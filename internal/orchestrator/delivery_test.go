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
	wrapper := "#!/bin/sh\n" + `if [ "$1 $2" = "remote get-url" ]; then
 echo "https://github.com/Sagoito/smith.git"
 exit
fi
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
		{"local", "assess docs approve", "completed", 0},
		{"budget", "assess wrong wrong wrong docs approve", "failed", 1},
		{"ignored", "assess ignored approve", "needs_review", 0},
		{"rewrite", "assess docs approve", "completed", 1},
		{"uncertain", "assess docs approve", "failed", 1},
		{"edited", "assess docs approve", "completed", 1},
		{"success", "assess docs approve", "completed", 1},
		{"blocked", "assess docs reject", "needs_review", 0},
		{"fork", "assess docs approve", "failed", 0},
		{"missingmeta", "assess docs approve", "failed", 0},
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
			write("story", "private description\n## Acceptance criteria\n- README.md contains \"Install Go first\"")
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
			command("init", "-q", "-b", "main")
			command("add", ".")
			command("-c", "user.name=test", "-c", "user.email=test@example.com", "commit", "-qm", "fixture")
			remote := filepath.Join(home, "remote")
			command("init", "-q", "--bare", remote)
			// Block all network protocols. Redirect the explicit push URL to disk.
			command("config", "protocol.allow", "never")
			command("config", "protocol.file.allow", "always")
			command("remote", "add", "origin", originURL)
			if tc.mode == "rewrite" {
				command("remote", "set-url", "--push", "origin", remote)
				command("config", "url."+filepath.Join(home, "wrong")+".pushInsteadOf", originURL)
			} else {
				command("config", "url."+remote+".insteadOf", originURL)
			}
			r, err := localEngine().Start(ctx, "story", tc.mode != "local")
			if err != nil {
				t.Fatal(err)
			}
			if tc.mode == "local" {
				if r.Delivery != nil || r.Outcome != "completed" {
					t.Fatal("unexpected local result")
				}
				if _, err := os.Stat(filepath.Join(home, "requests")); !os.IsNotExist(err) {
					t.Fatal("local run contacted gh")
				}
				return
			}
			if tc.mode == "pause" {
				if r.Outcome != "needs_clarification" || r.Baseline != nil || r.Delivery == nil || len(r.Delivery.Cycles) != 0 {
					t.Fatal("lost paused delivery")
				}
				r, err = localEngine().Resume(ctx, r.ID, 1, "milliseconds")
				if err != nil {
					t.Fatal(err)
				}
			}
			if tc.mode == "ignored" && (len(r.Evidence) != 2 || r.Evidence[1].Outcome != "needs_review" || command("--git-dir="+remote, "for-each-ref") != "") {
				t.Fatalf("ignored file published or verified: %+v", r.Evidence)
			}
			switch tc.mode {
			case "fork", "missingmeta", "otherrepo", "private", "moved", "base-missing", "base-wrong", "base-failed", "base-pending", "base-unavailable", "base-skipped":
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
			if err != nil || len(saved.Delivery.Cycles) != tc.cycles || saved.Pending() == nil {
				t.Fatalf("unexpected saved state: %v", err)
			}
			if command("status", "--porcelain") != "" {
				t.Fatal("dirty source")
			}
			raw, _ := os.ReadFile(filepath.Join(home, "requests"))
			requests := string(raw)
			if strings.Count(requests, "POST graphql") != boolCount(tc.outcome == "completed") || strings.Count(requests, "POST repos/Sagoito/smith/pulls --input -") != boolCount(tc.cycles > 0) {
				t.Fatalf("unexpected writes: %s", requests)
			}
			if tc.outcome == "completed" {
				if r.Preflight == nil || r.Preflight.RunID != 6 || r.Preflight.Commit != r.BaseCommit || r.Preflight.CI != "success" || r.Baseline == nil || r.Baseline.Fingerprint != r.BaseCommit || r.Baseline.Exit != 0 {
					t.Fatalf("base evidence missing: %+v, %+v", r.Preflight, r.Baseline)
				}
				body, err := os.ReadFile(filepath.Join(home, "receipt"))
				if err != nil || !strings.Contains(string(body), "AC1 verified") || !strings.Contains(string(body), "increased from 0 to") || strings.Contains(string(body), "private description") || strings.Contains(string(body), home) || !strings.Contains(string(body), "success") {
					t.Fatalf("unsafe or incomplete evidence: %s", body)
				}
			}
			if tc.mode == "repair" && (len(r.Attempts) != 5 || r.Evidence[0].CheckID != "2-file-0" || r.Delivery.Cycles[0].Commit == r.Delivery.Cycles[1].Commit) {
				t.Fatal("missing fresh review or evidence")
			}
			if strings.HasPrefix(tc.mode, "configured") {
				if len(r.Checks) == 0 || r.Checks[0].Command != "make test" {
					t.Fatalf("first configured command missing: %+v", r.Checks)
				}
				if tc.outcome == "failed" {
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
				if tc.mode == "configured-repair" {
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
		{"verify\tmake verify\t2026-01-02T03:04:05.123Z ./main.go:1:2: undefined: name", "main.go:1:2: undefined: name", false},
		{"other.go:1:2: undefined: name", "", true},
		{"main.go:1:2: token=private", "main.go:1:2: [redacted]", false},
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
	r := localRun(&session.Report{Delivery: &session.Delivery{}})
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()
	if err := r.wait(ctx, &session.Cycle{Attempt: 1}); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("wait = %v, want deadline", err)
	}
}

func TestReceiptUsesRecordedSummary(t *testing.T) {
	const summary = "`smith -h` exited 0 and printed usage"
	r := localRun(&session.Report{Delivery: &session.Delivery{}, Evidence: []session.Evidence{{
		CriterionID: "AC1", CheckID: "opaque-id", PublicSummary: summary,
		Criterion: "private requirements", Reference: "private path", Observed: "private output",
	}}})
	if got := r.receipt(); !strings.Contains(got, summary) || strings.Contains(got, "private requirements") || strings.Contains(got, "private path") || strings.Contains(got, "private output") {
		t.Fatalf("unexpected receipt: %s", got)
	}
}
