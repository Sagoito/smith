package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"smith/internal/sandbox"
)

func TestInit(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("PATH", "")
	var out strings.Builder
	if code := run([]string{"init", "extra"}, &out, nil); code != 2 {
		t.Fatalf("init extra returned %d, want 2", code)
	}
	out.Reset()
	if code := run([]string{"init"}, &out, nil); code != 0 || !strings.Contains(out.String(), "Replace both placeholders") {
		t.Fatalf("init returned %d, %q", code, out.String())
	}
	entries, err := os.ReadDir(".")
	if err != nil || len(entries) != 1 || entries[0].Name() != sandbox.ConfigFile {
		t.Fatalf("created entries %v, error %v", entries, err)
	}
	data, err := os.ReadFile(sandbox.ConfigFile)
	if err != nil || !strings.Contains(string(data), "version: 1") || !strings.Contains(string(data), "REPLACE_BASELINE") || !strings.Contains(string(data), "REPLACE_VERIFY") {
		t.Fatalf("starter file %q, error %v", data, err)
	}
	out.Reset()
	if code := run([]string{"init"}, &out, nil); code != 1 || !strings.Contains(out.String(), "already exists") {
		t.Fatalf("second init returned %d, %q", code, out.String())
	}
	if got, err := os.ReadFile(sandbox.ConfigFile); err != nil || string(got) != string(data) {
		t.Fatalf("existing file changed to %q, error %v", got, err)
	}
}

func TestInitRefusesSymlink(t *testing.T) {
	for _, target := range []string{"existing", "missing"} {
		t.Run(target, func(t *testing.T) {
			t.Chdir(t.TempDir())
			if target == "existing" {
				if err := os.WriteFile(target, []byte("keep"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.Symlink(target, sandbox.ConfigFile); err != nil {
				t.Fatal(err)
			}
			var out strings.Builder
			if code := run([]string{"init"}, &out, nil); code != 1 {
				t.Fatalf("init returned %d, %q", code, out.String())
			}
			if got, err := os.Readlink(sandbox.ConfigFile); err != nil || got != target {
				t.Fatalf("link points to %q, error %v", got, err)
			}
			data, err := os.ReadFile(target)
			if target == "missing" {
				if !errors.Is(err, os.ErrNotExist) {
					t.Fatalf("dangling link target now exists or is inaccessible: %v", err)
				}
				return
			}
			if err != nil || string(data) != "keep" {
				t.Fatalf("target changed to %q, error %v", data, err)
			}
		})
	}
}

func TestInitBeforeDispatch(t *testing.T) {
	home, repo := t.TempDir(), t.TempDir()
	bin := filepath.Join(t.TempDir(), "smith")
	command(t, ".", "go", "build", "-o", bin, ".")
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", home)
	t.Setenv("PATH", home+":"+os.Getenv("PATH"))
	if err := os.WriteFile(filepath.Join(home, "codex"), []byte("#!/bin/sh\ntouch \"$HOME/dispatched\"\nexit 1\n"), 0700); err != nil {
		t.Fatal(err)
	}
	command(t, repo, bin, "init")
	command(t, repo, "git", "init", "-q", "-b", "main")
	story := filepath.Join(home, "story.md")
	if err := os.WriteFile(story, []byte("Update docs\n## Acceptance criteria\n- README.md contains \"Go\"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, stage := range []string{"baseline", "verify"} {
		if stage == "verify" {
			data, err := os.ReadFile(filepath.Join(repo, sandbox.ConfigFile))
			if err != nil {
				t.Fatal(err)
			}
			config := strings.Replace(string(data), "REPLACE_BASELINE", "make, verify", 1)
			if err := os.WriteFile(filepath.Join(repo, sandbox.ConfigFile), []byte(config), 0600); err != nil {
				t.Fatal(err)
			}
		}
		command(t, repo, "git", "add", sandbox.ConfigFile)
		command(t, repo, "git", "-c", "user.name=Tests", "-c", "user.email=t@example.org", "commit", "-qm", stage)
		cmd := exec.Command(bin, "run", story)
		cmd.Dir = repo
		output, err := cmd.CombinedOutput()
		if cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != 1 || !strings.Contains(string(output), "smith.yaml: "+stage+"[1]") {
			t.Fatalf("unconfigured %s returned %q, error %v", stage, output, err)
		}
		if _, err := os.Stat(filepath.Join(home, "dispatched")); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("Codex invoked or marker inaccessible: %v", err)
		}
	}
}
