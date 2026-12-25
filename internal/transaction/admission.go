// Package transaction models local writer admission. It has no filesystem
// backend, portable authorization format or public apply operation.
package transaction

import (
	"slices"
	"sync"
)

// The coordinator supplies verified physical identities and validated SF-20
// values. The digest of the plan alone cannot identify the local operation.
type root struct{ Repository, Identity string }

type target struct {
	Path, Action string
	// Parent binds the verified ancestry, including absent directories.
	Parent, File  string
	Before, After string
}

type binding struct {
	Actor, Workspace, Name, Layout                         string
	Grants, Resources, Revision                            string
	PlanDigest, InputsDigest, PolicyDigest, BaselineDigest string
}

type request struct {
	binding
	Roots   []root
	Targets []target
}

func (r request) clone() request {
	r.Roots = slices.Clone(r.Roots)
	r.Targets = slices.Clone(r.Targets)
	return r
}

// Private comparison covers all local fields and exact byte strings.
// Hashes of portable evidence are computed by the trusted planner.
func (r request) matches(other request) bool {
	return r.binding == other.binding && slices.Equal(r.Roots, other.Roots) && slices.Equal(r.Targets, other.Targets)
}

func (r request) valid() bool {
	if r.Actor == "" || r.Workspace == "" || r.Name == "" || r.Grants == "" || r.Resources == "" || r.Revision == "" ||
		(r.Layout != "parent" && r.Layout != "independent") || len(r.Roots) == 0 || len(r.Targets) == 0 || len(r.Targets) > 3 {
		return false
	}
	for _, pin := range []string{r.PlanDigest, r.InputsDigest, r.PolicyDigest, r.BaselineDigest} {
		if len(pin) != 64 {
			return false
		}
		for _, c := range pin {
			if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
				return false
			}
		}
	}
	seen := map[string]bool{r.Workspace: true}
	for i, b := range r.Roots {
		if b.Repository == "" || b.Identity == "" || seen[b.Identity] || i > 0 && r.Roots[i-1].Repository >= b.Repository {
			return false
		}
		seen[b.Identity] = true
	}
	for i, t := range r.Targets {
		if i > 0 && r.Targets[i-1].Path >= t.Path || t.Parent == "" || t.After == "" {
			return false
		}
		switch t.Path {
		case ".tforge/catalog.yaml", ".tforge/profiles/engineering.yaml", ".tforge/workspace.yaml":
		default:
			return false
		}
		switch t.Action {
		case "create":
			if t.File != "" || t.Before != "" {
				return false
			}
		case "update":
			if t.File == "" || seen[t.File] || t.Before == "" || t.Before == t.After {
				return false
			}
			seen[t.File] = true
		default:
			return false
		}
	}
	return true
}

// outcome describes admission only. No receipt or successful publication
// can be inferred from admitted. Unknown values never authorize work.
type outcome uint8

const (
	unsafe           outcome = 3
	stale            outcome = 6
	recoveryRequired outcome = 7
	admitted         outcome = 8
)

// The trusted adapter must stop at an unsafe component before following it.
// conditional calls check once synchronously while protecting the whole
// comparison and simulated operation. False means protection failed.
// A separate path check followed by an unguarded operation cannot implement it.
type boundary interface {
	unfinished() bool
	inspect() observation
	conditional(check func(observation) outcome) bool
}

type observation struct {
	Files                                    []fileState // ordered, handle-bound metadata for protected staging
	Current                                  request
	Protected, Contained, Owned, Conditional bool
	Granted, Actionable                      bool
}

func validate(expected request, o observation) outcome {
	if !o.Protected || !o.Contained || !o.Owned || !o.Conditional {
		return unsafe
	}
	if !o.Granted || !o.Actionable || !expected.matches(o.Current) {
		return stale
	}
	return admitted
}

// All coordinators for one physical workspace share this protected state.
// Only the synthetic confirmation harness provisions the nonce table.
// Neither an exported plan nor a copy of its bytes can create an entry.
type authority struct {
	workspace string
	mu        sync.Mutex
	approvals map[*nonce]request
	busy      bool
	guard     boundary
	store     stagingStore // fixed for this authority, nil for admission-only rehearsals
}

type nonce struct{ marker byte }

// record is private to the protected authority. Only tests supply a
// simulated, already authenticated confirmation in this increment.
func (a *authority) record(r request) *nonce {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.store != nil && !a.store.ready() {
		return nil
	}
	if a.approvals == nil {
		a.approvals = make(map[*nonce]request)
	}
	id := new(nonce)
	a.approvals[id] = r.clone()
	return id
}

func (a *authority) reserve(id *nonce) (request, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	r, ok := a.approvals[id]
	// Retire the nonce even on contention or later failure. A new attempt
	// must go back through explicit confirmation and fresh observation.
	delete(a.approvals, id)
	if id == nil || !ok || a.busy || r.Workspace != a.workspace {
		return request{}, false
	}
	a.busy = true
	return r, true
}

func (a *authority) admit(id *nonce) outcome {
	return a.run(id, false)
}

// apply is private to the synthetic coordinator. Never resume an old
// staged operation here. Recovery owns any pre-existing intent.
func (a *authority) apply(id *nonce) outcome {
	return a.run(id, true)
}

func (a *authority) run(id *nonce, apply bool) outcome {
	expected, ok := a.reserve(id)
	if !ok {
		return stale
	}
	defer func() { a.mu.Lock(); a.busy = false; a.mu.Unlock() }()
	var publisher publicationStore
	if apply {
		publisher, ok = a.store.(publicationStore)
		if !ok {
			return unsafe
		}
	}
	if a.guard == nil || a.store != nil && !a.store.ready() {
		return unsafe
	}
	if a.guard.unfinished() || a.store != nil && a.store.pending() {
		return recoveryRequired
	}
	if !expected.valid() {
		return unsafe
	}
	first := a.guard.inspect()
	if result := validate(expected, first); result != admitted {
		return result
	}
	var files []fileState
	if a.store != nil {
		if !safeFiles(expected, first.Files) {
			return unsafe
		}
		files = slices.Clone(first.Files)
	}
	result := guardedComparison(a.guard, expected, files)
	if result != admitted || a.store == nil {
		return result
	}
	// Only private copies leave the guard. The writer remains exclusive
	// through the intent flush. Publication requires its own fresh guards.
	return stage(a.store, id, expected, files, publisher)
}

// Retire the check before admit releases the writer, even during a panic.
// A broken adapter may retain or race the callback. Serialize its calls
// with retirement and drop the reviewed bytes when the guard exits.
func guardedComparison(guard boundary, expected request, files []fileState) (result outcome) {
	var mu sync.Mutex
	used := false
	verdict := unsafe
	completed := false
	defer func() {
		mu.Lock()
		defer mu.Unlock()
		used = true
		expected = request{}
		files = nil
		if completed {
			result = verdict
		} else {
			result = unsafe
		}
	}()
	completed = guard.conditional(func(now observation) outcome {
		mu.Lock()
		defer mu.Unlock()
		if used {
			verdict = unsafe
			return unsafe
		}
		used = true
		verdict = validate(expected, now)
		if verdict == admitted && files != nil {
			if !safeFiles(expected, now.Files) {
				verdict = unsafe
			} else if !slices.Equal(files, now.Files) {
				verdict = stale
			}
		}
		return verdict
	})
	return
}
