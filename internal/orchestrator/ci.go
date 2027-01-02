package orchestrator

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"smith/internal/session"
)

type workflowRun struct {
	ID                        int64
	Attempt                   int    `json:"run_attempt"`
	Head                      string `json:"head_sha"`
	Branch                    string `json:"head_branch"`
	Event, Status, Conclusion string
}

// A base lookup is evidence about the pinned main commit. It never
// reserves a delivery cycle or triggers a rerun.
func (r *run) baseCI(ctx context.Context) error {
	w, err := r.workflow(ctx, "push", r.BaseCommit, "main")
	if err != nil {
		return fmt.Errorf("preflight: cannot establish Verify for the pinned base: %w", err)
	}
	if w.ID == 0 || w.Status != "completed" {
		return fmt.Errorf("preflight: wait for Verify on the pinned base %s", r.BaseCommit)
	}
	if w.Conclusion != "success" {
		return fmt.Errorf("preflight: Verify %s on the pinned base, inspect run %d", w.Conclusion, w.ID)
	}
	if err := r.verifyJobs(ctx, w.ID, w.Attempt); err != nil {
		return fmt.Errorf("preflight: check Verify jobs for the pinned base: %w", err)
	}
	r.Preflight.CI = "success"
	r.Preflight.RunID = w.ID
	r.Preflight.Attempt = w.Attempt
	return nil
}

func (r *run) workflow(ctx context.Context, event, head, branch string) (workflowRun, error) {
	path := r.repositoryAPI() + "/actions/workflows/verify.yml/runs?event=" + event + "&head_sha=" + head + "&branch=" + branch
	var list struct {
		Runs []workflowRun `json:"workflow_runs"`
	}
	if err := r.api(ctx, "GET", path, nil, &list); err != nil {
		return workflowRun{}, err
	}
	if len(list.Runs) == 0 {
		return workflowRun{}, nil
	}
	w := list.Runs[0]
	if len(list.Runs) != 1 || w.Event != event || w.Head != head || w.Branch != branch || w.ID <= 0 || w.Attempt < 1 {
		return workflowRun{}, fmt.Errorf("unexpected Verify run or attempt")
	}
	return w, nil
}

func (r *run) verifyJobs(ctx context.Context, id int64, attempt int) error {
	var result struct {
		Jobs []struct{ Name, Conclusion string }
	}
	path := fmt.Sprintf("%s/actions/runs/%d/attempts/%d/jobs", r.repositoryAPI(), id, attempt)
	if err := r.api(ctx, "GET", path, nil, &result); err != nil {
		return err
	}
	required := []string{"quality", "tests", "security", "build-linux", "build-macos", "acceptance", "verify"}
	for _, name := range required {
		count := 0
		for _, job := range result.Jobs {
			if job.Name == name {
				if job.Conclusion != "success" {
					return fmt.Errorf("unsuccessful %s job", name)
				}
				count++
			}
		}
		if count != 1 {
			return fmt.Errorf("expected one successful %s job", name)
		}
	}
	return nil
}

// status returns an empty result while the requested attempt is pending.
// A manual rerun or a second matching workflow invalidates our evidence.
func (r *run) status(ctx context.Context, c *session.Cycle) (string, error) {
	w, err := r.workflow(ctx, "pull_request", c.Commit, r.Delivery.Branch)
	if err != nil || w.ID == 0 {
		return "", err
	}
	if (c.RunID != 0 && c.RunID != w.ID) || w.Attempt > c.Attempt {
		return "", fmt.Errorf("unexpected Verify run or attempt")
	}
	if w.Attempt < c.Attempt {
		return "", nil
	}
	c.RunID = w.ID
	if w.Status != "completed" {
		c.Result = "running"
		return "", nil
	}
	switch w.Conclusion {
	case "failure":
		return "failure", nil
	case "success":
		if err := r.verifyJobs(ctx, c.RunID, c.Attempt); err != nil {
			return "", err
		}
		return "success", nil
	default:
		return "", fmt.Errorf("required Verify workflow did not pass, inspect the workflow")
	}
}

func (r *run) wait(ctx context.Context, c *session.Cycle) error {
	discovery := time.Now().Add(2 * time.Minute)
	for {
		before := c.RunID
		result, err := r.status(ctx, c)
		if err != nil {
			return err
		}
		if result != "" {
			c.Result = result
			return r.Save()
		}
		if before != c.RunID {
			if err := r.Save(); err != nil {
				return err
			}
		}
		if (c.RunID == 0 || c.Attempt > 1 && c.Result == "pending") && time.Now().After(discovery) {
			return fmt.Errorf("missing Verify run, check draft PR triggers")
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(10 * time.Second):
		}
	}
}

var locationPattern = regexp.MustCompile(`^([^:\s]+):[0-9]+(:[0-9]+)?: .+`)

// classify only recognizes narrow, actionable failures. Ignore job labels
// and timestamps prepended by gh. Never forward the full log to a model.
func classify(log string, paths []string) (string, error) {
	transient := false
	var failure string
	for line := range strings.Lines(log) {
		var command string
		if strings.Contains(line, "permission denied") || strings.Contains(line, "authentication failed") {
			return "", fmt.Errorf("CI requires credentials or permissions")
		}
		if strings.Contains(line, "TLS handshake timeout") || strings.Contains(line, "connection reset by peer") {
			transient = true
		} else if cause := infrastructureFailure(line); cause != "" {
			return "", fmt.Errorf("CI: %s", cause)
		}
		line = redact(line)
		_, fields, _ := strings.Cut(line, "\t")
		if step, output, ok := strings.Cut(fields, "\t"); ok {
			step = strings.TrimPrefix(step, "Run ")
			switch step {
			case "make verify", "make test", "make tests", "make acceptance", "make quality", "make security", "make build-linux", "make build-macos", "make snapshot":
				command = step + " failed: "
				line = output
			}
		}
		if stamp, rest, ok := strings.Cut(line, " "); ok {
			if _, err := time.Parse(time.RFC3339Nano, stamp); err == nil {
				line = rest
			}
		}
		line = strings.TrimPrefix(strings.TrimSpace(line), "./")
		if m := locationPattern.FindStringSubmatch(line); m != nil {
			if !slices.Contains(paths, m[1]) {
				return "", fmt.Errorf("CI diagnostic outside changed files, inspect Verify")
			}
			failure = command + diagnostic(line)
		}
	}
	if transient && failure == "" {
		return "", nil
	}
	if failure != "" && !transient {
		return failure, nil
	}
	return "", fmt.Errorf("CI failure cannot be attributed safely, inspect Verify")
}

func (r *run) failure(ctx context.Context, c session.Cycle) (string, error) {
	if err := r.Record("intent", "read failed Verify steps"); err != nil {
		return "", err
	}
	data, err := r.Host.GitHub(ctx, "", "run", "view", strconv.FormatInt(c.RunID, 10), "--repo", "github.com/"+r.Target.Repository, "--attempt", strconv.Itoa(c.Attempt), "--log-failed")
	if err != nil {
		return "", fmt.Errorf("cannot read failed Verify steps")
	}
	failure, err := classify(string(data), r.ChangedPaths)
	if failure != "" {
		failure = fmt.Sprintf("Verify run %d attempt %d: %s", c.RunID, c.Attempt, failure)
	}
	if logErr := r.Record("output", failure); logErr != nil {
		return "", logErr
	}
	return failure, err
}
