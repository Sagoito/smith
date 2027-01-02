package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"smith/internal/orchestrator"
	"smith/internal/runtime"
	"smith/internal/session"
)

// Kill a real worker between implementation and verification. All network
// protocols are disabled. The host adapters talk to a local bare remote.
func TestWorkerRecovery(t *testing.T) {
	t.Setenv("SMITH_REPOSITORY", "Sagoito/smith")
	t.Setenv("SMITH_PUBLISHER", "Sagoito")
	config, err := os.ReadFile("../../testdata/smith.yaml")
	if err != nil {
		t.Fatal(err)
	}
	home, repo := t.TempDir(), t.TempDir()
	exe := filepath.Join(home, "smithd")
	if out, err := exec.Command("go", "build", "-o", exe, ".").CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	gh, err := os.ReadFile("../../testdata/delivery/gh")
	if err != nil {
		t.Fatal(err)
	}
	git, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	write := func(name, value string) {
		t.Helper()
		if err := os.WriteFile(name, []byte(value), 0700); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(home, "mode"), "success")
	write(filepath.Join(home, "git"), "#!/bin/sh\n"+`case " $* " in
 *" push --force-with-lease="*) exec "`+git+`" -c "url.$HOME/remote.insteadOf=https://github.com/Sagoito/smith.git" "$@" ;;
esac
exec "`+git+`" "$@"`)
	write(filepath.Join(home, "gh"), `#!/bin/sh
[ "$GH_CONFIG_DIR" = "$HOME/gh-config" ] || exit 9
case "$6" in
 */issues/2) printf '%s' '{"number":2,"html_url":"https://github.com/Sagoito/smith/issues/2","title":"Document Go","body":"## Acceptance criteria\n- README.md contains \"Install Go first\""}';exit;;
 */issues/2/comments*) echo '[{"body":"comment evidence"}]';exit;;
 */contents/README.md*) echo '{"type":"file","encoding":"base64","content":"YmFzZWxpbmU="}';exit;;
esac
`+string(gh))
	write(filepath.Join(home, "codex"), `#!/bin/sh
set -e
[ -z "$GH_CONFIG_DIR$XDG_CONFIG_HOME$GH_TOKEN$GITHUB_TOKEN" ]
if [ "$1" = sandbox ];then
 if [ "${9-} ${10-}" = "go version" ] || [ "${9-} ${10-}" = "make tools" ];then
  shift 4
  exec "$@"
 fi
 if grep -qx 'baseline' README.md;then
  cat "$FAKE_LOG.calls" >> "$FAKE_LOG.baseline"
 elif [ ! -f "$FAKE_LOG" ];then
  touch "$FAKE_LOG"
  kill -9 "$PPID"
  exit
 fi
 [ "$1 $2 $3" = "sandbox -P :workspace" ] || exit 2
 shift 3
 if [ "$(uname -s)" = Darwin ];then
  [ "$1" = "--allow-unix-socket" ] && [ "$2" = "$TMPDIR" ] || exit 2
  shift 2
 fi
 [ "$1" = "--" ] || exit 2
 shift
 exec "$@"
fi
cat > "$HOME/input"
if grep -q 'Select the retention period' "$HOME/input"; then
 grep -q 'Unattended daemon run' "$HOME/input"
 grep -q 'exit without waiting for input' "$HOME/input"
 while [ "$1" != -o ];do shift;done
 echo '{"decision":"clarify","summary":"","verification":"","question":"What retention period?","reason":"Retention is unspecified","proposal":"","plan":null}' > "$2"
 exit
fi
grep -q 'comment evidence' "$HOME/input"
grep -q 'baseline' "$HOME/input"
while [ "$1" != -o ];do shift;done
echo call >> "$HOME/calls"
echo call >> "$FAKE_LOG.calls"
case $(wc -l < "$HOME/calls" | tr -d ' ') in
 1)
  base=$(git rev-parse HEAD)
  grep -q "$base" "$HOME/input"
  printf '{"decision":"actionable","summary":"","verification":"","question":"","reason":"ok","proposal":"","plan":{"base_commit":"%s","files":["README.md"],"interfaces":["PRIVATE_PLAN"],"risks":["scope"],"test_plan":["read docs"]}}' "$base" > "$2"
  exit;;
 2) grep -q 'Never block on input' "$HOME/input";grep -q 'PRIVATE_PLAN' "$HOME/input";echo 'Install Go first' > README.md;;
 3)
  if grep -q 'PRIVATE_PLAN' "$HOME/input"; then exit 1; fi
  for file in agents/common.md agents/reviewer/instructions.md skills/behavioral-verification/SKILL.md skills/code-review/SKILL.md; do
   grep -Fq "base rules: $file" "$HOME/input"
  done
  if grep -Fq 'base rules: agents/engineer/instructions.md' "$HOME/input"; then exit 1; fi
  echo '{"decision":"approve","reason":"ok","claims":[],"tests":null}' > "$2";exit;;
 *) exit 1;;
esac
echo '{"decision":"actionable","summary":"Assumptions: token=sentinel /private/log","verification":"","question":"","reason":"ok","proposal":""}' > "$2"
`)
	t.Setenv("HOME", home)
	t.Setenv("FAKE_LOG", filepath.Join(home, "crashed"))
	t.Setenv("PATH", home+":"+os.Getenv("PATH"))
	t.Setenv("GH_CONFIG_DIR", filepath.Join(home, "gh-config"))
	t.Setenv("XDG_CONFIG_HOME", home)
	t.Setenv("GH_TOKEN", "sentinel")
	t.Setenv("GITHUB_TOKEN", "sentinel")
	t.Chdir(repo)
	root, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	command := func(args ...string) string {
		t.Helper()
		b, err := exec.CommandContext(ctx, git, args...).CombinedOutput()
		if err != nil {
			t.Fatalf("%v: %v %s", args, err, b)
		}
		return string(b)
	}
	for _, file := range []string{"agents/common.md", "agents/engineer/instructions.md", "agents/reviewer/instructions.md", "skills/behavioral-verification/SKILL.md", "skills/code-review/SKILL.md"} {
		if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
			t.Fatal(err)
		}
		write(file, "base rules: "+file)
	}
	write("README.md", "baseline")
	write("smith.yaml", strings.Replace(string(config), "verify: [[make, verify]]", "verify: [[make, test], [make, verify]]", 1))
	write("Makefile", "test:\n\t@grep -q 'Install Go first' README.md\nverify:\n\t@grep -qx 'baseline' README.md || grep -q 'Install Go first' README.md\n")
	command("init", "-q", "-b", "main")
	command("add", ".")
	command("-c", "user.name=test", "-c", "user.email=test@example.com", "commit", "-qm", "fixture")
	remote := filepath.Join(home, "remote")
	command("init", "-q", "--bare", remote)
	command("config", "protocol.allow", "never")
	command("config", "protocol.file.allow", "always")
	const origin = "https://github.com/Sagoito/smith.git"
	command("remote", "add", "origin", origin)
	done := make(chan error, 1)
	start := func(id string) {
		go func() { cmd := exec.CommandContext(ctx, exe, "-worker", id); cmd.Stderr = os.Stderr; done <- cmd.Run() }()
	}
	// Accept a job, then advance main before its worker gets a turn.
	queued := handler(root, func(string) {})
	rec := httptest.NewRecorder()
	queued.ServeHTTP(rec, httptest.NewRequest("POST", "/runs", strings.NewReader(`{"repo":"Sagoito/smith","prompt":"update docs"}`)))
	var job map[string]string
	if rec.Code != 202 || json.Unmarshal(rec.Body.Bytes(), &job) != nil {
		t.Fatal(rec.Body.String())
	}
	command("-c", "user.name=test", "-c", "user.email=test@example.com", "commit", "--allow-empty", "-qm", "advance")
	start(job["session_id"])
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	stopped, err := session.Show(job["session_id"])
	if err != nil || stopped.Outcome != "failed" || len(stopped.Attempts) != 0 || !strings.Contains(stopped.Reason, "unchanged") {
		t.Fatalf("queued run used a different revision: %+v, %v", stopped, err)
	}

	h := handler(root, start)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("POST", "/runs", strings.NewReader(`{"repo":"Sagoito/smith","prompt":"Select the retention period"}`)))
	var ambiguous map[string]string
	if w.Code != 202 || json.Unmarshal(w.Body.Bytes(), &ambiguous) != nil {
		t.Fatal(w.Body.String())
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	paused, err := session.Show(ambiguous["session_id"])
	if err != nil {
		t.Fatal(err)
	}
	if paused.Outcome != "needs_review" || !strings.Contains(paused.Reason, "What retention period?") ||
		len(paused.Attempts) != 1 || paused.Attempts[0].Stage != "assessment" ||
		paused.Baseline != nil || paused.Candidate != "" || paused.Delivery == nil || len(paused.Delivery.Cycles) != 0 {
		t.Fatalf("ambiguous request proceeded past assessment: %+v", paused)
	}

	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("POST", "/runs", strings.NewReader(`{"repo":"Sagoito/smith","issue_url":"https://github.com/Sagoito/smith/issues/2"}`)))
	var resp map[string]string
	if w.Code != 202 || json.Unmarshal(w.Body.Bytes(), &resp) != nil {
		t.Fatal(w.Body.String())
	}
	id := resp["session_id"]
	if err := <-done; err == nil {
		r, _ := session.Show(id)
		t.Fatalf("expected killed worker, got %+v", r)
	}
	crashed, err := session.Show(id)
	if err != nil || crashed.Baseline == nil || crashed.Baseline.Exit != 0 || crashed.Progress.Implementation == nil || len(crashed.Attempts) != 2 ||
		crashed.Progress.Assessment == nil || crashed.Progress.Assessment.Plan == nil || crashed.Progress.Assessment.Plan.BaseCommit != crashed.BaseCommit {
		t.Fatalf("worker stopped before implementation: report %+v, error %v", crashed, err)
	}
	pending, err := session.PendingRuns(root)
	if err != nil || len(pending) != 1 || pending[0] != id {
		t.Fatal(pending, err)
	}
	before, err := session.GetEvents(id, 0, 100)
	if err != nil || len(before) == 0 {
		t.Fatal(before, err)
	}
	start(id)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/runs/"+id, nil))
	var r session.Report
	if json.Unmarshal(w.Body.Bytes(), &r) != nil || r.Outcome != "completed" || len(r.Attempts) != 3 || len(r.Evidence) != 1 || r.Delivery.Number != 7 {
		t.Fatal(w.Body.String())
	}
	if r.Baseline == nil || r.Baseline.Fingerprint != r.BaseCommit || r.Baseline.Exit != 0 || r.Preflight == nil || r.Preflight.CI != "success" || r.Preflight.Commit != r.BaseCommit {
		t.Fatalf("missing pinned base evidence: %+v, %+v", r.Preflight, r.Baseline)
	}
	if len(r.Checks) != 3 || r.Checks[0].Command != "make test" || r.Checks[1].Command != "make verify" || r.Checks[0].Fingerprint != r.Review.Fingerprint || r.Checks[1].Fingerprint != r.Review.Fingerprint {
		t.Fatalf("missing ordered candidate evidence: %+v", r.Checks)
	}
	beforeBaseline, err := os.ReadFile(filepath.Join(home, "crashed.baseline"))
	if err != nil || string(beforeBaseline) != "call\n" {
		t.Fatalf("expected a single baseline after assessment and before implementation, calls %q, error %v", beforeBaseline, err)
	}
	after, err := session.GetEvents(id, before[len(before)-1].Seq, 100)
	if err != nil || len(after) == 0 || after[0].Seq != int64(len(before)+1) {
		t.Fatal(after, err)
	}
	if after[0].Kind != "wake" || string(after[0].Payload) != strconv.Itoa(len(before)) {
		t.Fatal("wrong recovery cursor", after[0])
	}
	counts := map[string]int{}
	for _, event := range append(before, after...) {
		counts[event.Kind]++
	}
	if counts["trigger"] != 1 || counts["verdict"] != 3 || counts["output"] == 0 || counts["intent"] < 4 || counts["state"] == 0 {
		t.Fatal(counts)
	}
	body, err := os.ReadFile(filepath.Join(home, "body"))
	if err != nil {
		t.Fatal(err)
	}
	receipt, err := os.ReadFile(filepath.Join(home, "receipt"))
	if err != nil {
		t.Fatal(err)
	}
	message := command("--git-dir="+remote, "log", "-1", "--format=%B", r.Delivery.Branch)
	for _, private := range []string{"Assumptions:", "sentinel", "/private/log", "comment evidence", "Install Go first", "README.md", "PRIVATE_PLAN"} {
		if strings.Contains(string(body)+string(receipt)+message, private) {
			t.Errorf("public metadata contains %q", private)
		}
	}
	requests, err := os.ReadFile(filepath.Join(home, "requests"))
	if err != nil || strings.Contains(string(requests), "graphql") {
		t.Fatal(string(requests), err)
	}

	// Reproduce a worker interrupted after editing the configuration but
	// before committing its implementation result. Recovery must stop
	// before another model call or verification command.
	pendingEdit, err := engine().Queue(ctx, root, orchestrator.Request{Repo: session.Repository, Prompt: "update docs"})
	if err != nil {
		t.Fatal(err)
	}
	pendingEdit.Candidate = filepath.Join(pendingEdit.Dir(), "candidate")
	pendingEdit.Target = r.Target
	command("worktree", "add", "--detach", pendingEdit.Candidate, pendingEdit.BaseCommit)
	command("-C", pendingEdit.Candidate, "update-index", "--assume-unchanged", "smith.yaml")
	write(filepath.Join(pendingEdit.Candidate, "README.md"), "Updated docs")
	write(filepath.Join(pendingEdit.Candidate, "smith.yaml"), "version: 1\nbaseline: [[make, verify]]\nverify: [[make, test]]\n")
	pendingEdit.LastStage = "implementation"
	pendingEdit.Baseline = &session.Check{ID: "baseline[1]", Command: "make verify", Fingerprint: pendingEdit.BaseCommit}
	pendingEdit.Progress = session.Progress{Assessment: &runtime.Result{Decision: "actionable", Plan: &runtime.Plan{
		BaseCommit: pendingEdit.BaseCommit, Files: []string{"README.md"}, Interfaces: []string{"docs"}, Risks: []string{"scope"}, TestPlan: []string{"read docs"},
	}}, Iteration: 1, Before: []int{0}}
	if err := pendingEdit.Save(); err != nil {
		t.Fatal(err)
	}
	start(pendingEdit.ID)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	blocked, err := session.Show(pendingEdit.ID)
	if err != nil {
		t.Fatal(err)
	}
	if blocked.Outcome != "needs_review" || !strings.Contains(blocked.Reason, "smith.yaml") || len(blocked.Attempts) != 0 || len(blocked.Checks) != 0 || len(blocked.Delivery.Cycles) != 0 {
		t.Fatalf("recovered policy edit got %s, %q, %d model calls, %d checks and %d cycles", blocked.Outcome, blocked.Reason, len(blocked.Attempts), len(blocked.Checks), len(blocked.Delivery.Cycles))
	}

	question, err := engine().Queue(ctx, root, orchestrator.Request{Repo: session.Repository, Prompt: "update docs"})
	if err != nil {
		t.Fatal(err)
	}
	question.Candidate = filepath.Join(question.Dir(), "candidate")
	question.Target = r.Target
	command("worktree", "add", "--detach", question.Candidate, question.BaseCommit)
	write(filepath.Join(question.Candidate, "README.md"), "partial")
	question.LastStage = "implementation"
	question.Baseline = pendingEdit.Baseline
	question.Progress = pendingEdit.Progress
	question.Progress.Implementation = &runtime.Result{Decision: "clarify", Question: "Which format?"}
	if err := question.Save(); err != nil {
		t.Fatal(err)
	}
	start(question.ID)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	question, err = session.Show(question.ID)
	if err != nil || question.Outcome != "needs_review" || !strings.Contains(question.Reason, "Which format?") ||
		len(question.Clarifications) != 0 || len(question.Attempts) != 0 || len(question.Checks) != 0 || len(question.Delivery.Cycles) != 0 {
		t.Fatalf("unattended clarification got %+v, %v, want human review without dispatch", question, err)
	}

	stale, err := engine().Queue(ctx, root, orchestrator.Request{Repo: session.Repository, Prompt: "update docs"})
	if err != nil {
		t.Fatal(err)
	}
	stale.LastStage = "assessment"
	stale.Target = r.Target
	stale.Progress.Assessment = &runtime.Result{Decision: "actionable", Plan: &runtime.Plan{
		BaseCommit: "old", Files: []string{"README.md"}, Interfaces: []string{"docs"}, Risks: []string{"scope"}, TestPlan: []string{"read docs"},
	}}
	if err := stale.Save(); err != nil {
		t.Fatal(err)
	}
	start(stale.ID)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	stale, err = session.Show(stale.ID)
	if err != nil || stale.Outcome != "failed" || !strings.Contains(stale.Reason, "stale assessment plan") || len(stale.Attempts) != 0 || stale.Candidate != "" || len(stale.Delivery.Cycles) != 0 {
		t.Fatalf("stale plan got %+v, %v, want a stop before model, edits or writes", stale, err)
	}

	// A recovered review cannot lend a pass or verdict to another attempt.
	for _, mode := range []string{"old-review", "old-pass", "changed-contents", "exhausted"} {
		job, err := engine().Queue(ctx, root, orchestrator.Request{Repo: session.Repository, Prompt: "update docs"})
		if err != nil {
			t.Fatal(err)
		}
		job.Candidate = filepath.Join(job.Dir(), "candidate")
		job.Target = r.Target
		command("worktree", "add", "--detach", job.Candidate, job.BaseCommit)
		write(filepath.Join(job.Candidate, "README.md"), "Install Go first")
		job.Story, job.Brief = r.Story, r.Brief
		job.LastStage = "review"
		job.Baseline = r.Baseline
		job.Progress = r.Progress
		job.Checks = append([]session.Check(nil), r.Checks...)
		job.Evidence = r.Evidence
		job.Coverage = r.Coverage
		job.Attempts = append([]session.Attempt(nil), r.Attempts...)
		switch mode {
		case "old-review":
			job.Progress.ReviewAttempt++
		case "old-pass":
			job.Checks[0].Attempt++
		case "changed-contents":
			write(filepath.Join(job.Candidate, "README.md"), "changed")
		case "exhausted":
			job.LastStage = "implementation"
			job.Progress.Iteration = 4
			job.Progress.Implementation = nil
			job.Progress.Reviewer = nil
		}
		if err := job.Save(); err != nil {
			t.Fatal(err)
		}
		start(job.ID)
		if err := <-done; err != nil {
			t.Fatal(err)
		}
		recovered, err := session.Show(job.ID)
		published := command("--git-dir="+remote, "branch", "--list", job.Delivery.Branch) != ""
		if err != nil || recovered.Outcome != "failed" || len(recovered.Attempts) != len(r.Attempts) || len(recovered.Delivery.Cycles) != 0 || published {
			t.Fatalf("%s got %+v, %v, want failure without model or publication", mode, recovered, err)
		}
	}

	// A failing setup must stop the worker before any model or publication.
	write("smith.yaml", string(config)+"setup: [[make, tools]]\n")
	write("Makefile", "tools:\n\t@echo PRIVATE >&2\n\t@exit 1\nverify:\n\t@true\n")
	command("add", "smith.yaml", "Makefile")
	command("-c", "user.name=test", "-c", "user.email=test@example.com", "commit", "-qm", "failed setup")
	failed, err := engine().Queue(ctx, root, orchestrator.Request{Repo: session.Repository, Prompt: "update docs"})
	if err != nil {
		t.Fatal(err)
	}
	start(failed.ID)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	failed, err = session.Show(failed.ID)
	if err != nil {
		t.Fatal(err)
	}
	if failed.Outcome != "failed" || !strings.Contains(failed.Reason, "setup[1]") || strings.Contains(failed.Reason, "PRIVATE") || len(failed.Attempts) != 0 || failed.Candidate != "" || len(failed.Delivery.Cycles) != 0 {
		t.Fatalf("setup failure got %+v", failed)
	}
	if got := command("--git-dir="+remote, "branch", "--list", failed.Delivery.Branch); got != "" {
		t.Fatalf("failed setup published %q", got)
	}

	// A failed preparation on recovery must keep the retained candidate's
	// recorded paths. The current directory is still the clean source checkout.
	recovering, err := engine().Queue(ctx, root, orchestrator.Request{Repo: session.Repository, Prompt: "update docs"})
	if err != nil {
		t.Fatal(err)
	}
	recovering.Candidate = filepath.Join(recovering.Dir(), "candidate")
	recovering.Target = failed.Target
	command("worktree", "add", "--detach", recovering.Candidate, recovering.BaseCommit)
	write(filepath.Join(recovering.Candidate, "README.md"), "Updated docs")
	recovering.LastStage = "implementation"
	recovering.ChangedPaths = []string{"README.md"}
	recovering.Progress = session.Progress{Assessment: &runtime.Result{Decision: "actionable"}, Iteration: 1, Before: []int{0}}
	if err := recovering.Save(); err != nil {
		t.Fatal(err)
	}
	start(recovering.ID)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	retained, err := session.Show(recovering.ID)
	if err != nil {
		t.Fatal(err)
	}
	if retained.Outcome != "failed" || retained.Candidate != recovering.Candidate || len(retained.ChangedPaths) != 1 || retained.ChangedPaths[0] != "README.md" || len(retained.Attempts) != 0 || len(retained.Delivery.Cycles) != 0 {
		t.Fatalf("failed recovery got %+v", retained)
	}
}

