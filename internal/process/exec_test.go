package process

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestObserveStreams(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	if err := os.WriteFile(filepath.Join(dir, "codex"), []byte("#!/bin/sh\nshift 4\nexec \"$@\"\n"), 0700); err != nil {
		t.Fatal(err)
	}
	for _, stream := range []string{"stdout", "stderr"} {
		t.Run(stream, func(t *testing.T) {
			script := "printf '%s' \"$1\""
			if stream == "stderr" {
				script += " >&2"
			}
			out, stderr, err := Observe(t.Context(), dir, "", dir, "/bin/sh", "-c", script, "test", strings.Repeat("x", 5000))
			if err == nil || !strings.Contains(err.Error(), "exceeded limit") || len(out) > 4096 || len(stderr) > 4096 {
				t.Fatalf("%s got %d stdout bytes, %d stderr bytes, %v, want bounded output and overflow error", stream, len(out), len(stderr), err)
			}
		})
	}
}

func TestDeadline(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 200*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, err := Exec(ctx, "", "sh", "-c", "sleep 15 & wait")
	if !errors.Is(err, context.DeadlineExceeded) || time.Since(start) > 3*time.Second {
		t.Fatal(err)
	}
}
