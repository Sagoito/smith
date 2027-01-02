package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"smith/internal/session"
)

func command(t *testing.T, dir, name string, args ...string) string {
	t.Helper()
	c := exec.Command(name, args...)
	c.Dir = dir
	b, err := c.CombinedOutput()
	if err != nil {
		t.Fatalf("%v %v %s", args, err, b)
	}
	return string(b)
}

type scenario struct {
	story, steps string
	exit         int
	outcome      string
}

func TestRun(t *testing.T) {
	t.Setenv("SMITH_REPOSITORY", "Sagoito/smith")
	t.Setenv("SMITH_PUBLISHER", "Sagoito")
	commandCache := strings.TrimSpace(command(t, ".", "go", "env", "GOCACHE"))
	base := t.TempDir()
	smith := filepath.Join(base, "smith")
	command(t, ".", "go", "build", "-o", smith, ".")
	command(t, ".", "go", "build", "-o", filepath.Join(base, "codex"), "./testdata/fake-codex")
	t.Setenv("PATH", base+":"+os.Getenv("PATH"))
	for _, key := range []string{"SMITH_MODEL", "SMITH_ASSESS_MODEL", "SMITH_IMPLEMENT_MODEL", "SMITH_REVIEW_MODEL"} {
		t.Setenv(key, "")
	}
	cases := []scenario{
		{"display", "display-plan shared-printer show-only approve", 0, "completed"},
		{"display", "display-plan storage-only storage-only storage-only storage-only", 1, "failed"},
		{"display", "display-plan omit-zero omit-zero omit-zero omit-zero", 1, "failed"},
		{"docs", "malformed-plan", 1, "failed"},
		{"docs", "missing-plan", 1, "failed"},
		{"docs", "stale-plan", 1, "failed"},
		{"version", "assess version version-review", 0, "completed"},
		{"issue-version", "assess version version-review", 1, "needs_review"},
		{"issue-version", "assess version-test version-review", 1, "needs_review"},
		{"regression", "assess regression version-review", 1, "needs_review"},
		{"mapped", "probe mapped approve", 0, "completed"},
		{"mapped", "probe mapped-test approve", 1, "needs_review"},
		{"extra", "probe mapped approve", 1, "needs_review"},
		{"duplicate", "probe mapped approve", 1, "needs_review"},
		{"subjective", "probe wrong probe-fix approve", 1, "needs_review"},
		{"docs", "probe replace-probe approve", 1, "needs_review"},
		{"docs", "probe-bad", 1, "failed"},
		{"docs", "probe-green", 1, "failed"},
		{"docs", "probe-error", 1, "failed"},
		{"docs", "probe-silent", 1, "failed"},
		{"help", "assess duplicate duplicate duplicate duplicate", 1, "failed"},
		{"help", "assess broken broken broken broken", 1, "failed"},
		{"help", "assess wrong wrong wrong wrong", 1, "failed"},
		{"docs", "assess wrong retry approve", 0, "completed"},
		{"docs", "assess sleep", 130, "interrupted"},
		{"docs", "assess fail", 1, "failed"},
		{"docs", "bad", 1, "failed"},
		{"subjective", "assess docs approve", 1, "needs_review"},
		{"help", "assess help approve", 0, "completed"},
		{"docs", "assess docs approve", 0, "completed"},
		{"docs", "assess unrelated approve", 1, "needs_review"},
		{"docs", "assess additional approve", 0, "completed"},
		{"docs", "assess new-test approve", 1, "needs_review"},
		{"docs", "assess setup-test approve", 1, "needs_review"},
		{"docs", "assess file-test approve", 1, "needs_review"},
		{"docs", "assess edited-test approve", 1, "needs_review"},
		{"docs", "assess misleading-test approve", 1, "needs_review"},
		{"docs", "assess build-test approve", 1, "needs_review"},
		{"docs", "assess mixed-tests approve", 1, "needs_review"},
		{"docs", "assess late-question", 3, "needs_clarification"},
		{"docs", "assess change-guidance approve", 1, "needs_review"},
		{"docs", "assess weak approve", 1, "needs_review"},
		{"docs", "assess change-config", 1, "needs_review"},
		{"docs", "assess docs reject", 1, "needs_review"},
		{"docs", "assess docs uncertain", 1, "needs_review"},
		{"docs", "assess docs drift", 1, "failed"},
		{"docs", "assess docs bad", 1, "failed"},
		{"docs", "assess denied", 1, "failed"},
		{"docs", "assess", 1, "failed"},
		{"empty", "", 2, ""},
		{"retention", "clarify", 3, "needs_clarification"},
		{"oversized", "decline", 4, "declined"},
	}
	for _, s := range cases {
		t.Run(s.story+"-"+s.steps, func(t *testing.T) {
			tmp := t.TempDir()
			repo := filepath.Join(tmp, "repo")
			command(t, tmp, "git", "init", "-q", repo)
			put(t, filepath.Join(repo, "smith.yaml"), string(read(t, "testdata/smith.yaml")))
			for file, body := range map[string]string{"Makefile": "verify:\n\t@true\n", "README.md": "hello", "go.mod": "module demo\n\ngo 1.24\n", "main.go": `package main
import "fmt"
func main(){fmt.Println("Usage: smith doctor")}`} {
				if err := os.WriteFile(filepath.Join(repo, file), []byte(body), 0600); err != nil {
					t.Fatal(err)
				}
			}
			if s.steps == "assess unrelated approve" || s.steps == "assess additional approve" {
				if err := os.WriteFile(filepath.Join(repo, "README.md"), []byte("Example: Install Go first"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			if s.steps == "assess new-test approve" || s.steps == "assess setup-test approve" || s.steps == "assess build-test approve" || s.steps == "assess file-test approve" {
				put(t, filepath.Join(repo, "old_test.go"), "package main\nimport \"testing\"\nfunc TestOld(t *testing.T) {}\n")
			}
			if s.steps == "assess edited-test approve" || s.steps == "assess misleading-test approve" {
				put(t, filepath.Join(repo, "old_test.go"), `package main
import ("testing"; "os"; "strings")
func TestOld(t *testing.T) {
 b, err := os.ReadFile("README.md")
 if err != nil || !strings.Contains(string(b), "hello") { t.Errorf("wrong text: %s", b) }
}
`)
			}
			if s.steps == "assess wrong retry approve" {
				put(t, filepath.Join(repo, "Makefile"), "verify:\n\t@grep -qx 'hello' README.md || grep -q 'Install Go first' README.md || { echo 'README.md:1: Missing installation guidance'; exit 1; }\n")
			}
			if s.steps == "assess" {
				put(t, filepath.Join(repo, "Makefile"), "verify:\n\t@exit 1\n")
			}
			if strings.HasSuffix(s.steps, "version-review") {
				put(t, filepath.Join(repo, "main.go"), "package main\nimport \"fmt\"\nvar version = \"dev\"\nfunc main(){fmt.Println(\"smith dev (unknown)\")}\n")
				put(t, filepath.Join(repo, "main_test.go"), "package main\nimport \"testing\"\nfunc TestVersion(t *testing.T){if version != \"dev\" {t.Fatal(version)}}\n")
				put(t, filepath.Join(repo, "Makefile"), "verify:\n\t@go test -count=1 .\n")
			}
			if s.steps == "assess docs approve" {
				put(t, filepath.Join(repo, "smith.yaml"), "version: 1\nbaseline: [[make, verify]]\nverify: [[make, test], [make, verify]]\n")
				put(t, filepath.Join(repo, "Makefile"), "test:\n\t@grep -q 'Install Go first' README.md\nverify:\n\t@true\n")
			}
			if s.story == "display" {
				put(t, filepath.Join(repo, "main.go"), string(read(t, "testdata/display/main.go")))
				dir := filepath.Join(repo, "testdata", "smith")
				if err := os.MkdirAll(dir, 0700); err != nil {
					t.Fatal(err)
				}
				put(t, filepath.Join(dir, "show_active_ms.py"), string(read(t, "testdata/smith/show_active_ms.py")))
			}
			if strings.HasPrefix(s.steps, "probe") {
				dir := filepath.Join(repo, "testdata", "smith")
				if err := os.MkdirAll(dir, 0700); err != nil {
					t.Fatal(err)
				}
				success := `print("verified")`
				if strings.Contains(s.steps, " mapped") {
					success = `print('["smith_v1",["Print fixed.","PRIVATE fixed"],["Exit successfully.","exit zero"]]')`
				}
				put(t, filepath.Join(dir, "check.py"), `import subprocess, sys
if subprocess.check_output([sys.argv[1]]).strip() != b"fixed":
    print("expected fixed output")
    sys.exit(10)
`+success)
				put(t, filepath.Join(dir, "green.py"), "print('already passes')")
				put(t, filepath.Join(dir, "silent.py"), "import sys; print('launcher warning', file=sys.stderr); sys.exit(10)")
				put(t, filepath.Join(dir, "error.py"), "raise RuntimeError('setup failed')")
			}
			command(t, repo, "git", "add", ".")
			command(t, repo, "git", "-c", "user.name=Tests", "-c", "user.email=test@example.org", "commit", "-qm", "fixture")
			story, err := filepath.Abs("testdata/stories/" + s.story + ".md")
			if err != nil {
				t.Fatal(err)
			}
			if s.steps == "assess file-test approve" {
				story = filepath.Join(tmp, "guide.md")
				put(t, story, "Add the onboarding guide.\n## Acceptance criteria\n- guide contains \"Install Go first\"")
			}
			if s.story == "display" {
				story, err = filepath.Abs("specs/007-feature-handoff/story.md")
				if err != nil {
					t.Fatal(err)
				}
			}
			if strings.Contains(s.steps, " mapped") {
				story = filepath.Join(tmp, "mapped.md")
				body := "Update output.\n## Acceptance criteria\n- Exit successfully.\n- Print fixed."
				switch s.story {
				case "extra":
					body += " Also print more."
				case "duplicate":
					body += "\n- Print fixed."
				}
				put(t, story, body)
			}
			if s.story == "empty" {
				story = filepath.Join(tmp, "empty")
				if err = os.WriteFile(story, nil, 0600); err != nil {
					t.Fatal(err)
				}
			}
			if strings.HasSuffix(s.steps, "version-review") {
				story = filepath.Join(tmp, "version.md")
				put(t, story, "Add a short version command.\n## Acceptance criteria\n- Print only the version for scripts with version --short on default and linked builds.\n- Preserve the original version output including the commit and exit 2 for unsupported arguments.")
			}
			if s.story == "issue-version" {
				story = "https://github.com/Sagoito/smith/issues/67"
				const gh = `#!/bin/sh
case "$5 $6" in
  'GET repos/Sagoito/smith') echo '{"id":1,"full_name":"Sagoito/smith","visibility":"public","fork":false}' ;;
  'GET user') echo '{"id":2,"login":"Sagoito"}' ;;
  'GET repos/Sagoito/smith/issues/67')
    printf '%s\n' '{"number":67,"html_url":"https://github.com/Sagoito/smith/issues/67","title":"Print the Smith version alone for scripts","body":"Add a short version command for scripts that compare installed releases.\n\n## Acceptance criteria\n- smith version --short prints only the version followed by a newline and exits 0. Check both the default dev build and a build with an injected release version.\n- smith version retains its existing output including the commit. Unsupported arguments still exit 2.\n- Add a new Go regression test for the short form.\n"}' ;;
  'GET repos/Sagoito/smith/issues/67/comments?per_page=100&page=1') echo '[]' ;;
  *) exit 1 ;;
esac
`
				if err := os.WriteFile(filepath.Join(tmp, "gh"), []byte(gh), 0700); err != nil {
					t.Fatal(err)
				}
				t.Setenv("PATH", tmp+":"+os.Getenv("PATH"))
			}
			log := filepath.Join(tmp, "calls")
			t.Setenv("FAKE_LOG", log)
			t.Setenv("FAKE_STEPS", s.steps)
			t.Setenv("GOCACHE", commandCache)
			t.Setenv("HOME", tmp)
			t.Setenv("XDG_CONFIG_HOME", tmp)
			c := exec.Command(smith, "run", story)
			c.Dir = repo
			if s.steps == "assess wrong retry approve" {
				t.Setenv("SMITH_ASSESS_MODEL", "triage")
				t.Setenv("SMITH_IMPLEMENT_MODEL", "edit")
			}
			var buf bytes.Buffer
			c.Stdout = &buf
			c.Stderr = &buf
			if err = c.Start(); err != nil {
				t.Fatal(err)
			}
			if s.steps == "assess sleep" {
				for i := 0; i < 200; i++ {
					if _, err := os.Stat(log + ".sleep"); err == nil {
						break
					}
					time.Sleep(10 * time.Millisecond)
				}
				if err = c.Process.Signal(syscall.SIGINT); err != nil {
					t.Fatal(err)
				}
			}
			err = c.Wait()
			out := buf.Bytes()
			var exit *exec.ExitError
			if err != nil && !errors.As(err, &exit) {
				t.Fatal(err)
			}
			if c.ProcessState.ExitCode() != s.exit {
				t.Fatalf("expected %d, got %v %s", s.exit, err, out)
			}
			calls, _ := os.ReadFile(log)
			if len(strings.Fields(s.steps)) != strings.Count(string(calls), "\n") {
				t.Fatalf("calls %s", calls)
			}
			if command(t, repo, "git", "status", "--porcelain") != "" {
				t.Fatal("unexpected changes")
			}
			if s.exit == 2 {
				return
			}
			_, path, ok := strings.Cut(string(out), "Report: ")
			if !ok {
				t.Fatal(string(out))
			}
			data, err := os.ReadFile(strings.TrimSpace(path))
			if err != nil {
				t.Fatal(err)
			}
			var r session.Report
			if json.Unmarshal(data, &r) != nil || r.Outcome != s.outcome {
				t.Fatalf("%s", data)
			}
			if r.Preflight == nil || r.Preflight.Commit != r.BaseCommit || r.Preflight.CI != "local" {
				t.Fatalf("local preflight: %+v", r.Preflight)
			}
			if (s.steps == "clarify" || s.steps == "decline") && r.Baseline != nil {
				t.Fatalf("unexpected baseline for %s: %+v", s.steps, r.Baseline)
			}
			if r.Baseline != nil {
				before, err := os.ReadFile(log + ".baseline")
				if err != nil || strings.Count(string(before), "\n") != 1 || !strings.Contains(string(before), "read-only") {
					t.Fatalf("expected assessment before baseline and implementation after it, calls %q, error %v", before, err)
				}
			}
			if r.Candidate != "" && (r.Baseline == nil || r.Baseline.Fingerprint != r.BaseCommit || r.Baseline.Exit != 0) {
				t.Fatalf("candidate without passing pinned baseline: %+v", r.Baseline)
			}
			if r.Candidate != "" {
				if r.Candidate == repo || !strings.Contains(string(out), "Candidate: "+r.Candidate) || strings.TrimSpace(command(t, r.Candidate, "git", "rev-parse", "HEAD")) != r.BaseCommit {
					t.Fatal("missing or wrong candidate")
				}
			}
			if s.exit == 0 && (r.Review == nil || r.Review.Decision != "approve" || r.Review.Fingerprint != r.Checks[len(r.Checks)-1].Fingerprint) {
				t.Fatal("missing independent approval")
			}
			switch s.steps {
			case "missing-plan", "stale-plan", "malformed-plan":
				if r.Candidate != "" || r.Baseline != nil || len(r.Attempts) != 1 || r.Progress.Assessment != nil || !strings.Contains(r.Reason, "assessment plan") {
					t.Fatalf("got %+v, want invalid plan stopped before baseline or edits", r)
				}
			case "display-plan shared-printer show-only approve":
				if len(r.Coverage) != 4 || len(r.Checks) != 7 || !strings.Contains(r.Checks[3].Diagnostic, "Scope drift: run now prints elapsed time") ||
					r.Checks[3].Exit != 10 || r.Checks[5].Exit != 0 || r.Checks[3].Fingerprint == r.Checks[5].Fingerprint {
					t.Fatalf("got %+v and %+v, want a detected neighboring regression and corrected candidate", r.Coverage, r.Checks)
				}
				for _, row := range r.Coverage {
					if row.Outcome != "supported" || row.Fingerprint != r.Review.Fingerprint || len(row.CheckIDs) != 1 || row.CheckIDs[0] != "2-probe" {
						t.Fatalf("got %+v, want support from corrected probe", row)
					}
				}
			case "display-plan storage-only storage-only storage-only storage-only", "display-plan omit-zero omit-zero omit-zero omit-zero":
				want := "expected 1234 ms"
				if strings.Contains(s.steps, "omit-zero") {
					want = "expected 0 ms"
				}
				if r.Review != nil || !strings.Contains(r.Reason, want) || len(r.Attempts) != 5 {
					t.Fatalf("got %+v, want a failed display probe and no review", r)
				}
			case "assess version-test version-review":
				if r.Regression == nil || r.Regression.Verdict != "confirmed" || len(r.Coverage) != 3 || r.Coverage[2].Outcome != "supported" || len(r.Coverage[2].CheckIDs) != 4 {
					t.Fatalf("issue regression got %+v and %+v, want proof for AC3", r.Regression, r.Coverage)
				}
			case "assess edited-test approve", "assess misleading-test approve":
				want := "confirmed"
				if s.steps == "assess misleading-test approve" {
					want = "weakened"
				}
				if r.Regression == nil || r.Regression.Verdict != want || len(r.Checks) != 6 || r.Checks[3].Exit != 1 || r.Checks[4].Exit != 1 || r.Checks[5].Exit != 0 || r.Regression.OriginalFailure != r.Checks[3].Diagnostic {
					t.Fatalf("edited test got %+v and %+v, want %s, six checks ending in exits 1, 1, 0 and OriginalFailure matching original-production", r.Regression, r.Checks, want)
				}
			case "assess build-test approve", "assess mixed-tests approve":
				if r.Regression == nil || r.Regression.Status != "unavailable" || r.Regression.Verdict != "inconclusive" || len(r.Regression.Alternatives) != 1 {
					t.Fatalf("got %+v, want unavailable, inconclusive and one alternative", r.Regression)
				}
				if s.steps == "assess build-test approve" && !strings.Contains(r.Regression.Explanation, "build failed") {
					t.Fatalf("got %q, want build failed", r.Regression.Explanation)
				}
			case "assess version version-review", "assess regression version-review":
				want := "supported"
				if s.story == "regression" {
					want = "contradicted"
				}
				if s.story == "issue-version" {
					if len(r.Coverage) != 3 || r.Coverage[2].Outcome != "missing" || r.IssueURL != story {
						t.Fatalf("issue %q got coverage %+v, want three criteria and missing test evidence", story, r.Coverage)
					}
				} else if len(r.Coverage) != 2 {
					t.Fatalf("run %q got coverage %+v, want two criteria", s.story, r.Coverage)
				}
				if r.Coverage[0].Outcome != "supported" || r.Coverage[1].Outcome != want || r.Checks[0].Exit != 0 {
					t.Fatalf("run %q got coverage %+v and checks %+v, want passing suite and supported, %s", s.story, r.Coverage, r.Checks, want)
				}
				for i, row := range r.Coverage[:2] {
					if row.Fingerprint != r.Review.Fingerprint || len(row.CheckIDs) != i+2 || row.CheckIDs[0] != r.Checks[i+1].ID || strings.Contains(row.PublicSummary, "dev") {
						t.Fatalf("coverage %d = %+v, want private observation tied to %s", i, row, r.Review.Fingerprint)
					}
				}
			case "assess docs approve":
				if len(r.Checks) < 2 || r.Checks[0].Command != "make test" || r.Checks[1].Command != "make verify" {
					t.Fatalf("local verification commands: %+v", r.Checks)
				}
			case "assess":
				if r.Candidate != "" || !strings.Contains(r.Reason, "baseline[1]") || len(r.Attempts) != 1 {
					t.Fatalf("failed baseline reached implementation: %+v", r)
				}
			case "assess change-config":
				if len(r.Checks) != 0 || !strings.Contains(r.Reason, "smith.yaml") || len(r.Attempts) != 2 {
					t.Fatalf("configuration override: %d attempts, %d checks, reason %q", len(r.Attempts), len(r.Checks), r.Reason)
				}
			case "assess wrong retry approve":
				if len(r.Checks) != 3 {
					t.Fatalf("unexpected verification history: %+v", r.Checks)
				}
				failed, repaired := r.Checks[0], r.Checks[1]
				if failed.Attempt != 1 || failed.Exit == 0 ||
					!strings.Contains(failed.Diagnostic, "Missing installation guidance") ||
					repaired.Attempt != 2 || repaired.Exit != 0 || failed.Fingerprint == repaired.Fingerprint ||
					r.Review.Fingerprint != repaired.Fingerprint {
					t.Fatalf("unexpected verification handoff: %+v", r.Checks)
				}
			case "probe mapped approve", "probe mapped-test approve":
				if len(r.Evidence) < 2 || r.Evidence[0].Observed != "exit zero" || r.Evidence[0].CheckID != "1-probe" {
					t.Fatalf("misattributed evidence: %+v", r.Evidence)
				}
				if s.story == "mapped" {
					if r.Evidence[1].Observed != "PRIVATE fixed" || strings.Contains(r.Evidence[1].PublicSummary, "PRIVATE") {
						t.Fatalf("incorrect evidence: %+v", r.Evidence[1])
					}
					if s.exit == 1 && (!strings.Contains(r.Reason, "test change") || strings.Contains(r.NextAction, "unverified criteria")) {
						t.Fatalf("misleading test review handoff: %s %s", r.Reason, r.NextAction)
					}
				} else if r.Evidence[1].Outcome != "needs_review" {
					t.Fatal(r.Evidence)
				}
			case "probe wrong probe-fix approve":
				if len(r.Checks) != 7 || r.Checks[1].Attempt != 0 || r.Checks[1].Fingerprint != r.BaseCommit ||
					r.Checks[1].Exit != 10 || r.Checks[3].Exit != 10 || r.Checks[5].Exit != 0 ||
					r.Checks[5].Fingerprint != r.Review.Fingerprint || r.Attempts[1].Assignment != r.Attempts[2].Assignment {
					t.Fatalf("unexpected probe history: %+v", r.Checks)
				}
			case "probe replace-probe approve":
				if len(r.Checks) != 2 || !strings.Contains(r.Reason, "policy change") {
					t.Fatal(r.Reason)
				}
			case "probe-bad":
				if r.Candidate != "" || !strings.Contains(r.Reason, "unavailable") {
					t.Fatal(r.Reason)
				}
			case "probe-green":
				if !strings.Contains(r.Reason, "already passes") {
					t.Fatal(r.Reason)
				}
			case "probe-error", "probe-silent":
				if !strings.Contains(r.Reason, "could not establish") {
					t.Fatal(r.Reason)
				}
			}
			if s.steps == "assess new-test approve" || s.steps == "assess setup-test approve" || s.steps == "assess file-test approve" {
				want := "confirmed"
				if s.steps == "assess setup-test approve" {
					want = "unrelated"
				}
				if r.Regression == nil || r.Regression.Verdict != want {
					t.Fatalf("regression got %+v, want %s", r.Regression, want)
				}
				if len(r.Checks) != 6 || r.Review == nil || !strings.Contains(r.Reason, "added main_test.go TestInstall") || !strings.Contains(r.Reason, "Original named outcomes unchanged (1)") {
					t.Fatalf("unexpected test review %s, checks %+v", r.Reason, r.Checks)
				}
				for i, id := range []string{"1-original-base", "1-original-production", "1-added-base", "1-added-candidate"} {
					c := r.Checks[i+2]
					if c.Elapsed <= 0 {
						t.Fatal("missing replay timing", id)
					}
					if i == 2 {
						want := "missing installation guidance"
						if s.steps == "assess setup-test approve" {
							want = "missing setup fixture"
						}
						if s.steps == "assess file-test approve" {
							want = "no such file or directory"
						}
						if !strings.Contains(c.Diagnostic, want) || strings.Contains(c.Diagnostic, `"Action":`) {
							t.Fatal(c.Diagnostic)
						}
					}
					if c.ID != id || c.Fingerprint != r.Review.Fingerprint || (i == 2) != (c.Exit == 1) || i != 2 && c.Exit != 0 {
						t.Fatal(c)
					}
				}
			}
			if s.steps == "assess mixed-tests approve" && (!strings.Contains(r.Reason, "other_test.go") || strings.Contains(r.Reason, "added")) {
				t.Fatal(r.Reason)
			}
			if s.steps == "assess late-question" && (!strings.Contains(r.Reason, "retention") || len(r.ChangedPaths) != 1) {
				t.Fatal("lost implementation question or partial work")
			}
			if s.steps == "assess change-guidance approve" && (r.Review == nil || r.Review.Decision != "approve" || len(r.Checks) != 0) {
				t.Fatal("candidate guidance must trigger human review without executing changed policy")
			}
			if s.steps == "assess denied" && !strings.Contains(r.Reason, "sandbox") {
				t.Fatal(r.Reason)
			}
			if s.exit == 0 && (len(r.Evidence) == 0 || len(r.ChangedPaths) == 0 || r.BaseCommit != strings.TrimSpace(command(t, repo, "git", "rev-parse", "HEAD"))) {
				t.Fatal("missing proof or changed HEAD")
			}
			if _, err := os.Stat(filepath.Join(r.Candidate, "unsafe")); !os.IsNotExist(err) {
				t.Fatal("executed proposed replacement")
			}
			if s.steps == "assess wrong retry approve" && string(calls) != "triage read-only\nedit workspace-write\nedit workspace-write\nedit read-only\n" {
				t.Fatal(string(calls))
			}
			if s.steps == "assess help approve" {
				if len(r.Evidence) != 4 {
					t.Fatalf("expected evidence for both flags and criteria, got %d", len(r.Evidence))
				}
				for i, e := range r.Evidence {
					flag := []string{"-h", "--help"}[i%2]
					result := []string{"printed the requested example once", "printed usage"}[i/2]
					if want := "`smith " + flag + "` exited 0 and " + result; e.PublicSummary != want {
						t.Errorf("public summary = %q, want %q", e.PublicSummary, want)
					}
				}
			}
			if s.steps == "assess help approve" && string(calls) != "gpt-6-luna read-only\ngpt-6.2-sol workspace-write\ngpt-6.2-sol read-only\n" {
				t.Fatal(string(calls))
			}
			if len(r.Attempts) != len(strings.Fields(s.steps)) {
				t.Fatal("attempt count")
			}
			for _, a := range r.Attempts {
				if a.Tokens != nil || a.EstimatedCost != nil {
					t.Fatal(a)
				}
			}
			if s.exit == 130 && len(r.ChangedPaths) == 0 {
				t.Fatal("missing interrupted work")
			}
			if s.exit != 0 && r.NextAction == "" {
				t.Error("missing next action")
			}
		})
	}
}
