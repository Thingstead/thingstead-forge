package transaction

import "slices"

// Derive a private preview only from a complete, accepted forward
// transition and a newly evaluated binding. Never reinstate old grants.
// Inverse actions deliberately fail the forward request validator.
func inverseOf(history restart, current binding) (request, bool) {
	r := history.Committed
	if r == nil || !history.consistent() || current.Workspace != r.Review.Workspace ||
		current.Name != r.Review.Name || current.Layout != r.Review.Layout ||
		current.Revision == r.Review.Revision || current.PlanDigest == r.Review.PlanDigest {
		return request{}, false
	}
	// Check the current pins and actor using the original forward shape.
	plan := request{binding: current, Roots: slices.Clone(r.Roots)}
	for _, x := range history.Journal.Images {
		f := x.State
		action := "update"
		if f.Absent {
			action = "create"
		}
		plan.Targets = append(plan.Targets, target{f.Path, action, f.Parent, f.File, x.Before, x.After})
	}
	if !plan.valid() {
		return request{}, false
	}
	for k, t := range plan.Targets {
		d := r.Outputs[slices.Index(paths[:], t.Path)]
		action := "restore"
		if t.Action == "create" {
			action = "remove"
		}
		plan.Targets[k] = target{t.Path, action, d.State.Parent, d.State.File, d.Bytes, t.Before}
	}
	return plan, true
}

// A direction-specific store authenticates the retained history, verifies
// the whole live set inside every effect and binds the new operation to
// its own private journal. Missing files are valid only for owned removals.
type inverseStore interface {
	recoveryStore
	preview() (request, bool)
	writeInverse(restart, int) bool
	verifyInverse(receipt) bool
	syncRestore() bool
}

func (a *authority) applyInverse(id *nonce) outcome {
	expected, ok := a.reserve(id)
	if !ok {
		return stale
	}
	defer func() { a.mu.Lock(); a.busy = false; a.mu.Unlock() }()
	s, ok := a.store.(inverseStore)
	if !ok || !s.ready() || a.guard == nil {
		return unsafe
	}
	if s.pending() || a.guard.unfinished() {
		return recoveryRequired
	}
	fresh, ok := s.preview()
	if !ok || !fresh.matches(expected) {
		return stale
	}
	o := a.guard.inspect()
	if result := validate(expected, o); result != admitted {
		return result
	}
	if !safeFiles(expected, o.Files) {
		return unsafe
	}
	files := slices.Clone(o.Files)
	if result := guardedComparison(a.guard, expected, files); result != admitted {
		return result
	}
	if fresh, ok = s.preview(); !ok || !fresh.matches(expected) {
		return stale
	}
	if result := stage(s, id, expected, files, nil); result != staged {
		return result
	}
	state, ok := s.snapshot()
	if !ok || state.Live != state.Prior || state.Verified != nil || len(state.Progress) != 0 {
		return recoveryRequired
	}
	for _, t := range expected.Targets {
		i := slices.Index(paths[:], t.Path)
		if i < 0 || !s.writeInverse(state, i) {
			return recoveryRequired
		}
		state.Live[i] = state.Planned[i]
	}
	r := receipt{Operation: state.Journal.Operation, Review: expected.binding, Roots: slices.Clone(expected.Roots), Outputs: state.Planned}
	if !s.verifyInverse(r) || !s.mark(r.clone()) || !s.commit(r.clone()) || !s.retire(r) {
		return recoveryRequired
	}
	return committed
}
