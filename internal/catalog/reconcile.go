package catalog

import "slices"

// Graph is a validated local snapshot. Existing Catalog components may
// lack Manifest, which is inventory evidence outside the document.
type Graph struct {
	Components []Component
	Edges      []Edge
}

// Declarations separates assertions from denials. Each polarity requires
// its own independent approval bound to the selected inventory.
type Declarations struct {
	Claims []Claim
	Review DeclarationReview
}

// Hold refers to positions in the original snapshots. A missing record
// has position -1. Never expose snapshot contents in scope diagnostics.
type Hold struct {
	Accepted, Edited int
	Reason           string
}

type Reconciliation struct {
	Disposition string
	Relationships
	ComponentHolds, EdgeHolds []Hold
	Added                     []Component
}

// Reconcile computes a local diff only. Supply the ordered Index result
// and fresh claims. No snapshot, approval or edge is carried forward.
func Reconcile(accepted, edited Graph, selected []Component, positive, negative Declarations) Reconciliation {
	r := Reconciliation{Disposition: "projected"}
	current := make(map[string]Component)
	for _, c := range selected {
		current[c.ID] = c
	}
	held := make(map[string]bool)
	before := make(map[string]bool)
	for _, p := range positions(accepted.Components, edited.Components, func(c Component) string { return c.ID }) {
		c, ok := current[p.key]
		switch {
		case !ok:
			p.Reason = "mapping_required"
		case p.Accepted < 0 || p.Edited < 0 || !sameComponent(accepted.Components[p.Accepted], edited.Components[p.Edited]):
			p.Reason = "component_edited"
		case !sameComponent(accepted.Components[p.Accepted], c) || !sameComponent(edited.Components[p.Edited], c):
			p.Reason = "identity_changed"
		}
		if p.Accepted >= 0 {
			before[p.key] = true
		}
		if p.Reason != "" {
			held[p.key] = true
			r.ComponentHolds = append(r.ComponentHolds, p.Hold)
		}
	}
	for _, c := range selected {
		if !before[c.ID] {
			r.Added = append(r.Added, c)
		}
	}

	editedLinks := make(map[Edge]bool)
	links := positions(accepted.Edges, edited.Edges, func(e Edge) Edge { return e })
	for _, p := range links {
		if p.Accepted < 0 || p.Edited < 0 {
			editedLinks[p.key] = true
		}
	}
	r.Relationships = reconcileClaims(selected, positive, negative, held, editedLinks)
	for _, p := range links {
		e := p.key
		_, source := current[e.Source]
		_, target := current[e.Target]
		switch {
		case !source:
			p.Reason = "missing_source"
		case !target:
			p.Reason = "missing_target"
		case editedLinks[e]:
			p.Reason = "edge_edited"
		default:
			if _, ok := slices.BinarySearchFunc(r.Edges, e, compareEdges); ok {
				continue
			}
			p.Reason = "edge_withheld"
		}
		r.EdgeHolds = append(r.EdgeHolds, p.Hold)
	}
	if len(r.ComponentHolds)+len(r.EdgeHolds) > 0 || slices.ContainsFunc(r.Findings, func(f Finding) bool { return f.Disposition == "review" }) {
		r.Disposition = "review"
	}
	return r
}

func sameComponent(a, b Component) bool {
	return a.Repository == b.Repository && a.Stack == b.Stack && a.Path == b.Path &&
		(a.Manifest == "" || b.Manifest == "" || a.Manifest == b.Manifest)
}

type position[K comparable] struct {
	key K
	Hold
}

// Pair unique snapshot records by identity, preserving accepted order
// followed by edited additions. Snapshot validation precedes this diff.
func positions[T any, K comparable](accepted, edited []T, key func(T) K) []position[K] {
	var pairs []position[K]
	seen := make(map[K]int)
	for i, v := range accepted {
		k := key(v)
		seen[k] = i
		pairs = append(pairs, position[K]{k, Hold{Accepted: i, Edited: -1}})
	}
	for i, v := range edited {
		k := key(v)
		if j, ok := seen[k]; ok {
			pairs[j].Edited = i
		} else {
			pairs = append(pairs, position[K]{k, Hold{Accepted: -1, Edited: i}})
		}
	}
	return pairs
}

func reconcileClaims(selected []Component, positive, negative Declarations, held map[string]bool, edits map[Edge]bool) Relationships {
	yes := checkDeclarations(selected, positive)
	no := checkDeclarations(selected, negative)
	blocked := make(map[Edge]string)
	for _, f := range yes.Findings {
		if f.Reason == "unreviewed_declaration" || f.Reason == "invalid_reference" || f.Reason == "stale_declaration" {
			blocked[f.Edge] = "declaration_changed"
		}
	}
	for _, f := range no.Findings {
		if f.Evidence == "declared" {
			blocked[f.Edge] = "opposing_declaration"
		}
	}
	var result Relationships
	for polarity, group := range []Relationships{yes, no} {
		for _, f := range group.Findings {
			switch {
			case f.Disposition != "projected":
				// Keep SF-23B's explanation for rejected claims.
			case polarity == 1:
				f.Disposition, f.Reason = "review", "reviewed_denial"
			case blocked[f.Edge] != "":
				f.Disposition, f.Reason = "review", blocked[f.Edge]
			case held[f.Source] || held[f.Target]:
				f.Disposition, f.Reason = "review", "identity_pending"
			case edits[f.Edge]:
				f.Disposition, f.Reason = "review", "edge_edited"
			default:
				result.Edges = append(result.Edges, f.Edge)
			}
			result.Findings = append(result.Findings, f)
		}
	}
	normalize(&result)
	return result
}

// A locator is outside the ID vocabulary. Do not resolve it or return
// any part of its claim. Distinguish changed pins from missing approval.
func checkDeclarations(selected []Component, d Declarations) Relationships {
	type reference struct {
		Edge
		Pointer string
	}
	pins := make(map[reference]bool)
	for _, c := range d.Review.Declarations {
		pins[reference{c.Edge, c.Pointer}] = true
	}
	var claims []Claim
	var findings []Finding
	for _, c := range d.Claims {
		switch {
		case !documentDigest.MatchString(c.Source):
			findings = append(findings, Finding{Disposition: "review", Reason: "out_of_scope_source"})
		case !documentDigest.MatchString(c.Target):
			findings = append(findings, Finding{Disposition: "review", Reason: "out_of_scope_target"})
		default:
			claims = append(claims, c)
		}
	}
	result := ReviewRelationships(selected, claims, d.Review)
	for i, f := range result.Findings {
		if f.Source == "" || f.Target == "" {
			result.Findings[i].Claim = Claim{}
		} else if f.Reason == "unreviewed_declaration" && pins[reference{f.Edge, f.Pointer}] {
			result.Findings[i].Reason = "stale_declaration"
		}
	}
	result.Findings = append(result.Findings, findings...)
	return result
}
