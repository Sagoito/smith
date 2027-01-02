package worktree

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"

	"smith/internal/process"
	"smith/internal/sandbox"
)

// Driver owns the process working directory during a single run.
type Driver struct {
	base             string
	trusted          baseline
	original         string
	config           []byte
	configExecutable bool
}

// Reserve enough room for at least a full source snapshot. Larger build
// caches and tool installations are checked during preparation.
func (d *Driver) Capacity(dir string) error {
	var space syscall.Statfs_t
	if err := syscall.Statfs(dir, &space); err != nil {
		return fmt.Errorf("check free storage for the run workspace")
	}
	if uint64(space.Bavail)*uint64(space.Bsize) < maxSourceBytes {
		return fmt.Errorf("free at least 32 MiB for the source snapshot")
	}
	return nil
}

func (d *Driver) Checkout(ctx context.Context) (string, string, error) {
	for _, tool := range []string{"git", "go", "make", "codex"} {
		if _, err := exec.LookPath(tool); err != nil {
			return "", "", fmt.Errorf("preflight: install %s on the runner PATH", tool)
		}
	}
	prefix, err := git(ctx, "rev-parse", "--show-prefix")
	if err != nil || prefix != "" {
		return "", "", fmt.Errorf("run from a Git root")
	}
	cwd, err := os.Getwd()
	if err != nil {
		return "", "", err
	}
	cwd, err = filepath.EvalSymlinks(cwd)
	if err != nil {
		return "", "", err
	}
	branch, err := git(ctx, "rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		return "", "", err
	}

	d.original = cwd
	return cwd, branch, nil
}

func (d *Driver) Provision(ctx context.Context, dir, base string, retain bool) (string, error) {
	if d.trusted.dir == "" {
		tmp, err := os.MkdirTemp(dir, "trusted-")
		if err != nil {
			return "", err
		}
		d.trusted, err = snapshot(ctx, tmp, base)
		if err != nil {
			return "", err
		}
	} else if base != d.base {
		return "", fmt.Errorf("prepared base changed")
	}
	d.base = base
	candidate := filepath.Join(dir, "candidate")
	if info, err := os.Lstat(candidate); err == nil {
		if !info.IsDir() {
			return "", fmt.Errorf("unsafe retained candidate")
		}
		common, err := git(ctx, "rev-parse", "--path-format=absolute", "--git-common-dir")
		if err != nil {
			return "", err
		}
		if err = os.Chdir(candidate); err != nil {
			return "", err
		}
		got, err := git(ctx, "rev-parse", "--path-format=absolute", "--git-common-dir")
		if err != nil || got != common {
			return "", fmt.Errorf("candidate belongs to another repository")
		}
		head, err := git(ctx, "rev-parse", "HEAD")
		if err != nil || head != base {
			return "", fmt.Errorf("retained candidate base changed")
		}
		if _, err := git(ctx, "symbolic-ref", "-q", "HEAD"); err == nil {
			return "", fmt.Errorf("candidate must remain detached")
		}
		return candidate, nil
	}
	if retain {
		return "", fmt.Errorf("missing retained candidate, inspect the run")
	}
	if _, err := git(ctx, "worktree", "add", "--detach", candidate, base); err != nil {
		return "", fmt.Errorf("create candidate: %w", err)
	}
	return candidate, os.Chdir(candidate)
}

func (d *Driver) Destroy() error {
	d.config = nil
	if d.trusted.dir != "" {
		_ = os.RemoveAll(d.trusted.dir)
		d.trusted = baseline{}
	}
	if d.original != "" {
		original := d.original
		d.original = ""
		return os.Chdir(original)
	}
	return nil
}

func (d *Driver) Diff(ctx context.Context) ([]string, string, error) {
	paths, hash, err := changes(ctx)
	if err != nil || slices.Contains(paths, sandbox.ConfigFile) || d.configIntact() {
		return paths, hash, err
	}
	// A Git index flag can hide an edit. Report the protected path without
	// presenting the incomplete Git fingerprint as evidence.
	return append(paths, sandbox.ConfigFile), "", nil
}

func (d *Driver) Resolve(ctx context.Context, revision string) (string, error) {
	return git(ctx, "rev-parse", "--verify", revision)
}

func (d *Driver) Blob(ctx context.Context, object string) ([]byte, error) {
	return process.Exec(ctx, "", "git", "cat-file", "blob", object)
}

func (d *Driver) Origin(ctx context.Context, push bool) (string, error) {
	remotes, err := git(ctx, "remote")
	if err != nil || !slices.Contains(strings.Split(remotes, "\n"), "origin") {
		return "", err
	}
	if push {
		return git(ctx, "remote", "get-url", "--push", "--all", "origin")
	}
	return git(ctx, "remote", "get-url", "--all", "origin")
}

func (d *Driver) Intact() bool             { return d.configIntact() && d.trusted.intact() }
func (d *Driver) Scratch() (string, error) { return os.MkdirTemp(d.trusted.dir, "scratch-") }
func (d *Driver) Execute(ctx context.Context, scratch, name string, args ...string) (sandbox.Output, error) {
	return output(process.Sandbox(ctx, d.trusted.goRoot, scratch, name, args...))
}

func (d *Driver) ExecuteBase(ctx context.Context, command []string) (sandbox.Output, error) {
	files, _, err := readBase(ctx, d.base)
	if err != nil {
		return sandbox.Output{}, err
	}
	return d.executeView(ctx, files, "baseline-", command)
}

func (d *Driver) ExecuteCandidate(ctx context.Context, fingerprint string, command []string) (sandbox.Output, error) {
	// Only pinned Git blobs and fingerprinted edits enter the gate.
	v, err := captureViews(ctx, d.base, fingerprint)
	if err != nil {
		return sandbox.Output{}, err
	}
	return d.executeView(ctx, v.selectFiles(true, true), "verify-", command)
}

func (d *Driver) executeView(ctx context.Context, files sourceView, prefix string, command []string) (sandbox.Output, error) {
	args, err := d.trusted.verifyArgs(ctx)
	if err != nil {
		return sandbox.Output{}, err
	}
	scratch, err := d.Scratch()
	if err != nil {
		return sandbox.Output{}, err
	}
	defer func() { _ = os.RemoveAll(scratch) }()
	dir, err := os.MkdirTemp(d.trusted.dir, prefix)
	if err != nil {
		return sandbox.Output{}, err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	if err := files.write(dir); err != nil {
		return sandbox.Output{}, err
	}
	// A file or directory named after a Make target can make the recipe
	// appear up to date without running it.
	if _, err := os.Lstat(filepath.Join(dir, command[1])); !os.IsNotExist(err) {
		return sandbox.Output{}, fmt.Errorf("verification target is shadowed by a source path")
	}
	args = append(args, command[1:]...)
	result, err := output(process.SandboxIn(ctx, dir, d.trusted.goRoot, scratch, command[0], args...))
	if err == nil && !files.intact(dir) {
		return sandbox.Output{}, fmt.Errorf("verification changed source view")
	}
	return result, err
}

func output(stdout []byte, err error) (sandbox.Output, error) {
	result := sandbox.Output{Stdout: stdout}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		result.Exit = exit.ExitCode()
		result.Stderr = exit.Stderr
		return result, nil
	}
	return result, err
}

func (d *Driver) ReadFile(path string) ([]byte, error) {
	root, err := os.OpenRoot(".")
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()
	return root.ReadFile(path)
}
