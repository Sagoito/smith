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

// testBlocker describes source changes only. Every path still requires review.
func (r *run) testBlocker(ctx context.Context, base string, paths []string) (string, []string) {
	const reason = "test change requires human review: "
	var additions, selected []string
	for _, file := range paths {
		names := r.inspectTest(ctx, base, file)
		if len(names) == 0 {
			return reason + file, nil
		}
		if path.Dir(file) != path.Dir(paths[0]) {
			return reason + "multiple test packages", nil
		}
		selected = append(selected, names...)
		for _, name := range names {
			additions = append(additions, file+" "+name)
		}
	}
	return reason + "added " + bounded(strings.Join(additions, ", ")), selected
}

func (r *run) inspectTest(ctx context.Context, base, path string) []string {
	before, after, err := r.Sandbox.TestSources(ctx, base, path)
	if err != nil {
		return nil
	}
	return addedTests(before, after)
}

// addedTests removes only newly declared tests and their separating blank
// lines. Exact comparison preserves existing comments, imports and bodies.
func addedTests(before, after []byte) []string {
	existing := map[string]bool{}
	if len(before) > 0 {
		old, err := parser.ParseFile(token.NewFileSet(), "", before, parser.SkipObjectResolution)
		if err != nil {
			return nil
		}
		for _, decl := range old.Decls {
			if f, ok := decl.(*ast.FuncDecl); ok && f.Recv == nil {
				existing[f.Name.Name] = true
			}
		}
	}
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "", after, parser.SkipObjectResolution|parser.ParseComments)
	if err != nil {
		return nil
	}
	for _, group := range file.Comments {
		for _, c := range group.List {
			if strings.HasPrefix(c.Text, "//go:") || strings.HasPrefix(c.Text, "// +build") {
				return nil
			}
		}
	}
	if !testImports(file, len(before) == 0) {
		return nil
	}
	var names []string
	var kept []byte
	pos := 0
	for _, decl := range file.Decls {
		f, ok := decl.(*ast.FuncDecl)
		if !ok {
			if len(before) == 0 && decl.(*ast.GenDecl).Tok != token.IMPORT {
				return nil
			}
			continue
		}
		if existing[f.Name.Name] {
			continue
		}
		if !standaloneTest(f) || slices.Contains(names, f.Name.Name) {
			return nil
		}
		names = append(names, f.Name.Name)
		start, end := fs.PositionFor(f.Pos(), false).Offset, fs.PositionFor(f.End(), false).Offset
		if start == 0 || after[start-1] != '\n' || end >= len(after) || after[end] != '\n' {
			return nil
		}
		kept = append(kept, after[pos:start]...)
		pos = end + 1
		if pos < len(after) && after[pos] == '\n' {
			pos++
		} else if pos == len(after) && bytes.HasSuffix(kept, []byte("\n\n")) {
			kept = kept[:len(kept)-1]
		}
	}
	if len(before) > 0 && !bytes.Equal(before, append(kept, after[pos:]...)) {
		return nil
	}
	return names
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
		case `"bytes"`, `"fmt"`, `"os"`, `"path/filepath"`, `"strings"`:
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
