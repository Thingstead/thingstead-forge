package workspace

import (
	"errors"
	"io"
	"os"
	"path/filepath"
)

const maxProfileBytes = 1 << 20

var ErrProfileSize = errors.New("profile too large")

// ReadProfile reads one caller-selected file outside every bound checkout.
// Split before cleaning so a link/.. cannot silently change the selection.
func (s Selection) ReadProfile(path string) ([]byte, error) {
	parent, name := filepath.Split(path)
	if len(s.roots) == 0 || name == "" || name == "." || name == ".." {
		return nil, errUnsafe
	}
	if parent == "" {
		parent = "."
	}
	dir, err := resolve(parent)
	if err != nil {
		return nil, errUnsafe
	}
	for _, root := range s.roots {
		if overlaps(dir, root.dir) {
			return nil, errUnsafe
		}
	}
	root, err := os.OpenRoot(dir.path)
	if err != nil {
		return nil, errUnsafe
	}
	defer root.Close()
	info, err := root.Stat(".")
	if err != nil || !os.SameFile(info, dir.info) {
		return nil, errUnsafe
	}
	d := level{root: root, name: dir.path, info: dir.info}
	entry, err := root.Lstat(name)
	if err != nil || !entry.Mode().IsRegular() || !d.current() {
		return nil, errUnsafe
	}
	if entry.Size() > maxProfileBytes {
		return nil, ErrProfileSize
	}
	f, err := root.OpenFile(name, readFlags, 0)
	if err != nil {
		return nil, errUnsafe
	}
	defer f.Close()
	opened, err := f.Stat()
	if err != nil || !opened.Mode().IsRegular() || !os.SameFile(entry, opened) || !d.matches(entry) {
		return nil, errUnsafe
	}
	data, err := io.ReadAll(io.LimitReader(f, maxProfileBytes+1))
	if err != nil || !d.matches(entry) {
		return nil, errUnsafe
	}
	if len(data) > maxProfileBytes {
		return nil, ErrProfileSize
	}
	return data, nil
}
