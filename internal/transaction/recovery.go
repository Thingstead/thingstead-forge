package transaction

import (
	"crypto/sha256"
	"slices"
)

// Internal completion of a recovery pass, never a publication receipt.
const recovered outcome = 12

// A recovery read combines protected evidence and a fresh observation.
// Planned identities must be recoverable independently of progress: the
// process may have stopped between a replacement and its progress flush.
type restart struct {
	Journal              intent
	Parents              [2]string
	Revisions            int
	Prior, Planned, Live outputs
	Progress             []document
	Verified, Committed  *receipt
}

// The adapter must authenticate the complete record, check all private
// preimages and acquire fresh safe handles before returning a snapshot.
// Each effect rechecks the full snapshot and current authority under its
// guard. restore flushes the effect and its progress. clear verifies the
// predecessor, removes only empty owned creations and retires intent last.
type recoveryStore interface {
	publicationStore
	snapshot() (restart, bool)
	restore(restart, int) bool
	clear(restart) bool
}

func (s restart) consistent() bool {
	j := s.Journal
	if len(j.Images) == 0 || len(j.Images) > len(paths) || len(s.Progress) > len(j.Images) || !covers(s.Prior, j.Images) {
		return false
	}
	// The rehearsal counts advances relative to the sealed predecessor.
	if s.Committed == nil && s.Revisions != 0 || s.Committed != nil && s.Revisions != 1 {
		return false
	}
	if s.Parents[0] == "" && s.Parents[1] != "" {
		return false
	}
	r := request{binding: j.Predecessor, Roots: j.Roots}
	files := make([]fileState, len(j.Images))
	expected := s.Prior
	for k, x := range j.Images {
		i := slices.Index(paths[:], x.State.Path)
		// covers has already checked membership and order.
		f := x.State
		// Reconcile each recorded ancestry with the original directory set.
		parent := 0
		if i == 1 {
			parent = 1
		}
		missing := 0
		for k := parent; k >= 0 && s.Parents[k] == ""; k-- {
			missing++
		}
		if missing != f.MissingParents || missing == 0 && s.Parents[parent] != f.Parent {
			return false
		}
		action := "update"
		if f.Absent {
			action = "create"
		}
		r.Targets = append(r.Targets, target{Path: f.Path, Action: action, Parent: f.Parent, File: f.File, Before: x.Before, After: x.After})
		files[k] = f
		next := s.Planned[i]
		if next.Bytes != x.After || next.Digest != x.NewDigest || (!f.Absent && (x.OldDigest != sha256.Sum256([]byte(x.Before)) || next.State.Mode != f.Mode)) ||
			f.Absent && x.OldDigest != [sha256.Size]byte{} || k < len(s.Progress) && s.Progress[k] != next {
			return false
		}
		expected[i] = next
	}
	result := receipt{Operation: j.Operation, Review: j.Predecessor, Roots: j.Roots, Outputs: s.Planned}
	if !r.valid() || !safeFiles(r, files) || expected != s.Planned || !complete(result) {
		return false
	}
	if s.Verified != nil {
		return result.matches(s.Verified) && len(s.Progress) == len(j.Images) && s.Live == s.Planned && (s.Committed == nil || result.matches(s.Committed))
	}
	if s.Committed != nil {
		return false
	}
	return s.ordered()
}

func (s restart) ordered() bool {
	// Inspect the whole set first. A divergent earlier path must prevent
	// removal of even a perfectly matching later creation.
	// Ordered publication followed by reverse undo leaves only a prefix
	// of effects. Unchanged managed documents do not participate.
	// Each replacement waits for the preceding progress flush. Only
	// the last visible change can be ahead of the journal.
	visible := 0
	gap := false
	for i, d := range s.Live {
		if d == s.Prior[i] {
			if s.Prior[i] != s.Planned[i] {
				gap = true
			}
			continue
		}
		visible++
		if gap || visible > len(s.Progress)+1 || d != s.Planned[i] {
			return false
		}
	}
	return true
}

func (a *authority) recoverPending() outcome {
	a.mu.Lock()
	if a.busy {
		a.mu.Unlock()
		return stale
	}
	a.busy = true
	a.mu.Unlock()
	pending := true
	defer func() {
		a.mu.Lock()
		// A retry after an interrupted operation needs fresh confirmation.
		if pending {
			a.approvals = nil
		}
		a.busy = false
		a.mu.Unlock()
	}()
	store, ok := a.store.(recoveryStore)
	if !ok || !store.ready() || a.guard == nil || a.guard.unfinished() {
		return recoveryRequired
	}
	if !store.pending() {
		pending = false
		return unchanged
	}
	if inverse, ok := store.(inverseStore); ok {
		state, valid := inverse.snapshot()
		if !valid || state.Journal.Predecessor.Workspace != a.workspace || !state.ordered() ||
			!inverse.authorized(state.Journal.Predecessor, state.Journal.Roots) || !inverse.syncRestore() {
			return recoveryRequired
		}
		return finishRecovery(inverse, state, inverse.verifyInverse)
	}
	state, ok := store.snapshot()
	if !ok || state.Journal.Predecessor.Workspace != a.workspace || !state.consistent() ||
		!store.authorized(state.Journal.Predecessor, state.Journal.Roots) {
		return recoveryRequired
	}
	return finishRecovery(store, state, func(r receipt) bool { return matchesLive(store, r) })
}

// Both directions resume a verified transition once or undo its visible
// prefix in reverse order. Only the inverse can verify explicit removals.
func finishRecovery(store recoveryStore, state restart, verify func(receipt) bool) outcome {
	if state.Verified != nil {
		r := state.Verified.clone()
		if !verify(r) {
			return recoveryRequired
		}
		if state.Committed == nil && !store.commit(r.clone()) {
			return recoveryRequired
		}
		if !store.retire(r) {
			return recoveryRequired
		}
		return recovered
	}
	for i := len(paths) - 1; i >= 0; i-- {
		if state.Live[i] == state.Prior[i] {
			continue
		}
		if !store.restore(state, i) {
			return recoveryRequired
		}
		state.Live[i] = state.Prior[i]
	}
	if !store.clear(state) {
		return recoveryRequired
	}
	return recovered
}
