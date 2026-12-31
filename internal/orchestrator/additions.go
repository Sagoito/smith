package orchestrator

import (
	"bytes"
	"context"
	"go/ast"
	"go/parser"
	"go/token"
	"path"
	"regexp"
	"slices"
	"strings"
)

type testChanges struct {
	added, edited []string
}

func (c testChanges) names() []string {
	return slices.Concat(c.added, c.edited)
}

// testBlocker describes source changes only. Every path still requires review.
func (r *run) testBlocker(ctx context.Context, base string, paths []string) (string, testChanges) {
	const reason = "test change requires human review: "
	var description []string
	var selected testChanges
	for _, file := range paths {
		changes := r.inspectTest(ctx, base, file)
		if len(changes.names()) == 0 {
			return reason + file + " (cannot isolate test declarations)", testChanges{}
		}
		if path.Dir(file) != path.Dir(paths[0]) {
			return reason + "multiple test packages", testChanges{}
		}
		selected.added = append(selected.added, changes.added...)
		selected.edited = append(selected.edited, changes.edited...)
		for _, name := range changes.added {
			description = append(description, "added "+file+" "+name)
		}
		for _, name := range changes.edited {
			description = append(description, "edited "+file+" "+name)
		}
	}
	return reason + bounded(strings.Join(description, ", ")), selected
}

func (r *run) inspectTest(ctx context.Context, base, path string) testChanges {
	before, after, err := r.Sandbox.TestSources(ctx, base, path)
	if err != nil {
		return testChanges{}
	}
	return changedTests(before, after)
}

// changedTests removes new declarations and masks only edited test bodies.
// Exact comparison preserves imports, signatures, helpers and other tests.
func changedTests(before, after []byte) testChanges {
	type span struct{ start, end int }
	existing := map[string]span{}
	if len(before) > 0 {
		fs := token.NewFileSet()
		old, err := parser.ParseFile(fs, "", before, parser.SkipObjectResolution)
		if err != nil {
			return testChanges{}
		}
		for _, decl := range old.Decls {
			if f, ok := decl.(*ast.FuncDecl); ok && f.Recv == nil {
				existing[f.Name.Name] = span{}
				if standaloneTest(f) {
					existing[f.Name.Name] = span{fs.PositionFor(f.Body.Pos(), false).Offset, fs.PositionFor(f.Body.End(), false).Offset}
				}
			}
		}
	}
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "", after, parser.SkipObjectResolution|parser.ParseComments)
	if err != nil {
		return testChanges{}
	}
	for _, group := range file.Comments {
		for _, c := range group.List {
			if strings.HasPrefix(c.Text, "//go:") || strings.HasPrefix(c.Text, "// +build") {
				return testChanges{}
			}
		}
	}
	if !testImports(file, len(before) == 0) {
		return testChanges{}
	}
	var changes testChanges
	var kept, original []byte
	pos, oldPos := 0, 0
	for _, decl := range file.Decls {
		f, ok := decl.(*ast.FuncDecl)
		if !ok {
			if len(before) == 0 && decl.(*ast.GenDecl).Tok != token.IMPORT {
				return testChanges{}
			}
			continue
		}
		name := f.Name.Name
		if old, ok := existing[name]; ok {
			if old.start == 0 {
				continue
			}
			if !standaloneTest(f) || old.start < oldPos {
				return testChanges{}
			}
			start, end := fs.PositionFor(f.Body.Pos(), false).Offset, fs.PositionFor(f.Body.End(), false).Offset
			if !bytes.Equal(before[old.start:old.end], after[start:end]) {
				changes.edited = append(changes.edited, name)
				original = append(original, before[oldPos:old.start]...)
				kept = append(kept, after[pos:start]...)
				oldPos, pos = old.end, end
			}
			continue
		}
		if !standaloneTest(f) || slices.Contains(changes.added, name) {
			return testChanges{}
		}
		changes.added = append(changes.added, name)
		start, end := fs.PositionFor(f.Pos(), false).Offset, fs.PositionFor(f.End(), false).Offset
		if start == 0 || after[start-1] != '\n' || end >= len(after) || after[end] != '\n' {
			return testChanges{}
		}
		kept = append(kept, after[pos:start]...)
		pos = end + 1
		if pos < len(after) && after[pos] == '\n' {
			pos++
		} else if pos == len(after) && bytes.HasSuffix(kept, []byte("\n\n")) {
			kept = kept[:len(kept)-1]
		}
	}
	if len(before) > 0 && !bytes.Equal(append(original, before[oldPos:]...), append(kept, after[pos:]...)) {
		return testChanges{}
	}
	return changes
}

func testImports(file *ast.File, newFile bool) bool {
	testing := false
	for _, imp := range file.Imports {
		if imp.Name != nil {
			return false
		}
		switch imp.Path.Value {
		case `"testing"`:
			testing = true
		case `"bytes"`, `"fmt"`, `"os"`, `"os/exec"`, `"path/filepath"`, `"strings"`:
		default:
			if newFile {
				return false
			}
		}
	}
	return testing
}

var testName = regexp.MustCompile(`^Test[A-Z0-9_][a-zA-Z0-9_]*$`)

func standaloneTest(f *ast.FuncDecl) bool {
	if f.Recv != nil || f.Body == nil || f.Type.TypeParams != nil || f.Type.Results != nil || f.Name.Name == "TestMain" || !testName.MatchString(f.Name.Name) || f.Type.Params.NumFields() != 1 {
		return false
	}
	ptr, ok := f.Type.Params.List[0].Type.(*ast.StarExpr)
	if !ok {
		return false
	}
	typ, ok := ptr.X.(*ast.SelectorExpr)
	if !ok || typ.Sel.Name != "T" {
		return false
	}
	pkg, ok := typ.X.(*ast.Ident)
	if !ok || pkg.Name != "testing" {
		return false
	}
	for node := range ast.Preorder(f.Body) {
		if id, ok := node.(*ast.Ident); ok {
			switch id.Name {
			case "Skip", "Skipf", "SkipNow", "Exit", "Goexit":
				return false
			}
		}
	}
	return true
}
