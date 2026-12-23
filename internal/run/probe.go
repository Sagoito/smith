package run

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"smith/internal/process"
)

const probeMismatch = 10

const probeDir = "testdata/smith/"

var probeFile = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,63}\.py$`)

// probeNames offers regular files from the original tree only. In particular,
// a worker cannot introduce a check by adding an untracked file or a symlink.
func probeNames(ctx context.Context, base string) ([]string, error) {
	out, err := git(ctx, "ls-tree", "-z", base, "--", probeDir)
	if err != nil {
		return nil, err
	}
	var names []string
	for entry := range strings.SplitSeq(out, "\x00") {
		meta, path, ok := strings.Cut(entry, "\t")
		if !ok || (!strings.HasPrefix(meta, "100644 blob ") && !strings.HasPrefix(meta, "100755 blob ")) {
			continue
		}
		name, ok := strings.CutPrefix(path, probeDir)
		if ok && probeFile.MatchString(name) {
			names = append(names, name)
		}
	}
	return names, nil
}

// probe runs the same base-owned program before editing and after each
// implementation. A passing supplemental observation cannot approve a story.
func (r *Report) probe(ctx context.Context, b baseline, scratch string, attempt int, hash string) error {
	if b.probe == "" {
		return nil
	}
	source, err := process.Exec(ctx, "", "git", "cat-file", "blob", r.BaseCommit+":"+probeDir+b.probe)
	if err != nil {
		return fmt.Errorf("load base probe: %w", err)
	}
	bin := filepath.Join(scratch, "probe-target")
	build, err := r.check(ctx, b.goRoot, scratch, attempt, hash, "probe-build", "go", "build", "-o", bin, ".")
	if err != nil {
		return err
	}
	if build.Exit != 0 {
		if attempt == 0 {
			return fmt.Errorf("cannot build base for %s", b.probe)
		}
		return checkFailure("probe build", build.Diagnostic)
	}
	// Keep the script outside the build's writable scratch space.
	dir, err := os.MkdirTemp(b.dir, "probe-")
	if err != nil {
		return err
	}
	script := filepath.Join(dir, b.probe)
	if err := os.WriteFile(script, source, 0600); err != nil {
		return err
	}
	c, err := r.check(ctx, b.goRoot, scratch, attempt, hash, "probe", "python3", "-I", script, bin)
	if err != nil {
		return err
	}
	switch c.Exit {
	case 0:
		if attempt == 0 {
			return fmt.Errorf("base already passes %s, confirm the intended change", b.probe)
		}
		return nil
	case probeMismatch:
		if strings.TrimSpace(c.Diagnostic) != "" {
			if attempt == 0 {
				return nil
			}
			return defect{b.probe + " failed: " + private.ReplaceAllString(c.Diagnostic, "[redacted]")}
		}
	}
	return fmt.Errorf("probe %s could not establish behavior (exit %d), inspect %s", b.probe, c.Exit, c.ID)
}

// probeObservations accepts a complete record only for this base and attempt.
// A legacy diagnostic or an ambiguous record has no authority over readiness.
func (r *Report) probeObservations(attempt int, hash string) map[string]string {
	var base, current *Check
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
