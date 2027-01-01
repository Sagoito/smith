package main

import (
	"os/exec"
	"strings"
	"testing"
)

func TestDoctor(t *testing.T) {
	for _, tt := range []struct {
		name        string
		missing     string
		wantExit    int
		wantMessage string
	}{
		{"all installed", "", 0, "specify: /bin/specify"},
		{"optional tool missing", "specify", 0, "specify: missing (optional)"},
		{"git missing", "git", 1, "git: missing"},
		{"go missing", "go", 1, "go: missing"},
		{"codex missing", "codex", 1, "codex: missing"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var out strings.Builder
			code := run([]string{"doctor"}, &out, func(name string) (string, error) {
				if name == tt.missing {
					return "", exec.ErrNotFound
				}
				return "/bin/" + name, nil
			})
			if code != tt.wantExit || !strings.Contains(out.String(), tt.wantMessage+"\n") {
				t.Fatalf("doctor returned %d and %q, want exit %d and line %q", code, out.String(), tt.wantExit, tt.wantMessage)
			}
			for _, name := range []string{"git", "go", "specify", "codex"} {
				if name != tt.missing && !strings.Contains(out.String(), name+": /bin/"+name+"\n") {
					t.Errorf("doctor did not report path for %s: %q", name, out.String())
				}
			}
		})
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

func TestVersionShort(t *testing.T) {
	for _, tt := range []struct {
		want    string
		ldflags string
	}{
		{"dev\n", ""},
		{"v0.1.0\n", "-X main.version=v0.1.0 -X main.commit=abc1234"},
	} {
		bin := t.TempDir() + "/smith"
		command(t, ".", "go", "build", "-ldflags", tt.ldflags, "-o", bin, ".")
		if got := command(t, t.TempDir(), bin, "version", "--short"); got != tt.want {
			t.Errorf("version --short = %q, want %q", got, tt.want)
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
