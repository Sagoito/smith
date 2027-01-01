package orchestrator

import (
	"context"
	"encoding/json"
	"fmt"
	"path"
	"strings"

	"smith/internal/session"
)

const probeMismatch = 10

const probeDir = "testdata/smith/"

// probe runs the same base-owned program before editing and after each
// implementation. A passing supplemental observation cannot approve a story.
func (r *run) probe(ctx context.Context, scratch string, attempt int, hash string) error {
	if r.probeName == "" {
		return nil
	}
	source, err := r.Sandbox.Blob(ctx, r.BaseCommit+":"+probeDir+r.probeName)
	if err != nil {
		return fmt.Errorf("load base probe: %w", err)
	}
	bin := path.Join(scratch, "probe-target")
	build, err := r.check(ctx, scratch, attempt, hash, "probe-build", "go", "build", "-o", bin, ".")
	if err != nil {
		return err
	}
	if build.Exit != 0 {
		if attempt == 0 {
			return fmt.Errorf("cannot build base for %s with %s, inspect the pinned base and build tools", r.probeName, build.Command)
		}
		return checkFailure(build.Command, build.Diagnostic)
	}
	// Keep the script outside the build's writable scratch space.
	script, err := r.Sandbox.WriteProbe(r.probeName, source)
	if err != nil {
		return err
	}
	c, err := r.check(ctx, scratch, attempt, hash, "probe", "python3", "-I", script, bin)
	if err != nil {
		return err
	}
	switch c.Exit {
	case 0:
		if attempt == 0 {
			return fmt.Errorf("base already passes %s, confirm the intended change", r.probeName)
		}
		return nil
	case probeMismatch:
		if strings.TrimSpace(c.Diagnostic) != "" {
			if attempt == 0 {
				return nil
			}
			return checkFailure(c.Command, c.Diagnostic)
		}
	}
	return fmt.Errorf("probe %s could not establish behavior (exit %d), inspect %s", r.probeName, c.Exit, c.ID)
}

// probeObservations accepts a complete record only for this base and attempt.
// A legacy diagnostic or an ambiguous record has no authority over readiness.
func (r *run) probeObservations(attempt int, hash string) map[string]string {
	var base, current *session.Check
	id := fmt.Sprintf("%d-probe", attempt)
	for i := range r.Checks {
		c := &r.Checks[i]
		switch c.ID {
		case "0-probe":
			if base != nil {
				return nil
			}
			base = c
		case id:
			if current != nil {
				return nil
			}
			current = c
		}
	}
	if base == nil || base.Attempt != 0 || base.Fingerprint != r.BaseCommit ||
		base.Exit != probeMismatch || strings.TrimSpace(base.Diagnostic) == "" ||
		current == nil || current.Attempt != attempt || current.Exit != 0 || current.Fingerprint != hash {
		return nil
	}
	var records []json.RawMessage
	if json.Unmarshal([]byte(current.Diagnostic), &records) != nil || len(records) < 2 || string(records[0]) != `"smith_v1"` {
		return nil
	}
	out := make(map[string]string)
	for _, record := range records[1:] {
		var pair []string
		if json.Unmarshal(record, &pair) != nil || len(pair) != 2 ||
			strings.TrimSpace(pair[0]) == "" || strings.TrimSpace(pair[1]) == "" || out[pair[0]] != "" {
			return nil
		}
		out[pair[0]] = pair[1]
	}
	return out
}
