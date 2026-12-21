package run

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"smith/internal/process"
)

// commit rebuilds the complete candidate from the original base even for a
// repair. Only the parent advances. Neither worktree's real index is written.
func (r *Report) commit(ctx context.Context, parent string) (string, error) {
	if r.Review == nil || r.Review.Decision != "approve" {
		return "", fmt.Errorf("missing independent approval")
	}
	dir, err := os.MkdirTemp(r.dir, "index-")
	if err != nil {
		return "", err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	index := func(input io.Reader, args ...string) (string, error) {
		data, err := process.IndexGit(ctx, filepath.Join(dir, "index"), input, args...)
		if err != nil {
			return "", fmt.Errorf("git %s: %w", args[0], err)
		}
		return strings.TrimSpace(string(data)), nil
	}
	if _, err := index(nil, "read-tree", r.BaseCommit); err != nil {
		return "", err
	}
	var entries strings.Builder
	capture := func(path string, mode os.FileMode, src io.Reader) error {
		if src == nil {
			fmt.Fprintf(&entries, "0 %s\t%s\x00", strings.Repeat("0", len(r.BaseCommit)), path)
			return nil
		}
		blob, err := index(src, "hash-object", "-w", "--stdin")
		if err != nil {
			return err
		}
		perm := "100644"
		if mode&0100 != 0 {
			perm = "100755"
		}
		fmt.Fprintf(&entries, "%s %s\t%s\x00", perm, blob, path)
		return nil
	}
	paths, hash, err := scanChanges(ctx, capture)
	if err != nil {
		return "", err
	}
	head, err := git(ctx, "rev-parse", "HEAD")
	if err != nil || head != r.BaseCommit || len(paths) == 0 || hash != r.Review.Fingerprint {
		return "", fmt.Errorf("candidate changed since review")
	}
	if _, err := index(strings.NewReader(entries.String()), "update-index", "-z", "--index-info"); err != nil {
		return "", err
	}
	tree, err := index(nil, "write-tree")
	if err != nil {
		return "", err
	}
	// Check the actual Git blobs. A worktree can contain ignored files that
	// are absent from this tree even when another criterion changed a tracked file.
	for _, e := range r.Evidence {
		if e.Kind != "file" {
			continue
		}
		data, err := process.Exec(ctx, "", "git", "cat-file", "blob", tree+":"+e.Reference)
		if err != nil || e.After <= e.Before || strings.Count(string(data), e.Expected) != e.After {
			return "", fmt.Errorf("%s does not match the publication tree", e.CriterionID)
		}
	}
	old, err := git(ctx, "rev-parse", parent+"^{tree}")
	if err != nil || old == tree {
		return "", fmt.Errorf("no new verified tree to publish")
	}
	return index(nil, "-c", "user.name=Smith", "-c", "user.email=smith@users.noreply.github.com", "commit-tree", tree, "-p", parent, "-m", "Implement Smith story "+r.ID)
}

// push uses a compare-and-swap lease. A repair must also fast-forward.
func (r *Report) push(ctx context.Context, branch, sha, previous string) error {
	parent := r.BaseCommit
	if previous != "" {
		parent = previous
	}
	if got, err := git(ctx, "rev-parse", sha+"^"); err != nil || got != parent {
		return fmt.Errorf("unexpected publication parent")
	}
	ref := "refs/heads/" + branch
	_, err := process.IndexGit(ctx, filepath.Join(r.dir, "push-index"), nil, "-c", "push.followTags=false", "push", "--force-with-lease="+ref+":"+previous, "origin", sha+":"+ref)
	if err != nil {
		return fmt.Errorf("push failed, check Git authentication and branch ownership: %w", err)
	}
	return nil
}
