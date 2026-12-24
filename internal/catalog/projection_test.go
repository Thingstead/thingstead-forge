package catalog

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"slices"
	"testing"
)

func replay(t *testing.T) Request {
	t.Helper()
	var doc struct {
		Metadata Metadata
		Spec     Snapshot
	}
	fixture(t, "catalog", &doc)
	doc.Spec.Metadata = doc.Metadata
	edited := doc.Spec
	edited.Components = slices.Clone(doc.Spec.Components)
	return Request{Roots: baseline(t), Metadata: doc.Metadata, Accepted: &doc.Spec, Edited: &edited}
}

func extended(t *testing.T) Request {
	t.Helper()
	q := replay(t)
	var overlay struct{ AddFiles map[string]string }
	fixture(t, "onboarding", &overlay)
	if overlay.AddFiles["app/admin/package.json"] == "" {
		t.Fatal("missing overlay")
	}
	q.Roots[1].Projects = append(q.Roots[1].Projects, Project{"node", "admin/package.json"})
	q.Roots[0].Checkout, q.Roots[1].Checkout = 10, 20
	slices.Reverse(q.Roots)
	return q
}

func projected(t *testing.T, p Projection, changed bool) Snapshot {
	t.Helper()
	var doc struct {
		Metadata Metadata
		Spec     Snapshot
	}
	if p.Disposition != "projected" || p.Changed != changed || json.Unmarshal(p.Candidate, &doc) != nil {
		t.Fatalf("projection %+v", p)
	}
	doc.Spec.Metadata = doc.Metadata
	return doc.Spec
}

func withheld(t *testing.T, p Projection, disposition string) {
	t.Helper()
	if p.Disposition != disposition || p.Changed || p.Candidate != nil {
		t.Fatalf("unexpected projection %+v", p)
	}
}

func TestPreview(t *testing.T) {
	for name, path := range map[string]string{"SF-23-25": "/private/go.mod", "SF-23-26": "tools/../go.mod"} {
		t.Run(name, func(t *testing.T) {
			q := replay(t)
			q.Roots[1].Projects = append(q.Roots[1].Projects, Project{"go", path})
			got := Preview(q)
			withheld(t, got, "invalid")
			if got.Reason != "invalid_inventory" || len(got.Added) != 0 {
				t.Fatal("unsafe diagnostic or partial projection")
			}
		})
	}
	t.Run("SF-23-27", func(t *testing.T) {
		q := extended(t)
		p := Preview(q)
		got := projected(t, p, true)
		if len(got.Components) != 5 || len(got.Relationships) != 0 || len(p.Added) != 1 || p.Added[0].Manifest != "admin/package.json" || got.Components[3].ID != p.Added[0].ID {
			t.Fatalf("%+v", got)
		}
		if !slices.Equal(slices.Delete(got.Components, 3, 4), q.Accepted.Components) {
			t.Fatal("baseline changed")
		}
	})
	t.Run("SF-23-28", func(t *testing.T) {
		q := extended(t)
		nodes, err := Index(q.Roots)
		if err != nil {
			t.Fatal(err)
		}
		_, web := relationshipInputs(t)
		admin := web
		admin.Source = nodes[3].ID
		if admin.Source < web.Source {
			admin, web = web, admin
		}
		data, err := json.Marshal([]Edge{admin.Edge, web.Edge})
		if err != nil {
			t.Fatal(err)
		}
		admin.Document = fmt.Sprintf("%x", sha256.Sum256(data))
		web.Document = admin.Document
		admin.Pointer, web.Pointer = "/0", "/1"
		claims := []Claim{admin, web}
		q.Positive = Declarations{claims, DeclarationReview{nodes, slices.Clone(claims)}}
		p := Preview(q)
		got := projected(t, p, true)
		want := []Link{{web.Edge, "declared"}, {admin.Edge, "declared"}}
		if !slices.Equal(got.Relationships, want) {
			t.Fatalf("%+v", got)
		}
		slices.Reverse(q.Positive.Claims)
		slices.Reverse(q.Roots)
		q.Accepted, q.Edited = &got, &got
		if again := Preview(q); again.Changed || !bytes.Equal(again.Candidate, p.Candidate) {
			t.Fatal("unstable linked replay")
		}
	})
	t.Run("SF-23-29", func(t *testing.T) {
		q := replay(t)
		q.Accepted.Components[3].ID = "web"
		q.Edited.Components[3].ID = "web"
		q.Edited.Components[3].Path = "client"
		got := Preview(q)
		withheld(t, got, "review")
		if !slices.Equal(got.ComponentHolds, []Hold{{3, 3, "mapping_required"}}) || q.Edited.Components[3].Path != "client" || q.Edited.Components[3].ID != "web" {
			t.Fatalf("%+v", got)
		}
	})
	t.Run("SF-23-30", func(t *testing.T) {
		q := replay(t)
		id := q.Accepted.Components[0].ID
		for _, s := range []*Snapshot{q.Accepted, q.Edited} {
			s.Components[0].ID = "api"
			s.Components[3].ID = "web"
		}
		q.ReviewedMappings = []Mapping{{"api", id}, {"web", id}}
		p := Preview(q)
		withheld(t, p, "invalid")
		if p.Reason != "invalid_mapping" {
			t.Fatal(p.Reason)
		}
	})
	t.Run("SF-23-31", func(t *testing.T) {
		q := replay(t)
		nodes, c := relationshipInputs(t)
		c.Relation = "other"
		q.Positive = reviewed(nodes, c)
		p := Preview(q)
		withheld(t, p, "review")
		if len(p.Findings) != 1 || p.Findings[0].Reason != "unsupported_relation" || len(p.Edges) != 0 {
			t.Fatalf("%+v", p)
		}
	})
	t.Run("SF-23-32", func(t *testing.T) {
		q := replay(t)
		var doc any
		fixture(t, "catalog", &doc)
		want, err := json.Marshal(doc)
		if err != nil {
			t.Fatal(err)
		}
		p := Preview(q)
		projected(t, p, false)
		if !bytes.Equal(p.Candidate, want) || len(p.Added) != 0 || len(p.Edges) != 0 {
			t.Fatalf("%s", p.Candidate)
		}
		q.Accepted, q.Edited = nil, nil
		create := Preview(q)
		projected(t, create, true)
		if !bytes.Equal(create.Candidate, want) {
			t.Fatal("create differs")
		}
	})
}

