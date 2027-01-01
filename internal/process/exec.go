package process

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"time"
)

// Exec gives the whole command tree the same cancellation boundary.
func Exec(ctx context.Context, input string, name string, args ...string) ([]byte, error) {
	return execute(ctx, "", strings.NewReader(input), nil, nil, name, args...)
}

// Sandbox runs a verification command under the workspace profile. Require a
// startup marker so launcher failures never become implementation retries.
func Sandbox(ctx context.Context, goRoot, scratch, name string, args ...string) ([]byte, error) {
	return SandboxIn(ctx, "", goRoot, scratch, name, args...)
}

// SandboxIn makes a disposable source directory the sandbox workspace.
func SandboxIn(ctx context.Context, dir, goRoot, scratch, name string, args ...string) ([]byte, error) {
	return sandboxIn(ctx, dir, goRoot, scratch, "", nil, name, args...)
}

// Observe retains both streams, including stderr from a successful command.
// Incomplete output cannot be used as evidence.
func Observe(ctx context.Context, dir, goRoot, scratch, name string, args ...string) ([]byte, []byte, error) {
	streams := capture{stdout: limitedBuffer{limit: 4096}, stderr: limitedBuffer{limit: 4096}}
	out, err := sandboxIn(ctx, dir, goRoot, scratch, "", &streams, name, args...)
	return out, streams.stderr.buf.Bytes(), err
}

type capture struct{ stdout, stderr limitedBuffer }

type limitedBuffer struct {
	buf      bytes.Buffer
	limit    int
	overflow bool
}

func (b *limitedBuffer) Write(p []byte) (int, error) {
	n := len(p)
	if remaining := b.limit - b.buf.Len(); n > remaining {
		b.overflow = true
		p = p[:remaining]
	}
	// bytes.Buffer.Write always returns a nil error.
	_, _ = b.buf.Write(p)
	return n, nil
}

// Setup uses a private build cache and an offline proxy backed by the
// operator's preloaded Go modules. No user Go configuration is needed.
func Setup(ctx context.Context, dir, goRoot, scratch, modules, name string, args ...string) ([]byte, error) {
	return sandboxIn(ctx, dir, goRoot, scratch, modules, nil, name, args...)
}

func sandboxIn(ctx context.Context, dir, goRoot, scratch, modules string, streams *capture, name string, args ...string) ([]byte, error) {
	const marker = "smith-check-started\n"
	command := []string{"sandbox", "-P", ":workspace"}
	// On macOS the daemon's integration test binds a Unix socket under
	// TMPDIR. Grant only the disposable verification directory, never
	// the operator's socket or a host service.
	fullSuite := name == "go" && slices.Equal(args, []string{"test", "-json", "-count=1", "./..."})
	if runtime.GOOS == "darwin" && dir != "" && (name == "make" || fullSuite) && modules == "" {
		command = append(command, "--allow-unix-socket", scratch)
	}
	launcher := `printf 'smith-check-started\n'; exec "$@"`
	if modules != "" {
		// Only the startup marker and exit status leave setup. Avoid buffering
		// arbitrary build output or exposing it through the run journal.
		launcher += " >/dev/null 2>&1"
	}
	command = append(command, "--", "/bin/sh", "-c", launcher, "smith-check", name)
	env := []string{
		"TMPDIR=" + scratch,
		"HOME=" + scratch,
		"PATH=" + filepath.Join(goRoot, "bin") + ":" + os.Getenv("PATH"),
		"XDG_CACHE_HOME=" + scratch,
	}
	// Sandbox HOME is disposable. Keep the preloaded Go module cache
	// visible for offline builds without exposing host configuration.
	if modules != "" {
		makePath, err := exec.LookPath("make")
		if err != nil || !filepath.IsAbs(makePath) {
			return nil, fmt.Errorf("missing trusted make executable")
		}
		env = append(env, "PATH="+filepath.Join(goRoot, "bin")+":"+filepath.Dir(makePath)+":/usr/bin:/bin")
		proxy := url.URL{Scheme: "file", Path: filepath.Join(modules, "cache/download")}
		env = append(env, "GOENV=off", "GOTOOLCHAIN=local", "GOPROXY="+proxy.String(),
			"GOPATH="+filepath.Join(scratch, "go"), "GOCACHE="+filepath.Join(scratch, "cache"), "GOMODCACHE="+modules)
	} else if os.Getenv("GOMODCACHE") == "" && os.Getenv("GOPATH") == "" && os.Getenv("HOME") != "" {
		env = append(env, "GOMODCACHE="+filepath.Join(os.Getenv("HOME"), "go", "pkg", "mod"))
	}
	out, err := execute(ctx, dir, nil, env, streams, "codex", append(command, args...)...)
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	data, started := bytes.CutPrefix(out, []byte(marker))
	if !started {
		if exit, ok := err.(*exec.ExitError); ok {
			return nil, fmt.Errorf("sandbox startup: %v", exit)
		}
		return nil, fmt.Errorf("sandbox did not start check: %v", err)
	}
	return data, err
}

// IndexGit isolates publication from both worktree indexes.
func IndexGit(ctx context.Context, index string, input io.Reader, args ...string) ([]byte, error) {
	return execute(ctx, "", input, []string{"GIT_INDEX_FILE=" + index, "GIT_TERMINAL_PROMPT=0"}, nil, "git", args...)
}

func execute(ctx context.Context, dir string, input io.Reader, env []string, streams *capture, name string, args ...string) ([]byte, error) {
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
	var out []byte
	var err error
	if streams == nil && name == "codex" && len(args) > 0 && args[0] == "sandbox" {
		// Cmd.Output otherwise returns only the ends of long stderr,
		// potentially separating a credential from its label.
		stderr := limitedBuffer{limit: 128 << 10}
		cmd.Stderr = &stderr
		out, err = cmd.Output()
		if exit, ok := err.(*exec.ExitError); ok {
			if stderr.overflow {
				return nil, fmt.Errorf("sandbox diagnostic exceeded limit")
			}
			exit.Stderr = stderr.buf.Bytes()
		}
	} else if streams == nil {
		out, err = cmd.Output()
	} else {
		cmd.Stdout, cmd.Stderr = &streams.stdout, &streams.stderr
		err = cmd.Run()
		out = streams.stdout.buf.Bytes()
		if streams.stdout.overflow || streams.stderr.overflow {
			err = fmt.Errorf("observation output exceeded limit")
		}
	}
	if ctx.Err() != nil {
		return out, ctx.Err()
	}
	return out, err
}

// WithEnv runs a host command with explicit environment additions.
func WithEnv(ctx context.Context, input string, env []string, name string, args ...string) ([]byte, error) {
	return execute(ctx, "", strings.NewReader(input), env, nil, name, args...)
}
