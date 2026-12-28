package process

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
)

// Exec gives the whole command tree the same cancellation boundary.
func Exec(ctx context.Context, input string, name string, args ...string) ([]byte, error) {
	return execute(ctx, "", strings.NewReader(input), nil, name, args...)
}

// Sandbox runs a verification command under the workspace profile. Require a
// startup marker so launcher failures never become implementation retries.
func Sandbox(ctx context.Context, goRoot, scratch, name string, args ...string) ([]byte, error) {
	return SandboxIn(ctx, "", goRoot, scratch, name, args...)
}

// SandboxIn makes a disposable source directory the sandbox workspace.
func SandboxIn(ctx context.Context, dir, goRoot, scratch, name string, args ...string) ([]byte, error) {
	const marker = "smith-check-started\n"
	command := []string{"sandbox", "-P", ":workspace"}
	// On macOS the daemon's integration test binds a Unix socket under
	// TMPDIR. Grant only the disposable verification directory, never
	// the operator's socket or a host service.
	if runtime.GOOS == "darwin" && dir != "" && name == "make" {
		command = append(command, "--allow-unix-socket", scratch)
	}
	command = append(command, "--", "/bin/sh", "-c", `printf 'smith-check-started\n'; exec "$@"`, "smith-check", name)
	env := []string{
		"TMPDIR=" + scratch,
		"HOME=" + scratch,
		"PATH=" + filepath.Join(goRoot, "bin") + ":" + os.Getenv("PATH"),
		"XDG_CACHE_HOME=" + scratch,
	}
	// Sandbox HOME is disposable. Keep the preloaded Go module cache
	// visible for offline builds without exposing host configuration.
	if os.Getenv("GOMODCACHE") == "" && os.Getenv("GOPATH") == "" && os.Getenv("HOME") != "" {
		env = append(env, "GOMODCACHE="+filepath.Join(os.Getenv("HOME"), "go", "pkg", "mod"))
	}
	out, err := execute(ctx, dir, nil, env, "codex", append(command, args...)...)
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	data, started := bytes.CutPrefix(out, []byte(marker))
	if !started {
		if exit, ok := err.(*exec.ExitError); ok {
			return nil, fmt.Errorf("sandbox startup: %v: %.300s", err, exit.Stderr)
		}
		return nil, fmt.Errorf("sandbox did not start check: %v", err)
	}
	return data, err
}

// IndexGit isolates publication from both worktree indexes.
func IndexGit(ctx context.Context, index string, input io.Reader, args ...string) ([]byte, error) {
	return execute(ctx, "", input, []string{"GIT_INDEX_FILE=" + index, "GIT_TERMINAL_PROMPT=0"}, "git", args...)
}

func execute(ctx context.Context, dir string, input io.Reader, env []string, name string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	cmd.Stdin = input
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
	cmd.Env = append(cmd.Env, env...)
	out, err := cmd.Output()
	if ctx.Err() != nil {
		return out, ctx.Err()
	}
	return out, err
}

// WithEnv runs a host command with explicit environment additions.
func WithEnv(ctx context.Context, input string, env []string, name string, args ...string) ([]byte, error) {
	return execute(ctx, "", strings.NewReader(input), env, name, args...)
}
