package worktree

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSourceViews(t *testing.T) {
	t.Chdir(t.TempDir())
	write := func(name, data string) {
		t.Helper()
		if err := os.WriteFile(name, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("main.go", "base")
	write("old_test.go", "original")
	write(".gitignore", "hidden\n")
	for _, args := range [][]string{{"init", "-q"}, {"add", "."}, {"-c", "user.name=Tests", "-c", "user.email=t@example.org", "commit", "-qm", "base"}} {
		if _, err := git(t.Context(), args...); err != nil {
			t.Fatal(err)
		}
	}
	write("hidden", "ignored")
	write("main.go", "candidate")
	write("new_test.go", "added")
	_, hash, err := changes(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	views, err := captureViews(t.Context(), "HEAD", hash)
	if err != nil {
		t.Fatal(err)
	}
	for _, prod := range []bool{false, true} {
		for _, tests := range []bool{false, true} {
			files := views.selectFiles(prod, tests)
			if (string(files["main.go"].data) == "candidate") != prod || (files["new_test.go"].mode != 0) != tests || files["hidden"].mode != 0 || string(files["old_test.go"].data) != "original" {
				t.Fatal(files)
			}
			dir := t.TempDir()
			if err := files.write(dir); err != nil || !files.intact(dir) {
				t.Fatalf("snapshot: %v", err)
			}
			write(filepath.Join(dir, "main.go"), "different")
			if files.intact(dir) {
				t.Fatal("missed source mutation")
			}
		}
	}
	write("main.go", "drift")
	if _, err := captureViews(t.Context(), "HEAD", hash); err == nil {
		t.Fatal("accepted stale candidate")
	}
}
