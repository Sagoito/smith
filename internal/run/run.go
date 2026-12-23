package run

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"time"

	"smith/agents"
	"smith/internal/codex"
)

const activeLimit = 30 * time.Minute

func Start(parent context.Context, file string, deliver bool) (*Report, error) {
	return startStory(parent, file, activeLimit, deliver)
}

func startStory(parent context.Context, file string, limit time.Duration, deliver bool) (*Report, error) {
	start := time.Now()
	raw, err := os.ReadFile(file)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInput, err)
	}
	story, err := parse(string(raw))
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInput, err)
	}
	r, err := newReport(start, start.Add(limit))
	if err != nil {
		return nil, err
	}
	if deliver {
		r.Delivery = &Delivery{Branch: "codex/smith-" + r.ID}
	}
	r.Story = string(raw)
	r.Models = codex.Defaults()
	return r.advance(parent, start, story, "")
}

// advance charges one uninterrupted segment. Waiting for an answer happens
// outside the segment and cannot extend the remaining active budget.
func (r *Report) advance(parent context.Context, start time.Time, story Story, answer string) (*Report, error) {
	ctx, cancel := context.WithDeadline(parent, r.Deadline)
	defer cancel()
	err := r.preflight(ctx, answer != "")
	if err != nil && answer != "" && ctx.Err() == nil {
		return nil, err
	}
	if err == nil {
		if answer != "" {
			r.Clarifications[len(r.Clarifications)-1].Answer = answer
			r.Outcome = "running"
			r.Reason = ""
			r.NextAction = ""
		}
		err = r.perform(ctx, story)
	}
	r.ActiveElapsed += time.Since(start)
	if err != nil && r.LastStage != "intake" {
		cleanup, stop := context.WithTimeout(context.Background(), 2*time.Second)
		if paths, _, e := changes(cleanup); e == nil {
			r.ChangedPaths = paths
		}
		stop()
	}
	if r.Candidate != "" {
		if restoreErr := os.Chdir(r.Workspace); restoreErr != nil {
			err = fmt.Errorf("restore source checkout: %w", restoreErr)
		}
	}
	if ctx.Err() != nil {
		r.NextAction = ""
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
	if r.Outcome == "needs_clarification" {
		r.Deadline = time.Time{}
	}
	if r.Exit() != 0 && r.NextAction == "" {
		r.NextAction = "Inspect the report and retained changes before trying again."
	}
	if err = r.save(); err != nil {
		return nil, err
	}
	return r, nil
}
func (r *Report) Exit() int {
	switch r.Outcome {
	case "completed":
		return 0
	case "needs_clarification":
		return 3
	case "declined":
		return 4
	case "timed_out":
		return 124
	case "interrupted":
		return 130
	default:
		return 1
	}
}
func (r *Report) Print(out io.Writer) {
	_, _ = fmt.Fprintf(out, "%s %s: %s\n", r.ID, r.Outcome, r.Reason)
	if r.Candidate != "" {
		_, _ = fmt.Fprintln(out, "Candidate:", r.Candidate)
	}
	if d := r.Delivery; d != nil {
		d.print(out)
	}
	if r.Review != nil {
		_, _ = fmt.Fprintf(out, "Review: %s (%s)\n", r.Review.Decision, r.Review.Reason)
	}
	if r.NextAction != "" {
		_, _ = fmt.Fprintln(out, r.NextAction)
	}
	_, _ = fmt.Fprintf(out, "Cost: unavailable\nReport: %s\n", r.path())
}
func (r *Report) preflight(ctx context.Context, resuming bool) error {
	for _, tool := range []string{"git", "go", "make", "codex"} {
		if _, err := exec.LookPath(tool); err != nil {
			return err
		}
	}
	prefix, err := git(ctx, "rev-parse", "--show-prefix")
	if err != nil || prefix != "" {
		return fmt.Errorf("run from a Git root")
	}
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	cwd, err = filepath.EvalSymlinks(cwd)
	if err != nil {
		return err
	}
	branch, err := git(ctx, "rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		return err
	}
	if resuming {
		if r.Workspace != cwd || r.Branch != branch {
			return fmt.Errorf("resume from the original checkout and branch")
		}
	} else {
		r.Workspace = cwd
		r.Branch = branch
		r.BaseCommit, err = git(ctx, "rev-parse", "--verify", "HEAD")
		if err != nil {
			return err
		}
	}
	return r.clean(ctx)
}

func (r *Report) perform(ctx context.Context, s Story) error {
	probes, err := probeNames(ctx, r.BaseCommit)
	if err != nil {
		return err
	}
	raw := r.resolvedStory()
	res, err := r.call(ctx, "assessment", r.Models.Assess, "read-only", agents.Assess(raw, probes...))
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
	if status == "needs_clarification" {
		return r.pause(next, res.Reason)
	}
	if status != "" {
		r.Outcome = status
		r.Reason = res.Reason
		r.NextAction = next
		return nil
	}
	if res.Verification != "" && !slices.Contains(probes, res.Verification) {
		return fmt.Errorf("assessment selected an unavailable behavior check")
	}
	return r.implement(ctx, s, raw, res.Verification)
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
	res, err := codex.Invoke(ctx, r.dir, stage, model, mode, prompt)
	a.Elapsed = time.Since(start)
	a.Tokens = res.Tokens
	a.Outcome = "completed"
	if err != nil {
		a.Outcome = "failed"
	}
	r.Attempts[len(r.Attempts)-1] = a
	return res, err
}
