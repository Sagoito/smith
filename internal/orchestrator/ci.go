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

// status returns an empty result while the requested attempt is pending.
// A manual rerun or a second matching workflow invalidates our evidence.
func (r *run) status(ctx context.Context, c *session.Cycle) (string, error) {
	d := r.Delivery
	path := repositoryAPI + "/actions/workflows/verify.yml/runs?event=pull_request&head_sha=" + c.Commit + "&branch=" + d.Branch
	var list struct {
		Runs []workflowRun `json:"workflow_runs"`
	}
	if err := r.api(ctx, "GET", path, nil, &list); err != nil {
		return "", err
	}
	if len(list.Runs) == 0 {
		return "", nil
	}
	w := list.Runs[0]
	if len(list.Runs) != 1 || w.Event != "pull_request" || w.Head != c.Commit || w.Branch != d.Branch ||
		w.ID <= 0 || (c.RunID != 0 && c.RunID != w.ID) || w.Attempt < 1 || w.Attempt > c.Attempt {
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
		var result struct {
			Jobs []struct{ Name, Conclusion string }
		}
		path := fmt.Sprintf("%s/actions/runs/%d/attempts/%d/jobs", repositoryAPI, c.RunID, c.Attempt)
		if err := r.api(ctx, "GET", path, nil, &result); err != nil {
			return "", err
		}
		required := []string{"quality", "tests", "security", "build-linux", "build-macos", "acceptance", "verify"}
		for _, name := range required {
			count := 0
			for _, job := range result.Jobs {
				if job.Name == name {
					if job.Conclusion != "success" {
						return "", fmt.Errorf("unsuccessful %s job", name)
					}
					count++
				}
			}
			if count != 1 {
				return "", fmt.Errorf("expected one successful %s job", name)
			}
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
	var diagnostic string
	for line := range strings.Lines(log) {
		if strings.Contains(line, "permission denied") || strings.Contains(line, "authentication failed") {
			return "", fmt.Errorf("CI requires credentials or permissions")
		}
		if strings.Contains(line, "TLS handshake timeout") || strings.Contains(line, "connection reset by peer") {
			transient = true
		}
		if i := strings.LastIndexByte(line, '\t'); i >= 0 {
			line = line[i+1:]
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
			diagnostic = bounded(private.ReplaceAllString(line, "[redacted]"))
		}
	}
	if transient && diagnostic == "" {
		return "", nil
	}
	if diagnostic != "" && !transient {
		return diagnostic, nil
	}
	return "", fmt.Errorf("CI failure cannot be attributed safely, inspect Verify")
}

func (r *run) failure(ctx context.Context, c session.Cycle) (string, error) {
	if err := r.Record("intent", "read failed Verify steps"); err != nil {
		return "", err
	}
	data, err := r.Host.GitHub(ctx, "", "run", "view", strconv.FormatInt(c.RunID, 10), "--repo", "github.com/"+repo, "--attempt", strconv.Itoa(c.Attempt), "--log-failed")
	if err != nil {
		return "", fmt.Errorf("cannot read failed Verify steps: %w", err)
	}
	if err := r.Record("output", bounded(private.ReplaceAllString(string(data), "[redacted]"))); err != nil {
		return "", err
	}
	return classify(string(data), r.ChangedPaths)
}
