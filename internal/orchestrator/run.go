package orchestrator

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"smith/agents"
	"smith/internal/runtime"
	"smith/internal/session"
)

const activeLimit = 30 * time.Minute

func (e Engine) Start(parent context.Context, input string, deliver bool) (*session.Report, error) {
	return e.startStory(parent, input, activeLimit, deliver)
}

func (e Engine) startStory(parent context.Context, input string, limit time.Duration, deliver bool) (*session.Report, error) {
	start := time.Now()
	var story Story
	var raw, issueURL string
	var target *session.Target
	isIssue := looksLikeURL.MatchString(strings.TrimSpace(input))
	if deliver || isIssue {
		var err error
		target, err = e.settings()
		if err != nil {
			return nil, err
		}
	}
	if isIssue {
		if issueID(input, target.Repository) == "" {
			urlHint := "use https://github.com/" + target.Repository + "/issues/NUMBER"
			return nil, fmt.Errorf("%w: %s", session.ErrInput, urlHint)
		}
		issueURL = input
	} else {
		data, err := session.ReadStory(input)
		if err != nil {
			if strings.HasPrefix(input, "github.com/") {
				settings, err := e.settings()
				if err != nil {
					return nil, err
				}
				return nil, fmt.Errorf("%w: use https://github.com/%s/issues/NUMBER", session.ErrInput, settings.Repository)
			}
			return nil, fmt.Errorf("%w: %w", session.ErrInput, err)
		}
		raw = string(data)
		story, err = parse(raw)
		if err != nil {
			return nil, fmt.Errorf("%w: %w", session.ErrInput, err)
		}
	}
	report, err := session.New(start, start.Add(limit))
	if err != nil {
		return nil, err
	}
	r := &run{Engine: e, Report: report}
	r.Target = target
	if deliver {
		r.Delivery = &session.Delivery{Branch: "codex/smith-" + r.ID}
	}
	r.Story, r.IssueURL = raw, issueURL
	r.Models = e.Defaults
	if err := r.Trigger(); err != nil {
		return nil, err
	}
	return r.advance(parent, start, story, "")
}

