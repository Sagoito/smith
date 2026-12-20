package main

import (
	"os/exec"
	"strings"
	"testing"
)

func TestDoctor(t *testing.T) {
	for _, missing := range []string{"", "specify"} {
		var out strings.Builder
		code := run([]string{"doctor"}, &out, func(name string) (string, error) {
			if name == missing {
				return "", exec.ErrNotFound
			}
			return "/bin/" + name, nil
		})
		want := 0
		if missing != "" {
			want = 1
		}
		if code != want || !strings.Contains(out.String(), "codex: /bin/codex") || (missing != "" && !strings.Contains(out.String(), "specify: missing")) {
			t.Fatalf("missing %q got %d and %q", missing, code, out.String())
		}
	}
}

func TestUsage(t *testing.T) {
	for arg, want := range map[string]int{"--help": 0, "unknown": 2} {
		var out strings.Builder
		if got := run([]string{arg}, &out, nil); got != want || !strings.Contains(out.String(), "Usage:") {
			t.Fatalf("%s returned %d and %q", arg, got, out.String())
		}
	}
}
