package worktree

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"smith/internal/process"
)

// Prepare builds a disposable source view before assessment. Only pinned
// sources enter it. Only approved verification tools can leave it.
func (d *Driver) Prepare(ctx context.Context, dir, base string, setup [][]string) error {
	trusted, err := os.MkdirTemp(dir, "trusted-")
	if err != nil {
		return fmt.Errorf("setup: create private workspace")
	}
	d.trusted.dir = trusted
	d.base = base
	tools := ".smith/bin"
	if len(setup) > 0 {
		tools, err = prepareTools(ctx, trusted, base, setup)
		if err != nil {
			return err
		}
	}
	d.trusted, err = snapshotTools(ctx, trusted, base, tools)
	if err != nil {
		return fmt.Errorf("setup: check the pinned Makefile, Go toolchain and verification tools")
	}
	if len(setup) == 0 || d.trusted.python {
		scratch, err := d.Scratch()
		if err != nil {
			return fmt.Errorf("setup: create sandbox scratch space")
		}
		name, arg := "go", "version"
		if d.trusted.python {
			name, arg = "python3", "--version"
		}
		if _, err := process.SandboxIn(ctx, scratch, d.trusted.goRoot, scratch, name, arg); err != nil {
			return fmt.Errorf("setup: sandbox cannot run %s, check Codex and the runner PATH", name)
		}
	}
	if _, err := d.trusted.verifyArgs(ctx); err != nil {
		return fmt.Errorf("setup: vulnerability database unavailable, check access to vuln.go.dev")
	}
	return nil
}

func prepareTools(ctx context.Context, trusted, base string, setup [][]string) (string, error) {
	files, _, err := readBase(ctx, base)
	if err != nil {
		return "", fmt.Errorf("setup: read pinned base sources")
	}
	work := filepath.Join(trusted, "setup")
	if err := files.write(work); err != nil {
		return "", fmt.Errorf("setup: create base workspace")
	}
	defer func() { _ = os.RemoveAll(work) }()
	scratch, err := os.MkdirTemp(trusted, "build-")
	if err != nil {
		return "", fmt.Errorf("setup: create private build cache")
	}
	defer func() { _ = os.RemoveAll(scratch) }()
	env, err := process.Exec(ctx, "", "go", "env", "GOROOT", "GOMODCACHE")
	root, modules, ok := strings.Cut(strings.TrimSpace(string(env)), "\n")
	if err != nil || !ok || !filepath.IsAbs(root) || !filepath.IsAbs(modules) {
		return "", fmt.Errorf("setup: resolve Go toolchain and module cache")
	}
	generated := ""
	for i, args := range setup {
		label := fmt.Sprintf("setup[%d] %s", i+1, strings.Join(args, " "))
		_, err := process.Setup(ctx, work, root, scratch, modules, args[0], args[1:]...)
		if ctx.Err() != nil {
			return "", fmt.Errorf("%s: %w", label, ctx.Err())
		}
		if err != nil {
			if exit, ok := err.(*exec.ExitError); ok {
				return "", fmt.Errorf("%s: exit %d, check the prepared dependencies", label, exit.ExitCode())
			}
			return "", fmt.Errorf("%s: sandbox did not start, check Codex and Go", label)
		}
		if args[0] == "make" {
			generated = filepath.Join(work, ".smith")
		}
		if generated != "" && !approvedTools(generated) {
			return "", fmt.Errorf("%s: expected only golangci-lint, govulncheck and gitleaks in .smith/bin", label)
		}
		if !files.intactExcept(work, generated) {
			return "", fmt.Errorf("%s: changed base sources, inspect the setup command", label)
		}
	}
	if generated == "" {
		return ".smith/bin", nil
	}
	target := filepath.Join(trusted, "prepared")
	if err := os.Rename(generated, target); err != nil {
		return "", fmt.Errorf("setup: retain prepared verification tools")
	}
	return filepath.Join(target, "bin"), nil
}

func approvedTools(dir string) bool {
	for _, path := range []string{dir, filepath.Join(dir, "bin")} {
		info, err := os.Lstat(path)
		if err != nil || !info.IsDir() {
			return false
		}
	}
	items, err := os.ReadDir(dir)
	if err != nil || len(items) != 1 {
		return false
	}
	tools, err := os.ReadDir(filepath.Join(dir, "bin"))
	if err != nil || len(tools) != len(verificationTools) {
		return false
	}
	for _, tool := range tools {
		info, err := tool.Info()
		if err != nil || !info.Mode().IsRegular() || info.Mode()&0100 == 0 ||
			!slices.Contains(verificationTools, tool.Name()) {
			return false
		}
	}
	return true
}
