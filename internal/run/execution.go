package run

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"smith/internal/process"
)

type testRun struct {
	label             string
	production, added bool
}

// replayTests is supplemental. Even four complete runs cannot establish
// why a named test failed or authorize a change to the original suite.
func (r *Report) replayTests(ctx context.Context, b baseline, n int, hash, pkg string, names []string) (string, error) {
	views, err := captureViews(ctx, r.BaseCommit, hash)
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
		view := views.selectFiles(run.production, run.added)
		check := Check{ID: fmt.Sprintf("%d-%s", n, run.label), Attempt: n, Fingerprint: hash, Command: "go " + strings.Join(args, " "), Exit: -1}
		start := time.Now()
		events, err := view.execute(ctx, b, args, &check)
		check.Elapsed = time.Since(start)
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

func (v sourceView) execute(ctx context.Context, b baseline, args []string, c *Check) (testEvents, error) {
	root, err := os.MkdirTemp(b.dir, "replay-")
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.RemoveAll(root) }()
	dir, scratch := filepath.Join(root, "src"), filepath.Join(root, "scratch")
	if err := os.Mkdir(scratch, 0700); err != nil {
		return nil, err
	}
	if err := v.write(dir); err != nil {
		return nil, err
	}
	out, err := process.SandboxIn(ctx, dir, b.goRoot, scratch, "go", args...)
	c.Exit = 0
	if err != nil {
		var exit *exec.ExitError
		if !errors.As(err, &exit) {
			c.Exit = -1
			return nil, err
		}
		c.Exit = exit.ExitCode()
		c.Diagnostic = bounded(string(out) + string(exit.Stderr))
	}
	if !v.intact(dir) {
		return nil, fmt.Errorf("test changed source view")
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
