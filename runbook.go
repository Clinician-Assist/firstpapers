package main

import (
	"path/filepath"
	"regexp"
	"strings"
)

var (
	title  = regexp.MustCompile(`^# Runbook ([^: ]+):`)
	step   = regexp.MustCompile(`^\*\*([^ ]+)\s+\[[^]]+\]`)
	fields = []string{"Owner", "Requires", "Approval", "Action", "Done when", "Evidence", "On failure"}
)

type runbook struct {
	*report
	path, id, current string
	start             int
	steps, filled     map[string]bool
}

func (b *runbook) endStep() {
	if b.current == "" {
		return
	}
	for _, name := range fields {
		if !b.filled[name] {
			b.note(1, b.path, b.start, b.current+" missing "+name)
		}
	}
	b.current = ""
}

func (b *runbook) line(n int, line string) {
	if m := title.FindStringSubmatch(line); m != nil {
		if b.id != "" {
			b.note(1, b.path, n, "multiple runbook titles")
		}
		b.id = m[1]
	}
	if strings.HasPrefix(line, "#") || strings.HasPrefix(line, "Exit:") {
		b.endStep()
	}
	if m := step.FindStringSubmatch(line); m != nil {
		b.endStep()
		b.current, b.start = m[1], n
		if b.steps[b.current] {
			b.note(1, b.path, n, "duplicate step "+b.current)
		}
		b.steps[b.current] = true
		b.filled = map[string]bool{}
		return
	}
	name, value, ok := strings.Cut(line, ":")
	value = strings.TrimSpace(value)
	if b.current == "" || !ok || value == "" {
		return
	}
	b.filled[name] = true
	if name == "Requires" && value != "None" {
		ids := strings.Fields(strings.ReplaceAll(value, ",", " "))
		if len(ids) == 0 {
			b.filled[name] = false
		}
		for _, id := range ids {
			if id == b.current || !b.steps[id] {
				b.note(1, b.path, n, b.current+" requires missing or later step "+id)
			}
		}
	}
}

func (b *runbook) finish(ids map[string]bool) {
	b.endStep()
	name := filepath.Base(b.path)
	if b.id == "" || !strings.HasPrefix(name, "RUNBOOK-"+b.id+"-") || !strings.HasSuffix(name, ".md") {
		b.note(1, b.path, 1, "file and runbook title must give the same ID: "+b.id)
	}
	if b.id != "" {
		if ids[b.id] {
			b.note(1, b.path, 1, "duplicate runbook ID "+b.id)
		}
		ids[b.id] = true
	}
	if len(b.steps) == 0 {
		b.note(1, b.path, 1, "runbook needs a step")
	}
}
