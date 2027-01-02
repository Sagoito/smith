package host

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"smith/internal/process"
)

func TestDefaultSettings(t *testing.T) {
	for _, key := range []string{"SMITH_REPOSITORY", "SMITH_PUBLISHER"} {
		t.Setenv(key, "")
		if err := os.Unsetenv(key); err != nil {
			t.Fatal(err)
		}
	}
	if repo, publisher := (Client{}).Settings(); repo != "Sagoito/smith" || publisher != "Sagoito" {
		t.Errorf("Settings() = %q, %q, want Sagoito/smith, Sagoito", repo, publisher)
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
		var got []byte
		var err error
		if tc.name == "gh" {
			got, err = (Client{}).GitHub(t.Context(), "", "exec")
		} else {
			got, err = process.Exec(t.Context(), "", tc.name, "exec")
		}
		if err != nil || string(got) != tc.want {
			t.Errorf("%s environment = %q, %v, want %q", tc.name, got, err, tc.want)
		}
	}
	got, err := process.Sandbox(t.Context(), t.TempDir(), t.TempDir(), "gh", "api")
	if err != nil || string(got) != "|" {
		t.Errorf("sandbox environment = %q, %v, want no GitHub configuration", got, err)
	}
}

func TestPushUsesGitHubLogin(t *testing.T) {
	bin := t.TempDir()
	t.Setenv("PATH", bin)
	t.Setenv("XDG_CONFIG_HOME", "/custom xdg")
	t.Setenv("GH_TOKEN", "sentinel")
	t.Setenv("GITHUB_TOKEN", "sentinel")
	t.Setenv("SMITH_REPOSITORY", "Example-Team/notes")
	t.Setenv("SMITH_PUBLISHER", "release-bot")
	const probe = `#!/bin/sh
[ -z "$XDG_CONFIG_HOME" ] || exit 1
[ "$GH_CONFIG_DIR" = "$HOME/expected" ] || [ "$GH_CONFIG_DIR" = "$HOME/gh" ] || exit 1
printf '%s' "$GH_CONFIG_DIR" > "$HOME/config"
[ -z "$GH_TOKEN$GITHUB_TOKEN$SMITH_REPOSITORY$SMITH_PUBLISHER" ] || exit 1
[ "$GIT_INDEX_FILE" = index ] && [ "$GIT_TERMINAL_PROMPT" = 0 ] || exit 1
printf '%s\n' "$@" > "$HOME/args"
`
	t.Setenv("HOME", bin)
	t.Setenv("GH_CONFIG_DIR", filepath.Join(bin, "expected"))
	if err := os.WriteFile(filepath.Join(bin, "git"), []byte(probe), 0700); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{"expected", "gh"} {
		if dir == "gh" {
			t.Setenv("GH_CONFIG_DIR", "")
			t.Setenv("XDG_CONFIG_HOME", bin)
		}
		if err := (Client{}).Push(t.Context(), "Example-Team/notes", "index", "refs/heads/work", "next", "previous"); err != nil {
			t.Fatal(err)
		}
		got, err := os.ReadFile(filepath.Join(bin, "config"))
		if err != nil || string(got) != filepath.Join(bin, dir) {
			t.Fatalf("GH_CONFIG_DIR = %q, %v, want %s", got, err, dir)
		}
	}
	args, err := os.ReadFile(filepath.Join(bin, "args"))
	if err != nil {
		t.Fatal(err)
	}
	const scope = "http.https://github.com/Example-Team/notes.git."
	for _, want := range []string{
		"credential.helper=\n-c\ncredential.helper=!gh auth git-credential",
		scope + "followRedirects=false", scope + "extraHeader=",
		"--force-with-lease=refs/heads/work:previous\norigin\nnext:refs/heads/work",
	} {
		if !strings.Contains(string(args), want) {
			t.Errorf("Push used %q, want %q", args, want)
		}
	}
}
