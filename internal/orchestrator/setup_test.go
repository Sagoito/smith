package orchestrator

import (
	"archive/zip"
	"bytes"
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type setupDatabase []byte

func (db setupDatabase) RoundTrip(*http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(bytes.NewReader(db))}, nil
}

func TestSetupBeforeAssessment(t *testing.T) {
	var data bytes.Buffer
	archive := zip.NewWriter(&data)
	if _, err := archive.Create("index.json"); err != nil {
		t.Fatal(err)
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	client := http.DefaultClient
	t.Cleanup(func() { http.DefaultClient = client })
	http.DefaultClient = &http.Client{Transport: setupDatabase(data.Bytes())}
	home, repo := t.TempDir(), t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", home)
	t.Setenv("PATH", home+":"+os.Getenv("PATH"))
	t.Setenv("GH_TOKEN", "PRIVATE")
	t.Setenv("GITHUB_TOKEN", "PRIVATE")
	t.Setenv("FAKE_LOG", filepath.Join(home, "commands"))
	t.Chdir(repo)
	write := func(name, text string) {
		t.Helper()
		if err := os.WriteFile(name, []byte(text), 0700); err != nil {
			t.Fatal(err)
		}
	}
	story := filepath.Join(home, "story.md")
	write(story, "Update docs\n## Acceptance criteria\n- README.md contains \"Go\"")
	write("smith.yaml", "version: 1\nsetup: [[go, mod, download], [make, tools]]\nbaseline: [[make, verify]]\nverify: [[make, verify]]\n")
	write("go.mod", "module demo\n\ngo 1.24\n")
	write("README.md", "base")
	write("Makefile", "tools:\n\t@mkdir -p .smith/bin\n\t@cp /usr/bin/true .smith/bin/gitleaks\n\t@cp /usr/bin/true .smith/bin/golangci-lint\n\t@cp /usr/bin/true .smith/bin/govulncheck\nverify:\n\t@python3 --version\n")
	write(filepath.Join(home, "codex"), `#!/bin/sh
set -eu
[ "$1 $2 $3 $4" = "sandbox -P :workspace --" ] || exit 2
[ -z "${GH_TOKEN-}${GITHUB_TOKEN-}${GH_CONFIG_DIR-}${XDG_CONFIG_HOME-}" ] || exit 3
if [ "$9" = python3 ]; then
 if [ "$FAKE_STEPS" = python ]; then exit 1; fi
 shift 4
 exec "$@"
fi
[ ! -e .git ] && [ ! -e ignored ] && [ "$(cat README.md)" = base ] || exit 4
echo "${9-} ${10-} ${11-}" >> "$FAKE_LOG"
case "$FAKE_STEPS" in
  fail) echo PRIVATE >&2; exit 9;;
  second) if [ "$9" = make ]; then echo PRIVATE >&2; exit 9; fi;;
  cancel) sleep 30 & wait;;
  edit) echo changed > README.md;;
  extra) if [ "$9" = make ]; then mkdir -p .smith/bin; touch .smith/bin/other; fi;;
  missing) if [ "$9" = make ]; then mkdir -p .smith/bin; exit 0; fi;;
esac
shift 4
exec "$@"
`)
	for _, args := range [][]string{
		{"init", "-q", "-b", "main"}, {"add", "."},
		{"-c", "user.name=Tests", "-c", "user.email=t@example.org", "commit", "-qm", "base"},
	} {
		if _, err := git(t.Context(), args...); err != nil {
			t.Fatal(err)
		}
	}
	write(".git/info/exclude", "ignored\n")
	write("ignored", "host only")
	for _, tc := range []struct {
		name, outcome, reason string
		calls, steps          int
	}{
		{"fail", "failed", "setup[1]", 0, 1},
		{"second", "failed", "setup[2]", 0, 2},
		{"extra", "failed", "setup[2]", 0, 2},
		{"missing", "failed", "setup[2]", 0, 2},
		{"python", "failed", "python3", 0, 2},
		{"edit", "failed", "setup[1]", 0, 1},
		{"cancel", "timed_out", "setup[1]", 0, 1},
		{"success", "declined", "Too broad", 1, 2},
		{"repeat", "declined", "Too broad", 1, 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("FAKE_STEPS", tc.name)
			if tc.name == "repeat" {
				write("smith.yaml", "version: 1\nsetup: [[go, mod, download], [make, tools], [make, tools]]\nbaseline: [[make, verify]]\nverify: [[make, verify]]\n")
				if _, err := git(t.Context(), "-c", "user.name=Tests", "-c", "user.email=t@example.org", "commit", "-qam", "repeat"); err != nil {
					t.Fatal(err)
				}
			}
			write(filepath.Join(home, "commands"), "")
			model := &countingRuntime{}
			engine := localEngine()
			engine.Runtime = model
			ctx := t.Context()
			if tc.name == "cancel" {
				var cancel context.CancelFunc
				ctx, cancel = context.WithTimeout(ctx, time.Second)
				defer cancel()
			}
			start := time.Now()
			report, err := engine.Start(ctx, story, false)
			if err != nil {
				t.Fatal(err)
			}
			log, err := os.ReadFile(filepath.Join(home, "commands"))
			if err != nil {
				t.Fatal(err)
			}
			if report.Outcome != tc.outcome || !strings.Contains(report.Reason, tc.reason) || strings.Contains(report.Reason, "PRIVATE") || model.calls != tc.calls || report.Candidate != "" || time.Since(start) > 5*time.Second {
				t.Fatalf("got %s, %q, %d model calls, candidate %q in %v", report.Outcome, report.Reason, model.calls, report.Candidate, time.Since(start))
			}
			want := "go mod download\n"
			want += strings.Repeat("make tools \n", tc.steps-1)
			if string(log) != want {
				t.Fatalf("setup commands %q", log)
			}
			if tc.calls == 0 && (report.LastStage != "setup" || report.NextAction == "" || len(report.Attempts) != 0) {
				t.Fatalf("missing setup diagnostics or unexpected calls: %+v", report)
			}
		})
	}
}
