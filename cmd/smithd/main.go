// Command smithd serves local HTTP over an owner-only Unix socket.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"

	"smith/internal/codex"
	"smith/internal/host"
	"smith/internal/orchestrator"
	"smith/internal/sandbox/worktree"
	"smith/internal/session"
)

func engine() orchestrator.Engine {
	return orchestrator.Engine{Sandbox: &worktree.Driver{IsolateVerification: true}, Runtime: codex.Adapter{}, Defaults: codex.Defaults(), Host: host.Client{}}
}

func handler(root string, start func(string)) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /runs", func(w http.ResponseWriter, r *http.Request) {
		var req orchestrator.Request
		d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 256<<10))
		d.DisallowUnknownFields()
		if d.Decode(&req) != nil || d.Decode(new(any)) != io.EOF {
			http.Error(w, "invalid request", http.StatusBadRequest)
			return
		}
		run, err := engine().Queue(r.Context(), root, req)
		if errors.Is(err, session.ErrInput) {
			http.Error(w, "expected "+session.Repository+" and either issue_url or prompt", http.StatusBadRequest)
			return
		}
		if err != nil {
			http.Error(w, "cannot persist run", http.StatusInternalServerError)
			return
		}
		start(run.ID)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		_ = json.NewEncoder(w).Encode(map[string]string{"session_id": run.ID})
	})
	lookup := func(w http.ResponseWriter, r *http.Request) *session.Report {
		report, err := session.Show(r.PathValue("id"))
		if err != nil || !report.Unattended || report.Workspace != root {
			http.NotFound(w, r)
			return nil
		}
		return report
	}
	mux.HandleFunc("GET /runs/{id}", func(w http.ResponseWriter, r *http.Request) {
		if report := lookup(w, r); report != nil {
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Cache-Control", "no-store")
			_ = json.NewEncoder(w).Encode(report)
		}
	})
	mux.HandleFunc("POST /runs/{id}/stop", func(w http.ResponseWriter, r *http.Request) {
		report := lookup(w, r)
		if report == nil {
			return
		}
		if err := session.Stop(report.ID); err != nil {
			http.Error(w, "cannot stop run", http.StatusConflict)
			return
		}
		w.WriteHeader(http.StatusAccepted)
	})
	return mux
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	base, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	path := flag.String("socket", filepath.Join(base, "smith", "smithd.sock"), "private HTTP socket")
	worker := flag.String("worker", "", "wake one session and exit")
	flag.Parse()
	if *worker != "" {
		return engine().Wake(context.Background(), *worker)
	}
	root, err := os.Getwd()
	if err != nil {
		return err
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return err
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(*path), 0700); err != nil {
		return err
	}
	// Only the lock holder may replace a stale socket after a crash.
	lock, err := os.OpenFile(*path+".lock", os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	defer func() { _ = lock.Close() }()
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return err
	}
	if st, err := os.Lstat(*path); err == nil && st.Mode()&os.ModeSocket != 0 {
		if err := os.Remove(*path); err != nil {
			return err
		}
	}
	listener, err := net.Listen("unix", *path)
	if err != nil {
		return err
	}
	defer func() { _ = listener.Close() }()
	if err := os.Chmod(*path, 0600); err != nil {
		return err
	}
	start := func(id string) {
		go func() {
			// The worktree driver owns cwd. Each host worker needs its own process.
			cmd := exec.Command(exe, "-worker", id)
			cmd.Dir = root
			cmd.Stderr = os.Stderr
			if err := cmd.Run(); err != nil {
				log.Printf("worker %s: %v", id, err)
			}
		}()
	}
	ids, err := session.PendingRuns(root)
	if err != nil {
		return err
	}
	for _, id := range ids {
		start(id)
	}
	fmt.Fprintln(os.Stderr, "smithd listening on", *path)
	srv := http.Server{Handler: handler(root, start), ReadTimeout: 10 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: time.Minute}
	return srv.Serve(listener)
}
