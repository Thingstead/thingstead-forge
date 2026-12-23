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

// Keeping both handles open prevents inode reuse after deletion. Re-resolve the
// launch spelling too, so redirecting an ancestor cannot silently change scope.
type pinnedRoot struct {
	name string
	root *os.Root
}

func launchPath(name string) (string, error) {
	if name == "" {
		return "", errUnsafe
	}
	if !filepath.IsAbs(name) {
		cwd, err := os.Getwd()
		if err != nil {
			return "", errUnsafe
		}
		// Preserve link/.. until resolve checks the caller's original path.
		name = cwd + string(filepath.Separator) + name
	}
	return name, nil
}

func pin(name string) (pinnedRoot, error) {
	name, err := launchPath(name)
	if err != nil {
		return pinnedRoot{}, err
	}
	d, err := resolve(name)
	if err != nil {
		return pinnedRoot{}, errUnsafe
	}
	root, err := os.OpenRoot(d.path)
	if err != nil {
		return pinnedRoot{}, errUnsafe
	}
	info, err := root.Stat(".")
	if err != nil || !os.SameFile(info, d.info) {
		root.Close()
		return pinnedRoot{}, errUnsafe
	}
	return pinnedRoot{name, root}, nil
}

func (p pinnedRoot) current() (directory, bool) {
	d, err := resolve(p.name)
	if err != nil {
		return directory{}, false
	}
	info, err := p.root.Stat(".")
	return d, err == nil && os.SameFile(info, d.info)
}

// FormulaRoots owns the two directory handles for an explanation scope.
type FormulaRoots struct {
	producer, tap pinnedRoot
	exclude       *KnowledgeRoot
}

// BindFormula checks both roots without inspecting any checkout contents.
func BindFormula(producer, tap string) (*FormulaRoots, error) {
	return BindFormulaOutside(producer, tap, nil)
}

// BindFormulaOutside distinguishes a known overlap from a missing or
// unreadable checkout when recovery requires three disjoint directories.
func BindFormulaOutside(producer, tap string, exclude *KnowledgeRoot) (*FormulaRoots, error) {
	if exclude != nil && exclude.overlap(producer, tap) {
		return nil, ErrOverlap
	}
	if !supported {
		return nil, errUnsafe
	}
	p, err := pin(producer)
	if err != nil {
		return nil, err
	}
	t, err := pin(tap)
	if err != nil {
		p.root.Close()
		return nil, err
	}
	roots := &FormulaRoots{p, t, exclude}
	if !roots.current() {
		roots.Close()
		return nil, errUnsafe
	}
	return roots, nil
}

func (r *FormulaRoots) Close() error {
	return errors.Join(r.producer.root.Close(), r.tap.root.Close())
}

func (r *FormulaRoots) current() bool {
	p, ok := r.producer.current()
	if !ok {
		return false
	}
	t, ok := r.tap.current()
	if !ok || overlaps(p, t) || overlaps(t, p) {
		return false
	}
	if r.exclude == nil {
		return true
	}
	k, ok := r.exclude.current()
	return ok && !overlaps(k, p) && !overlaps(p, k) && !overlaps(k, t) && !overlaps(t, k)
}

type openFormula func(string, int, os.FileMode) (*os.File, error)

// ReadFormula returns nil only for an absent formula under still-bound roots.
// An existing empty file produces a non-nil slice.
func (r *FormulaRoots) ReadFormula(subject string) ([]byte, error) {
	return r.readFormula(subject, r.tap.root.OpenFile)
}

func (r *FormulaRoots) readFormula(subject string, open openFormula) ([]byte, error) {
	if strings.ContainsAny(subject, "/\\") || subject == "" || !r.current() {
		return nil, errUnsafe
	}
	data, err := r.readFile("Formula/"+subject+".rb", open)
	if err != nil || !r.current() {
		return nil, errUnsafe
	}
	return data, nil
}

func (r *FormulaRoots) readFile(path string, open openFormula) ([]byte, error) {
	root := r.tap.root
	dir, err := root.Lstat("Formula")
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil || !dir.IsDir() {
		return nil, errUnsafe
	}
	before, err := root.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil || !before.Mode().IsRegular() || before.Size() > maxBytes {
		return nil, errUnsafe
	}

	// Root enforces containment across renames. Nonblocking open also handles
	// the case where a regular file is swapped for a pipe after Lstat.
	file, err := open(path, readFlags, 0)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	opened, err := file.Stat()
	if err != nil || !r.current() || !os.SameFile(before, opened) || !opened.Mode().IsRegular() {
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
