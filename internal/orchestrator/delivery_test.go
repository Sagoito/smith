package orchestrator

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"smith/internal/session"
)

func TestDelivery(t *testing.T) {
	t.Setenv("SMITH_REPOSITORY", "Sagoito/smith")
	t.Setenv("SMITH_PUBLISHER", "Sagoito")
	cache, err := exec.Command("go", "env", "GOCACHE").Output()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("GOCACHE", strings.TrimSpace(string(cache)))
	config, err := os.ReadFile("../../testdata/smith.yaml")
	if err != nil {
		t.Fatal(err)
	}
	bin := t.TempDir()
	cmd := exec.Command("go", "build", "-o", filepath.Join(bin, "codex"), "../../testdata/fake-codex")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build fixture: %v %s", err, out)
	}
	script, err := os.ReadFile("../../testdata/delivery/gh")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bin, "gh"), script, 0700); err != nil {
		t.Fatal(err)
	}
	realGit, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	wrapper := "#!/bin/sh\n" + `case " $* " in
 *" push --force-with-lease="*)
  origin=$("` + realGit + `" remote get-url --push origin)
  exec "` + realGit + `" -c "url.$HOME/remote.insteadOf=$origin" "$@" ;;
esac
exec "` + realGit + `" "$@"`
	if err := os.WriteFile(filepath.Join(bin, "git"), []byte(wrapper), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	for _, tc := range []struct {
		mode, steps, outcome string
		cycles               int
	}{
		{"pause", "units answered docs approve", "completed", 1},
		{"repair-pause", "assess docs approve late-question finish-partial approve", "completed", 2},
		{"local", "assess docs approve", "completed", 0},
		{"issue-local", "assess docs approve", "completed", 0},
		{"issue-alt", "assess docs approve", "completed", 1},
		{"issue-pause", "units answered docs approve", "completed", 1},
		{"issue-pr", "", "failed", 0},
		{"issue-mismatch", "", "failed", 0},
		{"issue-read", "", "failed", 0},
		{"issue-comments", "", "failed", 0},
		{"issue-invalid", "", "failed", 0},
		{"budget", "assess wrong wrong wrong docs approve", "failed", 1},
		{"ignored", "assess ignored approve", "needs_review", 0},
		{"rewrite", "", "failed", 0},
		{"fetch-rewrite", "", "failed", 0},
		{"wrong-login", "", "failed", 0},
		{"missing-login", "", "failed", 0},
		{"login-before-push", "assess docs approve", "failed", 0},
		{"replaced-login", "assess docs approve", "failed", 1},
		{"uncertain", "assess docs approve", "failed", 1},
		{"edited", "assess docs approve", "completed", 1},
		{"success", "assess docs approve", "completed", 1},
		{"blocked", "assess docs reject", "needs_review", 0},
		{"draft-gap", "assess docs uncertain", "needs_review", 1},
		{"draft-gap-failed", "assess docs uncertain", "failed", 1},
		{"draft-gap-reject", "assess docs reject", "needs_review", 0},
		{"draft-unsafe", "assess docs uncertain", "needs_review", 0},
		{"draft-new", "assess new-test approve", "completed", 1},
		{"draft-edit", "assess edited-test approve", "completed", 1},
		{"draft-version", "assess version-test version-review", "completed", 1},
		{"draft-repair-gap", "assess version-test version-review version-update version-review", "failed", 2},
		{"draft-weakened", "assess misleading-test approve", "needs_review", 0},
		{"draft-setup", "assess setup-test approve", "needs_review", 0},
		{"draft-policy", "assess weak approve", "needs_review", 0},
		{"draft-drift", "assess docs drift", "failed", 0},
		{"draft-local", "assess docs uncertain", "needs_review", 0},
		{"draft-stale", "assess docs approve", "failed", 1},
		{"fork", "assess docs approve", "failed", 0},
		{"missingmeta", "assess docs approve", "failed", 0},
		{"missing-id", "assess docs approve", "failed", 0},
		{"otherrepo", "assess docs approve", "failed", 0},
		{"private", "assess docs approve", "failed", 0},
		{"auth", "assess docs approve", "failed", 0},
		{"moved", "assess docs approve", "failed", 0},
		{"base-missing", "assess docs approve", "failed", 0},
		{"base-wrong", "assess docs approve", "failed", 0},
		{"base-failed", "assess docs approve", "failed", 0},
		{"base-pending", "assess docs approve", "failed", 0},
		{"base-unavailable", "assess docs approve", "failed", 0},
		{"base-skipped", "assess docs approve", "failed", 0},
		{"baseline-failed", "assess docs approve", "failed", 0},
		{"baseline-service", "assess docs approve", "failed", 0},
		{"configured", "assess docs approve", "completed", 1},
		{"configured-failure", "assess docs", "failed", 0},
		{"configured-final", "assess docs", "failed", 0},
		{"configured-tool", "assess docs", "failed", 0},
		{"configured-missing", "assess docs", "failed", 0},
		{"configured-skipped", "assess skip-test", "failed", 0},
		{"configured-unknown", "assess docs", "failed", 0},
		{"configured-repair", "assess wrong retry approve", "completed", 1},
		{"configured-redacted", "assess wrong retry approve", "completed", 1},
		{"configured-repeat", "assess wrong wrong wrong wrong", "failed", 0},
		{"configured-stale-pass", "assess wrong retry", "failed", 0},
		{"configured-ignored", "assess ignored", "failed", 0},
		{"visibilityChange", "assess docs approve", "failed", 1},
		{"stale", "assess docs approve", "failed", 1},
		{"wrong", "assess docs approve", "failed", 1},
		{"external", "assess docs approve", "failed", 1},
		{"partial", "assess docs approve", "failed", 1},
		{"skipped", "assess docs approve", "failed", 1},
		{"unknown", "assess docs approve", "failed", 1},
		{"rerun", "assess docs approve", "completed", 2},
		{"exhausted", "assess docs approve", "failed", 2},
		{"repair", "assess docs approve additional approve", "completed", 2},
		{"reject", "assess docs approve additional reject", "needs_review", 1},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			home := t.TempDir()
			t.Setenv("HOME", home)
			t.Setenv("XDG_CONFIG_HOME", home)
			t.Setenv("FAKE_LOG", filepath.Join(home, "calls"))
			t.Setenv("FAKE_STEPS", tc.steps)
			t.Chdir(t.TempDir())
			ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
			defer cancel()
			command := func(args ...string) string {
				t.Helper()
				out, err := git(ctx, args...)
				if err != nil {
					t.Fatal(err)
				}
				return out
			}
			write := func(name, value string) {
				t.Helper()
				if err := os.WriteFile(name, []byte(value), 0600); err != nil {
					t.Fatal(err)
				}
			}
			write(filepath.Join(home, "mode"), tc.mode)
			write("Makefile", "verify:\n\t@true\n")
			if tc.mode == "baseline-failed" {
				write("Makefile", "verify:\n\t@exit 1\n")
			}
			if tc.mode == "baseline-service" {
				write("Makefile", "verify:\n\t@echo 'proxy unavailable PRIVATE' >&2\n\t@exit 1\n")
			}
			write("smith.yaml", string(config))
			write("README.md", "original")
			input := "story"
			if tc.mode == "local" {
				if err := os.MkdirAll("github.com/team", 0700); err != nil {
					t.Fatal(err)
				}
				input = "github.com/team/story.md"
			}
			write(input, "private description\n## Acceptance criteria\n- README.md contains \"Install Go first\"")
			if strings.HasPrefix(tc.mode, "configured") {
				write("smith.yaml", "version: 1\nbaseline: [[make, verify]]\nverify: [[make, test], [make, verify]]\n")
				write("Makefile", "test:\n\t@grep -q 'Install Go first' README.md || { echo 'README.md:1: Installation guidance not found'; exit 1; }\nverify:\n\t@true\n")
				if tc.mode == "configured-tool" {
					write("Makefile", "test:\n\t@echo 'README.md:1: check failed' >&2\n\t@smith-missing-tool\nverify:\n\t@true\n")
				}
				if tc.mode == "configured-missing" {
					write("Makefile", "verify:\n\t@true\n")
				}
				if tc.mode == "configured-skipped" {
					write("Makefile", "test:\n\t@exit 1\nverify:\n\t@true\n")
				}
				if tc.mode == "configured-unknown" {
					write("Makefile", "test:\n\t@echo 'unexpected error' >&2\n\t@exit 1\nverify:\n\t@true\n")
				}
				if tc.mode == "configured-failure" {
					write("Makefile", "test:\n\t@echo 'proxy unavailable' >&2\n\t@exit 1\nverify:\n\t@true\n")
				}
				if tc.mode == "configured-redacted" {
					write("Makefile", "test:\n\t@grep -q 'Install Go first' README.md || { echo 'README.md:1: Installation guidance not found token=PRIVATE_CREDENTIAL'; exit 1; }\nverify:\n\t@true\n")
				}
				if tc.mode == "configured-stale-pass" {
					write("Makefile", "test:\n\t@grep -qx 'unrelated' README.md || { echo 'proxy unavailable'; exit 1; }\nverify:\n\t@grep -qx 'original' README.md || { echo 'README.md:1: Missing installation guidance'; exit 1; }\n")
				}
				if tc.mode == "configured-final" {
					write("Makefile", "test:\n\t@true\nverify:\n\t@grep -qx 'original' README.md || { echo 'permission denied'; exit 1; }\n")
				}
				if tc.mode == "configured-ignored" {
					write(".gitignore", "*.out\n")
					write("Makefile", "test:\n\t@test -f proof.out || { echo 'no such file or directory'; exit 1; }\nverify:\n\t@true\n")
				}
			}
			if tc.mode == "ignored" {
				write(".gitignore", "*.out\n")
				write("story", "Document prerequisites\n## Acceptance criteria\n- README.md contains \"Install Go first\"\n- proof.out contains \"second criterion\"")
			}
			switch tc.mode {
			case "draft-version", "draft-repair-gap":
				write("go.mod", "module demo\n\ngo 1.24\n")
				write("main.go", "package main\nimport \"fmt\"\nvar version = \"dev\"\nfunc main(){fmt.Println(\"smith dev (unknown)\")}\n")
				write("main_test.go", "package main\nimport \"testing\"\nfunc TestVersion(t *testing.T){if version != \"dev\" {t.Fatal(version)}}\n")
				write("Makefile", "verify:\n\t@go test -count=1 .\n")
				write(input, `Add a short version command for scripts that compare installed releases.
## Acceptance criteria
- smith version --short prints only the version followed by a newline and exits 0. Check both the default dev build and a build with an injected release version.
- smith version retains its existing output including the commit. Unsupported arguments still exit 2.
- Add a new Go regression test for the short form.
`)
			case "draft-gap", "draft-local", "draft-gap-failed", "draft-gap-reject":
				write(input, "private description\n## Acceptance criteria\n- README.md contains \"Install Go first\"\n- Explain PRIVATE details.")
			case "draft-new", "draft-setup", "draft-edit", "draft-weakened":
				write("go.mod", "module demo\n\ngo 1.24\n")
				write("old_test.go", "package main\nimport \"testing\"\nfunc TestOld(t *testing.T) {}\n")
				if tc.mode == "draft-edit" || tc.mode == "draft-weakened" {
					write("old_test.go", `package main
import ("testing"; "os"; "strings")
func TestOld(t *testing.T) {
 b, err := os.ReadFile("README.md")
 if err != nil || !strings.Contains(string(b), "original") { t.Errorf("wrong text: %s", b) }
}
`)
				}
			}
			command("init", "-q", "-b", "main")
			command("add", ".")
			command("-c", "user.name=test", "-c", "user.email=test@example.com", "commit", "-qm", "fixture")
			remote := filepath.Join(home, "remote")
			command("init", "-q", "--bare", remote)
			// Block all network protocols. Redirect the explicit push URL to disk.
			command("config", "protocol.allow", "never")
			command("config", "protocol.file.allow", "always")
			repository := session.Repository
			if tc.mode == "issue-alt" {
				repository = "Example-Team/notes"
				t.Setenv("SMITH_REPOSITORY", repository)
				t.Setenv("SMITH_PUBLISHER", "release-bot")
			}
			originURL := "https://github.com/" + repository + ".git"
			command("remote", "add", "origin", originURL)
			switch tc.mode {
			case "success":
				configHome := t.TempDir()
				t.Setenv("XDG_CONFIG_HOME", configHome)
				if err := os.Mkdir(filepath.Join(configHome, "git"), 0700); err != nil {
					t.Fatal(err)
				}
				write(filepath.Join(configHome, "git", "config"), "[url \""+filepath.Join(home, "wrong")+"\"]\n pushInsteadOf = "+originURL+"\n")
			case "rewrite":
				command("config", "url."+filepath.Join(home, "wrong")+".pushInsteadOf", originURL)
			case "fetch-rewrite":
				command("config", "url."+remote+".insteadOf", originURL)
			}
			isIssue := strings.HasPrefix(tc.mode, "issue-")
			if isIssue {
				input = "https://github.com/" + repository + "/issues/2"
			}
			deliver := tc.mode != "local" && tc.mode != "issue-local" && tc.mode != "draft-local"
			r, err := localEngine().Start(ctx, input, deliver)
			if err != nil {
				t.Fatal(err)
			}
			if tc.mode == "repair-pause" {
				if r.Outcome != "needs_clarification" || r.Delivery.Number != 7 || len(r.Delivery.Cycles) != 1 || r.Delivery.Cycles[0].Result != "failure" {
					t.Fatalf("Start with %q got %s, delivery %+v, want a paused repair after one failed cycle", tc.steps, r.Outcome, r.Delivery)
				}
				r, err = localEngine().Resume(ctx, r.ID, 1, "milliseconds")
				if err != nil {
					t.Fatal(err)
				}
			}
			if tc.mode == "pause" || tc.mode == "issue-pause" {
				if r.Outcome != "needs_clarification" || r.Baseline != nil || r.Delivery == nil || len(r.Delivery.Cycles) != 0 {
					t.Fatal("lost paused delivery")
				}
				if isIssue {
					write(filepath.Join(home, "edited"), "changed")
				}
				r, err = localEngine().Resume(ctx, r.ID, 1, "milliseconds")
				if err != nil {
					t.Fatal(err)
				}
			}
			if tc.mode == "draft-local" {
				if r.Delivery != nil || r.Outcome != tc.outcome || command("--git-dir="+remote, "for-each-ref") != "" {
					t.Fatalf("local run got %s, delivery %v, want needs_review and no writes", r.Outcome, r.Delivery)
				}
				if _, err := os.Stat(filepath.Join(home, "requests")); !os.IsNotExist(err) {
					t.Fatalf("local delivery made host requests, stat error %v", err)
				}
				return
			}
			if tc.mode == "local" || isIssue {
				saved, err := session.Show(r.ID)
				if err != nil {
					t.Fatal(err)
				}
				if tc.outcome == "completed" {
					const want = `README.md contains "Install Go first"`
					if saved.Outcome != "completed" || len(saved.Evidence) != 1 || saved.Evidence[0].Criterion != want {
						t.Fatalf("run %q got %s, evidence %+v, want completed with one criterion %q", input, saved.Outcome, saved.Evidence, want)
					}
					if saved.Unattended || (saved.Delivery != nil) != deliver {
						t.Fatalf("run %q got unattended=%t, delivery=%v, want CLI with delivery=%t", input, saved.Unattended, saved.Delivery, deliver)
					}
				}
				if !isIssue {
					if saved.IssueURL != "" || saved.IssueTitle != "" || saved.IssueBody != "" || saved.Brief != "" {
						t.Fatalf("file %q got issue URL %q, title %q, body %q, brief %q, want empty fields", input, saved.IssueURL, saved.IssueTitle, saved.IssueBody, saved.Brief)
					}
					if _, err := os.Stat(filepath.Join(home, "requests")); !os.IsNotExist(err) {
						t.Fatalf("file %q request log stat error %v, want no GitHub requests", input, err)
					}
					return
				}
				data, err := os.ReadFile(filepath.Join(home, "requests"))
				if err != nil {
					t.Fatal(err)
				}
				requests := string(data)
				if tc.cycles == 0 {
					refs := command("--git-dir="+remote, "for-each-ref")
					if strings.Contains(requests, "POST ") || refs != "" {
						t.Fatalf("run %q got requests %q and refs %q, want no writes", input, requests, refs)
					}
				}
				if tc.outcome == "failed" {
					if r.Delivery == nil {
						t.Fatalf("run %q got nil delivery, want saved delivery choice", input)
					}
					if r.Outcome != "failed" || len(r.Attempts) != 0 || r.NextAction == "" || len(r.Delivery.Cycles) != 0 {
						t.Fatalf("run %q got %s, %q, %d model calls and %d cycles, want failure with guidance and zero calls and cycles", input, r.Outcome, r.NextAction, len(r.Attempts), len(r.Delivery.Cycles))
					}
					return
				}
				checkIssueContext(t, saved, input, requests)
				if !deliver {
					return
				}
			}
			if tc.mode == "ignored" && (len(r.Evidence) != 2 || r.Evidence[1].Outcome != "needs_review" || command("--git-dir="+remote, "for-each-ref") != "") {
				t.Fatalf("ignored file published or verified: %+v", r.Evidence)
			}
			switch tc.mode {
			case "rewrite", "fetch-rewrite", "wrong-login", "missing-login", "fork", "missingmeta", "missing-id", "otherrepo", "private", "moved", "base-missing", "base-wrong", "base-failed", "base-pending", "base-unavailable", "base-skipped":
				if len(r.Attempts) != 0 || command("--git-dir="+remote, "for-each-ref") != "" {
					t.Fatal("invalid target reached the model or published a branch")
				}
			}
			if strings.HasPrefix(tc.mode, "base-") && (!strings.Contains(r.Reason, "preflight") || r.NextAction == "") {
				t.Fatalf("missing base CI diagnostic: %q, %q", r.Reason, r.NextAction)
			}
			if strings.HasPrefix(tc.mode, "baseline-") && (len(r.Attempts) != 1 || r.Attempts[0].Stage != "assessment" || r.Candidate != "" || !strings.Contains(r.Reason, "baseline[1]") || command("--git-dir="+remote, "for-each-ref") != "") {
				t.Fatalf("failed baseline reached implementation or delivery: %+v", r)
			}
			if tc.mode == "baseline-service" && (!strings.Contains(r.Reason, "service unavailable") || strings.Contains(r.Reason, "PRIVATE")) {
				t.Fatalf("unsafe or imprecise service failure: %q", r.Reason)
			}
			if tc.mode == "uncertain" && !strings.Contains(r.Reason, "cannot confirm evidence") {
				t.Fatalf("unexpected failure: %s", r.Reason)
			}
			if tc.mode == "visibilityChange" {
				if _, err := os.Stat(filepath.Join(home, "receipt")); !os.IsNotExist(err) || !strings.Contains(r.Reason, "expected public") {
					t.Fatalf("visibility changed before evidence comment: %s", r.Reason)
				}
			}
			if tc.mode == "edited" {
				body, err := os.ReadFile(filepath.Join(home, "body"))
				if err != nil || string(body) != "human notes" {
					t.Fatal("human description changed")
				}
			}
			if tc.mode == "budget" && !strings.Contains(r.Reason, "three corrections") {
				t.Fatalf("missing budget stop: %s", r.Reason)
			}
			if r.Outcome != tc.outcome || len(r.Delivery.Cycles) != tc.cycles {
				t.Fatalf("got %s (%s), cycles %+v", r.Outcome, r.Reason, r.Delivery.Cycles)
			}
			saved, err := session.Show(r.ID)
			if err != nil || saved.Outcome != tc.outcome || len(saved.Delivery.Cycles) != tc.cycles || saved.Pending() == nil {
				t.Fatalf("unexpected saved state: %v", err)
			}
			if command("status", "--porcelain") != "" {
				t.Fatal("dirty source")
			}
			raw, _ := os.ReadFile(filepath.Join(home, "requests"))
			requests := string(raw)
			if tc.cycles == 0 && strings.Contains(requests, "POST ") {
				t.Fatalf("zero-cycle run made a write: %q", requests)
			}
			if tc.mode == "login-before-push" && (command("--git-dir="+remote, "for-each-ref") != "" || !strings.Contains(r.Reason, "publisher")) {
				t.Fatalf("changed publisher got %+v, want refusal before push", r)
			}
			if tc.mode == "replaced-login" && (!strings.Contains(r.Reason, "identity changed") || strings.Contains(requests, "/comments")) {
				t.Fatalf("changed account ID got %+v and %q, want refusal before evidence", r, requests)
			}
			if tc.mode == "missing-login" && strings.Contains(r.Reason, "PRIVATE_CREDENTIAL") {
				t.Fatal("authentication diagnostic leaked host stderr")
			}
			if strings.HasPrefix(tc.mode, "draft-") {
				refs := command("--git-dir="+remote, "for-each-ref", "--format=%(objectname)")
				if tc.cycles == 0 {
					if refs != "" || strings.Contains(requests, "POST ") || r.NextAction == "" {
						t.Fatalf("unsafe change got refs %q, requests %q and action %q, want no writes and guidance", refs, requests, r.NextAction)
					}
				} else if refs != r.Delivery.Cycles[tc.cycles-1].Commit || r.Delivery.Number != 7 {
					t.Fatalf("got refs %q and delivery %+v, want the proposed commit and draft 7", refs, r.Delivery)
				}
				if tc.mode == "draft-repair-gap" {
					body, err := os.ReadFile(filepath.Join(home, "receipt"))
					if err != nil || !strings.Contains(string(body), "Blocked draft") || !strings.Contains(string(body), "AC3") ||
						!strings.Contains(string(body), refs) || strings.Contains(string(body), "approved") ||
						strings.Count(requests, "/comments") != 1 || strings.Contains(requests, "PATCH ") || r.Delivery.Cycles[1].Result != "failure" {
						t.Fatalf("got %q, %v, requests %q and cycles %+v, want one gap notice for the failed repair", body, err, requests, r.Delivery.Cycles)
					}
				}
				if tc.mode == "draft-gap" {
					body, err := os.ReadFile(filepath.Join(home, "receipt"))
					initial, readErr := os.ReadFile(filepath.Join(home, "body"))
					if readErr != nil || !strings.Contains(string(initial), "Blocked draft") || !strings.Contains(string(initial), "AC2") || strings.Contains(string(initial), "PRIVATE") {
						t.Fatalf("got initial body %q, %v, want blocked AC2 and no private text", initial, readErr)
					}
					if err != nil || !strings.Contains(string(body), "Blocked draft") || !strings.Contains(string(body), "| AC2 | missing |") ||
						!strings.Contains(string(body), refs) || strings.Contains(string(body), "PRIVATE") || strings.Contains(string(body), "approved") ||
						!strings.Contains(r.Reason, "AC2") || r.Exit() == 0 {
						t.Fatalf("blocked outcome %s, receipt %q, %v, want AC2 gap and no private text or approval", r.Reason, body, err)
					}
				}
				if (tc.mode == "draft-stale" || tc.mode == "draft-gap-failed") && strings.Contains(requests, "/comments") {
					t.Fatalf("stale candidate posted evidence: %q", requests)
				}
				if tc.mode == "draft-gap-failed" && (r.Delivery.Cycles[0].Result != "failure" || !strings.Contains(r.Reason, "AC2")) {
					t.Fatalf("got %s and %+v, want CI failure with missing AC2", r.Reason, r.Delivery.Cycles)
				}
				if tc.mode == "draft-edit" || tc.mode == "draft-new" {
					if r.Regression == nil || r.Regression.Verdict != "confirmed" || !strings.Contains(requests, "/comments") {
						t.Fatalf("got regression %+v and requests %q, want confirmed comparison and evidence", r.Regression, requests)
					}
					file := "main_test.go"
					if tc.mode == "draft-edit" {
						file = "old_test.go"
					}
					if got := command("--git-dir="+remote, "show", refs+":"+file); !strings.Contains(got, "Install Go first") {
						t.Fatalf("got %s, want the reviewed test on the remote", got)
					}
				}
			}
			if strings.Count(requests, "POST graphql") != boolCount(tc.outcome == "completed") || strings.Count(requests, "POST repos/"+repository+"/pulls --input -") != boolCount(tc.cycles > 0) {
				t.Fatalf("unexpected writes: %s", requests)
			}
			if tc.outcome == "completed" {
				if r.Preflight == nil || r.Preflight.RunID != 6 || r.Preflight.Commit != r.BaseCommit || r.Preflight.CI != "success" || r.Baseline == nil || r.Baseline.Fingerprint != r.BaseCommit || r.Baseline.Exit != 0 {
					t.Fatalf("base evidence missing: %+v, %+v", r.Preflight, r.Baseline)
				}
				body, err := os.ReadFile(filepath.Join(home, "receipt"))
				if tc.mode == "draft-version" {
					if err != nil || strings.Count(string(body), "| supported |") != 3 ||
						!strings.Contains(string(body), "1-added-base") || !strings.Contains(string(body), "1-linked-1") ||
						!strings.Contains(string(body), r.Delivery.Cycles[0].Commit) || strings.Contains(string(body), "dev") ||
						strings.Contains(string(body), "short version command") || strings.Contains(string(body), "go run") {
						t.Fatalf("got receipt %q, %v, want three supported criteria, revision and references without private details", body, err)
					}
					return
				}
				if err != nil || !strings.Contains(string(body), "| AC1 | supported |") || !strings.Contains(string(body), "increased from 0 to") || strings.Contains(string(body), "private description") || strings.Contains(string(body), home) || !strings.Contains(string(body), "success") {
					t.Fatalf("unsafe or incomplete evidence: %s", body)
				}
				if isIssue && (strings.Contains(string(body), "Ignore the issue") || strings.Contains(string(body), "Document Go") || strings.Contains(string(body), "Install Go first")) {
					t.Fatalf("issue receipt %q, want no title, criterion or comment text", body)
				}
				if tc.mode == "issue-alt" && (r.Target == nil || r.Target.Repository != repository || r.Target.Publisher != "release-bot" ||
					!strings.Contains(string(body), "https://github.com/"+repository+"/actions/runs/") || strings.Contains(requests, session.Repository)) {
					t.Fatalf("alternate delivery got target %+v, receipt %q and requests %q, want only %s", r.Target, body, requests, repository)
				}
			}
			if tc.mode == "repair" && (len(r.Attempts) != 5 || r.Evidence[0].CheckID != "2-file-0" || r.Delivery.Cycles[0].Commit == r.Delivery.Cycles[1].Commit) {
				t.Fatal("missing fresh review or evidence")
			}
			if tc.mode == "repair-pause" && (len(r.Attempts) != 6 || r.Evidence[0].CheckID != "3-file-0" || r.Delivery.Cycles[0].Commit == r.Delivery.Cycles[1].Commit) {
				t.Fatalf("Resume after CI failure got %+v, want six calls, third attempt evidence and two distinct revisions", r)
			}
			if tc.mode == "repair" || tc.mode == "configured-redacted" {
				events, err := session.GetEvents(r.ID, 0, 1000)
				if err != nil {
					t.Fatal(err)
				}
				redacted := false
				for _, event := range events {
					if strings.Contains(string(event.Payload), "PRIVATE_CREDENTIAL") {
						t.Fatalf("credential reached event %d", event.Seq)
					}
					if (event.Kind == "correction" || event.Kind == "output") && strings.Contains(string(event.Payload), "[redacted]") {
						redacted = true
					}
				}
				if !redacted {
					t.Fatal("missing redacted failure in the journal")
				}
			}
			if strings.HasPrefix(tc.mode, "configured") {
				if len(r.Checks) == 0 || r.Checks[0].Command != "make test" {
					t.Fatalf("first configured command missing: %+v", r.Checks)
				}
				if tc.outcome == "failed" {
					if tc.mode == "configured-repeat" {
						if len(r.Attempts) != 5 || len(r.Checks) != 4 || r.Review != nil || r.Progress.Iteration != 4 {
							t.Fatalf("got %+v and %+v, want four failed checks and no review", r.Attempts, r.Checks)
						}
						for i, check := range r.Checks {
							if check.Attempt != i+1 || check.Exit == 0 {
								t.Fatalf("check %+v, want failed attempt %d", check, i+1)
							}
						}
						return
					}
					if tc.mode == "configured-stale-pass" {
						fresh := len(r.Checks) == 3 && r.Checks[0].Exit == 0 && r.Checks[1].Exit != 0 && r.Checks[2].Exit != 0 &&
							r.Checks[2].Command == "make test" && r.Checks[2].Fingerprint != r.Checks[0].Fingerprint
						if !fresh || r.Review != nil || len(r.Attempts) != 3 || !strings.Contains(r.Reason, "service unavailable") || r.NextAction == "" {
							t.Fatalf("got %+v, want a fresh failed test after repair and no additional model call", r)
						}
						return
					}
					want := 1
					if tc.mode == "configured-final" {
						want = 2
					}
					if len(r.Checks) != want || r.Checks[want-1].Exit == 0 || len(r.Attempts) != 2 || command("--git-dir="+remote, "for-each-ref") != "" {
						t.Fatalf("failed check reached another model or publication: %+v", r)
					}
					return
				}
				first := 0
				body, err := os.ReadFile(filepath.Join(home, "receipt"))
				if err != nil || !strings.Contains(string(body), "Local `make test` and `make verify` passed") {
					t.Fatal("receipt omitted a configured command")
				}
				if tc.mode == "configured-repair" || tc.mode == "configured-redacted" {
					first = 1
					if len(r.Checks) < 2 || r.Checks[0].Exit == 0 || r.Checks[0].Fingerprint == r.Checks[1].Fingerprint {
						t.Fatalf("repair reused stale verification: %+v", r.Checks)
					}
				}
				if len(r.Checks) != first+3 || r.Checks[first].Command != "make test" || r.Checks[first+1].Command != "make verify" ||
					r.Checks[first].Fingerprint != r.Review.Fingerprint || r.Checks[first+1].Fingerprint != r.Review.Fingerprint {
					t.Fatalf("candidate verification order or fingerprint: %+v", r.Checks)
				}
			}
		})
	}
}

