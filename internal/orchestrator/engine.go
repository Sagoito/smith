package orchestrator

import (
	"context"

	"smith/internal/runtime"
	"smith/internal/sandbox"
	"smith/internal/session"
)

// Host owns authenticated operations. Issue intake and delivery use it.
type Host interface {
	Settings() (repository, publisher string)
	GitHub(ctx context.Context, input string, args ...string) ([]byte, error)
	Push(ctx context.Context, repository, index, ref, sha, previous string) error
}

type Engine struct {
	Sandbox  sandbox.Workspace
	Runtime  runtime.RuntimeAdapter
	Defaults runtime.Models
	Host     Host
}

type run struct {
	Engine
	probeName      string
	setup          [][]string
	baseline       [][]string
	verifyCommands [][]string
	provisioned    bool
	answer         string
	*session.Report
}
