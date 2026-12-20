// Package workspace limits the query to two explicit local directories.
package workspace

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

const maxBytes = 64 << 10

var errUnsafe = errors.New("unsafe workspace input")

type directory struct {
	path string
	info os.FileInfo
}

func resolve(name string) (directory, error) {
	if name == "" {
		return directory{}, errUnsafe
	}
	// Cleaning link/.. can change which directory the caller selected.
	// Preserve the original identity and fail closed on any mismatch.
	original, err := os.Stat(name)
	if err != nil || !original.IsDir() {
		return directory{}, errUnsafe
	}
	name = filepath.Clean(name)
	info, err := os.Lstat(name)
	if err != nil || !info.IsDir() || !os.SameFile(original, info) {
		return directory{}, errUnsafe
	}
	path, err := filepath.Abs(name)
	if err != nil {
		return directory{}, err
	}
	path, err = filepath.EvalSymlinks(path)
	if err != nil {
		return directory{}, err
	}
	current, err := os.Stat(path)
	if err != nil || !os.SameFile(info, current) {
		return directory{}, errUnsafe
	}
	return directory{path, info}, nil
}

// Compare directory identities so case-insensitive filesystems and aliases
// cannot disguise an ancestor as an independent checkout.
func overlaps(child, other directory) bool {
	for path := child.path; ; path = filepath.Dir(path) {
		info, err := os.Stat(path)
		if err != nil || os.SameFile(info, other.info) {
			return true
		}
		if filepath.Dir(path) == path {
			return false
		}
	}
}

// ReadFormula returns nil data for an absent formula and an error for any
// other read failure. An existing empty file produces a non-nil slice.
func ReadFormula(producer, tap, subject string) ([]byte, error) {
	if !supported || strings.ContainsAny(subject, "/\\") || subject == "" {
		return nil, errUnsafe
	}
	p, err := resolve(producer)
	if err != nil {
		return nil, err
	}
	t, err := resolve(tap)
	if err != nil {
		return nil, err
	}
	if overlaps(p, t) || overlaps(t, p) {
		return nil, errUnsafe
	}
	root, err := os.OpenRoot(t.path)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	info, err := root.Stat(".")
	if err != nil || !os.SameFile(t.info, info) {
		return nil, errUnsafe
	}
	dir, err := root.Lstat("Formula")
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil || !dir.IsDir() {
		return nil, errUnsafe
	}
	path := "Formula/" + subject + ".rb"
	before, err := root.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil || !before.Mode().IsRegular() || before.Size() > maxBytes {
		return nil, errUnsafe
	}

	// Root enforces containment across renames. Nonblocking open also handles
	// the case where a regular file is swapped for a pipe after Lstat.
	file, err := root.OpenFile(path, readFlags, 0)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	opened, err := file.Stat()
	if err != nil || !os.SameFile(before, opened) || !opened.Mode().IsRegular() {
		return nil, errUnsafe
	}
	for name, want := range map[string]os.FileInfo{"Formula": dir, path: before} {
		current, err := root.Lstat(name)
		if err != nil || !os.SameFile(current, want) {
			return nil, errUnsafe
		}
	}
	data, err := io.ReadAll(io.LimitReader(file, maxBytes+1))
	if err != nil || len(data) > maxBytes {
		return nil, errUnsafe
	}
	return data, nil
}
