package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const eventBook = "delivery/runbooks/RUNBOOK-EV1-SWAP.md"

func event(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS("testdata/event")); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestEvent(t *testing.T) {
	dir := event(t)
	t.Chdir(dir)
	out := expect(t, 0, "check")
	if !strings.Contains(out, "AUDIT.md:3: Pending:") || !strings.Contains(out, "completeness only") {
		t.Fatal(out)
	}
	if err := os.Remove("docs/SPEC.md"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(expect(t, 1, "check"), "docs/SPEC.md") {
		t.Fatal("missing page")
	}
}

func TestBadBooks(t *testing.T) {
	for name, want := range map[string]string{
		"missing":   "EV1-A02 requires missing or later step EV1-X99",
		"future":    "EV1-A01 requires missing or later step EV1-A02",
		"duplicate": "duplicate step EV1-A01", "field": "EV1-A02 missing Evidence",
		"title": "same ID", "empty": "needs a step",
	} {
		dir := event(t)
		put(t, filepath.Join(dir, eventBook), read(t, "testdata/bad/"+name+"/RUNBOOK-EV1-SWAP.md"))
		if out := expect(t, 1, "check", dir); !strings.Contains(out, want) {
			t.Fatalf("%s: %s", name, out)
		}
	}
}

func TestAnswers(t *testing.T) {
	dir := event(t)
	path := filepath.Join(dir, "README.md")
	put(t, path, "~~~go\n{{FILL: ignore}}\n~~~\n    Pending\nDoes not apply: owner, 2026-12-30, paper only")
	if out := expect(t, 0, "check", dir); !strings.Contains(out, "Does not apply") {
		t.Fatal(out)
	}
	put(t, path, "{{FILL: a}} {{FILL: b}}\nPending\nOwner: Pending: , 2026-12-30, why\nDoes not apply: me, 2026-02-30, why")
	out := expect(t, 1, "check", dir)
	if strings.Count(out, "README.md:1:") != 2 || strings.Count(out, "incomplete answer") != 3 {
		t.Fatal(out)
	}
}

func TestPack(t *testing.T) {
	dir := event(t)
	path := filepath.Join(dir, "pack.json")
	original := read(t, path)
	expect(t, 1, "check", "--profile=open", dir)
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	expect(t, 1, "check", dir)
	other := "RUNBOOK-EV1-OTHER.md"
	put(t, filepath.Join(dir, other), read(t, filepath.Join(dir, eventBook)))
	for _, data := range []string{
		"{", original + "{}", strings.Replace(original, "iso9001", "unknown", 1),
		strings.Replace(original, `"README.md"`, `"../outside"`, 1),
		strings.Replace(original, `"README.md"`, `"missing.md"`, 1),
		strings.Replace(original, `"runbooks": [`, `"runbooks": ["`+other+`",`, 1),
		`{"version":"1","profiles":["core"],"documents":[],"runbooks":[]}`,
	} {
		put(t, path, data)
		expect(t, 1, "check", dir)
	}
	put(t, path, `{"version":"1","profiles":["core"],"documents":[],"runbooks":["`+eventBook+`"]}`)
	expect(t, 0, "check", dir)
	put(t, filepath.Join(dir, "README.md"), "Pending")
	expect(t, 1, "check", dir)
}

func TestCompactRegister(t *testing.T) {
	dir := event(t)
	path := filepath.Join(dir, "pack.json")
	put(t, path, `{"version":"1","profiles":["core"],"documents":[{"path":"README.md","owner":"Pending","approver":"\u007b\u007bFILL: name}}"}],"runbooks":["`+eventBook+`"]}`)
	out := expect(t, 1, "check", dir)
	if !strings.Contains(out, "{{FILL: name}}") || !strings.Contains(out, "incomplete answer: Pending") {
		t.Fatal(out)
	}
}
