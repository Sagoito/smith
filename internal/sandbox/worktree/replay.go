package worktree

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"smith/internal/process"
	"smith/internal/sandbox"
)

type replay struct {
	views sourceViews
	b     baseline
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
