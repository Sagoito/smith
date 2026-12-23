package run

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"smith/internal/process"
)

type baseline struct {
	dir, goRoot, probe string
	hashes             map[string][32]byte
}

func protected(path string) bool {
	return strings.HasSuffix(path, "_test.go") || policyFile(path)
}

func policyFile(path string) bool {
	name := filepath.Base(path)
	switch name {
	case "CHANGELOG.md", "version.txt", ".goreleaser.yaml", ".goreleaser.yml", "release-please-config.json", ".release-please-manifest.json":
		return true
	case "Makefile", "GNUmakefile", "makefile", "go.mod", "go.sum", "go.work", ".gitignore", "AGENTS.md":
		return true
	}
	for _, root := range []string{"agents/", "skills/", ".agents/", ".codex/", "internal/codex/schemas/"} {
		if strings.HasPrefix(path, root) {
			return true
		}
	}
	return strings.HasPrefix(name, ".golangci") || strings.HasPrefix(name, ".gitleaks") || strings.HasPrefix(path, ".github/") || strings.HasPrefix(path, ".specify/") || strings.HasPrefix(path, "testdata/") || strings.HasPrefix(path, "scripts/")
}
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
func snapshot(ctx context.Context, dir string) (baseline, error) {
	b := baseline{dir: dir, hashes: make(map[string][32]byte)}
	root, err := process.Exec(ctx, "", "go", "env", "GOROOT")
	if err != nil {
		return b, fmt.Errorf("resolve Go toolchain: %w", err)
	}
	b.goRoot = strings.TrimSpace(string(root))
	tools, err := os.ReadDir(".smith/bin")
	if err != nil && !os.IsNotExist(err) {
		return b, err
	}
	names := []string{"Makefile"}
	for _, file := range tools {
		names = append(names, filepath.Join(".smith/bin", file.Name()))
	}
	for _, name := range names {
		st, err := os.Lstat(name)
		if err != nil || !st.Mode().IsRegular() {
			return b, fmt.Errorf("missing or invalid %s", name)
		}
		data, err := os.ReadFile(name)
		if err != nil {
			return b, err
		}
		if name == "Makefile" && strings.Contains(string(data), "$(BIN)/golangci-lint") {
			for _, tool := range []string{"golangci-lint", "govulncheck", "gitleaks"} {
				if _, err = os.Stat(".smith/bin/" + tool); err != nil {
					return b, fmt.Errorf("install verification tools with make tools")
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