func TestPreviewMapping(t *testing.T) {
	q := replay(t)
	nodes, c := relationshipInputs(t)
	for _, s := range []*Snapshot{q.Accepted, q.Edited} {
		s.Components[3].ID = "web"
		s.Relationships = []Link{{Edge{"web", c.Relation, c.Target}, "declared"}}
	}
	for _, mapping := range [][]Mapping{
		{{"web", c.Target}}, {{"web", "missing"}}, {{"missing", c.Source}}, {{"web", c.Source}, {"web", c.Source}},
	} {
		q.ReviewedMappings = mapping
		withheld(t, Preview(q), "invalid")
	}
	q.ReviewedMappings = []Mapping{{"web", c.Source}}
	withheld(t, Preview(q), "review")
	q.Positive = reviewed(nodes, c)
	got := projected(t, Preview(q), true)
	if got.Components[3].ID != c.Source || got.Relationships[0].Edge != c.Edge || q.Edited.Components[3].ID != "web" || q.Accepted.Relationships[0].Source != "web" {
		t.Fatal("incorrect mapping or snapshot mutation")
	}
	q.Edited.Components[3].Path = "client"
	withheld(t, Preview(q), "review")
	q.Edited.Components[3].Path = "web"
	q.Edited.Relationships[0].Evidence = "inferred"
	withheld(t, Preview(q), "review")
}

func TestPreviewSnapshots(t *testing.T) {
	for name, change := range map[string]func(*Request){
		"duplicate ID": func(q *Request) { q.Accepted.Components[1] = q.Accepted.Components[0] },
		"dangling":     func(q *Request) { q.Edited.Relationships = []Link{{Edge{"web", "consumesApi", "api"}, "declared"}} },
		"path":         func(q *Request) { q.Edited.Components[1].Path = "../private" },
		"metadata":     func(q *Request) { q.Metadata.Name = "/private" },
	} {
		t.Run(name, func(t *testing.T) { q := replay(t); change(&q); withheld(t, Preview(q), "invalid") })
	}
	q := replay(t)
	q.Edited.Version = "0.2.0"
	withheld(t, Preview(q), "review")
	q.Edited = nil
	withheld(t, Preview(q), "review")
}

func TestHistoricalComponentID(t *testing.T) {
	const prior = "team/web"
	for _, name := range []string{"unmapped", "approved", "missing_approval", "stale_approval", "occupied_destination"} {
		t.Run(name, func(t *testing.T) {
			q := replay(t)
			nodes, claim := relationshipInputs(t)
			original := Link{Edge{prior, claim.Relation, claim.Target}, "declared"}
			for _, s := range []*Snapshot{q.Accepted, q.Edited} {
				s.Components[3].ID = prior
				s.Relationships = []Link{original}
			}
			q.ReviewedMappings = []Mapping{{prior, claim.Source}}
			q.Positive = reviewed(nodes, claim)
			switch name {
			case "unmapped":
				q.ReviewedMappings = nil
				q.Positive = Declarations{}
				q.Edited.Components[3].Path = "client"
			case "missing_approval":
				q.Positive.Review = DeclarationReview{}
			case "stale_approval":
				q.Positive.Review.Components = q.Positive.Review.Components[1:]
			case "occupied_destination":
				q.ReviewedMappings[0].Current = claim.Target
			}
			before, err := json.Marshal(q)
			if err != nil {
				t.Fatal(err)
			}
			got := Preview(q)
			after, err := json.Marshal(q)
			if err != nil || !bytes.Equal(before, after) {
				t.Fatal("request changed", err)
			}
			report, err := json.Marshal(got)
			if err != nil || bytes.Contains(report, []byte(prior)) || bytes.Contains(got.Candidate, []byte(prior)) {
				t.Fatal("historical ID escaped", err)
			}
			switch name {
			case "approved":
				doc := projected(t, got, true)
				if doc.Components[3].ID != claim.Source || !slices.Equal(doc.Relationships, []Link{{claim.Edge, "declared"}}) {
					t.Fatal("incorrect mapped document")
				}
			case "occupied_destination":
				withheld(t, got, "invalid")
				if got.Reason != "invalid_mapping" {
					t.Fatal(got.Reason)
				}
			default:
				withheld(t, got, "review")
				if len(got.Edges) != 0 || len(got.EdgeHolds) != 1 {
					t.Fatal("expected historical edge to be held")
				}
				if name == "unmapped" && !slices.Equal(got.ComponentHolds, []Hold{{3, 3, "mapping_required"}}) {
					t.Fatal(got.ComponentHolds)
				}
			}
		})
	}
}
