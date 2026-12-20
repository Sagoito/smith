package run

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
	b, err := snapshot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	write(".smith/bin/tool", "edited")
	if b.intact() {
		t.Fatal("changed tool")
	}
	for _, name := range []string{"Makefile", ".github/workflows/test.yml", "main_test.go", "go.mod"} {
		if !protected(name) {
			t.Fatal(name)
		}
	}
}
