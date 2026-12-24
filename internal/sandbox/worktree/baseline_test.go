package worktree

import (
	"os"
	"testing"
)

func TestTools(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.MkdirAll(".smith/bin", 0700); err != nil {
		t.Fatal(err)
	}
	write := func(name, value string) {
		if err := os.WriteFile(name, []byte(value), 0700); err != nil {
			t.Fatal(err)
		}
	}
	write("Makefile", "verify:\n\ttrue")
	write(".smith/bin/tool", "original")
	b, err := snapshot(t.Context(), t.TempDir(), "")
	if err != nil {
		t.Fatal(err)
	}
	write(".smith/bin/tool", "edited")
	if b.intact() {
		t.Fatal("changed tool")
	}
}

func TestVerifySnapshot(t *testing.T) {
	makefile, err := os.ReadFile("../../../Makefile")
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(t.TempDir())
	if err := os.WriteFile("Makefile", makefile, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := snapshot(t.Context(), t.TempDir(), ""); err == nil {
		t.Fatal("snapshot accepted missing check tools")
	}
	if err := os.MkdirAll(".smith/bin", 0700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"golangci-lint", "govulncheck", "gitleaks"} {
		if err := os.WriteFile(".smith/bin/"+name, []byte(name), 0700); err != nil {
			t.Fatal(err)
		}
	}
	b, err := snapshot(t.Context(), t.TempDir(), "")
	if err != nil || !b.intact() {
		t.Fatalf("snapshot failed integrity check, err = %v", err)
	}
}
