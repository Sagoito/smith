package worktree

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const probeDir = "testdata/smith/"

var probeFile = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,63}\.py$`)

// Probes offers regular files from the original tree only. In particular,
// a worker cannot introduce a check by adding an untracked file or a symlink.
func (d *Driver) Probes(ctx context.Context, base string) ([]string, error) {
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

func (d *Driver) WriteProbe(name string, source []byte) (string, error) {
	if !probeFile.MatchString(name) {
		return "", os.ErrInvalid
	}
	dir, err := os.MkdirTemp(d.trusted.dir, "probe-")
	if err != nil {
		return "", err
	}
	script := filepath.Join(dir, name)
	if err := os.WriteFile(script, source, 0600); err != nil {
		return "", err
	}
	return script, nil
}
