package run

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDelivery(t *testing.T) {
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
		{"success", "assess docs approve", "completed", 1},
		{"blocked", "assess docs reject", "needs_review", 0},
		{"auth", "assess docs approve", "failed", 0},
		{"moved", "assess docs approve", "failed", 0},
		{"stale", "assess docs approve", "failed", 1},
		{"wrong", "assess docs approve", "failed", 1},
		{"external", "assess docs approve", "failed", 1},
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
			write("README.md", "original")
			write("story", "private description\n## Acceptance criteria\n- README.md contains \"Install Go first\"")
			command("init", "-q", "-b", "main")
			command("add", ".")
			command("-c", "user.name=test", "-c", "user.email=test@example.com", "commit", "-qm", "fixture")
			remote := filepath.Join(home, "remote")
			command("init", "-q", "--bare", remote)
			// Block all network protocols. Redirect the explicit push URL to disk.
			command("config", "protocol.allow", "never")
			command("config", "protocol.file.allow", "always")
			command("config", "url."+remote+".insteadOf", originURL)
			command("remote", "add", "origin", originURL)
			r, err := Start(ctx, "story", tc.mode != "local")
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
				if r.Outcome != "needs_clarification" || r.Delivery == nil || len(r.Delivery.Cycles) != 0 {
					t.Fatal("lost paused delivery")
				}
				r, err = Resume(ctx, r.ID, 1, "milliseconds")
				if err != nil {
					t.Fatal(err)
				}
			}
			if tc.mode == "budget" && !strings.Contains(r.Reason, "three corrections") {
				t.Fatalf("missing budget stop: %s", r.Reason)
			}
			if r.Outcome != tc.outcome || len(r.Delivery.Cycles) != tc.cycles {
				t.Fatalf("got %s (%s), cycles %+v", r.Outcome, r.Reason, r.Delivery.Cycles)
			}
			saved, err := Show(r.ID)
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
				body, err := os.ReadFile(filepath.Join(home, "body"))
				if err != nil || !strings.Contains(string(body), "AC1 verified") || !strings.Contains(string(body), "increased from 0 to") || strings.Contains(string(body), "private description") || strings.Contains(string(body), home) || !strings.Contains(string(body), "success") {
					t.Fatalf("unsafe or incomplete evidence: %s", body)
				}
			}
			if tc.mode == "repair" && (len(r.Attempts) != 5 || r.Evidence[0].CheckID != "2-file-0" || r.Delivery.Cycles[0].Commit == r.Delivery.Cycles[1].Commit) {
				t.Fatal("missing fresh review or evidence")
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
	r := Report{Delivery: &Delivery{}}
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()
	if err := r.wait(ctx, &Cycle{Attempt: 1}); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("wait = %v, want deadline", err)
	}
}
