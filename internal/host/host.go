// Package host handles authenticated calls outside the candidate sandbox.
package host

import (
	"context"
	"os"

	"smith/internal/process"
)

type Client struct{}

func (Client) GitHub(ctx context.Context, input string, args ...string) ([]byte, error) {
	var env []string
	for _, key := range []string{"GH_CONFIG_DIR", "XDG_CONFIG_HOME"} {
		if value, ok := os.LookupEnv(key); ok {
			env = append(env, key+"="+value)
		}
	}
	return process.WithEnv(ctx, input, env, "gh", args...)
}

func (Client) Push(ctx context.Context, index, ref, sha, previous string) error {
	_, err := process.IndexGit(ctx, index, nil, "-c", "push.followTags=false", "push", "--force-with-lease="+ref+":"+previous, "origin", sha+":"+ref)
	return err
}
