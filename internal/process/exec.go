package process

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"time"
)

// Exec gives the whole command tree the same cancellation boundary.
func Exec(ctx context.Context, input string, name string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Stdin = strings.NewReader(input)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = time.Second
	for _, v := range os.Environ() {
		key, _, _ := strings.Cut(v, "=")
		switch key {
		case "HOME", "PATH", "USER", "TMPDIR", "LANG", "FAKE_LOG", "FAKE_STEPS", "GOCACHE", "GOPATH", "GOMODCACHE", "GOROOT", "XDG_CACHE_HOME":
			cmd.Env = append(cmd.Env, v)
		}
	}
	out, err := cmd.Output()
	if ctx.Err() != nil {
		return out, ctx.Err()
	}
	return out, err
}
