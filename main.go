package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

//go:embed all:templates
var blanks embed.FS

const book = "delivery/runbooks/RUNBOOK-P1-PROJECT.md"

var profiles = map[string][]string{
	"core": {"README.md", "docs/BRIEF.md", "docs/USER-STORIES.md", "docs/SPEC.md",
		"docs/TEST-PLAN.md", "docs/DECISIONS.md", "delivery/STATE.md"},
	"open":    {"LICENSE", "CONTRIBUTING.md", "SECURITY.md", ".github/pull_request_template.md"},
	"release": {"docs/THREATS.md", ".goreleaser.yaml"},
	"iso9001": {"docs/ROLES.md", "docs/quality/QUALITY-PLAN.md", "docs/quality/PROCEDURES.md",
		"docs/quality/RISKS.md", "docs/quality/SUPPLIERS.md", "docs/quality/NONCONFORMITIES.md",
		"docs/quality/AUDIT.md", "docs/quality/MANAGEMENT-REVIEW.md"},
}

type document struct {
	Path     string `json:"path"`
	ID       string `json:"id"`
	Version  string `json:"version"`
	Owner    string `json:"owner"`
	Approver string `json:"approver"`
	Date     string `json:"date"`
}

type pack struct {
	Version   string     `json:"version"`
	Profiles  []string   `json:"profiles"`
	Documents []document `json:"documents"`
	Runbooks  []string   `json:"runbooks"`
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout))
}

func run(args []string, out io.Writer) int {
	usage := func() int {
		fmt.Fprintln(out, "firstpapers new <folder> | check [folder]  (repeat --profile core|open|release|iso9001)")
		return 2
	}
	if len(args) == 0 || (args[0] != "new" && args[0] != "check") {
		return usage()
	}
	create := args[0] == "new"
	if !create {
		fmt.Fprintln(out, "This checks completeness only, not quality or conformity.")
	}
	selected := []string{"core"}
	dir := ""
	for i := 1; i < len(args); i++ {
		arg := args[i]
		value, flag := strings.CutPrefix(arg, "--profile=")
		switch {
		case arg == "--profile":
			i++
			if i == len(args) {
				return usage()
			}
			value = args[i]
		case flag:
		case arg == "" || strings.HasPrefix(arg, "-") || dir != "":
			return usage()
		default:
			dir = arg
			continue
		}
		if _, ok := profiles[value]; !ok {
			return usage()
		}
		if !slices.Contains(selected, value) {
			selected = append(selected, value)
		}
	}
	if dir == "" {
		if create {
			return usage()
		}
		dir = "."
	}
	root, err := openFolder(dir, create)
	if err != nil {
		fmt.Fprintln(out, err)
		return 3
	}
	defer root.Close()
	if create {
		return writePack(root, selected, out, writeFile)
	}
	return check(root, selected, out)
}

func openFolder(dir string, create bool) (*os.Root, error) {
	dir = filepath.Clean(dir)
	if create {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return nil, err
		}
	}
	before, err := os.Lstat(dir)
	if err != nil {
		return nil, err
	}
	if !before.IsDir() || before.Mode()&os.ModeSymlink != 0 || reparse(before) {
		return nil, fmt.Errorf("%s: expected a folder without a link", dir)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	after, err := root.Stat(".")
	if err != nil || !os.SameFile(before, after) {
		root.Close()
		return nil, fmt.Errorf("%s: cannot confirm folder identity", dir)
	}
	return root, nil
}

func writeFile(f *os.File, data []byte) error {
	if _, err := f.Write(data); err != nil {
		return err
	}
	return f.Sync()
}

func writePack(root *os.Root, selected []string, out io.Writer, write func(*os.File, []byte) error) int {
	fail := func(err error) int {
		fmt.Fprintln(out, err)
		return 3
	}
	dir, err := root.Open(".")
	if err != nil {
		return fail(err)
	}
	names, err := dir.Readdirnames(1)
	dir.Close()
	if err != nil && err != io.EOF {
		return fail(err)
	}
	if len(names) != 0 {
		fmt.Fprintln(out, "folder already contains", names[0])
		return 1
	}
	p := pack{Version: "1", Profiles: selected, Runbooks: []string{book}}
	paths := []string{}
	for _, profile := range selected {
		paths = append(paths, profiles[profile]...)
	}
	paths = append(paths, book)
	for i, path := range paths {
		p.Documents = append(p.Documents, document{path, fmt.Sprintf("D%02d", i+1), "1",
			"{{FILL: owner}}", "{{FILL: approver}}", "{{FILL: date}}"})
	}
	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return fail(err)
	}
	data = append(data, '\n')
	// The manifest is also the exclusive claim for concurrent creators.
	for _, path := range append([]string{"pack.json"}, paths...) {
		if path != "pack.json" {
			data, err = blanks.ReadFile("templates/" + path)
			if err != nil {
				return fail(err)
			}
		}
		if parent := filepath.Dir(path); parent != "." {
			if err := root.MkdirAll(parent, 0755); err != nil {
				return fail(err)
			}
		}
		f, err := root.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0644)
		if os.IsExist(err) {
			fmt.Fprintln(out, "already exists:", path)
			return 1
		}
		if err != nil {
			return fail(err)
		}
		fmt.Fprintln(out, "created", path)
		err = write(f, data)
		closeErr := f.Close()
		if err != nil {
			return fail(fmt.Errorf("%s: %w", path, err))
		}
		if closeErr != nil {
			return fail(closeErr)
		}
	}
	return 0
}
