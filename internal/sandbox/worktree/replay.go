package worktree

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"smith/internal/process"
	"smith/internal/sandbox"
)

type replay struct {
	views sourceViews
	b     baseline
}

// Observe builds from the captured candidate. Each invocation gets its
// own copy of the binary and a fresh workspace, including a private HOME.
func (x replay) Observe(ctx context.Context, linked bool, commands [][]string) (results []sandbox.Output, err error) {
	root, err := os.MkdirTemp(x.b.dir, "observe-")
	if err != nil {
		return nil, err
	}
	defer func() {
		if cleanupErr := os.RemoveAll(root); cleanupErr != nil {
			err = errors.Join(err, cleanupErr)
		}
	}()
	v := x.views.selectFiles(true, true)
	dir, scratch := filepath.Join(root, "src"), filepath.Join(root, "scratch")
	if err := os.Mkdir(scratch, 0700); err != nil {
		return nil, err
	}
	if err := v.write(dir); err != nil {
		return nil, err
	}
	bin := filepath.Join(scratch, "candidate")
	args := []string{"build", "-o", bin}
	if linked {
		args = append(args, "-ldflags", sandbox.LinkedFlags)
	}
	if _, _, err := process.Observe(ctx, dir, x.b.goRoot, scratch, "go", append(args, ".")...); err != nil {
		return nil, err
	}
	if !v.intact(dir) {
		return nil, fmt.Errorf("build changed observation source")
	}
	info, err := os.Lstat(bin)
	if err != nil || !info.Mode().IsRegular() || info.Size() > 128<<20 {
		return nil, fmt.Errorf("invalid observation binary")
	}
	data, err := os.ReadFile(bin)
	if err != nil {
		return nil, err
	}
	for _, args := range commands {
		run, err := os.MkdirTemp(root, "run-")
		if err != nil {
			return nil, err
		}
		cmd := filepath.Join(run, "smith")
		if err := os.WriteFile(cmd, data, 0700); err != nil {
			return nil, err
		}
		out, stderr, err := process.Observe(ctx, run, x.b.goRoot, run, cmd, args...)
		result := sandbox.Output{Stdout: out, Stderr: stderr}
		if err != nil {
			var exit *exec.ExitError
			if !errors.As(err, &exit) || exit.ExitCode() < 0 {
				return nil, err
			}
			result.Exit = exit.ExitCode()
		}
		results = append(results, result)
	}
	return results, nil
}

func (d *Driver) Capture(ctx context.Context, base, hash string) (sandbox.Replay, error) {
	views, err := captureViews(ctx, base, hash)
	if err != nil {
		return nil, err
	}
	return replay{views, d.trusted}, nil
}

func (x replay) Execute(ctx context.Context, production, added bool, args []string) (sandbox.Output, error) {
	v := x.views.selectFiles(production, added)
	root, err := os.MkdirTemp(x.b.dir, "replay-")
	if err != nil {
		return sandbox.Output{Exit: -1}, err
	}
	defer func() { _ = os.RemoveAll(root) }()
	dir, scratch := filepath.Join(root, "src"), filepath.Join(root, "scratch")
	if err := os.Mkdir(scratch, 0700); err != nil {
		return sandbox.Output{Exit: -1}, err
	}
	if err := v.write(dir); err != nil {
		return sandbox.Output{Exit: -1}, err
	}

	result, err := output(process.SandboxIn(ctx, dir, x.b.goRoot, scratch, "go", args...))
	if err != nil {
		return sandbox.Output{Exit: -1}, err
	}
	if !v.intact(dir) {
		err = fmt.Errorf("test changed source view")
	}
	return result, err
}
