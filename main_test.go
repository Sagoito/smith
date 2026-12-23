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

func TestVersion(t *testing.T) {
	var out strings.Builder
	if got := run([]string{"version"}, &out, nil); got != 0 || out.String() != "smith dev (unknown)\n" {
		t.Fatalf("version returned %d and %q, want 0 and %q", got, out.String(), "smith dev (unknown)\n")
	}
	out.Reset()
	if got := run([]string{"version", "extra"}, &out, nil); got != 2 {
		t.Errorf("version extra returned %d, want 2", got)
	}
	for _, flag := range []string{"-h", "--help"} {
		out.Reset()
		if got := run([]string{flag}, &out, nil); got != 0 || !strings.Contains(out.String(), "smith version") {
			t.Errorf("%s returned %d and %q, want 0 and usage containing smith version", flag, got, out.String())
		}
	}
}

func TestLinkedVersion(t *testing.T) {
	const revision = "cd1d78987cb333b0204fa07ae38dc40a04c59afb"
	bin := t.TempDir() + "/smith"
	command(t, ".", "go", "build", "-ldflags", "-X main.version=v0.1.0 -X main.commit="+revision, "-o", bin, ".")
	if got, want := command(t, t.TempDir(), bin, "version"), "smith v0.1.0 ("+revision+")\n"; got != want {
		t.Errorf("version = %q, want %q", got, want)
	}
}
