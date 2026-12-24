package worktree

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func (d *Driver) TestSources(ctx context.Context, base, path string) ([]byte, []byte, error) {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Mode()&0111 != 0 || strings.HasPrefix(filepath.Base(path), "_") || strings.HasPrefix(filepath.Base(path), ".") {
		return nil, nil, fmt.Errorf("unsupported test source %q", path)
	}
	entry, err := git(ctx, "ls-tree", "-z", base, "--", ":(literal)"+path)
	if err != nil {
		return nil, nil, fmt.Errorf("unsupported test source %q", path)
	}
	var before []byte
	if entry != "" {
		meta, p, ok := strings.Cut(entry, "\t")
		if !ok || p != path+"\x00" || !strings.HasPrefix(meta, "100644 blob ") {
			return nil, nil, fmt.Errorf("unsupported test source %q", path)
		}
		before, err = d.Blob(ctx, strings.TrimPrefix(meta, "100644 blob "))
		if err != nil || len(before) == 0 {
			return nil, nil, fmt.Errorf("unsupported test source %q", path)
		}
	}
	after, err := d.ReadFile(path)
	if err != nil {
		return nil, nil, fmt.Errorf("unsupported test source %q", path)
	}
	return before, after, nil
}
