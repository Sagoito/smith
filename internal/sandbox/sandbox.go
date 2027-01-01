// Package sandbox defines the workspace capabilities available to a workflow.
package sandbox

import "context"

// ConfigFile is the repository's protected root configuration.
const ConfigFile = "smith.yaml"

// LinkedFlags identifies the injected version used by CLI observations.
const LinkedFlags = "-X main.version=v1.2.3 -X main.commit=abc1234"

// Sandbox owns one candidate. Destroy releases transient resources and
// restores the original checkout, retaining the candidate for human review.
type Sandbox interface {
	Capacity(dir string) error
	Prepare(ctx context.Context, dir, base string, setup [][]string) error
	Provision(ctx context.Context, dir, base string, retain bool) (string, error)
	PauseInputs(context.Context) (string, error)
	Execute(ctx context.Context, scratch, name string, args ...string) (Output, error)
	Diff(context.Context) ([]string, string, error)
	Destroy() error
}

// Output distinguishes command failures from launcher or cancellation errors.
type Output struct {
	Stdout, Stderr []byte
	Exit           int
}

type Workspace interface {
	Sandbox
	Repository
	Verification
}

type Repository interface {
	Checkout(context.Context) (root, branch string, err error)
	Resolve(ctx context.Context, revision string) (string, error)
	ReadFile(path string) ([]byte, error)
	Blob(ctx context.Context, object string) ([]byte, error)
	BaseConfig(ctx context.Context, base string) ([]byte, error)
	BaseFile(ctx context.Context, base, path string) bool
	Origin(ctx context.Context, push bool) (string, error)
	Tree(ctx context.Context, dir, base, fingerprint string) (string, error)
	Commit(ctx context.Context, tree, parent, id string) (string, error)
}

type Verification interface {
	ExecuteBase(ctx context.Context, command []string) (Output, error)
	ExecuteCandidate(ctx context.Context, fingerprint string, command []string) (Output, error)
	Intact() bool
	Scratch() (string, error)
	Probes(ctx context.Context, base string) ([]string, error)
	WriteProbe(name string, source []byte) (string, error)
	TestSources(ctx context.Context, base, path string) (before, after []byte, err error)
	Capture(ctx context.Context, base, hash string) (Replay, error)
}

type Replay interface {
	Execute(ctx context.Context, production, added bool, args []string) (Output, error)
	Observe(ctx context.Context, linked bool, args [][]string) ([]Output, error)
}
