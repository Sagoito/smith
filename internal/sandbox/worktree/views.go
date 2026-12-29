package worktree

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"smith/internal/process"
)

type sourceFile struct {
	data []byte
	mode os.FileMode
}

type sourceView map[string]sourceFile

const maxSourceBytes = 32 << 20

// sourceViews holds only Git blobs and the exact bytes hashed by scanChanges.
// Keep ignored files, Git filters and worktree indexes out of the replay.
type sourceViews struct {
	base, edits sourceView
}

func readBase(ctx context.Context, base string) (sourceView, int64, error) {
	files := sourceView{}
	raw, err := git(ctx, "ls-tree", "-rlz", base)
	if err != nil {
		return nil, 0, err
	}
	// Bound the in-memory snapshot. Larger trees retain ordinary review.
	var remaining int64 = maxSourceBytes
	for row := range strings.SplitSeq(raw, "\x00") {
		if row == "" {
			continue
		}
		meta, path, ok := strings.Cut(row, "\t")
		fields := strings.Fields(meta)
		if !ok || !fs.ValidPath(path) || len(fields) != 4 || fields[1] != "blob" || (fields[0] != "100644" && fields[0] != "100755") {
			return nil, 0, fmt.Errorf("unsupported base entry %q", path)
		}
		size, err := strconv.ParseInt(fields[3], 10, 64)
		if err != nil || size < 0 || size > remaining {
			return nil, 0, fmt.Errorf("source snapshot exceeds limit")
		}
		remaining -= size
		data, err := process.Exec(ctx, "", "git", "cat-file", "blob", fields[2])
		if err != nil || int64(len(data)) != size {
			return nil, 0, fmt.Errorf("cannot read original %q", path)
		}
		mode := os.FileMode(0600)
		if fields[0] == "100755" {
			mode = 0700
		}
		files[path] = sourceFile{data, mode}
	}
	return files, remaining, nil
}

func captureViews(ctx context.Context, base, hash string) (sourceViews, error) {
	files, remaining, err := readBase(ctx, base)
	if err != nil {
		return sourceViews{}, err
	}
	v := sourceViews{files, sourceView{}}
	_, got, err := scanChanges(ctx, func(path string, mode os.FileMode, r io.Reader) error {
		if !fs.ValidPath(path) {
			return fmt.Errorf("unsupported path %q", path)
		}
		if r == nil {
			v.edits[path] = sourceFile{}
			return nil
		}
		data, err := io.ReadAll(io.LimitReader(r, remaining+1))
		if err != nil {
			return err
		}
		remaining -= int64(len(data))
		if remaining < 0 {
			return fmt.Errorf("source snapshot exceeds limit")
		}
		v.edits[path] = sourceFile{data, 0600 | mode&0100}
		return nil
	})
	if err != nil {
		return v, err
	}
	if got != hash {
		return v, fmt.Errorf("candidate changed before replay")
	}
	return v, nil
}

func (v sourceViews) selectFiles(production, tests bool) sourceView {
	out := make(sourceView, len(v.base))
	for path, file := range v.base {
		out[path] = file
	}
	for path, file := range v.edits {
		if strings.HasSuffix(path, "_test.go") && !tests || !strings.HasSuffix(path, "_test.go") && !production {
			continue
		}
		if file.mode == 0 {
			delete(out, path)
		} else {
			out[path] = file
		}
	}
	return out
}

func (v sourceView) write(dir string) error {
	for path, file := range v {
		target := filepath.Join(dir, path)
		if err := os.MkdirAll(filepath.Dir(target), 0700); err != nil {
			return err
		}
		f, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, file.mode)
		if err != nil {
			return err
		}
		_, writeErr := f.Write(file.data)
		if err = f.Close(); err != nil {
			return err
		}
		if writeErr != nil {
			return writeErr
		}
	}
	return nil
}

func (v sourceView) intact(dir string) bool {
	return v.intactExcept(dir, "")
}

func (v sourceView) intactExcept(dir, generated string) bool {
	count := 0
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err == nil && path == generated && d.IsDir() {
			return fs.SkipDir
		}
		if err != nil || d.IsDir() {
			return err
		}
		name, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		f, ok := v[name]
		info, err := d.Info()
		if !ok || err != nil || info.Mode() != f.mode || info.Size() != int64(len(f.data)) {
			return fmt.Errorf("changed file")
		}
		data, err := os.ReadFile(path)
		if err != nil || !bytes.Equal(data, f.data) {
			return fmt.Errorf("changed contents")
		}
		count++
		return nil
	})
	return err == nil && count == len(v)
}
