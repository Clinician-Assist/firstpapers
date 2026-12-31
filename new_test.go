package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func expect(t *testing.T, want int, args ...string) string {
	t.Helper()
	var out bytes.Buffer
	if got := run(args, &out); got != want {
		t.Fatalf("%v: got %d, want %d\n%s", args, got, want, out.String())
	}
	return out.String()
}

func put(t *testing.T, path, data string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestNew(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "new")
	expect(t, 0, "new", "--profile", "open", dir, "--profile=iso9001", "--profile", "release")
	for _, paths := range profiles {
		for _, path := range paths {
			if !strings.Contains(read(t, filepath.Join(dir, path)), "{{FILL:") {
				t.Error(path)
			}
		}
	}
	expect(t, 1, "check", dir)
	expect(t, 2, "new")
	expect(t, 2, "new", "--profile", "bad", dir)
	expect(t, 2, "check", "--profile=bad")
	expect(t, 2, "check", dir, dir)
	expect(t, 3, "check", filepath.Join(dir, "absent"))
}

func TestNonempty(t *testing.T) {
	for _, data := range []string{"", "keep"} {
		dir := t.TempDir()
		path := filepath.Join(dir, "README.md")
		put(t, path, data)
		if !strings.Contains(expect(t, 1, "new", dir), "README.md") || read(t, path) != data {
			t.Fatal("existing file lost or unnamed")
		}
	}
}

func TestConcurrent(t *testing.T) {
	dir := t.TempDir()
	results := make(chan int, 2)
	for range 2 {
		go func() { results <- run([]string{"new", dir}, io.Discard) }()
	}
	if a, b := <-results, <-results; a+b != 1 {
		t.Fatal(a, b)
	}
}

func TestInterruptedWrite(t *testing.T) {
	dir := t.TempDir()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	var out bytes.Buffer
	code := writePack(root, []string{"core"}, &out, func(f *os.File, data []byte) error {
		if strings.HasSuffix(f.Name(), "README.md") {
			return errors.New("disk full")
		}
		return writeFile(f, data)
	})
	if code != 3 || !strings.Contains(out.String(), "created pack.json\ncreated README.md") ||
		read(t, filepath.Join(dir, "README.md")) != "" || read(t, filepath.Join(dir, "pack.json")) == "" {
		t.Fatal(code, out.String())
	}
	expect(t, 1, "new", dir)
}

func linkDir(t *testing.T, target, link string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		if msg, err := exec.Command("cmd", "/c", "mklink", "/J", link, target).CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, msg)
		}
	} else if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
}

func TestOutsideLinkOrJunction(t *testing.T) {
	dir, outside := t.TempDir(), t.TempDir()
	link := filepath.Join(dir, "docs")
	linkDir(t, outside, link)
	expect(t, 3, "new", link+string(os.PathSeparator))
	expect(t, 3, "check", link)
	expect(t, 1, "new", dir)
	put(t, filepath.Join(dir, "pack.json"), `{"version":"1","profiles":["core"],"documents":[],"runbooks":["x"]}`)
	expect(t, 3, "check", dir)
	if entries, err := os.ReadDir(outside); err != nil || len(entries) != 0 {
		t.Fatal(entries, err)
	}
}

func TestFileAppearsDuringCreation(t *testing.T) {
	dir := t.TempDir()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	path := filepath.Join(dir, "README.md")
	code := writePack(root, []string{"core"}, io.Discard, func(f *os.File, data []byte) error {
		put(t, path, "someone else's work")
		return writeFile(f, data)
	})
	if code != 1 || read(t, path) != "someone else's work" {
		t.Fatal("failed to protect a late arrival")
	}
}
