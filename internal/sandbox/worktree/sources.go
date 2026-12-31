package worktree

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"smith/internal/sandbox"
)

// baseEntry returns the metadata for one literal path. An empty result
// means the file was absent on the pinned base.
func baseEntry(ctx context.Context, base, path string) (string, error) {
	entry, err := git(ctx, "ls-tree", "-z", base, "--", ":(literal)"+path)
	if err != nil || entry == "" {
		return "", err
	}
	meta, name, ok := strings.Cut(entry, "\t")
	if !ok || name != path+"\x00" {
		return "", fmt.Errorf("unexpected base entry")
	}
	return meta, nil
}

// BaseFile recognizes a single regular file in the pinned tree.
func (d *Driver) BaseFile(ctx context.Context, base, path string) bool {
	meta, err := baseEntry(ctx, base, path)
	return err == nil && (strings.HasPrefix(meta, "100644 blob ") || strings.HasPrefix(meta, "100755 blob "))
}

// BaseConfig inspects the Git entry before reading its contents. A symlink
// is also a blob, so cat-file alone cannot establish that it is a file.
func (d *Driver) BaseConfig(ctx context.Context, base string) ([]byte, error) {
	entry, err := git(ctx, "ls-tree", "-l", "-z", base, "--", sandbox.ConfigFile)
	if err != nil {
		return nil, fmt.Errorf("smith.yaml: inspect pinned base: %w", err)
	}
	if entry == "" {
		return nil, fmt.Errorf("smith.yaml: commit the configuration at the repository root")
	}
	meta, name, _ := strings.Cut(entry, "\t")
	fields := strings.Fields(meta)
	if name != sandbox.ConfigFile+"\x00" || len(fields) != 4 || fields[1] != "blob" || (fields[0] != "100644" && fields[0] != "100755") {
		return nil, fmt.Errorf("smith.yaml: use a regular file at the repository root")
	}
	size, err := strconv.ParseInt(fields[3], 10, 64)
	if err != nil || size < 0 || size > 64<<10 {
		return nil, fmt.Errorf("smith.yaml: keep the configuration within 64 KiB")
	}
	data, err := d.Blob(ctx, fields[2])
	if err != nil || int64(len(data)) != size {
		return nil, fmt.Errorf("smith.yaml: cannot read the pinned configuration, check the Git object")
	}
	d.config = bytes.Clone(data)
	d.configExecutable = fields[0] == "100755"
	return data, nil
}

func (d *Driver) configIntact() bool {
	if d.config == nil {
		return true
	}
	info, err := os.Lstat(sandbox.ConfigFile)
	if err != nil || !info.Mode().IsRegular() || info.Size() != int64(len(d.config)) || (info.Mode()&0100 != 0) != d.configExecutable {
		return false
	}
	data, err := os.ReadFile(sandbox.ConfigFile)
	return err == nil && bytes.Equal(data, d.config)
}

func (d *Driver) TestSources(ctx context.Context, base, path string) ([]byte, []byte, error) {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Mode()&0111 != 0 || strings.HasPrefix(filepath.Base(path), "_") || strings.HasPrefix(filepath.Base(path), ".") {
		return nil, nil, fmt.Errorf("unsupported test source %q", path)
	}
	meta, err := baseEntry(ctx, base, path)
	if err != nil {
		return nil, nil, fmt.Errorf("unsupported test source %q", path)
	}
	var before []byte
	if meta != "" {
		if !strings.HasPrefix(meta, "100644 blob ") {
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
