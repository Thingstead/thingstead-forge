package reconciliation

import (
	"encoding/json"
	"reflect"
	"slices"
	"testing"
)

func TestUnknownOrder(t *testing.T) {
	for _, state := range []observation{missing, denied, unsupported, unset} {
		b, c, s := fixture(t)
		f := s.Facts[3]
		f.State, f.Values, f.Sources = state, nil, nil
		s.Facts[3] = f
		f.Values, f.Sources = []string{}, []source{}
		s.Facts = append(s.Facts, f)
		first := classify(&b, c, s)
		slices.Reverse(s.Facts)
		second := classify(&b, c, s)
		left, err := json.Marshal(first)
		right, other := json.Marshal(second)
		if err != nil || other != nil || string(left) != string(right) || !reflect.DeepEqual(first, second) || len(first.Changes) != 1 || first.Changes[0].Override != "pnpm" || first.Changes[0].Fresh.State != state {
			t.Fatal(state, first, second)
		}
	}
}

func TestHistoricalState(t *testing.T) {
	for _, state := range []observation{denied, unsupported, unset} {
		b, c, s := fixture(t)
		b.Scan.Facts[2].State = state
		b.Scan.Facts[2].Values = nil
		got := classify(&b, c, s)
		if state == unset {
			if got.Outcome != propose || got.Changes[0].Previous.State != unset {
				t.Fatal("lost intentional unset", got)
			}
		} else if got.Outcome != blocked || got.Changes[0].Reason != incomplete {
			t.Fatal(state, got)
		}
	}
}

func TestPracticeMembership(t *testing.T) {
	for _, variant := range []string{"existing", "new", "replace", "unset"} {
		t.Run(variant, func(t *testing.T) {
			b, c, s := fixture(t)
			f := s.Facts[1]
			if variant == "new" {
				f.Repository = "demo/docs"
				f.Sources = []source{{"go.mod", hash("module example.test/docs\n\ngo 1.26.12\n")}}
				s.Roots = append(s.Roots, root{"demo/docs", true, true})
				s.Facts = append(s.Facts, f)
			}
			f.Practice = "toolchain"
			f.Values = []string{"go1.26.13"}
			if variant == "unset" {
				f.State = unset
				f.Values = nil
			}
			if variant == "replace" {
				s.Facts[1] = f
			} else {
				s.Facts = append(s.Facts, f)
			}
			got := classify(&b, c, s)
			nodes, practices := 0, 0
			for _, d := range got.Changes {
				if d.Reason == mappingRequired {
					t.Fatal("false mapping")
				}
				if d.Reason == nodeAdded {
					nodes++
				}
				if d.Reason == practiceAdded {
					practices++
					if d.Component != f.id() || d.Practice != "toolchain" || !reflect.DeepEqual(*d.Fresh, f) {
						t.Fatal(d)
					}
				}
			}
			if variant == "new" {
				if nodes != 1 || practices != 1 || got.Outcome != propose || len(got.Changes) != 3 {
					t.Fatal(got)
				}
			} else if variant == "unset" {
				if nodes != 0 || got.Outcome != review || got.Changes[0].Fresh.State != unset {
					t.Fatal(got)
				}
			} else if nodes != 0 || practices != 1 || (variant == "replace" && got.Outcome != review) {
				t.Fatal(got)
			}
			slices.Reverse(s.Facts)
			if !reflect.DeepEqual(got, classify(&b, c, s)) {
				t.Fatal("practice ordering")
			}
		})
	}
}

func TestLostLockAndReplacement(t *testing.T) {
	for _, variant := range []string{"lost", "replaced", "override", "partial", "wrong manager", "new digest"} {
		t.Run(variant, func(t *testing.T) {
			b, c, s := fixture(t)
			prior := &b.Scan.Facts[3]
			fresh := &s.Facts[3]
			if variant != "override" && variant != "partial" {
				b.Overrides = nil
				c.Digests[1] = hash("profile with no overrides")
				b.Config = c
				prior.Values = []string{"npm"}
				prior.Sources = prior.Sources[:2]
				prior.Sources[0].Digest = hash("{\"packageManager\":\"npm@10.0.0\"}\n")
				fresh.Values = []string{"npm"}
				fresh.Sources = slices.Clone(prior.Sources)
			}
			want, why := review, evidenceLost
			switch variant {
			case "lost":
				fresh.Sources = fresh.Sources[:1]
			case "partial":
				fresh.Sources = fresh.Sources[:2]
				fresh.Values = []string{"npm"}
			case "override":
				fresh.Sources = fresh.Sources[:1]
				fresh.Values = []string{"npm"}
			case "replaced", "wrong manager":
				fresh.Sources[1].Path = "web/pnpm-lock.yaml"
				fresh.Sources[0].Digest = hash("updated package manifest")
				fresh.Values = []string{"pnpm"}
				if variant == "replaced" {
					want, why = propose, factsChanged
				} else {
					fresh.Values = []string{"yarn"}
				}
			case "new digest":
				fresh.Sources[0].Digest = hash("changed declaration")
				want, why = propose, factsChanged
			}
			got := classify(&b, c, s)
			if got.Outcome != want || len(got.Changes) != 1 || got.Changes[0].Reason != why || got.Changes[0].Override != b.Overrides[key{prior.id(), prior.Practice}] {
				t.Fatal(variant, got)
			}
		})
	}
}

