package reconciliation

import (
	"cmp"
	"encoding/json"
	"maps"
	"path"
	"reflect"
	"slices"
)

// Private projections at the coordinator boundary. Authority binds the
// actor, workspace, live destination identities, grants and proof inputs.
// It is a local fingerprint, never a credential or a portable plan.
type rehearsal struct {
	Prior             *baseline
	Files             snapshots
	Fresh             scan
	Context           contextView
	Authority         string
	Planned           documents // complete, schema-checked candidate bytes
	Recovering        bool
	EvidenceSupported bool
}

type decisionKind string

const (
	filesDecision    decisionKind = "owned-files"
	evidenceDecision decisionKind = "evidence-only"
)

type transition struct {
	Revision, Before, After, Reasons, Authority string
	Kind                                        decisionKind
	EvidencePending                             bool
}
type preview struct {
	Assessment assessment
	Binding    transition
	Targets    []string
	Exit       int
}

// Detached canonical records make equivalent reordered scans identical.
// No map keyed by a private component tuple enters the JSON encoding.
func canonicalScan(s scan) scan {
	x, _ := normalize(s) // assess already validated both scans
	s.Roots = slices.Clone(s.Roots)
	slices.SortFunc(s.Roots, func(a, b root) int { return cmp.Compare(a.Repository, b.Repository) })
	s.Facts = nil
	for _, f := range x.facts {
		s.Facts = append(s.Facts, *f)
	}
	slices.SortFunc(s.Facts, func(a, b fact) int {
		return cmp.Or(cmp.Compare(a.Repository, b.Repository), cmp.Compare(a.Stack, b.Stack), cmp.Compare(a.Path, b.Path), cmp.Compare(a.Practice, b.Practice))
	})
	return s
}

func snapshotID(s scan, docs documents, roots map[string]string, preset localBundle) string {
	var pins [3]string
	for i, img := range docs {
		pins[i] = digest(img.Raw)
	}
	// All fields have a closed JSON representation. Raw document hashes
	// include whitespace and comments. Local root identities stay protected.
	data, err := json.Marshal(struct {
		Evidence scan
		Files    [3]string
		Roots    map[string]string
		Preset   localBundle
	}{canonicalScan(s), pins, roots, preset})
	if err != nil {
		return ""
	}
	return digest(string(data))
}

// This rehearsal only permits additive repository and component edits.
// Check the planner's output by stripping exactly the explained additions.
// Everything else must still agree with the accepted document.
func additionsOnly(before, after image, i int, field string, added map[string]any, rank map[string]int) bool {
	if len(added) == 0 {
		return before == after
	}
	if after.Absent {
		return false
	}
	old := document(before.Raw, resources[i].kind)
	proposed := document(after.Raw, resources[i].kind)
	if old == nil || proposed == nil {
		return false
	}
	spec := proposed["spec"].(object)
	rows, ok := spec[field].([]any)
	if !ok {
		return false
	}
	kept := []any{}
	previous := ""
	for _, row := range rows {
		id, _ := row.(string)
		if i == catalogFile {
			node, _ := row.(object)
			id, _ = node["id"].(string)
		}
		if id == "" {
			return false
		}
		if i == catalogFile {
			// Ranks start at one. An unknown ID cannot prove canonical order.
			if rank[id] <= rank[previous] {
				return false
			}
		} else if id <= previous {
			return false
		}
		previous = id
		if expected, exists := added[id]; exists {
			if !reflect.DeepEqual(row, expected) {
				return false
			}
			delete(added, id)
		} else {
			kept = append(kept, row)
		}
	}
	spec[field] = kept
	return len(added) == 0 && reflect.DeepEqual(old, proposed)
}

func (r rehearsal) matchesPlan(a assessment) bool {
	nodes, repos := map[string]any{}, map[string]any{}
	for _, d := range a.Changes.Evidence.Changes {
		switch d.Reason {
		case bindingAdded:
			repos[d.Repository] = d.Repository
		case nodeAdded:
			if d.Fresh.Stack != "mise" {
				nodes[d.Component] = object{"id": d.Component, "path": path.Dir(d.Path), "repository": d.Repository, "stack": d.Fresh.Stack}
			}
		}
	}
	// SF-23 orders by repository, stack and manifest, not projected
	// directory or digest. Multiple practices share a component rank.
	var rank map[string]int
	if len(nodes) > 0 {
		rank = make(map[string]int)
		for i, f := range canonicalScan(r.Fresh).Facts {
			rank[f.id()] = i + 1
		}
	}
	return r.Planned[profileFile] == r.Files.Current[profileFile] &&
		additionsOnly(r.Files.Current[catalogFile], r.Planned[catalogFile], catalogFile, "components", nodes, rank) &&
		additionsOnly(r.Files.Current[workspaceFile], r.Planned[workspaceFile], workspaceFile, "repositories", repos, nil)
}

