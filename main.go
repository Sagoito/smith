// Smith coordinates engineering work from a user story.
package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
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
	if len(args) == 1 && args[0] == "doctor" {
		status := 0
		for _, name := range []string{"git", "go", "specify", "codex"} {
			path, err := lookup(name)
			if err != nil {
				path = "missing"
				status = 1
			}
			if _, err := fmt.Fprintf(out, "%s: %s\n", name, path); err != nil {
				return 1
			}
		}
		return status
	}
	if _, err := fmt.Fprintln(out, "Usage: smith doctor | smith run <story.md> [--deliver] [--headless|--interactive]\n       smith show <id> | smith resume <id> [--question N] [--answer TEXT]"); err != nil {
		return 1
	}
	if len(args) == 0 || (len(args) == 1 && (args[0] == "--help" || args[0] == "-h")) {
		return 0
	}
	return 2
}
