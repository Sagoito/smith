package orchestrator

import (
	"context"
	"fmt"

	"smith/internal/session"
)

const repo = session.Repository

// deliver returns a diagnostic only when a fresh implementation and review
// can still fit in both budgets. Reruns consume a cycle without an edit.
func (r *run) deliver(ctx context.Context, canRepair bool) (string, error) {
	if r.blockPolicy("") {
		return "", nil
	}
	if r.Delivery == nil {
		return "", fmt.Errorf("delivery is not authorized")
	}
	d := r.Delivery
	r.LastStage = "delivery"
	r.Outcome, r.Reason = "running", "waiting for delivery"
	if len(d.Cycles) >= 2 {
		return "", fmt.Errorf("two CI cycles consumed")
	}
	parent, previous := r.BaseCommit, ""
	if len(d.Cycles) == 1 {
		first := d.Cycles[0]
		if status, err := r.status(ctx, &first); err != nil || status != "failure" {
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
	return r.cycle(ctx, session.Cycle{Commit: sha, Attempt: 1, Result: "reserved"}, previous, canRepair)
}

func (r *run) cycle(ctx context.Context, next session.Cycle, previous string, canRepair bool) (string, error) {
	d := r.Delivery
	sha := next.Commit
	if next.Result == "reserved" {
		if err := r.verifyPublication(ctx, sha); err != nil {
			return "", err
		}
		if next.Attempt == 1 {
			if err := r.target(ctx); err != nil {
				return "", err
			}
		}
		d.Cycles = append(d.Cycles, next)
		if err := r.Save(); err != nil {
			return "", err
		}
		if next.Attempt == 1 {
			if err := r.push(ctx, d.Branch, sha, previous); err != nil {
				return "", err
			}
		} else {
			path := fmt.Sprintf("%s/actions/runs/%d/rerun", repositoryAPI, next.RunID)
			if err := r.api(ctx, "POST", path, nil, nil); err != nil {
				return "", err
			}
		}
		if _, err := r.draft(ctx, sha); err != nil {
			return "", err
		}
		// During repair the description belongs to its editors. Record
		// gaps before waiting for CI, while the write is still reserved.
		if previous != "" {
			if gap := r.gapNotice(sha); gap != "" {
				if err := r.verifyPublication(ctx, sha); err != nil {
					return "", err
				}
				if err := r.postEvidence(ctx, gap); err != nil {
					return "", err
				}
			}
		}
		c := &d.Cycles[len(d.Cycles)-1]
		c.Result = "pending"
		if err := r.Save(); err != nil {
			return "", err
		}
	}
	c := &d.Cycles[len(d.Cycles)-1]
	if err := r.wait(ctx, c); err != nil {
		return "", err
	}
	if c.Result == "success" {
		return "", r.ready(ctx, *c)
	}
	if gap := r.gapNotice(sha); gap != "" {
		return "", fmt.Errorf("required Verify workflow failed. %s", gap)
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
	if status, err := r.status(ctx, c); err != nil || status != "failure" {
		return "", fmt.Errorf("cannot reconfirm failed attempt")
	}
	return r.cycle(ctx, session.Cycle{Commit: sha, RunID: c.RunID, Attempt: 2, Result: "reserved"}, "", canRepair)
}
