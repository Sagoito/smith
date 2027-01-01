package orchestrator

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"smith/internal/sandbox"
	"smith/internal/session"
)

type testRun struct {
	label                string
	production, selected bool
}

var replayRuns = []testRun{
	{"original-base", false, false}, {"original-production", true, false},
	{"added-base", false, true}, {"added-candidate", true, true},
}

func (run testRun) command(pkg string, names []string) []string {
	args := []string{"test", "-json", "-count=1"}
	if !run.selected {
		return append(args, "./...")
	}
	if pkg != "." {
		pkg = "./" + pkg
	}
	return append(args, "-run", "^("+strings.Join(names, "|")+")$", pkg)
}

func (run testRun) check(attempt int, hash string, args []string) session.Check {
	return session.Check{ID: fmt.Sprintf("%d-%s", attempt, run.label), Attempt: attempt, Fingerprint: hash, Command: "go " + strings.Join(args, " "), Exit: -1}
}

// replayTests records an observed comparison. Independent review determines
// whether the named failure demonstrates the requested behavior.
func (r *run) replayTests(ctx context.Context, n int, hash, pkg string, changes testChanges) (string, error) {
	views, err := r.Sandbox.Capture(ctx, r.BaseCommit, hash)
	if err != nil {
		return "execution inconclusive: " + bounded(err.Error()), nil
	}
	var original, before, reversed testEvents
	names := changes.names()
	count := 0
	for _, run := range replayRuns {
		args := run.command(pkg, names)
		check := run.check(n, hash, args)
		if err := r.Record("intent", check); err != nil {
			return "", err
		}
		start := time.Now()
		events, err := run.execute(ctx, views, args, &check)
		check.Elapsed = time.Since(start)
		if err == nil {
			switch {
			case !run.selected && !run.production:
				err = events.original(check.Exit)
				original = events
			case !run.selected:
				reversed, err = originalChanges(original, events, changes.edited, check.Exit)
				if err == nil && len(reversed) > 0 {
					r.Regression.OriginalFailure = check.Diagnostic
				}
			case !run.production:
				err = events.selected(names, true, check.Exit)
				if err == nil {
					err = matchFailures(original, reversed, events, changes.edited)
				}
			default:
				err = events.selected(names, false, check.Exit)
				if err == nil {
					err = compareEvents(before, events, true)
				}
			}
		}
		if run.selected && events != nil {
			var details []string
			for key, outcome := range events {
				if key.name != "" {
					details = append(details, key.name+" "+outcome)
				}
			}
			slices.Sort(details)
			check.Diagnostic = bounded(redact(strings.Join(details, ", ") + "\n" + check.Diagnostic))
		}
		if err == nil && strings.HasPrefix(check.Diagnostic, "…") {
			err = fmt.Errorf("truncated replay evidence")
		}
		r.Checks = append(r.Checks, check)
		r.Regression.CheckIDs = append(r.Regression.CheckIDs, check.ID)
		if logErr := r.Record("output", check); logErr != nil {
			return "", logErr
		}
		if err != nil {
			return "execution inconclusive: " + run.label + ": " + bounded(redact(err.Error())), nil
		}
		if run.selected && !run.production {
			before = events
		}
		if !run.selected {
			count = events.count()
		}
	}
	r.Regression.Status = "compared"
	if len(reversed) > 0 {
		return fmt.Sprintf("Original expectation failed on production edits. The same case failed on base with the edited test and passed on candidate. Review both failures (%d original outcomes).", count), nil
	}
	return fmt.Sprintf("Original named outcomes unchanged (%d). Selected tests failed on base and passed on candidate. Inspect the base failure cause.", count), nil
}

func (run testRun) execute(ctx context.Context, views sandbox.Replay, args []string, c *session.Check) (testEvents, error) {
	result, err := views.Execute(ctx, run.production, run.selected, args)
	out := result.Stdout
	c.Exit = result.Exit
	if c.Exit != 0 {
		c.Diagnostic = bounded(redact(string(out) + string(result.Stderr)))
	}
	if err != nil {
		return nil, err
	}
	events, err := readEvents(out)
	if err != nil {
		return nil, err
	}
	if c.Exit != 0 {
		message := failureOutput(out, events, "")
		if message == "" {
			return nil, fmt.Errorf("no named failure message")
		}
		// An OS error can be the behavior under test. Preserve the named
		// message for review against the request and changed test.
		c.Diagnostic = message
	} else {
		c.Diagnostic = fmt.Sprintf("%d named outcomes", events.count())
	}
	return events, nil
}

// failureOutput prioritizes named failure messages over test runner framing
// and launcher warnings. It never interprets the cause of the failure.
func failureOutput(out []byte, events testEvents, fallback string) string {
	var messages strings.Builder
	for line := range bytes.Lines(out) {
		var e struct{ Package, Test, Action, Output, OutputType string }
		if json.Unmarshal(line, &e) != nil || e.Action != "output" || e.Test == "" || e.OutputType == "frame" || events[testKey{e.Package, e.Test}] != "fail" {
			continue
		}
		if msg := strings.TrimSpace(e.Output); msg != "" {
			fmt.Fprintf(&messages, "%s/%s: %s\n", e.Package, e.Test, msg)
		}
	}
	if messages.Len() == 0 {
		return fallback
	}
	return bounded(redact(strings.TrimSpace(messages.String())))
}