func refusal(exit int) preview {
	return preview{Assessment: assessment{Outcome: blocked, InvalidatesApproval: true}, Exit: exit}
}

// SF-27 consumers receive the same logical preview in either mode.
// A preview carries no consent. A partial preview cannot advance the
// entire baseline while a human edit is still held.
func (r rehearsal) inspect() preview {
	if r.Recovering {
		return refusal(7)
	}
	a := assess(r.Prior, r.Files, r.Fresh, r.Context)
	p := preview{Assessment: a}
	if a.Outcome != propose {
		return p
	}
	if len(a.Changes.Files) != 0 {
		p.Assessment.Outcome = review
		return p
	}
	if !pin.MatchString(r.Authority) || !r.matchesPlan(a) {
		return refusal(6)
	}
	for i, img := range r.Planned {
		if img != r.Files.Current[i] {
			p.Targets = append(p.Targets, resources[i].path)
		}
	}
	kind := filesDecision
	if len(p.Targets) == 0 {
		kind = evidenceDecision
	}
	changes, err := json.Marshal(a)
	if err != nil {
		return refusal(6)
	}
	p.Binding = transition{
		EvidencePending: kind == evidenceDecision && !r.EvidenceSupported,
		Revision:        r.Prior.Revision, Kind: kind, Authority: r.Authority, Reasons: digest(string(changes)),
		Before: snapshotID(r.Prior.Scan, r.Files.Accepted, r.Context.Before, a.PreviousBundle),
		After:  snapshotID(r.Fresh, r.Planned, r.Context.Now, a.CurrentBundle),
	}
	if p.Binding.Before == "" || p.Binding.After == "" || p.Binding.Before == p.Binding.After {
		return refusal(6)
	}
	return p
}

type reply uint8

const (
	readOnly reply = iota
	deferReview
	approveFiles
	approveEvidence
)

// The trusted coordinator supplies a current, complete SF-27 decision.
// The returned preview is an assessment, never a writer capability.
func (r rehearsal) recheck(displayed transition, answer reply) preview {
	p := r.inspect()
	if answer == readOnly || p.Exit != 0 {
		return p
	}
	// Loss of support may only downgrade a matching request to pending.
	// Never upgrade a pending decision when support becomes available.
	if p.Binding.EvidencePending && answer == approveEvidence {
		displayed.EvidencePending = true
	}
	if p.Assessment.Outcome != propose || displayed != p.Binding {
		// Preserve the newly observed differences for a fresh review,
		// but never return a replacement approval binding on this path.
		p.Assessment.Outcome = blocked
		p.Assessment.InvalidatesApproval = true
		p.Binding = transition{}
		p.Targets = nil
		p.Exit = 6
		return p
	}
	switch answer {
	case deferReview:
		p.Assessment.Outcome = review
	case approveFiles:
		if p.Binding.Kind != filesDecision {
			return refusal(6)
		}
	case approveEvidence:
		if p.Binding.Kind != evidenceDecision {
			return refusal(6)
		}
		if p.Binding.EvidencePending {
			p.Assessment.Outcome = review
		}
	default:
		return refusal(6)
	}
	return p
}

// Only a protected SF-28 confirmation can supply this projection after
// durable verification. This package never commits or consumes approval.
type confirmation struct {
	Binding  transition
	Revision string
	Outputs  documents
	Verified bool
}

// Reconstruct the already committed revision, then require identical
// inputs to yield an empty assessment before returning it to the caller.
func (r rehearsal) replay(displayed transition, answer reply, done confirmation) (*baseline, preview) {
	p := r.recheck(displayed, answer)
	if p.Assessment.Outcome != propose {
		return nil, p
	}
	if (answer != approveFiles && answer != approveEvidence) || !done.Verified || done.Binding != p.Binding || done.Outputs != r.Planned || done.Revision == "" || done.Revision == r.Prior.Revision {
		return nil, refusal(6)
	}
	next := &baseline{Revision: done.Revision, Scan: canonicalScan(r.Fresh), Config: configuration{Safe: true, Owned: true}, Overrides: maps.Clone(r.Prior.Overrides)}
	for i, img := range done.Outputs {
		next.Config.Digests[i] = digest(img.Raw)
	}
	r.Prior = next
	r.Files.Accepted, r.Files.Current = done.Outputs, done.Outputs
	r.Context.Accepted = p.Assessment.CurrentBundle.Pin
	r.Context.Before = maps.Clone(r.Context.Now)
	repeat := r.inspect()
	if repeat.Assessment.Outcome != unchanged {
		return nil, refusal(6)
	}
	return next, repeat
}
