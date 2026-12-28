package orchestrator

import (
	"path"
	"strings"

	"smith/internal/sandbox"
)

func protected(path string) bool {
	return strings.HasSuffix(path, "_test.go") || policyFile(path)
}

func policyFile(file string) bool {
	if file == sandbox.ConfigFile {
		return true
	}
	name := path.Base(file)
	switch name {
	case "CHANGELOG.md", "version.txt", ".goreleaser.yaml", ".goreleaser.yml", "release-please-config.json", ".release-please-manifest.json":
		return true
	case "architecture_test.go", "Makefile", "GNUmakefile", "makefile", "go.mod", "go.sum", "go.work", ".gitignore", "AGENTS.md":
		return true
	}
	for _, root := range []string{"agents/", "skills/", ".agents/", ".codex/", "internal/codex/schemas/"} {
		if strings.HasPrefix(file, root) {
			return true
		}
	}
	return strings.HasPrefix(name, ".golangci") || strings.HasPrefix(name, ".gitleaks") || strings.HasPrefix(file, ".github/") || strings.HasPrefix(file, ".specify/") || strings.HasPrefix(file, "testdata/") || strings.HasPrefix(file, "scripts/")
}
