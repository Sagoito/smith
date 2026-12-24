package worktree

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
)

// verifyArgs prepares a fresh database outside the candidate's writable
// roots. The candidate itself never needs network access.
func (b baseline) verifyArgs(ctx context.Context) ([]string, error) {
	args := []string{"-f", filepath.Join(b.dir, "Makefile"), "BIN=" + b.dir}
	if _, err := os.Stat(filepath.Join(b.dir, "govulncheck")); err == nil {
		db := filepath.Join(b.dir, "db")
		if _, err := os.Stat(db); os.IsNotExist(err) {
			if err := fetchDatabase(ctx, db); err != nil {
				return nil, fmt.Errorf("prepare vulnerability database: %w", err)
			}
		}
		u := url.URL{Scheme: "file", Path: db}
		args = append(args, "VULNDB="+u.String())
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	return append(args, "verify"), nil
}

func fetchDatabase(ctx context.Context, dir string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://vuln.go.dev/vulndb.zip", nil)
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download: %s", resp.Status)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	if err != nil {
		return err
	}
	archive, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return err
	}
	return os.CopyFS(dir, archive)
}
