package workspace

import (
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

// OnboardingScope pins local directory identities. Binding grants neither
// permission to write the destination nor permission to inspect siblings.
type OnboardingScope struct {
	destination  route
	repositories []route
}

// A route contains the traversed identities from / through the explicit root.
// Keep the final handle live for the lifetime of the selection.
type route struct {
	id        string
	root      *os.File
	ancestors []os.FileInfo
}

func (r route) contains(info os.FileInfo) bool {
	for _, ancestor := range r.ancestors {
		if os.SameFile(info, ancestor) {
			return true
		}
	}
	return false
}

func (r route) identity() os.FileInfo { return r.ancestors[len(r.ancestors)-1] }

// BindOnboarding checks syntax before opening any directory. The caller
// must close a successful selection. SF-05 selection remains independent.
func BindOnboarding(destination string, bindings []string) (*OnboardingScope, error) {
	if destination == "" || len(bindings) == 0 {
		return nil, ErrInvalidBinding
	}
	paths := map[string]string{}
	for _, raw := range bindings {
		id, name, ok := strings.Cut(raw, "=")
		if !ok || name == "" || !repoID.MatchString(id) || paths[id] != "" {
			return nil, ErrInvalidBinding
		}
		paths[id] = name
	}
	if !supported {
		return nil, errUnsafe
	}
	w, err := openRoute(destination)
	if err != nil {
		return nil, errUnsafe
	}
	s := &OnboardingScope{destination: w}
	for _, id := range slices.Sorted(maps.Keys(paths)) {
		r, err := openRoute(paths[id])
		if err != nil {
			s.Close()
			return nil, errUnsafe
		}
		r.id = id
		s.repositories = append(s.repositories, r)
	}
	if !s.Current() {
		s.Close()
		return nil, errUnsafe
	}
	return s, nil
}

// IDs returns the portable binding order, without local names or handles.
func (s *OnboardingScope) IDs() []string {
	ids := make([]string, len(s.repositories))
	for i, r := range s.repositories {
		ids[i] = r.id
	}
	return ids
}

func (s *OnboardingScope) Close() error {
	var err error
	for _, r := range s.repositories {
		err = errors.Join(err, r.root.Close())
	}
	return errors.Join(err, s.destination.root.Close())
}

// Current repeats physical containment checks and marker probes before use.
// The destination may have an existing baseline. Its ownership is a separate gate.
func (s *OnboardingScope) Current() bool {
	if s == nil || len(s.repositories) == 0 {
		return false
	}
	w := s.destination
	if !w.current(nil) {
		return false
	}
	c, err := onboardingChild(w.root, ".tforge")
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return false
	}
	var output os.FileInfo
	if err == nil {
		defer c.Close()
		output, err = c.Stat()
		if err != nil {
			return false
		}
	}
	parent := s.repositories[0].contains(w.identity())
	for i, r := range s.repositories {
		if w.contains(r.identity()) || r.contains(w.identity()) != parent || output != nil && r.contains(output) {
			return false
		}
		for _, other := range s.repositories[:i] {
			if r.contains(other.identity()) || other.contains(r.identity()) {
				return false
			}
		}
		if !r.current(w.identity()) {
			return false
		}
	}
	return true
}

func openRoute(name string) (route, error) {
	// Avoid silently cleaning away a selected link or missing component.
	for _, part := range strings.Split(name, "/") {
		if part == ".." {
			return route{}, errUnsafe
		}
	}
	path, err := filepath.Abs(name)
	if err != nil {
		return route{}, errUnsafe
	}
	// Match the standard system aliases allowed by plainPath on macOS.
	if runtime.GOOS == "darwin" {
		for _, prefix := range []string{"/var", "/tmp"} {
			if path == prefix || strings.HasPrefix(path, prefix+"/") {
				if target, err := os.Readlink(prefix); err == nil && target == "private"+prefix {
					path = "/private" + path
				}
			}
		}
	}
	return walkRoute(path, nil, nil)
}

func (r route) current(workspace os.FileInfo) bool {
	if _, err := r.root.Stat(); err != nil {
		return false
	}
	checked, err := walkRoute(r.root.Name(), r.ancestors, workspace)
	if err != nil {
		return false
	}
	checked.root.Close()
	return true
}

// Walk only explicit components. For a parent layout, check every selected
// directory below W for competing authority. For disjoint roots check only
// the checkout itself. Never probe arbitrary ancestors for metadata.
func walkRoute(path string, expected []os.FileInfo, workspace os.FileInfo) (route, error) {
	var r route
	var below bool
	for part := range strings.SplitSeq(path, "/") {
		if part == "" && r.root != nil {
			continue
		}
		child, err := onboardingChild(r.root, part)
		if r.root != nil {
			r.root.Close()
		}
		if err != nil {
			return route{}, errUnsafe
		}
		r.root = child
		info, err := child.Stat()
		i := len(r.ancestors)
		if err != nil || expected != nil && (i >= len(expected) || !os.SameFile(expected[i], info)) {
			child.Close()
			return route{}, errUnsafe
		}
		if workspace != nil {
			if below || i == len(expected)-1 {
				if !noWorkspaceMarker(child) {
					child.Close()
					return route{}, errUnsafe
				}
			}
			below = below || os.SameFile(workspace, info)
		}
		r.ancestors = append(r.ancestors, info)
	}
	return r, nil
}

func noWorkspaceMarker(root *os.File) bool {
	config, err := onboardingChild(root, ".tforge")
	if err != nil {
		return errors.Is(err, fs.ErrNotExist)
	}
	defer config.Close()
	// Directory-only opens reject files and special entries without reading
	// them. Only definite absence permits the checkout to participate.
	marker, err := onboardingChild(config, "workspace.yaml")
	if err == nil {
		marker.Close()
	}
	return errors.Is(err, fs.ErrNotExist)
}

// FreshDestination verifies absence through the pinned handle. Existing
// state requires a separate ownership review, even for an empty directory.
func (s *OnboardingScope) FreshDestination() bool {
	if !s.Current() {
		return false
	}
	child, err := onboardingChild(s.destination.root, ".tforge")
	if err == nil {
		child.Close()
		return false
	}
	return errors.Is(err, fs.ErrNotExist) && s.Current()
}

// ParentDestination describes the pinned relation, independent of path spelling.
func (s *OnboardingScope) ParentDestination() bool {
	return s.repositories[0].contains(s.destination.identity())
}
