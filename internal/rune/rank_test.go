package rune

import (
	"reflect"
	"slices"
	"testing"
)

func TestRank(t *testing.T) {
	npm := Candidate{Value: "npm", Source: "first", Scope: Workspace, Kind: Default}
	pnpm := Candidate{Value: "pnpm", Source: "second", Scope: Workspace, Kind: Default}
	exact := pnpm
	exact.Exact = true
	inherited := npm
	inherited.Inherited = true
	observed := npm
	observed.Kind = Observation
	observed.Scope = 0
	override := exact
	override.Kind = Override
	override.Scope = Initiative
	duplicate := npm
	duplicate.Source = "other"
	scopes := []Candidate{}
	for i, value := range []string{"a", "b", "c", "d", "e", "f"} {
		scopes = append(scopes, Candidate{Value: value, Source: value, Kind: Default, Scope: Scope(int(Factory) + i), Exact: i < 5})
	}
	both := Restriction{Source: "org", Allowed: []string{"pnpm", "npm", "pnpm"}}
	only := Restriction{Source: "repo", Allowed: []string{"pnpm"}}
	policy := Restriction{Source: "policy", Allowed: []string{"npm"}}
	for _, tc := range []struct {
		id      string
		rules   []Restriction
		inputs  []Candidate
		state   State
		value   string
		allowed []string
	}{
		{"SF-24-11", []Restriction{both, only}, []Candidate{pnpm}, Resolved, "pnpm", []string{"pnpm"}},
		{"SF-24-12", []Restriction{only, policy}, []Candidate{npm}, Blocked, "", []string{}},
		{"SF-24-13", []Restriction{{Source: "deny", Allowed: []string{}}}, []Candidate{npm}, Blocked, "", []string{}},
		{"SF-24-14", nil, []Candidate{observed, pnpm}, Resolved, "npm", nil},
		{"SF-24-15", nil, []Candidate{npm, exact}, Resolved, "pnpm", nil},
		{"SF-24-16", nil, []Candidate{npm, pnpm}, Ambiguous, "", nil},
		{"SF-24-17", nil, []Candidate{npm, duplicate}, Resolved, "npm", nil},
		{"SF-24-18", nil, scopes, Resolved, "f", nil},
		{"SF-24-19", []Restriction{policy}, []Candidate{npm, observed, override}, Blocked, "", []string{"npm"}},
		{"SF-24-20", nil, []Candidate{inherited, pnpm}, Resolved, "pnpm", nil},
		{"no preference", []Restriction{only}, nil, Unknown, "", []string{"pnpm"}},
		{"no fallback", []Restriction{policy}, []Candidate{npm, exact}, Blocked, "", []string{"npm"}},
	} {
		t.Run(tc.id, func(t *testing.T) {
			got, err := Rank(tc.rules, tc.inputs)
			if err != nil || got.State != tc.state || got.Effective != tc.value || !reflect.DeepEqual(got.Allowed, tc.allowed) {
				t.Fatalf("got %+v, %v", got, err)
			}
			if tc.id == "SF-24-17" && !reflect.DeepEqual(got.Top, []Choice{{Value: "npm", Sources: []string{"first", "other"}}}) {
				t.Fatal(got.Top)
			}
			inputs := slices.Clone(tc.inputs)
			rules := slices.Clone(tc.rules)
			for i := range rules {
				rules[i].Allowed = slices.Clone(rules[i].Allowed)
				slices.Reverse(rules[i].Allowed)
			}
			slices.Reverse(inputs)
			slices.Reverse(rules)
			again, err := Rank(rules, inputs)
			if err != nil || !reflect.DeepEqual(got, again) {
				t.Fatalf("order changed ranking %+v", again)
			}
		})
	}
}

func TestRankPolicyTie(t *testing.T) {
	npm := Candidate{Kind: Default, Scope: Workspace, Value: "npm", Source: "b"}
	other := npm
	other.Source = "a"
	pnpm := Candidate{Kind: Default, Scope: Workspace, Value: "pnpm", Source: "c"}
	fallback := Candidate{Kind: Default, Scope: Factory, Value: "pnpm", Source: "lower"}
	top := []Choice{
		{Value: "npm", Sources: []string{"a", "b"}},
		{Value: "pnpm", Sources: []string{"c"}},
	}
	for _, tc := range []struct {
		name    string
		allowed []string
		state   State
	}{
		{"veto npm", []string{"pnpm"}, Blocked},
		{"veto pnpm", []string{"npm"}, Blocked},
		{"permit both", []string{"npm", "pnpm"}, Ambiguous},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rules := []Restriction{{Source: "org", Allowed: tc.allowed}}
			inputs := []Candidate{npm, npm, other, pnpm, fallback}
			want := Ranking{State: tc.state, Allowed: tc.allowed, Top: top}
			for range 2 {
				got, err := Rank(rules, inputs)
				if err != nil || !reflect.DeepEqual(got, want) {
					t.Fatalf("got %+v, %v, want %+v", got, err, want)
				}
				slices.Reverse(inputs)
			}
		})
	}
}

func TestRankBoundary(t *testing.T) {
	for _, c := range []Candidate{
		{Kind: Default, Scope: Initiative + 1, Value: "npm", Source: "a"},
		{Kind: Override, Scope: Repository, Value: "npm", Source: "a"},
		{Kind: Default, Scope: Factory, Value: "", Source: "a"},
		{Kind: Observation, Value: "npm"},
		{Kind: Override + 1, Value: "pnpm", Source: "a"},
	} {
		if _, err := Rank(nil, []Candidate{c}); err == nil {
			t.Fatal("accepted invalid candidate", c)
		}
	}
	rules := []Restriction{{Source: "org", Allowed: []string{"pnpm", "npm", "npm"}}}
	got, err := Rank(rules, nil)
	if err != nil || !slices.Equal(got.Allowed, []string{"npm", "pnpm"}) {
		t.Fatal(got, err)
	}
	got.Allowed[0] = "changed"
	if !slices.Equal(rules[0].Allowed, []string{"pnpm", "npm", "npm"}) {
		t.Fatal("mutated input")
	}
}

func TestScopePrecedence(t *testing.T) {
	scopes := []Scope{Factory, Organization, Workspace, Blueprint, Repository, Initiative}
	for i, high := range scopes[1:] {
		lower := Candidate{Kind: Default, Scope: scopes[i], Exact: true, Value: "npm", Source: "lower"}
		higher := Candidate{Kind: Default, Scope: high, Inherited: true, Value: "pnpm", Source: "higher"}
		got, err := Rank(nil, []Candidate{higher, lower})
		if err != nil || got.Effective != "pnpm" {
			t.Fatalf("scope %d: %+v, %v", high, got, err)
		}
	}
}
