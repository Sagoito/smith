package orchestrator

import (
	"context"
	"fmt"
	"strings"
	"time"

	"smith/internal/session"
)

// verifyBase runs after an actionable assessment and before provisioning a
// candidate. Its evidence cannot satisfy a candidate verification check.
func (r *run) verifyBase(ctx context.Context) error {
	command := r.baseline[0] // Validation requires exactly one make verify gate.
	c := &session.Check{ID: "baseline[1]", Command: strings.Join(command, " "), Fingerprint: r.BaseCommit, Exit: -1}
	if r.Progress.Iteration > 0 {
		if r.Baseline == nil || r.Baseline.Exit != 0 || r.Baseline.Fingerprint != c.Fingerprint || r.Baseline.ID != c.ID || r.Baseline.Command != c.Command {
			return fmt.Errorf("missing passing baseline for the pinned base, start a new run")
		}
		return nil
	}
	r.LastStage = "baseline"
	r.Baseline = c
	if err := r.Save(); err != nil {
		return err
	}
	if err := r.Record("intent", c); err != nil {
		return err
	}
	start := time.Now()
	args, err := r.Sandbox.VerifyArgs(ctx, r.BaseCommit)
	if err == nil {
		r.runBaseCommand(ctx, c, command[0], args)
	} else {
		c.Diagnostic = "verification inputs unavailable, check the runner"
	}
	c.Elapsed = time.Since(start)
	if err := r.Record("output", c); err != nil {
		return err
	}
	if c.Exit != 0 {
		return fmt.Errorf("%s %s: %s", c.ID, c.Command, c.Diagnostic)
	}
	return r.Save()
}

func (r *run) runBaseCommand(ctx context.Context, c *session.Check, name string, args []string) {
	result, err := r.Sandbox.ExecuteBase(ctx, name, args...)
	switch {
	case ctx.Err() != nil:
		c.Diagnostic = ctx.Err().Error()
	case err != nil:
		c.Diagnostic = "runner or sandbox failure, check the verification environment"
	case !r.Sandbox.Intact():
		c.Diagnostic = "trusted inputs changed, inspect the runner"
	case result.Exit == 126 || result.Exit == 127:
		c.Exit = result.Exit
		c.Diagnostic = "command unavailable, check the sandbox toolchain and executable permissions"
	case result.Exit != 0:
		c.Exit = result.Exit
		c.Diagnostic = infrastructureFailure(string(result.Stdout) + string(result.Stderr))
		if c.Diagnostic == "" {
			c.Diagnostic = fmt.Sprintf("base check exited %d, reproduce make verify on the pinned base", result.Exit)
		}
	default:
		if err := r.clean(ctx); err != nil {
			c.Diagnostic = "checkout changed during baseline, restore the pinned revision"
		} else {
			c.Exit = 0
		}
	}
}
