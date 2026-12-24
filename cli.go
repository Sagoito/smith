package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"smith/internal/codex"
	"smith/internal/host"
	"smith/internal/orchestrator"
	"smith/internal/sandbox/worktree"
	"smith/internal/session"
)

// dispatch is the local development wrapper. Unattended requests enter via smithd.
func dispatch(ctx context.Context, args []string, in *os.File, out, stderr io.Writer) int {
	action, params := args[0], args[1:]
	flags := flag.NewFlagSet(action, flag.ContinueOnError)
	flags.SetOutput(stderr)
	deliver := flags.Bool("deliver", false, "publish a verified story for review")
	headless := flags.Bool("headless", false, "pause without reading stdin")
	interactive := flags.Bool("interactive", false, "ask on stdin")
	answer := flags.String("answer", "", "answer to the pending question")
	number := flags.Int("question", 1, "question number")
	// Support both smith run --headless file and smith run file --headless.
	if len(params) > 1 && !strings.HasPrefix(params[0], "-") {
		params = append(params[1:], params[0])
	}
	if err := flags.Parse(params); err != nil {
		return 2
	}
	set := map[string]bool{}
	flags.Visit(func(f *flag.Flag) { set[f.Name] = true })
	if flags.NArg() != 1 || (action != "run" && set["deliver"]) || (*headless && *interactive) || (action == "show" && len(set) > 0) ||
		(action != "resume" && (set["answer"] || set["question"])) ||
		(set["question"] && !set["answer"]) || (*interactive && set["answer"]) {
		_, _ = fmt.Fprintln(stderr, "Invalid arguments. See smith --help.")
		return 2
	}
	arg := flags.Arg(0)
	engine := orchestrator.Engine{Sandbox: &worktree.Driver{}, Runtime: codex.Adapter{}, Defaults: codex.Defaults(), Host: host.Client{}}
	var r *session.Report
	var err error
	switch {
	case action == "run":
		r, err = engine.Start(ctx, arg, *deliver)
	case set["answer"]:
		r, err = engine.Resume(ctx, arg, *number, *answer)
	default:
		r, err = session.Show(arg)
	}
	if err != nil {
		return problem(stderr, err)
	}
	if action == "show" {
		r.Print(out)
		return 0
	}
	if action == "resume" && !set["answer"] {
		if err := r.Pending(); err != nil {
			return problem(stderr, err)
		}
	}
	if r.Outcome == "needs_clarification" && !*headless && !set["answer"] && (*interactive || isTerminal(in)) {
		scanner := bufio.NewScanner(in)
		for r.Outcome == "needs_clarification" {
			r.Print(out)
			_, _ = fmt.Fprint(out, "Answer (blank to pause): ")
			line := make(chan string, 1)
			go func() {
				if scanner.Scan() {
					line <- scanner.Text()
				} else {
					line <- ""
				}
			}()
			select {
			case <-ctx.Done():
				return 3
			case text := <-line:
				if strings.TrimSpace(text) == "" {
					return 3
				}
				r, err = engine.Resume(ctx, r.ID, len(r.Clarifications), text)
				if err != nil {
					return problem(stderr, err)
				}
			}
		}
	}
	r.Print(out)
	return r.Exit()
}

func problem(w io.Writer, err error) int {
	_, _ = fmt.Fprintln(w, err)
	if errors.Is(err, session.ErrInput) {
		return 2
	}
	return 1
}

// Use the POSIX terminal test. A character device can also be /dev/null.
func isTerminal(in *os.File) bool {
	cmd := exec.Command("/bin/test", "-t", "0")
	cmd.Stdin = in
	return cmd.Run() == nil
}
