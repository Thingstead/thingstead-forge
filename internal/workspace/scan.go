package workspace

import (
	"errors"
	"io"
	"maps"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

var ErrInvalidBinding = errors.New("invalid repository binding")
var repoID = regexp.MustCompile(`^[a-z][a-z0-9-]{0,62}(/[a-z][a-z0-9-]{0,62})?$`)

// Limits bounds work per repository. Callers may tighten the defaults.
type Limits struct {
	Depth, Entries, FileBytes, TotalBytes int
}

func DefaultLimits() Limits {
	return Limits{Depth: 12, Entries: 25000, FileBytes: 1 << 20, TotalBytes: 16 << 20}
}

// Inventory contains either the selected files or a limit diagnostic, never both.
type Inventory struct {
	ID    string
	Files []File
	Limit *Diagnostic
}

// File has a root-relative path. Data is nil for presence-only markers.
type File struct {
	Path string
	Data []byte
}

type Diagnostic struct {
	Code, Path string
}

// Scan binds all ID=path pairs before enumerating any files. Unsafe access
// aborts the entire request. Budget exhaustion affects only the current root.
func Scan(bindings []string, limits Limits) ([]Inventory, error) {
	return scan(bindings, limits, nil)
}

type binding struct {
	name string
	id   string
	dir  directory
}

// Selection pins the identities used for both profile exclusion and traversal.
type Selection struct{ roots []binding }

func Bind(bindings []string) (Selection, error) {
	if len(bindings) == 0 {
		return Selection{}, ErrInvalidBinding
	}
	paths := map[string]string{}
	for _, raw := range bindings {
		id, name, ok := strings.Cut(raw, "=")
		if !ok || name == "" || !repoID.MatchString(id) || paths[id] != "" {
			return Selection{}, ErrInvalidBinding
		}
		paths[id] = name
	}
	if !supported {
		return Selection{}, errUnsafe
	}
	var roots []binding
	for _, id := range slices.Sorted(maps.Keys(paths)) {
		name, err := launchPath(paths[id])
		if err != nil {
			return Selection{}, errUnsafe
		}
		dir, err := resolve(name)
		if err != nil {
			return Selection{}, errUnsafe
		}
		for _, other := range roots {
			if overlaps(dir, other.dir) || overlaps(other.dir, dir) {
				return Selection{}, errUnsafe
			}
		}
		roots = append(roots, binding{name: name, id: id, dir: dir})
	}
	return Selection{roots}, nil
}

func scan(bindings []string, limits Limits, beforeOpen func(string, string)) ([]Inventory, error) {
	selection, err := Bind(bindings)
	if err != nil {
		return nil, err
	}
	return selection.scan(limits, beforeOpen)
}

func (s Selection) Scan(limits Limits) ([]Inventory, error) {
	return s.scan(limits, nil)
}

func (selection Selection) scan(limits Limits, beforeOpen func(string, string)) ([]Inventory, error) {
	return scanRoots(selection.roots, limits, beforeOpen, false)
}

// ScanInputs applies SF-05 bounds to the roots pinned by BindOnboarding.
// The returned buffers belong to the coordinator, never to individual readers.
func (scope *OnboardingScope) ScanInputs(limits Limits) ([]Inventory, error) {
	return scope.scanInputs(limits, nil)
}

func (scope *OnboardingScope) scanInputs(limits Limits, beforeOpen func(string, string)) ([]Inventory, error) {
	if !scope.Current() {
		return nil, errUnsafe
	}
	roots := make([]binding, 0, len(scope.repositories))
	for _, r := range scope.repositories {
		roots = append(roots, binding{id: r.id, dir: directory{path: r.root.Name(), info: r.identity()}})
	}
	got, err := scanRoots(roots, limits, beforeOpen, true)
	if err != nil || !scope.Current() {
		return nil, errUnsafe
	}
	return got, nil
}

func scanRoots(roots []binding, limits Limits, beforeOpen func(string, string), onboarding bool) ([]Inventory, error) {
	max := DefaultLimits()
	if len(roots) == 0 || limits.Depth < 0 || limits.Depth > max.Depth ||
		limits.Entries < 0 || limits.Entries > max.Entries ||
		limits.FileBytes < 0 || limits.FileBytes > max.FileBytes ||
		limits.TotalBytes < 0 || limits.TotalBytes > max.TotalBytes {
		return nil, errUnsafe
	}
	results := make([]Inventory, 0, len(roots))
	for _, b := range roots {
		s := scanner{onboarding: onboarding, result: Inventory{ID: b.id}, remaining: limits, beforeOpen: beforeOpen}
		if err := s.walkRoot(b.dir); err != nil {
			return nil, errUnsafe
		}
		slices.SortFunc(s.result.Files, func(a, b File) int { return strings.Compare(a.Path, b.Path) })
		results = append(results, s.result)
	}
	return results, nil
}

type scanner struct {
	onboarding bool
	result     Inventory
	remaining  Limits
	// Per-scan seam for deterministic replacement tests. No shared mutable hooks.
	beforeOpen func(id, relative string)
}

func (s *scanner) stop(code, relative string) {
	s.result.Files = nil
	s.result.Limit = &Diagnostic{Code: code, Path: relative}
}

// Each level owns a pinned directory. Only single names are passed to its
// Root, so a child can never resolve a path through a sibling directory.
type level struct {
	parent *level
	root   *os.Root
	name   string
	info   os.FileInfo
}

func (d *level) current() bool {
	for ; d != nil; d = d.parent {
		var now os.FileInfo
		var err error
		if d.parent == nil {
			now, err = os.Lstat(d.name)
		} else {
			now, err = d.parent.root.Lstat(d.name)
		}
		if err != nil || !os.SameFile(d.info, now) {
			return false
		}
	}
	return true
}

// A rooted open enforces containment. Recheck the directory entry too:
// an in-root link to the original inode could pass a descriptor-only check.
func (d *level) matches(entry os.FileInfo) bool {
	now, err := d.root.Lstat(entry.Name())
	return err == nil && os.SameFile(entry, now) && d.current()
}

// Check the exact workspace marker before dispatching any child in a
// bounded listing. A child can sort before .tforge. Never list its assets.
func (d *level) checkAuthority(names []string) error {
	for _, name := range names {
		if !strings.EqualFold(name, ".tforge") {
			continue
		}
		entry, err := d.root.Lstat(name)
		if err != nil || !entry.IsDir() {
			return errUnsafe
		}
		config, err := d.root.OpenRoot(name)
		if err != nil {
			return errUnsafe
		}
		defer config.Close()
		info, err := config.Stat(".")
		if err != nil || !os.SameFile(entry, info) || !d.matches(entry) {
			return errUnsafe
		}
		if _, err := config.Lstat("workspace.yaml"); !os.IsNotExist(err) || !d.matches(entry) {
			return errUnsafe
		}
	}
	return nil
}

func (s *scanner) walkRoot(dir directory) error {
	root, err := os.OpenRoot(dir.path)
	if err != nil {
		return err
	}
	defer root.Close()
	d := level{root: root, name: dir.path, info: dir.info}
	return s.walk(&d, ".", 0)
}

func (s *scanner) walk(d *level, rel string, depth int) error {
	f, err := d.root.Open(".")
	if err != nil {
		return err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !os.SameFile(info, d.info) || !d.current() {
		return errUnsafe
	}
	// Probe one name beyond the remaining budget. Never sort or process a
	// partial directory listing, whose order depends on the filesystem.
	names, err := f.Readdirnames(s.remaining.Entries + 1)
	if err != nil && err != io.EOF {
		return err
	}
	if len(names) > s.remaining.Entries {
		s.stop("entry-limit", rel)
		return nil
	}
	s.remaining.Entries -= len(names)
	if s.onboarding && (!distinctNames(names) || d.checkAuthority(names) != nil) {
		return errUnsafe
	}
	slices.Sort(names)
	for _, name := range names {
		if !safeName(name) {
			return errUnsafe
		}
		relative := path.Join(rel, name)
		if depth >= s.remaining.Depth {
			s.stop("depth-limit", relative)
			return nil
		}
		entry, err := d.root.Lstat(name)
		if err != nil {
			return err
		}
		switch {
		case entry.IsDir():
			directoryName := name
			if s.onboarding {
				// A different spelling can still name the same excluded directory.
				directoryName = strings.ToLower(name)
			}
			if s.onboarding && strings.EqualFold(name, ".tforge") {
				continue
			}
			switch directoryName {
			case ".git", "node_modules", "bin", "obj", "dist", "coverage", ".venv", "vendor":
				continue
			}
			if s.beforeOpen != nil {
				s.beforeOpen(s.result.ID, relative)
			}
			if !d.matches(entry) {
				return errUnsafe
			}
			child, err := d.root.OpenRoot(name)
			if err != nil {
				return err
			}
			err = s.walk(&level{d, child, name, entry}, relative, depth+1)
			child.Close()
			if err != nil {
				return err
			}
		case entry.Mode().IsRegular():
			if err := s.selectFile(d, relative, entry); err != nil {
				return err
			}
		default:
			return errUnsafe
		}
		if s.result.Limit != nil {
			return nil
		}
	}
	if !d.current() {
		return errUnsafe
	}
	return nil
}

// Refuse case collisions even when the source filesystem permits both
// spellings. The same inventory must remain unambiguous after relocation.
func distinctNames(names []string) bool {
	seen := make(map[string]bool, len(names))
	for _, name := range names {
		key := strings.ToLower(name)
		if seen[key] {
			return false
		}
		seen[key] = true
	}
	return true
}

func safeName(name string) bool {
	if !utf8.ValidString(name) || strings.ContainsAny(name, "\\:") {
		return false
	}
	for _, r := range name {
		if r < 32 || r == 127 {
			return false
		}
	}
	return true
}

// Content selection is deliberately closed. A marker authorizes presence
// only, even if its contents are large, malformed or executable.
func (s *scanner) selectFile(d *level, rel string, entry os.FileInfo) error {
	name := entry.Name()
	if s.onboarding {
		switch name {
		case "go.mod", "go.work", "mise.toml", ".mise.toml":
			return s.readContent(d, rel, entry)
		case "go.sum":
			s.result.Files = append(s.result.Files, File{Path: rel})
			return nil
		}
	}
	switch name {
	case "package-lock.json", "pnpm-lock.yaml", "yarn.lock", "bun.lock", "bun.lockb",
		"global.json", "Directory.Packages.props", "mise.toml", ".mise.toml", ".tool-versions", ".nvmrc", ".node-version":
		s.result.Files = append(s.result.Files, File{Path: rel})
		return nil
	}
	if path.Ext(name) == ".sln" {
		s.result.Files = append(s.result.Files, File{Path: rel})
		return nil
	}
	if name != "package.json" && path.Ext(name) != ".csproj" && path.Ext(name) != ".fsproj" {
		return nil
	}
	return s.readContent(d, rel, entry)
}

// SameFile alone cannot detect a new link to the same inode.
func (s *scanner) currentContent(d *level, entry os.FileInfo) bool {
	now, err := d.root.Lstat(entry.Name())
	return err == nil && os.SameFile(entry, now) && (!s.onboarding || singleLink(now)) && d.current()
}

func (s *scanner) readContent(d *level, rel string, entry os.FileInfo) error {
	if s.onboarding && !singleLink(entry) {
		return errUnsafe
	}
	name := entry.Name()
	code, limit := "file-limit", s.remaining.FileBytes
	if s.remaining.TotalBytes < limit {
		code, limit = "byte-limit", s.remaining.TotalBytes
	}
	if entry.Size() > int64(limit) {
		s.stop(code, rel)
		return nil
	}
	if s.beforeOpen != nil {
		s.beforeOpen(s.result.ID, rel)
	}
	if !s.currentContent(d, entry) {
		return errUnsafe
	}
	f, err := d.root.OpenFile(name, readFlags, 0)
	if err != nil {
		return err
	}
	defer f.Close()
	opened, err := f.Stat()
	if err != nil || !opened.Mode().IsRegular() || !os.SameFile(entry, opened) || (s.onboarding && !singleLink(opened)) {
		return errUnsafe
	}
	if !s.currentContent(d, entry) {
		return errUnsafe
	}
	data, err := io.ReadAll(io.LimitReader(f, int64(limit)+1))
	if err != nil {
		return err
	}
	if !s.currentContent(d, entry) {
		return errUnsafe
	}
	if len(data) > limit {
		s.stop(code, rel)
		return nil
	}
	s.remaining.TotalBytes -= len(data)
	s.result.Files = append(s.result.Files, File{Path: rel, Data: data})
	return nil
}
