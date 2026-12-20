package workspace

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

var ErrInvalidRecord = errors.New("missing or oversized record")

// ReadDecision reads precisely the two files under decisions/id. Keep the
// directories and both files pinned until the last identity check.
func ReadDecision(root, id string) ([]byte, []byte, error) {
	return readDecision(root, id, nil)
}

func readDecision(root, id string, beforeRead func()) ([]byte, []byte, error) {
	if !supported || !filepath.IsLocal(id) || strings.ContainsAny(id, "/\\") || id == "." || !plainPath(root) {
		return nil, nil, errUnsafe
	}
	pinned, err := pin(root)
	if err != nil {
		return nil, nil, errUnsafe
	}
	defer pinned.root.Close()
	dir, ok := pinned.current()
	if !ok {
		return nil, nil, errUnsafe
	}
	d := &level{root: pinned.root, name: dir.path, info: dir.info}
	for _, name := range []string{"decisions", id} {
		info, err := d.root.Lstat(name)
		if errors.Is(err, fs.ErrNotExist) && d.current() {
			return nil, nil, ErrInvalidRecord
		}
		if err != nil || !info.IsDir() || !d.matches(info) {
			return nil, nil, errUnsafe
		}
		child, err := d.root.OpenRoot(name)
		if err != nil {
			return nil, nil, errUnsafe
		}
		defer child.Close()
		opened, err := child.Stat(".")
		if err != nil || !os.SameFile(info, opened) || !d.matches(info) {
			return nil, nil, errUnsafe
		}
		d = &level{parent: d, root: child, name: name, info: info}
	}

	var files [2]*os.File
	var entries [2]os.FileInfo
	for i, name := range []string{"decision.yaml", "rationale.md"} {
		entry, err := d.root.Lstat(name)
		if errors.Is(err, fs.ErrNotExist) && d.current() {
			return nil, nil, ErrInvalidRecord
		}
		if err != nil || !entry.Mode().IsRegular() || !d.matches(entry) {
			return nil, nil, errUnsafe
		}
		f, err := d.root.OpenFile(name, readFlags, 0)
		if err != nil {
			return nil, nil, errUnsafe
		}
		defer f.Close()
		files[i], entries[i] = f, entry
	}
	current := func() bool {
		if _, ok := pinned.current(); !ok || !plainPath(root) {
			return false
		}
		for i, f := range files {
			info, err := f.Stat()
			entry := entries[i]
			if err != nil || !os.SameFile(entry, info) || !d.matches(entry) ||
				entry.Size() != info.Size() || !entry.ModTime().Equal(info.ModTime()) {
				return false
			}
		}
		return true
	}
	if beforeRead != nil {
		beforeRead()
	}
	var data [2][]byte
	for i, f := range files {
		if !current() {
			return nil, nil, errUnsafe
		}
		data[i], err = io.ReadAll(io.LimitReader(f, maxBytes+1))
		if err != nil || !current() {
			return nil, nil, errUnsafe
		}
		if len(data[i]) == 0 || len(data[i]) > maxBytes {
			return nil, nil, ErrInvalidRecord
		}
	}
	return data[0], data[1], nil
}

// Inspect every original component before cleaning away any "..". On
// macOS the standard temporary paths include system aliases at the root.
func plainPath(path string) bool {
	if path == "" {
		return false
	}
	prefix := "."
	if filepath.IsAbs(path) {
		prefix = "/"
	}
	for _, part := range strings.Split(path, "/") {
		if part == "" || part == "." {
			continue
		}
		prefix = filepath.Join(prefix, part)
		info, err := os.Lstat(prefix)
		if err != nil {
			return false
		}
		if info.Mode()&os.ModeSymlink != 0 {
			if runtime.GOOS != "darwin" || (prefix != "/var" && prefix != "/tmp") {
				return false
			}
			target, err := os.Readlink(prefix)
			if err != nil || target != "private"+prefix {
				return false
			}
		}
	}
	return true
}
