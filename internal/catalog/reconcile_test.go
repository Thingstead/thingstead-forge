package catalog

import (
	"slices"
	"strings"
	"testing"
)

func reviewed(nodes []Component, c Claim) Declarations {
	return Declarations{[]Claim{c}, DeclarationReview{slices.Clone(nodes), []Claim{c}}}
}

func TestReconcile(t *testing.T) {
	for _, tc := range []struct {
		name, reason string
		source       bool
		locator      string
	}{
		{"SF-23-17", "unresolved_target", false, strings.Repeat("0", 64)},
		{"SF-23-18", "unresolved_source", true, strings.Repeat("0", 64)},
		{"SF-23-19", "out_of_scope_target", false, "../private/service"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			nodes, c := relationshipInputs(t)
			if tc.source {
				c.Source = tc.locator
			} else {
				c.Target = tc.locator
			}
			g := Graph{Components: nodes}
			got := Reconcile(g, g, nodes, reviewed(nodes, c), Declarations{})
			if got.Disposition != "review" || len(got.Edges)+len(got.ComponentHolds)+len(got.EdgeHolds)+len(got.Added) != 0 || !slices.Equal(got.Findings, []Finding{{Disposition: "review", Reason: tc.reason}}) {
				t.Fatalf("%+v", got)
			}
		})
	}
	for _, tc := range []struct {
		name   string
		old    int
		reason string
		change func([]Root) []Root
	}{
		{"SF-23-20", 3, "", func(r []Root) []Root {
			for i, p := range r[1].Projects {
				if p.Manifest == "web/package.json" {
					r[1].Projects[i].Manifest = "client/package.json"
				}
			}
			r[1].Checkout = 5
			return r
		}},
		{"SF-23-21", 0, "missing_target", func(r []Root) []Root { r[0].Repository = "demo/backend"; return r }},
		{"SF-23-22", 0, "missing_target", func(r []Root) []Root { return r[1:] }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			nodes, c := relationshipInputs(t)
			g := Graph{Components: slices.Clone(nodes)}
			if tc.reason != "" {
				g.Edges = []Edge{c.Edge}
			}
			next, err := Index(tc.change(baseline(t)))
			if err != nil {
				t.Fatal(err)
			}
			got := Reconcile(g, g, next, reviewed(nodes, c), Declarations{})
			if got.Disposition != "review" || len(got.Edges) != 0 || !slices.Equal(got.ComponentHolds, []Hold{{tc.old, tc.old, "mapping_required"}}) || !slices.Equal(nodes, g.Components) {
				t.Fatalf("%+v", got)
			}
			if tc.reason != "" && (!slices.Equal(got.EdgeHolds, []Hold{{0, 0, tc.reason}}) || !slices.Equal(g.Edges, []Edge{c.Edge})) {
				t.Fatalf("%+v", got)
			}
			if len(next) == 4 {
				i := slices.IndexFunc(next, func(v Component) bool { return !slices.Contains(nodes, v) })
				if i < 0 || !slices.Equal(got.Added, []Component{next[i]}) || next[i].ID == nodes[tc.old].ID {
					t.Fatalf("%+v", got)
				}
			} else if len(got.Added) != 0 {
				t.Fatalf("%+v", got)
			}
		})
	}
	t.Run("SF-23-23", func(t *testing.T) {
		nodes, c := relationshipInputs(t)
		g := Graph{Components: nodes}
		no := c
		no.Document = strings.Repeat("a", 64)
		got := Reconcile(g, g, nodes, reviewed(nodes, c), reviewed(nodes, no))
		if got.Disposition != "review" || len(got.Edges) != 0 || len(got.Findings) != 2 || !slices.Contains(got.Findings, Finding{c, "review", "opposing_declaration"}) || !slices.Contains(got.Findings, Finding{no, "review", "reviewed_denial"}) {
			t.Fatalf("%+v", got)
		}
	})
	t.Run("SF-23-24", func(t *testing.T) {
		nodes, c := relationshipInputs(t)
		g := Graph{Components: nodes}
		d := reviewed(nodes, c)
		d.Claims[0].Document = strings.Repeat("f", 64)
		got := Reconcile(g, g, nodes, d, Declarations{})
		if got.Disposition != "review" || len(got.Edges) != 0 || !slices.Equal(got.Findings, []Finding{{d.Claims[0], "review", "stale_declaration"}}) {
			t.Fatalf("%+v", got)
		}
		d.Claims = append(d.Claims, c)
		if got := Reconcile(g, g, nodes, d, Declarations{}); len(got.Edges) != 0 {
			t.Fatalf("%+v", got)
		}
	})
}

func TestReconcileExisting(t *testing.T) {
	nodes, c := relationshipInputs(t)
	g := Graph{nodes, []Edge{c.Edge}}
	d := reviewed(nodes, c)
	got := Reconcile(g, g, nodes, d, Declarations{})
	if got.Disposition != "projected" || !slices.Equal(got.Edges, g.Edges) || len(got.Added) != 0 {
		t.Fatalf("%+v", got)
	}
	edited := Graph{Components: slices.Clone(nodes)}
	got = Reconcile(g, edited, nodes, d, Declarations{})
	if got.Disposition != "review" || len(got.Edges) != 0 || !slices.Equal(got.EdgeHolds, []Hold{{0, -1, "edge_edited"}}) {
		t.Fatalf("%+v", got)
	}
	edited.Edges = g.Edges
	edited.Components[0].Path = "custom"
	got = Reconcile(g, edited, nodes, d, Declarations{})
	if got.Disposition != "review" || len(got.Edges) != 0 || !slices.Equal(got.ComponentHolds, []Hold{{0, 0, "component_edited"}}) {
		t.Fatalf("%+v", got)
	}
}

func TestReconcileMissingAcceptedManifest(t *testing.T) {
	nodes, c := relationshipInputs(t)
	accepted := Graph{slices.Clone(nodes), []Edge{c.Edge}}
	accepted.Components[0].Manifest = ""
	for _, tc := range []struct {
		name, editedManifest string
		conflict             bool
	}{
		{"conflicting_edited_manifest", "Other.csproj", true},
		{"matching_edited_manifest", "Api.csproj", false},
		{"both_historical_manifests_absent", "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			edited := Graph{slices.Clone(nodes), []Edge{c.Edge}}
			edited.Components[0].Manifest = tc.editedManifest
			got := Reconcile(accepted, edited, nodes, reviewed(nodes, c), Declarations{})
			if tc.conflict {
				if got.Disposition != "review" || len(got.Edges) != 0 ||
					!slices.Equal(got.ComponentHolds, []Hold{{0, 0, "identity_changed"}}) ||
					!slices.Equal(got.EdgeHolds, []Hold{{0, 0, "edge_withheld"}}) ||
					!slices.Equal(got.Findings, []Finding{{c, "review", "identity_pending"}}) {
					t.Fatalf("%+v", got)
				}
				return
			}
			if got.Disposition != "projected" || len(got.ComponentHolds)+len(got.EdgeHolds) != 0 ||
				!slices.Equal(got.Edges, []Edge{c.Edge}) ||
				!slices.Equal(got.Findings, []Finding{{c, "projected", "reviewed_declaration"}}) {
				t.Fatalf("%+v", got)
			}
		})
	}
}
