package reconciliation

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func raw(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile("../../docs/bootstrap/m15-shared/" + name + ".json")
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func hash(s string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(s))) }

func fixture(t *testing.T) (baseline, configuration, scan) {
	t.Helper()
	read := func(name string, v any) {
		if err := json.Unmarshal([]byte(raw(t, name)), v); err != nil {
			t.Fatal(err)
		}
	}
	var inv struct {
		Components []fact
		Hints      []struct{ Repository, Path, Digest, Tool, Value string }
	}
	read("inventory", &inv)
	var plan struct {
		PolicyDigest string
		Repositories []string
	}
	read("review-plan", &plan)
	var bundle struct{ Pin struct{ Digest string } }
	read("onboarding", &bundle)
	var catalog struct {
		Spec struct{ Components []struct{ ID string } }
	}
	read("catalog", &catalog)
	var resolution struct {
		Decisions []struct {
			Component, Practice string
			Configured          []string
		}
	}
	read("reviewed", &resolution)
	var roots []root
	for _, id := range plan.Repositories {
		roots = append(roots, root{id, true, true})
	}
	for i := range inv.Components {
		f := &inv.Components[i]
		f.State = observed
		f.Practice = map[string]string{"go": "minimum", "node": "manager", "dotnet": "dependencies"}[f.Stack]
		if f.id() != catalog.Spec.Components[i].ID {
			t.Fatal("component identity", i)
		}
	}
	for _, h := range inv.Hints {
		inv.Components = append(inv.Components, fact{Repository: h.Repository, Stack: "mise", Path: h.Path, Practice: h.Tool, State: observed, Values: []string{h.Value}, Sources: []source{{h.Path, h.Digest}}})
	}
	s := scan{roots, inv.Components, plan.PolicyDigest, bundle.Pin.Digest}
	c := configuration{true, true, [3]string{hash(raw(t, "catalog")), hash(raw(t, "engineering")), hash(raw(t, "configured"))}}
	b := baseline{Revision: "accepted-2", Config: c, Scan: s, Overrides: map[key]string{}}
	for _, d := range resolution.Decisions {
		if len(d.Configured) > 0 {
			b.Overrides[key{d.Component, d.Practice}] = d.Configured[0]
		}
	}
	// Independent slices model a fresh explicit scan, without filesystem handles.
	s.Roots = slices.Clone(roots)
	s.Facts = slices.Clone(s.Facts)
	for i, f := range s.Facts {
		s.Facts[i].Values = slices.Clone(f.Values)
		s.Facts[i].Sources = slices.Clone(f.Sources)
	}
	return b, c, s
}

func TestDrift(t *testing.T) {
	for n := 1; n <= 10; n++ {
		t.Run(fmt.Sprintf("SF-29-%02d", n), func(t *testing.T) {
			b, c, s := fixture(t)
			prior := &b
			want := unchanged
			var reasons []reason
			switch n {
			case 2:
				slices.Reverse(s.Roots)
				slices.Reverse(s.Facts)
				for _, f := range s.Facts {
					slices.Reverse(f.Values)
					slices.Reverse(f.Sources)
				}
			case 3:
				s.Roots = append(s.Roots, root{"demo/docs", true, true})
				s.Facts = append(s.Facts, fact{"demo/docs", "go", "go.mod", "minimum", observed, []string{"1.26.12"}, []source{{"go.mod", hash("module example.test/docs\n\ngo 1.26.12\n")}}})
				want, reasons = propose, []reason{bindingAdded, nodeAdded}
			case 4:
				// Relocate the selected roots and install a trap beside them.
				locations := map[string]string{"demo/app": "moved/app", "demo/api": "moved/api"}
				read := map[string]int{}
				data := map[string][]fact{"moved/private": {{Repository: "unselected"}}}
				for _, f := range s.Facts {
					loc := locations[f.Repository]
					data[loc] = append(data[loc], f)
				}
				s.Facts = nil
				for _, r := range s.Roots {
					loc := locations[r.Repository]
					read[loc]++
					s.Facts = append(s.Facts, data[loc]...)
				}
				if read["moved/private"] != 0 || len(read) != 2 {
					t.Fatal("unexpected inspection")
				}
			case 5:
				s.Roots = slices.DeleteFunc(s.Roots, func(r root) bool { return r.Repository == "demo/api" })
				s.Facts = slices.DeleteFunc(s.Facts, func(f fact) bool { return f.Repository == "demo/api" })
				want, reasons = review, []reason{scopeLost}
			case 6:
				f := &s.Facts[2]
				f.Values[0] = "1.26.13"
				f.Sources[0].Digest = hash("module example.test/tools\n\ngo 1.26.13\n")
				want, reasons = propose, []reason{factsChanged}
			case 7:
				f := &s.Facts[3]
				f.Sources = f.Sources[:1]
				f.Values = nil
				f.State = missing
				want, reasons = review, []reason{evidenceLost}
			case 8:
				f := &s.Facts[3]
				f.Path = "client/package.json"
				for i := range f.Sources {
					f.Sources[i].Path = strings.Replace(f.Sources[i].Path, "web/", "client/", 1)
				}
				want, reasons = review, []reason{mappingRequired, mappingRequired}
			case 9:
				for i, r := range s.Roots {
					if r.Repository == "demo/api" {
						s.Roots[i].Complete = false
					}
				}
				want, reasons = blocked, []reason{incomplete}
			case 10:
				prior = nil
				want, reasons = review, []reason{adoptionRequired}
			}
			before := fmt.Sprintf("%#v %#v %#v", b, c, s)
			got := classify(prior, c, s)
			t.Logf("actor=demo-actor revision=%s outcome=%s deltas=%d", b.Revision, got.Outcome, len(got.Changes))
			if got.Outcome != want || len(got.Changes) != len(reasons) {
				t.Fatal(got)
			}
			for i, d := range got.Changes {
				if d.Reason != reasons[i] {
					t.Fatal(d)
				}
			}
			if n == 3 && (got.Changes[0].Repository != "demo/docs" || got.Changes[1].Component != s.Facts[5].id()) {
				t.Fatal("scope addition")
			}
			if n == 6 && (got.Changes[0].Component != b.Scan.Facts[2].id() || got.Changes[0].Fresh.Values[0] != "1.26.13") {
				t.Fatal("nested module")
			}
			if n == 7 && (got.Changes[0].Override != "pnpm" || got.Changes[0].Fresh.State != missing) {
				t.Fatal("lost override")
			}
			if n == 8 && got.Changes[0].Component == got.Changes[1].Component {
				t.Fatal("identity transferred")
			}
			if before != fmt.Sprintf("%#v %#v %#v", b, c, s) {
				t.Fatal("mutated input")
			}
			slices.Reverse(s.Roots)
			slices.Reverse(s.Facts)
			if !reflect.DeepEqual(got, classify(prior, c, s)) {
				t.Fatal("order-dependent")
			}
		})
	}
}

