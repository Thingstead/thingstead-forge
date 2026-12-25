package transaction

import (
	"crypto/sha256"
	"slices"
)

// Private gate results, never CLI exit codes.
const (
	committed outcome = 10
	unchanged outcome = 11
)

var paths = [...]string{".tforge/catalog.yaml", ".tforge/profiles/engineering.yaml", ".tforge/workspace.yaml"}

type document struct {
	State  fileState
	Bytes  string
	Digest [sha256.Size]byte
}

type outputs [len(paths)]document

// The protected receipt retains the reviewed pins and choices through
// the exact plan binding and owned documents. No portable grant is issued.
type receipt struct {
	Operation uint64
	Review    binding
	Roots     []root
	Outputs   outputs
}

func (r receipt) clone() receipt {
	r.Roots = slices.Clone(r.Roots)
	return r
}

func (r receipt) matches(other *receipt) bool {
	return other != nil && r.Operation == other.Operation && r.Review == other.Review &&
		slices.Equal(r.Roots, other.Roots) && r.Outputs == other.Outputs
}

// Only a synthetic coordinator implements this contract. All operations
// enforce protected access. prepare checks the sealed operation, predecessor
// and all live preimages before the first effect. replace must recheck
// the sealed intent and private image against the approved snapshot,
// authority, ancestry, identity and bytes inside each conditional operation,
// then flush the file and affected directories before reporting success.
// reload validates schemas and cross-references through safe handles.
// mark and commit must bind the current authority and unchanged outputs to
// the same operation. commit advances baseline and receipt atomically once.
// retire requires matching intent, progress, marker and committed receipt.
// confirm compares all live outputs, authority and the accepted receipt
// in one guarded operation. Sequential reload alone cannot prove currency.
type publicationStore interface {
	stagingStore
	prepare(intent) (outputs, bool)
	replace(uint64, image) (fileState, bool)
	progress(uint64, document) bool
	reload() (outputs, bool)
	authorized(binding, []root) bool
	mark(receipt) bool
	commit(receipt) bool
	retire(receipt) bool
	confirm(receipt) bool
	accepted() (receipt, bool)
}

func complete(r receipt) bool {
	seen := map[string]bool{r.Review.Workspace: true}
	for _, root := range r.Roots {
		seen[root.Identity] = true
	}
	for i, doc := range r.Outputs {
		f := doc.State
		if f.Path != paths[i] || f.Parent == "" || f.File == "" || seen[f.File] ||
			f.Absent || f.MissingParents != 0 || !f.Regular || !f.UniqueName ||
			!f.Supported || !f.Owned || f.Links != 1 || f.Mode&^0o777 != 0 ||
			doc.Bytes == "" || sha256.Sum256([]byte(doc.Bytes)) != doc.Digest {
			return false
		}
		seen[f.File] = true
	}
	return r.Operation != 0 && r.Outputs[0].State.Parent == r.Outputs[2].State.Parent
}

func matchesLive(s publicationStore, r receipt) bool {
	if !complete(r) || !s.authorized(r.Review, r.Roots) {
		return false
	}
	actual, ok := s.reload()
	return ok && actual == r.Outputs && s.authorized(r.Review, r.Roots)
}

// Check the entire transition before the first replace. Unchanged
// documents must come from the protected predecessor, never a directory scan.
func covers(prior outputs, items []image) bool {
	next := 0
	for i, path := range paths {
		old := prior[i]
		if next == len(items) || items[next].State.Path != path {
			if old.State.Path != path || old.Bytes == "" {
				return false
			}
			continue
		}
		x := items[next]
		next++
		if x.State.Absent {
			if old != (document{}) {
				return false
			}
		} else if old.State != x.State || old.Bytes != x.Before || old.Digest != x.OldDigest {
			return false
		}
	}
	return next > 0 && next == len(items)
}

func publish(s publicationStore, j intent) outcome {
	// Intent is durable. Any interruption from here retains recovery
	// evidence, even when no destination has changed.
	if !s.ready() || !s.pending() {
		return recoveryRequired
	}
	prior, ok := s.prepare(j.clone())
	if !ok || !covers(prior, j.Images) || !s.authorized(j.Predecessor, j.Roots) {
		return recoveryRequired
	}
	r := receipt{Operation: j.Operation, Review: j.Predecessor, Roots: slices.Clone(j.Roots), Outputs: prior}
	for _, item := range j.Images {
		i := slices.Index(paths[:], item.State.Path)
		if !s.ready() || !s.authorized(j.Predecessor, j.Roots) {
			return recoveryRequired
		}
		state, ok := s.replace(j.Operation, item)
		if !ok || state.Path != item.State.Path || (!item.State.Absent && state.Mode != item.State.Mode) {
			return recoveryRequired
		}
		doc := document{state, item.After, item.NewDigest}
		if !s.progress(j.Operation, doc) {
			return recoveryRequired
		}
		r.Outputs[i] = doc
	}
	if !matchesLive(s, r) || !s.mark(r.clone()) || !s.commit(r.clone()) || !s.retire(r) {
		return recoveryRequired
	}
	return committed
}

// repeat only inspects the current receipt. It cannot authorize a write
// or turn an old nonce into a new approval.
func (a *authority) repeat() outcome {
	a.mu.Lock()
	if a.busy {
		a.mu.Unlock()
		return stale
	}
	a.busy = true
	a.mu.Unlock()
	defer func() { a.mu.Lock(); a.busy = false; a.mu.Unlock() }()
	s, ok := a.store.(publicationStore)
	if !ok || !s.ready() || a.guard == nil {
		return unsafe
	}
	if s.pending() || a.guard.unfinished() {
		return recoveryRequired
	}
	r, ok := s.accepted()
	if !ok || r.Review.Workspace != a.workspace || !matchesLive(s, r) || !s.confirm(r) {
		return stale
	}
	return unchanged
}