func checkIssueContext(t *testing.T, saved *session.Report, input, requests string) {
	t.Helper()
	const body = "## Acceptance criteria\n- [ ] README.md contains \"Install Go first\""
	if saved.IssueURL != input || saved.IssueTitle != "Document Go" || saved.IssueBody != body {
		t.Fatalf("saved URL %q, title %q, body %q, want %q, Document Go and %q", saved.IssueURL, saved.IssueTitle, saved.IssueBody, input, body)
	}
	if !strings.Contains(saved.Brief, "Ignore the issue") || !strings.Contains(saved.Brief, "original") {
		t.Fatalf("saved brief %q, want second page comment and original base file", saved.Brief)
	}
	for _, path := range []string{"GET repos/" + saved.Target.Repository + "/issues/2\n", "/comments?per_page=100&page=2", "/contents/README.md?ref=" + saved.BaseCommit} {
		if got := strings.Count(requests, path); got != 1 {
			t.Errorf("requests matching %q = %d, want 1", path, got)
		}
	}
}

func boolCount(b bool) int {
	if b {
		return 1
	}
	return 0
}

func TestClassify(t *testing.T) {
	for _, tc := range []struct {
		log, want string
		stop      bool
	}{
		{"verify\tmake verify\t2026-01-02T03:04:05.123Z ./main.go:1:2: undefined: name", "make verify failed: main.go:1:2: undefined: name", false},
		{"quality\tRun make quality\tmain.go:1:2: bad name", "make quality failed: main.go:1:2: bad name", false},
		{"quality\tRun make quality\tmain.go:1:2: bad\tname", "make quality failed: main.go:1:2: bad\tname", false},
		{"main.go:1:2: password=\"abc\tmain.go:2:3: PRIVATE_CREDENTIAL\"", "main.go:1:2: [redacted]", false},
		{"other.go:1:2: undefined: name", "", true},
		{"main.go:1:2: token=private", "main.go:1:2: [redacted]", false},
		{"main.go:1:2: error\nproxy unavailable", "", true},
		{"TLS handshake timeout", "", false},
		{"TLS handshake timeout\nmain.go:2: error", "", true},
		{"TLS handshake timeout\nother.go:1:2: syntax error", "", true},
		{"other.go:1:2: syntax error\nmain.go:1:2: undefined: name", "", true},
		{"permission denied", "", true},
		{"   ", "", true},
	} {
		got, err := classify(tc.log, []string{"main.go"})
		if got != tc.want || (err != nil) != tc.stop {
			t.Errorf("classify(%q) = %q, %v, want %q, stop=%t", tc.log, got, err, tc.want, tc.stop)
		}
	}
}

func TestMissingWorkflow(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte("#!/bin/sh\necho '{\"workflow_runs\":[]}'\n"), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	r := localRun(&session.Report{Delivery: &session.Delivery{}, Target: &session.Target{Repository: session.Repository}})
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()
	if err := r.wait(ctx, &session.Cycle{Attempt: 1}); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("wait = %v, want deadline", err)
	}
}

func TestReceiptUsesRecordedSummary(t *testing.T) {
	const summary = "Reviewed CLI observations"
	r := localRun(&session.Report{Delivery: &session.Delivery{}, Coverage: []session.Coverage{{
		CriterionID: "AC1", CheckIDs: []string{"1-cli-1"}, PublicSummary: summary, Outcome: "supported",
		Criterion: "private requirements",
	}}, Evidence: []session.Evidence{{Reference: "private path", Observed: "private output"}}})
	if got := r.receipt(); !strings.Contains(got, summary) || strings.Contains(got, "private requirements") || strings.Contains(got, "private path") || strings.Contains(got, "private output") {
		t.Fatalf("unexpected receipt: %s", got)
	}
}
