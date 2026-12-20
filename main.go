// Smith coordinates engineering work from a user story.
package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	workflow "smith/internal/run"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, exec.LookPath))
}

func run(args []string, out io.Writer, lookup func(string) (string, error)) int {
	if len(args) == 2 && args[0] == "run" {
		ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
		defer cancel()
		return workflow.Run(ctx, args[1], out, os.Stderr)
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
	if _, err := fmt.Fprintln(out, "Usage: smith doctor | smith run <story.md>\nCheck for required development tools on PATH."); err != nil {
		return 1
	}
	if len(args) == 0 || (len(args) == 1 && (args[0] == "--help" || args[0] == "-h")) {
		return 0
	}
	return 2
}
