package run

import (
	"context"
	"fmt"
	"io"
)

const repo = "Sagoito/smith"

type Delivery struct {
	Branch string
	Number int
	Cycles []Cycle
}
type Cycle struct {
	Commit  string
	RunID   int64
	Attempt int
	Result  string
}

func (d *Delivery) print(out io.Writer) {
	_, _ = fmt.Fprintf(out, "Delivery: %s (%d/2 CI cycles)\n", d.Branch, len(d.Cycles))
	if d.Number > 0 {
		_, _ = fmt.Fprintf(out, "PR: https://github.com/%s/pull/%d\n", repo, d.Number)
	}
	for _, c := range d.Cycles {
		_, _ = fmt.Fprintf(out, "CI: %s run %d attempt %d %s\n", c.Commit, c.RunID, c.Attempt, c.Result)
	}
}

// deliver returns a diagnostic only when a fresh implementation and review
// can still fit in both budgets. Reruns consume a cycle without an edit.
func (r *Report) deliver(ctx context.Context, canRepair bool) (string, error) {
	d := r.Delivery
	r.LastStage = "delivery"
	r.Outcome, r.Reason = "running", "waiting for delivery"
	if len(d.Cycles) >= 2 {
		return "", fmt.Errorf("two CI cycles consumed")
	}
	if err := r.target(ctx); err != nil {
		return "", err
	}
	parent, previous := r.BaseCommit, ""
	if len(d.Cycles) == 1 {
		first := d.Cycles[0]
		if status, err := d.status(ctx, &first); err != nil || status != "failure" {
			return "", fmt.Errorf("previous CI attempt changed during repair")
		}
		previous = first.Commit
		parent = previous
		if _, err := r.draft(ctx, previous); err != nil {
			return "", err
		}
	}
	sha, err := r.commit(ctx, parent)
	if err != nil {
		return "", err
	}
	next := Cycle{Commit: sha, Attempt: 1, Result: "reserved"}
	for {
		d.Cycles = append(d.Cycles, next)
		if err := r.save(); err != nil {
			return "", err
		}
		if next.Attempt == 1 {
			if err := r.push(ctx, originURL, d.Branch, sha, previous); err != nil {
				return "", err
			}
		} else {
			path := fmt.Sprintf("%s/actions/runs/%d/rerun", repositoryAPI, next.RunID)
			if err := api(ctx, "POST", path, nil, nil); err != nil {
				return "", err
			}
		}
		if _, err := r.draft(ctx, sha); err != nil {
			return "", err
		}
		c := &d.Cycles[len(d.Cycles)-1]
		c.Result = "pending"
		if err := r.save(); err != nil {
			return "", err
		}
		if err := r.wait(ctx, c); err != nil {
			return "", err
		}
		if c.Result == "success" {
			return "", r.ready(ctx, *c)
		}
		if len(d.Cycles) >= 2 {
			return "", fmt.Errorf("required Verify workflow failed after two CI cycles")
		}
		diagnostic, err := r.failure(ctx, *c)
		if err != nil {
			return "", err
		}
		if _, err := r.draft(ctx, sha); err != nil {
			return "", err
		}
		if diagnostic != "" {
			if !canRepair {
				return "", fmt.Errorf("CI repair would exceed three corrections")
			}
			return diagnostic, nil
		}
		if status, err := d.status(ctx, c); err != nil || status != "failure" {
			return "", fmt.Errorf("cannot reconfirm failed attempt")
		}
		next = Cycle{Commit: sha, RunID: c.RunID, Attempt: 2, Result: "reserved"}
	}
}
