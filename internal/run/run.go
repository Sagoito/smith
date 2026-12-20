package run

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"smith/internal/codex"
	"time"
)

func Run(parent context.Context, file string, out, stderr io.Writer) int {
	return execute(parent, file, out, stderr, 30*time.Minute)
}
func execute(parent context.Context, file string, out, stderr io.Writer, limit time.Duration) int {
	start := time.Now()
	deadline := start.Add(limit)
	ctx, cancel := context.WithDeadline(parent, deadline)
	defer cancel()
	raw, err := os.ReadFile(file)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, err)
		return 2
	}
	story, err := parse(string(raw))
	if err != nil {
		_, _ = fmt.Fprintln(stderr, err)
		return 2
	}
	r, err := newReport(start, deadline)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, err)
		return 1
	}
	err = r.perform(ctx, story, string(raw))
	if err != nil && r.LastStage != "intake" {
		cleanup, stop := context.WithTimeout(context.Background(), 2*time.Second)
		if paths, _, e := changes(cleanup); e == nil {
			r.ChangedPaths = paths
		}
		stop()
	}
	switch {
	case ctx.Err() == context.DeadlineExceeded:
		r.Outcome = "timed_out"
		r.Reason = "active deadline reached"
	case ctx.Err() != nil:
		r.Outcome = "interrupted"
		r.Reason = "interrupted"
	case err != nil:
		r.Outcome = "failed"
		r.Reason = err.Error()
	}
	code, ok := map[string]int{"completed": 0, "needs_clarification": 3, "declined": 4, "timed_out": 124, "interrupted": 130}[r.Outcome]
	if !ok {
		code = 1
	}
	if code != 0 && r.NextAction == "" {
		r.NextAction = "Inspect the report and retained changes before trying again."
	}
	if err = r.save(); err != nil {
		_, _ = fmt.Fprintln(stderr, err)
		return 1
	}
	_, _ = fmt.Fprintf(out, "%s %s: %s\n", r.ID, r.Outcome, r.Reason)
	if r.NextAction != "" {
		_, _ = fmt.Fprintln(out, r.NextAction)
	}
	_, _ = fmt.Fprintf(out, "Cost: unavailable\nReport: %s\n", r.path())
	return code
}
func (r *Report) perform(ctx context.Context, s Story, raw string) error {
	for _, tool := range []string{"git", "go", "make", "codex"} {
		if _, err := exec.LookPath(tool); err != nil {
			return err
		}
	}
	prefix, err := git(ctx, "rev-parse", "--show-prefix")
	if err != nil || prefix != "" {
		return fmt.Errorf("run from a Git root")
	}
	r.BaseCommit, err = git(ctx, "rev-parse", "--verify", "HEAD")
	if err != nil {
		return err
	}
	if err = r.clean(ctx); err != nil {
		return err
	}
	models := codex.Defaults()
	res, err := r.call(ctx, "assessment", models.Assess, "read-only", assessment+raw)
	if err != nil {
		return err
	}
	if err = r.clean(ctx); err != nil {
		return err
	}
	status, next, err := decision(res)
	if err != nil {
		return err
	}
	if status != "" {
		r.Outcome = status
		r.Reason = res.Reason
		r.NextAction = next
		return nil
	}
	return r.implement(ctx, s, raw, models.Implement)
}
func (r *Report) clean(ctx context.Context) error {
	head, err := git(ctx, "rev-parse", "HEAD")
	if err != nil {
		return err
	}
	paths, _, err := changes(ctx)
	if err != nil {
		return err
	}
	if len(paths) != 0 || head != r.BaseCommit {
		return fmt.Errorf("expected a clean, unchanged disposable checkout")
	}
	return nil
}
func (r *Report) call(ctx context.Context, stage, model, mode, prompt string) (codex.Result, error) {
	r.LastStage = stage
	a := Attempt{Stage: stage, Assignment: model, Outcome: "running", Ordinal: 1, Calls: 1}
	for _, old := range r.Attempts {
		if old.Stage == stage {
			a.Ordinal++
		}
	}
	r.Attempts = append(r.Attempts, a)
	if err := r.save(); err != nil {
		return codex.Result{}, err
	}
	start := time.Now()
	res, err := codex.Invoke(ctx, r.dir, model, mode, prompt)
	a.Elapsed = time.Since(start)
	a.Tokens = res.Tokens
	a.Outcome = "completed"
	if err != nil {
		a.Outcome = "failed"
	}
	r.Attempts[len(r.Attempts)-1] = a
	return res, err
}
