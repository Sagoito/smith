package main

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// Check all production files, including those behind platform build tags.
// Tests may wire concrete drivers and create local fixtures.
var allowedImports = map[string][]string{
	"orchestrator":     {"agents", "internal/session", "internal/runtime", "internal/sandbox"},
	"session":          {"agents", "internal/runtime"},
	"runtime":          {},
	"sandbox":          {},
	"sandbox/worktree": {"internal/sandbox", "internal/process"},
	"codex":            {"internal/runtime", "internal/process"},
	"host":             {"internal/process"},
	"process":          {},
}

func forbidden(dir, path string) bool {
	if local, ok := strings.CutPrefix(path, "smith/"); ok {
		return !slices.Contains(allowedImports[dir], local)
	}
	if dir == "orchestrator" && slices.Contains([]string{"os", "os/exec", "syscall", "net/http", "io/ioutil", "path/filepath"}, path) {
		return true
	}
	if dir == "runtime" || dir == "sandbox" {
		return path != "context"
	}
	return strings.HasPrefix(dir, "sandbox/") && (strings.Contains(path, "github") || strings.Contains(path, "credential"))
}

func TestArchitecture(t *testing.T) {
	seen := map[string]bool{}
	err := filepath.WalkDir("internal", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		dir := strings.TrimPrefix(filepath.ToSlash(filepath.Dir(path)), "internal/")
		if _, ok := allowedImports[dir]; !ok {
			t.Errorf("%s: declare the package dependencies in allowedImports before adding a driver", path)
			return nil
		}
		seen[dir] = true
		f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, imp := range f.Imports {
			name, err := strconv.Unquote(imp.Path.Value)
			if err != nil {
				return err
			}
			if forbidden(dir, name) {
				t.Errorf("%s imports %q. Use sandbox.Workspace for checkout operations and runtime.RuntimeAdapter.RunStep for model calls. Keep credentials in the CLI-injected Host and persist state through session.Report.", path, name)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for dir := range allowedImports {
		if !seen[dir] {
			t.Errorf("restore internal/%s or update the dependency contract", dir)
		}
	}
}

func TestForbiddenImports(t *testing.T) {
	for _, tc := range []struct{ dir, path string }{
		{"orchestrator", "os/exec"}, {"orchestrator", "os"}, {"orchestrator", "smith/internal/sandbox/worktree"},
		{"orchestrator", "smith/internal/codex"}, {"sandbox", "smith/internal/github"}, {"sandbox/worktree", "smith/internal/host"},
		{"session", "smith/internal/orchestrator"},
	} {
		if !forbidden(tc.dir, tc.path) {
			t.Errorf("%s must reject %s", tc.dir, tc.path)
		}
	}
}