// advance charges one uninterrupted segment. Waiting for an answer happens
// outside the segment and cannot extend the remaining active budget.
func (r *run) advance(parent context.Context, start time.Time, story Story, answer string) (*session.Report, error) {
	watched, closeWatch, err := r.Watch(parent)
	if err != nil {
		return nil, err
	}
	defer closeWatch()
	ctx, cancel := context.WithDeadline(watched, r.Deadline)
	defer cancel()
	preflightStart := time.Now()
	fast, stop := context.WithTimeout(ctx, 10*time.Second)
	resuming := r.BaseCommit != ""
	err = r.preflight(fast, resuming)
	if err == nil && (r.Unattended || (r.IssueURL != "" && !resuming)) {
		story, err = r.intake(fast)
		if err != nil && r.IssueURL != "" {
			r.NextAction = "Check the issue URL, GitHub access and acceptance criteria, then start a new run."
		}
	}
	if fast.Err() == context.DeadlineExceeded && ctx.Err() == nil {
		err = fmt.Errorf("preflight: exceeded ten seconds, check runner and GitHub availability")
	}
	stop()
	if r.Preflight != nil {
		r.Preflight.Elapsed = time.Since(preflightStart)
	}
	if err != nil && answer != "" && ctx.Err() == nil {
		return nil, err
	}
	if err == nil {
		if answer != "" {
			if r.Progress.Pause != nil {
				// Validate the retained candidate before consuming this answer.
				r.answer = answer
				r.NextAction = ""
			} else {
				r.Progress = session.Progress{}
				r.accept(answer)
			}
		}
		err = r.prepare(ctx)
		if err == nil && r.Progress.Pause == nil {
			err = r.Save()
		}
		if err == nil {
			err = r.perform(ctx, story)
		}
	}
	r.ActiveElapsed += time.Since(start)
	// A persisted stage does not imply that this worker entered the candidate.
	if err != nil && (r.provisioned || r.Candidate == "" && r.LastStage == "assessment") {
		cleanup, stop := context.WithTimeout(context.Background(), 2*time.Second)
		if paths, _, e := r.Sandbox.Diff(cleanup); e == nil {
			r.ChangedPaths = paths
		}
		stop()
	}
	if restoreErr := r.Sandbox.Destroy(); restoreErr != nil {
		err = fmt.Errorf("restore source checkout: %w", restoreErr)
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
	if r.LastStage == "setup" && err != nil {
		r.Reason = err.Error()
		r.NextAction = "Check the approved toolchain, sandbox and prepared dependencies before starting a new run."
	}
	if r.LastStage == "baseline" && err != nil {
		r.Reason = err.Error()
		r.NextAction = "Inspect the base and runner, then start a new run after the baseline passes."
	}
	if r.Outcome == "needs_clarification" {
		r.Deadline = time.Time{}
	}
	if r.Exit() != 0 && r.NextAction == "" {
		r.NextAction = "Inspect the report and retained changes before trying again."
	}
	if err = r.Save(); err != nil {
		return nil, err
	}
	return r.Report, nil
}

func (r *run) preflight(ctx context.Context, resuming bool) error {
	r.Preflight = &session.Preflight{}
	cwd, branch, err := r.Sandbox.Checkout(ctx)
	if err != nil {
		return err
	}
	if resuming {
		if r.Workspace != cwd || r.Branch != branch {
			return fmt.Errorf("resume from the original checkout and branch")
		}
	} else {
		if r.Workspace != "" && r.Workspace != cwd {
			return fmt.Errorf("wrong worker checkout")
		}
		r.Workspace = cwd
		r.Branch = branch
		r.BaseCommit, err = r.Sandbox.Resolve(ctx, "HEAD")
		if err != nil {
			return err
		}
	}
	data, err := r.Sandbox.BaseConfig(ctx, r.BaseCommit)
	if err != nil {
		return err
	}
	if err := r.validateConfig(data, func(path string) ([]byte, error) {
		return r.Sandbox.Blob(ctx, r.BaseCommit+":"+path)
	}); err != nil {
		return err
	}
	if err := r.clean(ctx); err != nil {
		return err
	}
	r.Preflight.Commit = r.BaseCommit
	if err := r.Sandbox.Capacity(r.Dir()); err != nil {
		return fmt.Errorf("preflight: workspace capacity: %w", err)
	}
	if r.Delivery != nil || r.IssueURL != "" || r.Target != nil {
		initial := !resuming || r.Unattended && r.LastStage == "intake"
		if err := r.checkTarget(ctx, initial); err != nil {
			return err
		}
	}
	if r.Delivery != nil {
		return r.baseCI(ctx)
	}
	r.Preflight.CI = "local"
	return nil
}

func (r *run) prepare(ctx context.Context) error {
	stage := r.LastStage
	r.LastStage = "setup"
	// A stop must identify setup even if the worker has not yet returned.
	// Keep the previous checkpoint on recovery so delivery is never replayed.
	if stage == "intake" {
		if err := r.Save(); err != nil {
			return err
		}
	}
	if err := r.Record("intent", "prepare workspace at "+r.BaseCommit); err != nil {
		return err
	}
	if err := r.Sandbox.Prepare(ctx, r.Dir(), r.BaseCommit, r.setup); err != nil {
		return err
	}
	if err := r.clean(ctx); err != nil {
		return fmt.Errorf("setup: checkout changed, restart from the pinned base: %w", err)
	}
	r.LastStage = stage
	return r.Record("output", "workspace prepared at "+r.BaseCommit)
}

func (r *run) perform(ctx context.Context, s Story) error {
	probes, err := r.Sandbox.Probes(ctx, r.BaseCommit)
	if err != nil {
		return err
	}
	raw := r.resolvedStory()
	var res runtime.Result
	if saved := r.Progress.Assessment; saved != nil {
		res = *saved
		err = r.validatePlan(ctx, res)
	} else {
		res, err = r.call(ctx, "assessment", r.Models.Assess, "read-only", agents.Assess(raw, r.BaseCommit, probes...))
	}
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
	if status == "needs_clarification" && r.Unattended {
		r.review("assessment requires human scope decision: " + bounded(next))
		return nil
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
	if err := r.verifyBase(ctx); err != nil {
		return err
	}
	return r.implement(ctx, s, res.Verification)
}

func (r *run) clean(ctx context.Context) error {
	head, err := r.Sandbox.Resolve(ctx, "HEAD")
	if err != nil {
		return err
	}
	paths, _, err := r.Sandbox.Diff(ctx)
	if err != nil {
		return err
	}
	if len(paths) != 0 || head != r.BaseCommit {
		return fmt.Errorf("expected a clean, unchanged disposable checkout")
	}
	return nil
}

func (r *run) call(ctx context.Context, stage, model, mode, prompt string) (runtime.Result, error) {
	if err := ctx.Err(); err != nil {
		return runtime.Result{}, err
	}
	r.LastStage = stage
	a := session.Attempt{Stage: stage, Assignment: model, Outcome: "running", Ordinal: 1, Calls: 1}
	for _, old := range r.Attempts {
		if old.Stage == stage {
			a.Ordinal++
		}
	}
	r.Attempts = append(r.Attempts, a)
	if err := r.Record("intent", a); err != nil {
		return runtime.Result{}, err
	}
	if err := r.Save(); err != nil {
		return runtime.Result{}, err
	}
	start := time.Now()
	res, err := r.Runtime.RunStep(ctx, r.Dir(), stage, model, mode, prompt)
	if stage == "assessment" && err == nil {
		err = r.validatePlan(ctx, res)
	}
	if err != nil {
		res.Plan = nil
	}
	a.Elapsed = time.Since(start)
	a.Tokens = res.Tokens
	a.Outcome = "completed"
	if err != nil {
		a.Outcome = "failed"
	}
	r.Attempts[len(r.Attempts)-1] = a
	if err == nil {
		switch stage {
		case "assessment":
			r.Progress.Assessment = &res
		case "implementation":
			r.Progress.Implementation = &res
		case "review":
			r.Progress.Reviewer = &res
		}
	}
	if saveErr := r.Save(); saveErr != nil {
		return runtime.Result{}, saveErr
	}
	if logErr := r.Record("verdict", res); logErr != nil {
		return runtime.Result{}, logErr
	}
	return res, err
}
