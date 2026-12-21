package process

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDeadline(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 200*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, err := Exec(ctx, "", "sh", "-c", "sleep 15 & wait")
	if !errors.Is(err, context.DeadlineExceeded) || time.Since(start) > 3*time.Second {
		t.Fatal(err)
	}
}

func TestGitHubConfigIsolation(t *testing.T) {
	bin := t.TempDir()
	t.Setenv("PATH", bin)
	t.Setenv("GH_CONFIG_DIR", "/custom gh")
	t.Setenv("XDG_CONFIG_HOME", "/custom xdg")
	t.Setenv("GH_TOKEN", "sentinel")
	t.Setenv("GITHUB_TOKEN", "sentinel")

	const probe = `#!/bin/sh
if [ "$1" = sandbox ]; then printf 'smith-check-started\n'; fi
if [ -n "$GH_TOKEN$GITHUB_TOKEN" ]; then exit 1; fi
printf '%s|%s' "$GH_CONFIG_DIR" "$XDG_CONFIG_HOME"
`
	for _, name := range []string{"gh", "codex"} {
		if err := os.WriteFile(filepath.Join(bin, name), []byte(probe), 0700); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct{ name, want string }{
		{"gh", "/custom gh|/custom xdg"},
		{"codex", "|"},
	} {
		got, err := Exec(t.Context(), "", tc.name, "exec")
		if err != nil || string(got) != tc.want {
			t.Errorf("%s environment = %q, %v, want %q", tc.name, got, err, tc.want)
		}
	}
	got, err := Sandbox(t.Context(), t.TempDir(), t.TempDir(), "gh", "api")
	if err != nil || string(got) != "|" {
		t.Errorf("sandbox environment = %q, %v, want no GitHub configuration", got, err)
	}
}