func TestInvalidSnapshots(t *testing.T) {
	for _, bad := range []string{"unsafe", "owner", "digest", "root", "unauthorized", "out of scope", "traversal", "absolute", "no values", "no sources", "unknown", "contradiction", "empty value", "pin", "duplicate", "conflicting source", "malformed source", "no manifest", "dangling override", "no scope", "cross practice"} {
		t.Run(bad, func(t *testing.T) {
			b, c, s := fixture(t)
			f := &s.Facts[1]
			switch bad {
			case "unsafe":
				c.Safe = false
			case "owner":
				c.Owned = false
			case "digest":
				b.Config.Digests[0] = ""
			case "root":
				s.Roots = append(s.Roots, s.Roots[0])
			case "unauthorized":
				s.Roots[1].Authorized = false
			case "out of scope":
				f.Repository = "demo/private"
			case "absolute":
				f.Path = "/outside"
			case "traversal":
				f.Path = "../outside"
			case "no values":
				f.Values = nil
			case "no sources":
				f.Sources = nil
			case "unknown":
				f.State = ""
			case "contradiction":
				f.State = missing
			case "empty value":
				f.Values[0] = ""
			case "pin":
				s.Bundle = ""
			case "duplicate":
				other := *f
				other.Values = []string{"different"}
				s.Facts = append(s.Facts, other)
			case "conflicting source":
				f.Sources = append(f.Sources, source{f.Path, hash("different")})
			case "malformed source":
				f.Sources[0].Digest = "bad"
			case "no manifest":
				f.Sources[0].Digest = ""
			case "dangling override":
				b.Overrides[key{"absent", "manager"}] = "npm"
			case "no scope":
				s.Roots = nil
				s.Facts = nil
			case "cross practice":
				other := *f
				other.Practice = "other"
				other.Sources = []source{{f.Path, hash("different")}}
				s.Facts = append(s.Facts, other)
			}
			if got := classify(&b, c, s); got.Outcome != blocked || len(got.Changes) != 1 || got.Changes[0].Reason != incomplete {
				t.Fatal(bad, got)
			}
		})
	}
}

func TestDriftBoundaries(t *testing.T) {
	b, c, s := fixture(t)
	for _, state := range []observation{missing, denied, unsupported, unset} {
		f := &s.Facts[3]
		f.State = state
		f.Values = nil
		f.Sources = f.Sources[:1]
		got := classify(&b, c, s)
		want := review
		if state == denied || state == unsupported {
			want = blocked
		}
		if got.Outcome != want || len(got.Changes) != 1 || got.Changes[0].Fresh.State != state || got.Changes[0].Override != "pnpm" {
			t.Fatal(state, got)
		}
	}
	b, c, s = fixture(t)
	// A new digest with the same tool declaration is evidence drift.
	s.Facts[2].Sources[0].Digest = hash("changed bytes")
	got := classify(&b, c, s)
	if got.Outcome != propose || len(got.Changes) != 1 {
		t.Fatal(got)
	}
	got.Changes[0].Previous.Values[0] = "mutated"
	got.Changes[0].Fresh.Sources[0].Digest = "mutated"
	if !reflect.DeepEqual(b.Scan.Facts[2].Values, []string{"1.26.12"}) || s.Facts[2].Sources[0].Digest != hash("changed bytes") {
		t.Fatal("aliased snapshots")
	}
	c.Digests[0] = hash("edited")
	if classify(&b, c, s).Outcome != review {
		t.Fatal("ignored human edit")
	}
	s.Facts[0].State = denied
	s.Facts[0].Values = nil
	if classify(&b, c, s).Outcome != blocked {
		t.Fatal("lost hold")
	}
	s.Policy = hash("changed policy")
	if classify(&b, c, s).Changes[0].Reason != pinsChanged {
		t.Fatal("stale pins")
	}
	b, c, s = fixture(t)
	s.Facts = slices.Delete(s.Facts, 3, 4)
	if got := classify(&b, c, s); got.Outcome != review || got.Changes[0].Reason != evidenceLost || got.Changes[0].Override != "pnpm" {
		t.Fatal(got)
	}
}

func TestCoalesce(t *testing.T) {
	b, c, s := fixture(t)
	original := s.Facts[3]
	part := original
	part.Sources = original.Sources[1:]
	s.Facts[3].Sources = original.Sources[:1]
	s.Facts = append(s.Facts, part, part)
	for range 2 {
		if got := classify(&b, c, s); got.Outcome != unchanged || len(got.Changes) != 0 {
			t.Fatal(got)
		}
		slices.Reverse(s.Facts)
	}
}