func TestSourceKinds(t *testing.T) {
	for _, tc := range []struct {
		i    int
		ref  source
		want disposition
	}{
		{1, source{"go.work", ""}, blocked}, {1, source{"go.work", hash("workspace")}, propose},
		{1, source{"go.sum", ""}, propose}, {1, source{"tools/go.sum", ""}, blocked},
		{1, source{"module.txt", ""}, blocked}, {1, source{"../other", hash("x")}, blocked},
		{1, source{"yarn.lock", ""}, blocked}, {3, source{"elsewhere/yarn.lock", ""}, blocked},
		{3, source{"web/yarn.lock", hash("lock")}, blocked}, {3, source{"web/yarn.lock", ""}, review},
		{3, source{"web/bun.lock", ""}, review}, {3, source{"web/bun.lockb", ""}, review},
	} {
		b, c, s := fixture(t)
		s.Facts[tc.i].Sources = append(s.Facts[tc.i].Sources, tc.ref)
		if got := classify(&b, c, s); got.Outcome != tc.want {
			t.Fatal(tc, got)
		}
	}
}

func TestScopeOverrides(t *testing.T) {
	b, c, s := fixture(t)
	web := b.Scan.Facts[3]
	other := b.Scan.Facts[2]
	b.Overrides[key{other.id(), other.Practice}] = "1.26.12"
	s.Roots = s.Roots[:1]
	s.Facts = s.Facts[:1]
	got := classify(&b, c, s)
	if got.Outcome != review || len(got.Changes) != 2 {
		t.Fatal(got)
	}
	seen := map[key]string{}
	for _, d := range got.Changes {
		if d.Repository != "demo/app" || d.Reason != scopeLost || d.Previous == nil || d.Fresh != nil || d.Previous.id() != d.Component || d.Previous.Path != d.Path {
			t.Fatal(d)
		}
		seen[key{d.Component, d.Practice}] = d.Override
	}
	if !reflect.DeepEqual(seen, b.Overrides) || seen[key{web.id(), "manager"}] != "pnpm" {
		t.Fatal("missing choice")
	}
	got.Changes[0].Previous.Sources[0].Digest = "changed"
	if reflect.DeepEqual(got, classify(&b, c, s)) {
		t.Fatal("aliased history")
	}
}

func TestManifestRequired(t *testing.T) {
	b, c, s := fixture(t)
	s.Facts[3].Sources = s.Facts[3].Sources[1:]
	if got := classify(&b, c, s); got.Outcome != blocked {
		t.Fatal("locks without manifest", got)
	}
}

func TestMixedPractices(t *testing.T) {
	b, c, s := fixture(t)
	s.Roots = append(s.Roots, root{"demo/docs", true, true})
	f := fact{"demo/docs", "go", "go.mod", "minimum", observed, []string{"1.26.12"}, []source{{"go.mod", hash("module example.test/docs\n\ngo 1.26.12\n")}}}
	optional := f
	optional.Practice, optional.State, optional.Values = "formatter", unset, nil
	s.Facts = append(s.Facts, optional, f)
	got := classify(&b, c, s)
	if got.Outcome != review || len(got.Changes) != 3 || got.Changes[1].Fresh.State != unset || got.Changes[1].Reason == nodeAdded || got.Changes[2].Reason != nodeAdded || got.Changes[2].Practice != "minimum" {
		t.Fatal(got)
	}
	slices.Reverse(s.Facts)
	if !reflect.DeepEqual(got, classify(&b, c, s)) {
		t.Fatal("unstable node addition")
	}
}

func TestReplacementPreservesOverride(t *testing.T) {
	b, c, s := fixture(t)
	old, next := &b.Scan.Facts[3], &s.Facts[3]
	old.Values = []string{"pnpm"}
	old.Sources = []source{old.Sources[0], old.Sources[2]}
	next.Values = []string{"npm"}
	next.Sources = next.Sources[:2]
	got := classify(&b, c, s)
	if got.Outcome != review || len(got.Changes) != 1 {
		t.Fatal(got)
	}
	d := got.Changes[0]
	if d.Reason != factsChanged || d.Override != "pnpm" || !slices.Equal(d.Fresh.Values, []string{"npm"}) || !slices.Equal(d.Previous.Values, []string{"pnpm"}) {
		t.Fatal(d)
	}
}

func TestRebindScope(t *testing.T) {
	b, c, full := fixture(t)
	f := b.Scan.Facts[2]
	b.Overrides[key{f.id(), f.Practice}] = "1.26.12"
	reduced := full
	reduced.Roots = full.Roots[:1]
	reduced.Facts = full.Facts[:1]
	before := classify(&b, c, reduced)
	full.Roots[1].Authorized = false
	if classify(&b, c, full).Outcome != blocked {
		t.Fatal("restored selection without consent")
	}
	full.Roots[1].Authorized = true
	if got := classify(&b, c, full); got.Outcome != unchanged || len(got.Changes) != 0 {
		t.Fatal(got)
	}
	if len(before.Changes) != 2 || !reflect.DeepEqual(before, classify(&b, c, reduced)) {
		t.Fatal("lost choices on rebind")
	}
}
