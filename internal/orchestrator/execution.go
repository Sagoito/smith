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
	label             string
	production, added bool
}

// replayTests is supplemental. Even four complete runs cannot establish
// why a named test failed or authorize a change to the original suite.
func (r *run) replayTests(ctx context.Context, n int, hash, pkg string, names []string) (string, error) {
	views, err := r.Sandbox.Capture(ctx, r.BaseCommit, hash)
	if err != nil {
		return "", err
	}
	var before testEvents
	count := 0
	for _, run := range []testRun{
		{"original-base", false, false}, {"original-production", true, false},
		{"added-base", false, true}, {"added-candidate", true, true},
	} {
		args := []string{"test", "-json", "-count=1"}
		if run.added {
			target := "."
			if pkg != "." {
				target = "./" + pkg
			}
			args = append(args, "-run", "^("+strings.Join(names, "|")+")$", target)
		} else {
			args = append(args, "./...")
		}

		check := session.Check{ID: fmt.Sprintf("%d-%s", n, run.label), Attempt: n, Fingerprint: hash, Command: "go " + strings.Join(args, " "), Exit: -1}
		if err := r.Record("intent", check); err != nil {
			return "", err
		}
		start := time.Now()
		events, err := run.execute(ctx, views, args, &check)
		check.Elapsed = time.Since(start)
		if logErr := r.Record("output", check); logErr != nil {
			return "", logErr
		}
		if err == nil {
			if run.added {
				err = events.added(names, !run.production, check.Exit)
			} else {
				err = events.original(check.Exit)
			}
		}
		if err == nil && run.production {
			err = compareEvents(before, events, run.added)
		}
		if run.added && events != nil {
			var details []string
			for key, outcome := range events {
				if key.name != "" {
					details = append(details, key.name+" "+outcome)
				}
			}
			slices.Sort(details)
			check.Diagnostic = bounded(strings.Join(details, ", ") + "\n" + check.Diagnostic)
		}
		r.Checks = append(r.Checks, check)
		if err != nil {
			return "", fmt.Errorf("%s: %w", run.label, err)
		}
		if !run.production {
			before = events
		}
		if !run.added {
			count = events.count()
		}
	}
	return fmt.Sprintf("Original named outcomes unchanged (%d). Added tests failed on base and passed on candidate. Inspect the base failure cause.", count), nil
}

func (run testRun) execute(ctx context.Context, views sandbox.Replay, args []string, c *session.Check) (testEvents, error) {
	result, err := views.Execute(ctx, run.production, run.added, args)
	out := result.Stdout
	c.Exit = result.Exit
	if c.Exit != 0 {
		c.Diagnostic = bounded(string(out) + string(result.Stderr))
	}
	if err != nil {
		return nil, err
	}
	events, err := readEvents(out)
	if err != nil {
		return nil, err
	}
	if c.Exit != 0 {
		c.Diagnostic = failureOutput(out, events, c.Diagnostic)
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
	return bounded(strings.TrimSpace(messages.String()))
}
