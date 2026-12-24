package catalog

import (
	"encoding/json"
	"regexp"
	"slices"
	"unicode/utf8"
)

type Metadata struct{ Name, Version string }

type Link struct {
	Edge
	Evidence string
}

// Snapshot retains the fields outside Graph that a projection must not
// silently replace. A nil snapshot means the destination is absent.
type Snapshot struct {
	Metadata
	Components    []Component
	Relationships []Link
}

// Mapping is an independently reviewed prior ID to current digest pair.
type Mapping struct{ Prior, Current string }

type Request struct {
	Roots []Root
	Metadata
	Accepted, Edited   *Snapshot
	ReviewedMappings   []Mapping
	Positive, Negative Declarations
}

type Projection struct {
	Reconciliation
	Reason    string
	Candidate []byte
	Changed   bool
}

var token = regexp.MustCompile(`^[a-zA-Z0-9_-][a-zA-Z0-9._-]*$`)

// Preview recomputes identity and declaration checks from fresh inputs.
// Only a clean projection has document bytes. Changed compares logical
// documents, leaving formatting and destination ownership to the caller.
func Preview(q Request) Projection {
	nodes, err := Index(q.Roots)
	if err != nil {
		return invalid(err.Error())
	}
	if !validMetadata(q.Metadata) {
		return invalid("invalid_metadata")
	}
	before, ok := snapshotGraph(q.Accepted)
	if !ok {
		return invalid("invalid_snapshot")
	}
	edited, ok := snapshotGraph(q.Edited)
	if !ok {
		return invalid("invalid_snapshot")
	}
	if !mapIdentities(before, edited, nodes, q.ReviewedMappings) {
		return invalid("invalid_mapping")
	}

	p := Projection{Reconciliation: Reconcile(before, edited, nodes, q.Positive, q.Negative)}
	switch {
	case (q.Accepted == nil) != (q.Edited == nil):
		p.Disposition, p.Reason = "review", "destination_changed"
	case q.Edited != nil && (q.Accepted.Metadata != q.Edited.Metadata || q.Edited.Metadata != q.Metadata):
		p.Disposition, p.Reason = "review", "metadata_changed"
	case hasOtherEvidence(q.Accepted) || hasOtherEvidence(q.Edited):
		p.Disposition, p.Reason = "review", "evidence_pending"
	}
	if p.Disposition == "review" {
		return p
	}
	p.Candidate = encodeCatalog(q.Metadata, nodes, p.Edges)
	p.Changed = q.Edited == nil || len(q.ReviewedMappings) > 0 || len(p.Added) > 0 || len(p.Edges) != len(edited.Edges)
	return p
}

func invalid(reason string) Projection {
	return Projection{Reconciliation: Reconciliation{Disposition: "invalid"}, Reason: reason}
}

func validMetadata(m Metadata) bool {
	return token.MatchString(m.Name) && (m.Version == "" || token.MatchString(m.Version))
}

func hasOtherEvidence(s *Snapshot) bool {
	return s != nil && slices.ContainsFunc(s.Relationships, func(l Link) bool { return l.Evidence != "declared" })
}

func snapshotGraph(s *Snapshot) (Graph, bool) {
	if s == nil {
		return Graph{}, true
	}
	if !validMetadata(s.Metadata) {
		return Graph{}, false
	}
	ids := make(map[string]bool)
	for _, c := range s.Components {
		// Existing IDs are opaque local keys. Compare them exactly, even
		// when they contain slashes. Only Index supplies output IDs.
		if c.ID == "" || !utf8.ValidString(c.ID) || ids[c.ID] {
			return Graph{}, false
		}
		if !repositoryID.MatchString(c.Repository) || !token.MatchString(c.Stack) ||
			(c.Path != "." && !relativePath.MatchString(c.Path)) || (c.Manifest != "" && !relativePath.MatchString(c.Manifest)) {
			return Graph{}, false
		}
		ids[c.ID] = true
	}
	g := Graph{Components: slices.Clone(s.Components)}
	seen := make(map[Edge]bool)
	for _, l := range s.Relationships {
		if !ids[l.Source] || !ids[l.Target] || l.Relation == "" || seen[l.Edge] {
			return Graph{}, false
		}
		switch l.Evidence {
		case "declared", "observed", "detected", "inferred":
		default:
			return Graph{}, false
		}
		seen[l.Edge] = true
		g.Edges = append(g.Edges, l.Edge)
	}
	return g, true
}

// Include implicit unchanged IDs in the injectivity check. Resolve only
// snapshot references. Fresh claims must independently name current IDs.
func mapIdentities(before, edited Graph, nodes []Component, mappings []Mapping) bool {
	current := make(map[string]bool)
	for _, c := range nodes {
		current[c.ID] = true
	}
	prior := make(map[string]bool)
	for _, c := range before.Components {
		prior[c.ID] = true
	}
	occupied := make(map[string]bool)
	for _, c := range edited.Components {
		occupied[c.ID] = true
	}
	mapped := make(map[string]string)
	for _, m := range mappings {
		if !prior[m.Prior] || current[m.Prior] || mapped[m.Prior] != "" || !current[m.Current] || prior[m.Current] || occupied[m.Current] {
			return false
		}
		occupied[m.Current] = true
		mapped[m.Prior] = m.Current
	}
	replace := func(id string) string {
		if target, ok := mapped[id]; ok {
			return target
		}
		return id
	}
	for _, g := range []Graph{before, edited} {
		for i, c := range g.Components {
			g.Components[i].ID = replace(c.ID)
		}
		for i, e := range g.Edges {
			g.Edges[i].Source = replace(e.Source)
			g.Edges[i].Target = replace(e.Target)
		}
	}
	return true
}

// encodeCatalog emits the SF-20 canonical structured value. Only checked
// fields enter this adapter. Maps of strings and slices cannot fail to encode.
func encodeCatalog(m Metadata, nodes []Component, edges []Edge) []byte {
	metadata := map[string]string{"name": m.Name}
	if m.Version != "" {
		metadata["version"] = m.Version
	}
	components := make([]map[string]string, len(nodes))
	for i, c := range nodes {
		components[i] = map[string]string{"id": c.ID, "path": c.Path, "repository": c.Repository, "stack": c.Stack}
	}
	links := make([]map[string]string, len(edges))
	for i, e := range edges {
		links[i] = map[string]string{"source": e.Source, "relation": e.Relation, "target": e.Target, "evidence": "declared"}
	}
	data, _ := json.Marshal(map[string]any{"apiVersion": "factory/v1alpha1", "kind": "Catalog", "metadata": metadata, "spec": map[string]any{"components": components, "relationships": links}})
	return data
}
