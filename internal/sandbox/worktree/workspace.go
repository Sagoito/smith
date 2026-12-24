package worktree

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"strings"

	"smith/internal/process"
)

func git(ctx context.Context, args ...string) (string, error) {
	b, err := process.Exec(ctx, "", "git", args...)
	if err != nil {
		return "", fmt.Errorf("git %s: %w", args[0], err)
	}
	return strings.TrimSuffix(string(b), "\n"), nil
}

func changes(ctx context.Context) ([]string, string, error) {
	return scanChanges(ctx, nil)
}

// scanChanges lets publication consume exactly the bytes being fingerprinted.
func scanChanges(ctx context.Context, capture func(string, os.FileMode, io.Reader) error) ([]string, string, error) {
	raw, err := git(ctx, "status", "--porcelain=v1", "-z", "--untracked-files=all", "--no-renames")
	if err != nil {
		return nil, "", err
	}
	var paths []string
	h := sha256.New()
	for _, row := range strings.Split(raw, "\x00") {
		if len(row) < 4 {
			continue
		}
		path := row[3:]
		paths = append(paths, path)
		_, _ = fmt.Fprintf(h, "%q", row)
		st, err := os.Lstat(path)
		if os.IsNotExist(err) {
			if capture != nil {
				if err := capture(path, 0, nil); err != nil {
					return nil, "", err
				}
			}
			continue
		}
		if err != nil {
			return nil, "", err
		}
		if !st.Mode().IsRegular() {
			return nil, "", fmt.Errorf("review nonregular path %q", path)
		}
		f, err := os.Open(path)
		if err != nil {
			return nil, "", err
		}
		_, _ = fmt.Fprintf(h, "%d:%d:", st.Mode(), st.Size())
		if capture == nil {
			_, err = io.Copy(h, f)
		} else {
			err = capture(path, st.Mode(), io.TeeReader(f, h))
		}
		_ = f.Close()
		if err != nil {
			return nil, "", err
		}
	}
	return paths, hex.EncodeToString(h.Sum(nil)), nil
}
