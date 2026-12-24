package catalog

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"testing"
)

func relationshipInputs(t *testing.T) ([]Component, Claim) {
	t.Helper()
	components, err := Index(baseline(t))
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile("../../docs/bootstrap/m15-shared/onboarding.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct{ Declaration Claim }
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	c := doc.Declaration
	if c.Edge != (Edge{components[3].ID, "consumesApi", components[0].ID}) || c.Evidence != "declared" {
		t.Fatal("unexpected web to API vector")
	}
	c.Document = fmt.Sprintf("%x", sha256.Sum256(data))
	c.Pointer = "/declaration"
	return components, c
}

func TestRelationships(t *testing.T) {
	t.Run("SF-23-09 no declarations", func(t *testing.T) {
		components, _ := relationshipInputs(t)
		var baseline struct {
			Spec struct{ Relationships []Edge }
		}
		fixture(t, "catalog", &baseline)
		got := ReviewRelationships(components, nil, DeclarationReview{})
		if !slices.Equal(got.Edges, baseline.Spec.Relationships) || len(got.Findings) != 0 {
			t.Fatalf("%+v", got)
		}
	})
	t.Run("SF-23-10 shared declaration", func(t *testing.T) {
		components, c := relationshipInputs(t)
		got := ReviewRelationships(components, []Claim{c}, DeclarationReview{components, []Claim{c}})
		if !slices.Equal(got.Edges, []Edge{c.Edge}) || !slices.Equal(got.Findings, []Finding{{c, "projected", "reviewed_declaration"}}) {
			t.Fatalf("%+v", got)
		}
	})
	t.Run("SF-23-11 two supporting pointers", func(t *testing.T) {
		components, a := relationshipInputs(t)
		// Model a reviewed document containing two copies of the vector.
		data, err := json.Marshal([]Edge{a.Edge, a.Edge})
		if err != nil {
			t.Fatal(err)
		}
		a.Document = fmt.Sprintf("%x", sha256.Sum256(data))
		b := a
		a.Pointer, b.Pointer = "/0", "/1"
		claims := []Claim{b, a, a}
		review := DeclarationReview{components, []Claim{a, b}}
		got := ReviewRelationships(components, claims, review)
		if claims[0] != b {
			t.Fatal("mutated claims")
		}
		clear(claims)
		clear(review.Declarations)
		clear(components)
		want := []Finding{{a, "projected", "reviewed_declaration"}, {b, "projected", "reviewed_declaration"}}
		if !slices.Equal(got.Edges, []Edge{a.Edge}) || !slices.Equal(got.Findings, want) {
			t.Fatalf("%+v", got)
		}
	})
	t.Run("SF-23-15 membership hints only", func(t *testing.T) {
		// The coordinator passes projects only. go.work membership cannot
		// introduce a repository or supply a declaration at this boundary.
		roots := baseline(t)
		components, err := Index(roots)
		if err != nil {
			t.Fatal(err)
		}
		got := ReviewRelationships(components, nil, DeclarationReview{})
		if len(roots) != 2 || len(components) != 4 || len(got.Edges) != 0 || len(got.Findings) != 0 {
			t.Fatalf("%+v", got)
		}
	})
	for _, tc := range []struct {
		name   string
		change func(*Claim)
		reason string
	}{
		{"SF-23-12 inferred", func(c *Claim) { c.Evidence = "inferred" }, "suggestion"},
		{"SF-23-13 detected", func(c *Claim) { c.Evidence = "detected" }, "reader_unavailable"},
		{"SF-23-14 observed", func(c *Claim) { c.Evidence = "observed" }, "unverified_observation"},
		{"SF-23-16 self", func(c *Claim) { c.Target = c.Source }, "self_link"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			components, c := relationshipInputs(t)
			tc.change(&c)
			got := ReviewRelationships(components, []Claim{c}, DeclarationReview{components, []Claim{c}})
			if len(got.Edges) != 0 || !slices.Equal(got.Findings, []Finding{{c, "review", tc.reason}}) {
				t.Fatalf("%+v", got)
			}
		})
	}
}

func TestDeclarationBinding(t *testing.T) {
	components, c := relationshipInputs(t)
	review := DeclarationReview{components, []Claim{c}}
	reversed := c
	reversed.Source, reversed.Target = c.Target, c.Source
	for _, tc := range []struct {
		claim  Claim
		review DeclarationReview
	}{
		{c, DeclarationReview{}},
		{c, DeclarationReview{components[1:], []Claim{c}}},
		{reversed, review},
	} {
		got := ReviewRelationships(components, []Claim{tc.claim}, tc.review)
		if len(got.Edges) != 0 || !slices.Equal(got.Findings, []Finding{{tc.claim, "review", "unreviewed_declaration"}}) {
			t.Fatalf("%+v", got)
		}
	}
	invalid := c
	invalid.Target, invalid.Document, invalid.Pointer = "../private", "invalid", "/../private"
	got := ReviewRelationships(components, []Claim{invalid}, DeclarationReview{components, []Claim{invalid}})
	invalid.Target, invalid.Document, invalid.Pointer = "", "", ""
	if len(got.Edges) != 0 || !slices.Equal(got.Findings, []Finding{{invalid, "review", "unresolved_target"}}) {
		t.Fatalf("%+v", got)
	}
}
