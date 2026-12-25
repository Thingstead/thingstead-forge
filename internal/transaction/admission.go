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
}

type nonce struct{ marker byte }

// record is private to the protected authority. Only tests supply a
// simulated, already authenticated confirmation in this increment.
func (a *authority) record(r request) *nonce {
	a.mu.Lock()
	defer a.mu.Unlock()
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
	expected, ok := a.reserve(id)
	if !ok {
		return stale
	}
	defer func() { a.mu.Lock(); a.busy = false; a.mu.Unlock() }()
	if a.guard == nil {
		return unsafe
	}
	if a.guard.unfinished() {
		return recoveryRequired
	}
	if !expected.valid() {
		return unsafe
	}
	if result := validate(expected, a.guard.inspect()); result != admitted {
		return result
	}
	// Model the last guarded comparison. SF-28B and C own private staging
	// and publication. No writer lease escapes this critical section.
	return guardedComparison(a.guard, expected)
}

// Retire the check before admit releases the writer, even during a panic.
// A broken adapter may retain or race the callback. Serialize its calls
// with retirement and drop the reviewed bytes when the guard exits.
func guardedComparison(guard boundary, expected request) (result outcome) {
	var mu sync.Mutex
	used := false
	verdict := unsafe
	completed := false
	defer func() {
		mu.Lock()
		defer mu.Unlock()
		used = true
		expected = request{}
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
		return verdict
	})
	return
}
