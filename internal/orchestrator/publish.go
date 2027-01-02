package orchestrator

import (
	"context"
	"fmt"
	"path"
	"slices"
	"strings"
)

// commit rebuilds the complete candidate from the original base even for a
// repair. Only the parent advances. Neither worktree's real index is written.
func (r *run) commit(ctx context.Context, parent string) (string, error) {
	tree, err := r.publicationTree(ctx)
	if err != nil {
		return "", err
	}
	old, err := r.Sandbox.Resolve(ctx, parent+"^{tree}")
	if err != nil || old == tree {
		return "", fmt.Errorf("no new verified tree to publish")
	}
	if err := r.Record("intent", "commit "+tree); err != nil {
		return "", err
	}
	return r.Sandbox.Commit(ctx, tree, parent, r.ID)
}

func (r *run) publicationTree(ctx context.Context) (string, error) {
	if r.Review == nil {
		return "", fmt.Errorf("missing independent review")
	}
	paths, hash, err := r.Sandbox.Diff(ctx)
	if err != nil || hash != r.Review.Fingerprint || !slices.Equal(paths, r.ChangedPaths) || !r.Sandbox.Intact() {
		return "", fmt.Errorf("candidate or verification inputs changed before publication")
	}
	head, err := r.Sandbox.Resolve(ctx, "HEAD")
	if err != nil || head != r.BaseCommit {
		return "", fmt.Errorf("publication base changed")
	}
	if _, err := r.publication(r.Progress.Iteration, hash); err != nil {
		return "", err
	}
	tree, err := r.Sandbox.Tree(ctx, r.Dir(), r.BaseCommit, r.Review.Fingerprint)
	if err != nil {
		return "", err
	}
	// Check the actual Git blobs. A worktree can contain ignored files that
	// are absent from this tree even when another criterion changed a tracked file.
	for _, e := range r.Evidence {
		if e.Kind != "file" {
			continue
		}
		data, err := r.Sandbox.Blob(ctx, tree+":"+e.Reference)
		if err != nil || e.After <= e.Before || strings.Count(string(data), e.Expected) != e.After {
			return "", fmt.Errorf("%s does not match the publication tree", e.CriterionID)
		}
	}
	return tree, nil
}

func (r *run) verifyPublication(ctx context.Context, sha string) error {
	tree, err := r.publicationTree(ctx)
	if err != nil {
		return err
	}
	published, err := r.Sandbox.Resolve(ctx, sha+"^{tree}")
	if err != nil || tree != published {
		return fmt.Errorf("published revision differs from the checked tree")
	}
	return nil
}

// push uses a compare-and-swap lease. A repair must also fast-forward.
func (r *run) push(ctx context.Context, branch, sha, previous string) error {
	parent := r.BaseCommit
	if previous != "" {
		parent = previous
	}
	if got, err := r.Sandbox.Resolve(ctx, sha+"^"); err != nil || got != parent {
		return fmt.Errorf("unexpected publication parent")
	}
	if err := r.target(ctx); err != nil {
		return err
	}
	ref := "refs/heads/" + branch
	if err := r.Record("intent", "push "+ref+" "+sha); err != nil {
		return err
	}
	err := r.Host.Push(ctx, r.Target.Repository, path.Join(r.Dir(), "push-index"), ref, sha, previous)
	if err != nil {
		return fmt.Errorf("push failed, check Git authentication and branch ownership")
	}
	return nil
}
