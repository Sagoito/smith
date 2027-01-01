package worktree

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"smith/internal/process"
)

type baseline struct {
	dir, goRoot string
	hashes      map[string][32]byte
	python      bool
}

var verificationTools = []string{"golangci-lint", "govulncheck", "gitleaks"}

func digest(path string) ([32]byte, error) {
	var sum [32]byte
	f, err := os.Open(path)
	if err != nil {
		return sum, err
	}
	defer func() { _ = f.Close() }()
	h := sha256.New()
	_, err = io.Copy(h, f)
	copy(sum[:], h.Sum(nil))
	return sum, err
}

func snapshot(ctx context.Context, dir, base string) (baseline, error) {
	return snapshotTools(ctx, dir, base, ".smith/bin")
}

func snapshotTools(ctx context.Context, dir, base, toolDir string) (baseline, error) {
	b := baseline{dir: dir, hashes: make(map[string][32]byte)}
	root, err := process.Exec(ctx, "", "go", "env", "GOROOT")
	if err != nil {
		return b, fmt.Errorf("resolve Go toolchain: %w", err)
	}
	b.goRoot = strings.TrimSpace(string(root))
	tools, err := os.ReadDir(toolDir)
	if err != nil && !os.IsNotExist(err) {
		return b, err
	}
	names := []string{"Makefile"}
	for _, file := range tools {
		names = append(names, filepath.Join(toolDir, file.Name()))
	}
	for _, name := range names {
		st, err := os.Lstat(name)
		if err != nil || !st.Mode().IsRegular() {
			return b, fmt.Errorf("missing or invalid %s", name)
		}
		var data []byte
		if name == "Makefile" && base != "" {
			data, err = process.Exec(ctx, "", "git", "cat-file", "blob", base+":Makefile")
		} else {
			data, err = os.ReadFile(name)
		}
		if err != nil {
			return b, err
		}
		if name == "Makefile" {
			b.python = strings.Contains(string(data), "python3")
			for _, tool := range verificationTools {
				if !strings.Contains(string(data), "$(BIN)/"+tool) {
					continue
				}
				if _, err = os.Stat(filepath.Join(toolDir, tool)); err != nil {
					return b, fmt.Errorf("install %s with make tools", tool)
				}
			}
		}
		source, err := filepath.Abs(name)
		if err != nil {
			return b, err
		}
		b.hashes[source] = sha256.Sum256(data)
		if err = os.WriteFile(filepath.Join(dir, filepath.Base(name)), data, 0500); err != nil {
			return b, err
		}
	}
	return b, nil
}

func (b baseline) intact() bool {
	for name, sum := range b.hashes {
		for _, path := range []string{name, filepath.Join(b.dir, filepath.Base(name))} {
			if v, err := digest(path); err != nil || v != sum {
				return false
			}
		}
	}
	return true
}

// PauseInputs binds the index and verification inputs across preparation.
// The temporary tool directory changes between processes.
func (d *Driver) PauseInputs(ctx context.Context) (string, error) {
	if !d.Intact() {
		return "", fmt.Errorf("trusted verification inputs changed, inspect the run")
	}
	index, err := git(ctx, "ls-files", "-v", "--stage", "-z")
	if err != nil {
		return "", err
	}
	for row := range strings.SplitSeq(index, "\x00") {
		if row != "" && !strings.HasPrefix(row, "H ") {
			return "", fmt.Errorf("unsupported candidate index entry, inspect the worktree")
		}
	}
	h := sha256.New()
	// hash.Hash.Write never returns an error.
	_, _ = fmt.Fprintf(h, "%q%q", index, d.trusted.goRoot)
	for _, path := range slices.Sorted(maps.Keys(d.trusted.hashes)) {
		_, _ = fmt.Fprintf(h, "%q%x", filepath.Base(path), d.trusted.hashes[path])
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}
