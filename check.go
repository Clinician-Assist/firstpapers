package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

type report struct {
	out  io.Writer
	code int
}

func (r *report) note(level int, file string, line int, msg string) {
	r.code = max(level, r.code)
	fmt.Fprintf(r.out, "%s:%d: %s\n", file, line, msg)
}

func (r *report) read(root *os.Root, path string) ([]byte, bool) {
	if !fs.ValidPath(path) || path == "." || !filepath.IsLocal(path) || strings.ContainsAny(path, "\\:\x00") {
		r.note(1, "pack.json", 1, "invalid document path "+path)
		return nil, false
	}
	info, err := root.Stat(path)
	if err == nil && !info.Mode().IsRegular() {
		err = errors.New("expected a regular file")
	}
	var data []byte
	if err == nil {
		data, err = root.ReadFile(path)
	}
	if errors.Is(err, fs.ErrNotExist) {
		r.note(1, path, 1, "missing document")
	} else if err != nil {
		r.note(3, path, 1, err.Error())
	} else if !utf8.Valid(data) || len(bytes.TrimSpace(data)) == 0 {
		r.note(1, path, 1, "expected nonempty UTF-8 text")
	} else {
		return data, true
	}
	return nil, false
}

func check(root *os.Root, selected []string, out io.Writer) int {
	r := report{out: out}
	const manifest = "pack.json"
	var p pack
	if data, ok := r.read(root, manifest); ok {
		r.register(data)
		decoder := json.NewDecoder(bytes.NewReader(data))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&p); err != nil || decoder.Decode(new(any)) != io.EOF ||
			p.Version != "1" || len(p.Profiles) == 0 || p.Documents == nil {
			r.note(1, manifest, 1, "broken pack: expected version 1, profiles and document register")
		}
	}
	paths := []string{}
	books := map[string]bool{}
	for _, profile := range append(selected, p.Profiles...) {
		names, ok := profiles[profile]
		if !ok {
			r.note(1, manifest, 1, "unknown profile "+profile)
		}
		paths = append(paths, names...)
	}
	for _, doc := range p.Documents {
		paths = append(paths, doc.Path)
	}
	if len(p.Runbooks) == 0 {
		r.note(1, manifest, 1, "list at least one runbook")
	}
	for _, path := range p.Runbooks {
		if path == manifest {
			r.note(1, manifest, 1, "pack.json cannot be a runbook")
			continue
		}
		if books[path] {
			r.note(1, manifest, 1, "duplicate runbook "+path)
		}
		books[path] = true
		paths = append(paths, path)
	}
	seen, ids := map[string]bool{}, map[string]bool{}
	for _, path := range paths {
		if seen[path] {
			continue
		}
		seen[path] = true
		data, ok := r.read(root, path)
		if !ok || path == manifest {
			continue
		}
		if books[path] {
			b := &runbook{report: &r, path: path, steps: map[string]bool{}}
			r.lines(path, data, b)
			b.finish(ids)
		} else {
			r.lines(path, data, nil)
		}
	}
	return r.code
}

var (
	blank  = regexp.MustCompile(`\{\{FILL:[^}]*\}\}`)
	fence  = regexp.MustCompile("^ {0,3}(`{3,}|~{3,})")
	status = regexp.MustCompile(`(?i)^(Pending|Does not apply)(:.*)?$`)
)

// Scan decoded strings so compact JSON and escaped braces behave like pretty JSON.
func (r *report) register(data []byte) {
	dec := json.NewDecoder(bytes.NewReader(data))
	line, offset := 1, int64(0)
	for {
		token, err := dec.Token()
		if err != nil {
			return // check reports malformed JSON separately.
		}
		end := dec.InputOffset()
		line += bytes.Count(data[offset:end], []byte{'\n'})
		offset = end
		if value, ok := token.(string); ok {
			for _, gap := range blank.FindAllString(value, -1) {
				r.note(1, "pack.json", line, gap)
			}
			r.answer("pack.json", line, value)
		}
	}
}

func (r *report) lines(path string, data []byte, book *runbook) {
	open := ""
	for i, raw := range strings.Split(string(data), "\n") {
		line := strings.TrimSpace(raw)
		if open != "" {
			if close := fence.FindStringSubmatch(raw); close != nil && strings.HasPrefix(close[1], open) && line == close[1] {
				open = ""
			}
			continue
		}
		if m := fence.FindStringSubmatch(raw); m != nil {
			open = m[1]
			continue
		}
		if strings.HasPrefix(raw, "    ") || strings.HasPrefix(raw, "\t") {
			continue
		}
		for _, gap := range blank.FindAllString(line, -1) {
			r.note(1, path, i+1, gap)
		}
		if book != nil {
			book.line(i+1, line)
		}
		for _, cell := range strings.Split(line, "|") {
			answer := strings.TrimSpace(cell)
			if strings.HasPrefix(answer, "- ") || strings.HasPrefix(answer, "* ") {
				answer = strings.TrimSpace(answer[2:])
			}
			if !status.MatchString(answer) {
				if _, value, ok := strings.Cut(answer, ":"); ok {
					answer = strings.TrimSpace(value)
				}
			}
			r.answer(path, i+1, answer)
		}
	}
}

func (r *report) answer(path string, n int, s string) {
	m := status.FindStringSubmatch(s)
	if m == nil {
		return
	}
	parts := strings.SplitN(strings.TrimPrefix(m[2], ":"), ",", 3)
	if strings.HasPrefix(m[2], ":") && len(parts) == 3 && strings.TrimSpace(parts[0]) != "" && strings.TrimSpace(parts[2]) != "" {
		if _, err := time.Parse("2006-01-02", strings.TrimSpace(parts[1])); err == nil {
			r.note(0, path, n, s)
			return
		}
	}
	r.note(1, path, n, "incomplete answer: "+s)
}
