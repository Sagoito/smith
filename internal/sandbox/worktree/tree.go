package worktree

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"smith/internal/process"
)

func (d *Driver) Tree(ctx context.Context, root, base, fingerprint string) (string, error) {
	dir, err := os.MkdirTemp(root, "index-")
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
	if _, err := index(nil, "read-tree", base); err != nil {
		return "", err
	}
	var entries strings.Builder
	capture := func(path string, mode os.FileMode, src io.Reader) error {
		if src == nil {
			fmt.Fprintf(&entries, "0 %s\t%s\x00", strings.Repeat("0", len(base)), path)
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
	if err != nil || head != base || len(paths) == 0 || hash != fingerprint || !d.configIntact() {
		return "", fmt.Errorf("candidate changed since review")
	}
	if _, err := index(strings.NewReader(entries.String()), "update-index", "-z", "--index-info"); err != nil {
		return "", err
	}
	return index(nil, "write-tree")
}

func (d *Driver) Commit(ctx context.Context, tree, parent, id string) (string, error) {
	return git(ctx, "-c", "user.name=Smith", "-c", "user.email=smith@users.noreply.github.com", "commit-tree", tree, "-p", parent, "-m", "Implement Smith story "+id)
}