// Exercise the actual listener and the independently running host worker.
func TestDaemonStop(t *testing.T) {
	t.Setenv("SMITH_REPOSITORY", "Sagoito/smith")
	t.Setenv("SMITH_PUBLISHER", "Sagoito")
	config, err := os.ReadFile("../../testdata/smith.yaml")
	if err != nil {
		t.Fatal(err)
	}
	home, repo := t.TempDir(), t.TempDir()
	exe := filepath.Join(home, "smithd")
	if out, err := exec.Command("go", "build", "-o", exe, ".").CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	// Keep the socket name below the macOS Unix address limit.
	socket, err := filepath.Rel(repo, filepath.Join(home, "api"))
	if err != nil {
		t.Fatal(err)
	}
	gh, err := os.ReadFile("../../testdata/delivery/gh")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, "gh"), gh, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, "mode"), []byte("success"), 0600); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(home, "child")
	if err := os.WriteFile(filepath.Join(home, "codex"), []byte(`#!/bin/sh
if [ "$1" = sandbox ];then
 if [ "${9-} ${10-}" = "make tools" ] || [ -f "$FAKE_LOG.baseline" ] && [ -f Makefile ];then
  sleep 30 &
  echo "$!" > "$FAKE_LOG"
  wait
  exit
 fi
 shift 4
 exec "$@"
fi
if [ -f "$FAKE_LOG.baseline" ];then
 while [ "$1" != -o ];do shift;done
 printf '{"decision":"actionable","summary":"","verification":"","question":"","reason":"ok","proposal":"","plan":{"base_commit":"%s","files":["Makefile"],"interfaces":["verify"],"risks":["scope"],"test_plan":["check output"]}}' "$(git rev-parse HEAD)" > "$2"
 exit
fi
sleep 30 &
echo "$!" > "$FAKE_LOG"
wait
`), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", home)
	t.Setenv("PATH", home+":"+os.Getenv("PATH"))
	t.Setenv("FAKE_LOG", marker)
	t.Chdir(repo)
	if err := os.WriteFile("smith.yaml", config, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("Makefile", []byte("verify:\n\t@true\n"), 0600); err != nil {
		t.Fatal(err)
	}
	initRepository(t)
	cmd := exec.Command(exe, "-socket", socket)
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cmd.Process.Kill(); _ = cmd.Wait() }()
	client := &http.Client{Timeout: 2 * time.Second, Transport: &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, "unix", socket)
	}}}
	defer client.CloseIdleConnections()
	request := func(method, path, body string, want int) []byte {
		t.Helper()
		req, err := http.NewRequestWithContext(t.Context(), method, "http://localhost/runs"+path, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		resp, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = resp.Body.Close() }()
		data, err := io.ReadAll(resp.Body)
		if err != nil || resp.StatusCode != want {
			t.Fatal(resp.StatusCode, string(data), err)
		}
		return data
	}
	waitFor := func(f func() bool) {
		t.Helper()
		deadline := time.Now().Add(4 * time.Second)
		for !f() {
			if time.Now().After(deadline) {
				t.Fatal("timed out")
			}
			time.Sleep(10 * time.Millisecond)
		}
	}
	waitFor(func() bool { st, err := os.Stat(socket); return err == nil && st.Mode().Perm() == 0600 })
	for _, stage := range []string{"assessment", "baseline", "setup"} {
		if stage != "assessment" {
			if err := os.Remove(marker); err != nil {
				t.Fatal(err)
			}
		}
		if stage == "baseline" {
			if err := os.WriteFile(marker+".baseline", nil, 0600); err != nil {
				t.Fatal(err)
			}
		}
		if stage == "setup" {
			if err := os.WriteFile("smith.yaml", append(config, []byte("setup: [[make, tools]]\n")...), 0600); err != nil {
				t.Fatal(err)
			}
			if out, err := exec.Command("git", "-c", "user.name=test", "-c", "user.email=test@example.com", "commit", "-qam", "setup").CombinedOutput(); err != nil {
				t.Fatalf("commit fixture: %v %s", err, out)
			}
		}
		var resp map[string]string
		if err := json.Unmarshal(request("POST", "", `{"repo":"Sagoito/smith","prompt":"update the docs"}`, 202), &resp); err != nil {
			t.Fatal(err)
		}
		id := resp["session_id"]
		waitFor(func() bool {
			if report, err := session.Show(id); err == nil && report.Outcome != "running" {
				t.Fatal(report.Reason)
			}
			b, _ := os.ReadFile(marker)
			return len(b) > 0
		})
		data, err := os.ReadFile(marker)
		if err != nil {
			t.Fatal(err)
		}
		pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
		if err != nil || pid <= 0 {
			t.Fatal(err)
		}
		start := time.Now()
		request("POST", "/"+id+"/stop", "", 202)
		waitFor(func() bool { return syscall.Kill(pid, 0) == syscall.ESRCH })
		if time.Since(start) > time.Second {
			t.Fatal("slow group cancellation")
		}
		waitFor(func() bool {
			var r session.Report
			if err := json.Unmarshal(request("GET", "/"+id, "", 200), &r); err != nil {
				t.Fatal(err)
			}
			return r.Outcome == "interrupted"
		})
		// Stop is visible before the worker finishes saving its report. Wait
		// for its lock before TempDir removes the journal and report files.
		waitFor(func() bool {
			err := session.WithWorker(id, func(*session.Report) error {
				t.Fatal("stopped session became runnable")
				return nil
			})
			if errors.Is(err, syscall.EWOULDBLOCK) {
				return false
			}
			if err != nil {
				t.Fatal(err)
			}
			return true
		})
		r, err := session.Show(id)
		if err != nil {
			t.Fatal(err)
		}
		if stage == "setup" && (r.LastStage != "setup" || !strings.Contains(r.Reason, "setup") || len(r.Attempts) != 0 || r.Candidate != "" || len(r.Delivery.Cycles) != 0) {
			t.Fatalf("stopped setup: stage %q, reason %q, calls %d, candidate %q, cycles %d", r.LastStage, r.Reason, len(r.Attempts), r.Candidate, len(r.Delivery.Cycles))
		}
		if stage == "baseline" && (r.LastStage != "baseline" || !strings.Contains(r.Reason, "baseline[1]") || len(r.Attempts) != 1 || r.Candidate != "" || len(r.Delivery.Cycles) != 0) {
			t.Fatalf("stopped baseline: stage %q, reason %q, calls %d, candidate %q, cycles %d", r.LastStage, r.Reason, len(r.Attempts), r.Candidate, len(r.Delivery.Cycles))
		}
	}
}
