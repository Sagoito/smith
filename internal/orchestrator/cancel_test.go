package orchestrator

import (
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
	if code, err := localEngine().startStory(t.Context(), p, -time.Second, false); err != nil || code.Exit() != 124 {
		t.Fatal(code)
	}
}
