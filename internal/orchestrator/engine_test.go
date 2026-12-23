package orchestrator

import (
	"context"
	"strings"

	"smith/internal/codex"
	"smith/internal/host"
	"smith/internal/process"
	"smith/internal/sandbox/worktree"
	"smith/internal/session"
)

func localEngine() Engine {
	return Engine{Sandbox: &worktree.Driver{}, Runtime: codex.Adapter{}, Defaults: codex.Defaults(), Host: host.Client{}}
}

func localRun(report *session.Report) *run { return &run{Engine: localEngine(), Report: report} }
func git(ctx context.Context, args ...string) (string, error) {
	out, err := process.Exec(ctx, "", "git", args...)
	return strings.TrimSuffix(string(out), "\n"), err
}
