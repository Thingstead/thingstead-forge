package workspace

import (
	"errors"
	"path/filepath"
)

var ErrOverlap = errors.New("overlapping roots")

// KnowledgeRoot keeps the knowledge identity alive across loading and
// revalidation. Only the decision loader reads its contents.
type KnowledgeRoot struct{ pinned pinnedRoot }

func PinKnowledge(name string) (*KnowledgeRoot, error) {
	if !supported || !plainPath(name) {
		return nil, errUnsafe
	}
	p, err := pin(name)
	if err != nil {
		return nil, errUnsafe
	}
	return &KnowledgeRoot{p}, nil
}

func (k *KnowledgeRoot) Close() error { return k.pinned.root.Close() }
func (k *KnowledgeRoot) current() (directory, bool) {
	d, ok := k.pinned.current()
	return d, ok && plainPath(k.pinned.name)
}

func (k *KnowledgeRoot) Current() bool { _, ok := k.current(); return ok }

// Check every resolvable pair, even if one checkout is missing. Resolving
// an alias here can reject overlap but cannot authorize opening that alias.
func (k *KnowledgeRoot) overlap(producer, tap string) bool {
	d, ok := k.current()
	if !ok {
		return false
	}
	dirs := []directory{d}
	for _, name := range []string{producer, tap} {
		path, err := filepath.EvalSymlinks(name)
		if err != nil {
			continue
		}
		dir, err := resolve(path)
		if err != nil {
			continue
		}
		for _, prior := range dirs {
			if overlaps(dir, prior) || overlaps(prior, dir) {
				return true
			}
		}
		dirs = append(dirs, dir)
	}
	return false
}
