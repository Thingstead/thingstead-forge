package catalog

import (
	"cmp"
	"regexp"
	"slices"
)

// Edge points from consumer to provider, exactly as declared.
type Edge struct{ Source, Relation, Target string }

type Claim struct {
	Edge
	Evidence, Document, Pointer string
}

// DeclarationReview comes separately from claims. The coordinator verifies
// the containing document, its pointers and approval for this inventory.
type DeclarationReview struct {
	Components   []Component
	Declarations []Claim
}

// Finding is local evidence. Unknown endpoints and unsafe references are
// omitted. Only Edges can pass into a portable projection.
type Finding struct {
	Claim
	Disposition, Reason string
}

type Relationships struct {
	Edges    []Edge
	Findings []Finding
}

var (
	documentDigest     = regexp.MustCompile(`^[0-9a-f]{64}$`)
	declarationPointer = regexp.MustCompile(`^(/[A-Za-z0-9_-]+)+$`)
)

// ReviewRelationships consumes the complete, ordered result of Index.
// Inventory hints are not claims. No reader or observation is enabled.
func ReviewRelationships(components []Component, claims []Claim, review DeclarationReview) Relationships {
	selected := make(map[string]bool, len(components))
	for _, c := range components {
		selected[c.ID] = true
	}
	approved := make(map[Claim]bool)
	if slices.Equal(components, review.Components) {
		for _, c := range review.Declarations {
			approved[c] = true
		}
	}

	var result Relationships
	for _, c := range claims {
		f := assess(c, selected, approved[c])
		result.Findings = append(result.Findings, f)
		if f.Disposition == "projected" {
			result.Edges = append(result.Edges, c.Edge)
		}
	}
	normalize(&result)
	return result
}

func normalize(result *Relationships) {
	slices.SortFunc(result.Edges, compareEdges)
	result.Edges = slices.Compact(result.Edges)
	slices.SortFunc(result.Findings, func(a, b Finding) int {
		return cmp.Or(compareEdges(a.Edge, b.Edge), cmp.Compare(a.Evidence, b.Evidence),
			cmp.Compare(a.Document, b.Document), cmp.Compare(a.Pointer, b.Pointer),
			cmp.Compare(a.Disposition, b.Disposition), cmp.Compare(a.Reason, b.Reason))
	})
	result.Findings = slices.Compact(result.Findings)
}

func compareEdges(a, b Edge) int {
	return cmp.Or(cmp.Compare(a.Source, b.Source), cmp.Compare(a.Relation, b.Relation), cmp.Compare(a.Target, b.Target))
}

func assess(c Claim, selected map[string]bool, approved bool) Finding {
	if !selected[c.Source] {
		c.Source = ""
	}
	if !selected[c.Target] {
		c.Target = ""
	}
	if c.Relation != "consumesApi" {
		c.Relation = ""
	}
	if !documentDigest.MatchString(c.Document) {
		c.Document = ""
	}
	if !declarationPointer.MatchString(c.Pointer) {
		c.Pointer = ""
	}
	switch c.Evidence {
	case "declared", "detected", "observed", "inferred":
	default:
		c.Evidence = ""
	}

	f := Finding{Claim: c, Disposition: "review"}
	switch {
	case c.Source == "":
		f.Reason = "unresolved_source"
	case c.Target == "":
		f.Reason = "unresolved_target"
	case c.Relation == "":
		f.Reason = "unsupported_relation"
	case c.Source == c.Target:
		f.Reason = "self_link"
	case c.Evidence == "inferred":
		f.Reason = "suggestion"
	case c.Evidence == "detected":
		f.Reason = "reader_unavailable"
	case c.Evidence == "observed":
		f.Reason = "unverified_observation"
	case c.Evidence != "declared":
		f.Reason = "unsupported_evidence"
	case c.Document == "" || c.Pointer == "":
		f.Reason = "invalid_reference"
	case !approved:
		f.Reason = "unreviewed_declaration"
	default:
		f.Disposition, f.Reason = "projected", "reviewed_declaration"
	}
	return f
}
