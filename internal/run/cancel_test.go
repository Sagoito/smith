package run

import (
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestTimeout(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	p := filepath.Join(dir, "story")
	if err := os.WriteFile(p, []byte("do it\n## Acceptance criteria\n- complete"), 0600); err != nil {
		t.Fatal(err)
	}
	if code := execute(t.Context(), p, io.Discard, io.Discard, -time.Second); code != 124 {
		t.Fatal(code)
	}
}
