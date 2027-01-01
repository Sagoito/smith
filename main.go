// Smith coordinates engineering work from a user story.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"

	"smith/internal/sandbox"
)

var (
	version = "dev"
	commit  = "unknown"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, exec.LookPath))
}

func run(args []string, out io.Writer, lookup func(string) (string, error)) int {
	if len(args) > 0 && (args[0] == "run" || args[0] == "resume" || args[0] == "show") {
		ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
		defer cancel()
		return dispatch(ctx, args, os.Stdin, out, os.Stderr)
	}
	if len(args) == 1 && args[0] == "init" {
		return initConfig(out)
	}
	if len(args) == 2 && args[0] == "version" && args[1] == "--short" {
		if _, err := fmt.Fprintln(out, version); err != nil {
			return 1
		}
		return 0
	}
	if len(args) == 1 && args[0] == "version" {
		if _, err := fmt.Fprintf(out, "smith %s (%s)\n", version, commit); err != nil {
			return 1
		}
		return 0
	}
	if len(args) == 1 && args[0] == "doctor" {
		status := 0
		for _, name := range []string{"git", "go", "specify", "codex"} {
			path, err := lookup(name)
			if err != nil {
				path = "missing"
				if name == "specify" {
					path = "missing (optional)"
				} else {
					status = 1
				}
			}
			if _, err := fmt.Fprintf(out, "%s: %s\n", name, path); err != nil {
				return 1
			}
		}
		return status
	}
	if _, err := fmt.Fprintln(out, "Usage: smith version [--short] | smith doctor | smith init | smith run <story.md|issue-url> [--deliver] [--headless|--interactive]\n       smith show <id> | smith resume <id> [--question N] [--answer TEXT]"); err != nil {
		return 1
	}
	if len(args) == 0 || (len(args) == 1 && (args[0] == "--help" || args[0] == "-h")) {
		return 0
	}
	return 2
}

const starterConfig = `# Replace both placeholders with real repository commands before committing.
# Each command is a list of literal arguments. The runner must approve it.
version: 1
# Optional preparation before assessment, e.g. [go, mod, download].
setup: []
# Check the pinned base before implementation. This runner requires [make, verify].
baseline:
  - [REPLACE_BASELINE]
# Check each candidate. Use [make, verify], optionally preceded by [make, test].
verify:
  - [REPLACE_VERIFY]
`

func initConfig(out io.Writer) int {
	f, err := os.OpenFile(sandbox.ConfigFile, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if errors.Is(err, os.ErrExist) {
		return problem(out, fmt.Errorf("%s already exists, review it instead", sandbox.ConfigFile))
	}
	if err != nil {
		return problem(out, err)
	}
	_, err = f.WriteString(starterConfig)
	closeErr := f.Close()
	if err != nil {
		return problem(out, err)
	}
	if closeErr != nil {
		return problem(out, closeErr)
	}
	if _, err := fmt.Fprintf(out, "Created %s. Replace both placeholders with repository commands, review and commit the file.\n", sandbox.ConfigFile); err != nil {
		return 1
	}
	return 0
}
