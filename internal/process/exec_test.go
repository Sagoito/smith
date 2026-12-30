package process

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestReplaySocketScope(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	if err := os.WriteFile(filepath.Join(dir, "codex"), []byte("#!/bin/sh\nprintf 'smith-check-started\\n%s' \"$*\"\n"), 0700); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		args      []string
		fullSuite bool
	}{
		{[]string{"test", "-json", "-count=1", "./..."}, true},
		{[]string{"test", "-json", "-count=1", "-run", "TestShort", "."}, false},
		{[]string{"build", "."}, false},
	} {
		out, err := SandboxIn(t.Context(), dir, "", dir, "go", tc.args...)
		want := runtime.GOOS == "darwin" && tc.fullSuite
		if err != nil || strings.Contains(string(out), "--allow-unix-socket") != want || want && !strings.Contains(string(out), "--allow-unix-socket "+dir+" ") {
			t.Errorf("go %v got %q, %v, want scratch socket grant %t", tc.args, out, err, want)
		}
	}
}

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
