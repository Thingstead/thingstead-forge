package rune

import (
	"encoding/json"
	"os"
	"reflect"
	"slices"
	"testing"
)

func vector(t *testing.T, name string, v any) {
	t.Helper()
	raw, err := os.ReadFile("../../docs/bootstrap/m15-shared/" + name + ".json")
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(raw, v); err != nil {
		t.Fatal(err)
	}
}

func reviewedInput(t *testing.T) ReviewInput {
	var inv struct {
		Components []struct {
			Repository, Stack, Path string
			Sources                 []struct{ Path, Digest string }
		}
	}
	var workspace struct{ Policy, ReviewOverlay map[string]any }
	vector(t, "inventory", &inv)
	vector(t, "workspace", &workspace)
	policy := digest(workspace.Policy)
	allowed := policy + "#/allowed"
	manager := digest(workspace.ReviewOverlay) + "#/manager"
	in := ReviewInput{PolicyDigest: policy, Rules: map[string][]string{allowed: {"npm", "pnpm"}, manager: {"pnpm"}}}
	for _, it := range inv.Components {
		c := Component{Repository: it.Repository, Stack: it.Stack, Manifest: it.Path}
		switch c.Stack {
		case "node":
			c.Managers = Facts{Required: true, Observed: []Evidence{{"pnpm", "web/pnpm-lock.yaml"}, {"npm", "web/package-lock.json"}}, Restrictions: []Restriction{{allowed, []string{"pnpm", "npm"}}}}
		case "dotnet":
			c.Managers.Observed = []Evidence{{"nuget", it.Path}}
			c.Tests.Observed = []Evidence{{"xunit", it.Path}}
		}
		sources := map[string]string{}
		for _, s := range it.Sources {
			sources[s.Path] = s.Digest
		}
		in.Inventory = append(in.Inventory, Item{c, digest([]string{c.Repository, c.Stack, c.Manifest}), sources})
	}
	in.Preferences.Managers = []Preference{{Kind: Override, Scope: Repository, Repository: "demo/app", Directory: "web", Values: []string{"pnpm"}, Source: manager}}
	return in
}

func reviewed(t *testing.T, in ReviewInput) ReviewResult {
	t.Helper()
	got, err := Review(in)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func TestReviewShared(t *testing.T) {
	in := reviewedInput(t)
	got := reviewed(t, in)
	var plan struct {
		Decisions    []PlanManager
		PolicyDigest string
	}
	vector(t, "review-plan", &plan)
	var golden struct{ Decisions []struct{ Rules []string } }
	vector(t, "reviewed", &golden)
	// SF-24-38. The projection matches the pinned plan, including both tuple digests.
	if got.Exit != 0 || got.PolicyDigest != plan.PolicyDigest || !reflect.DeepEqual(got.Managers, plan.Decisions) {
		t.Fatal(got)
	}
	web := got.Traces[3].Manager
	if !web.Conflict || !slices.Equal(web.Rules, golden.Decisions[2].Rules) || len(web.Observed) != 2 || len(web.Shadowed) != 2 || got.Traces[0].Tests.Effective[0] != "xunit" {
		t.Fatal(got.Traces)
	}
	// SF-24-33,39.
	in.Preferences.Managers = nil
	unresolved := reviewed(t, in)
	d := unresolved.Managers[1]
	if unresolved.Exit != 5 || d.Reason != "conflict" || d.Effective != nil || d.Configured != nil || !reflect.DeepEqual(unresolved.Traces[3].Manager.Observed, web.Observed) || got.InputPin == unresolved.InputPin {
		t.Fatal(unresolved)
	}
}

func TestReviewPins(t *testing.T) {
	in := reviewedInput(t)
	extra := digest("extra") + "#/allowed"
	in.Rules[extra] = []string{"pnpm"}
	facts := &in.Inventory[3].Managers
	facts.Restrictions = append(facts.Restrictions, Restriction{extra, []string{"pnpm"}})
	got := reviewed(t, in)
	// SF-24-31,34. The portable values contain no checkout bindings.
	slices.Reverse(facts.Restrictions)
	slices.Reverse(facts.Observed)
	slices.Reverse(in.Inventory)
	if again := reviewed(t, in); !reflect.DeepEqual(again, got) {
		t.Fatal(again)
	}
	// SF-24-32. Changing only policy invalidates the pin pair.
	in.PolicyDigest = digest("updated")
	changed := reviewed(t, in)
	if changed.PolicyDigest == got.PolicyDigest || !reflect.DeepEqual(got.Managers, changed.Managers) {
		t.Fatal(changed)
	}
	// SF-24-37. Digest changes without changing semantic evidence.
	in.Inventory[0].Sources["web/package.json"] = digest("new")
	if next := reviewed(t, in); next.InputPin == changed.InputPin || !reflect.DeepEqual(next.Managers, got.Managers) || reflect.DeepEqual(got.Traces[3].Sources, in.Inventory[0].Sources) {
		t.Fatal(next)
	}
}

func TestReviewRestrictions(t *testing.T) {
	in := reviewedInput(t)
	// SF-24-35. Identify the denying rule even with another allowlist.
	deny := digest("deny") + "#/allowed"
	in.Rules[deny] = []string{"npm"}
	c := &in.Inventory[3]
	c.Managers.Restrictions = append(c.Managers.Restrictions, Restriction{deny, []string{"npm"}})
	got := reviewed(t, in)
	if got.Exit != 5 || got.Managers[1].Reason != "restricted" || got.Managers[1].Effective != nil || !slices.Equal(got.Traces[3].Manager.DeniedBy, []string{deny}) || len(got.Managers[1].Observed) != 2 {
		t.Fatal(got)
	}
	// SF-24-36.
	sibling := *c
	sibling.Repository = "demo/other"
	sibling.ComponentDigest = digest([]string{sibling.Repository, sibling.Stack, sibling.Manifest})
	sibling.Managers.Observed = []Evidence{{"npm", "web/package-lock.json"}}
	in.Inventory = append(in.Inventory, sibling)
	next := reviewed(t, in)
	if *next.Managers[2].Effective != "npm" || next.Managers[2].Configured != nil {
		t.Fatal(next)
	}
}

func TestReviewRefusal(t *testing.T) {
	for name, mutate := range map[string]func(*ReviewInput){
		"SF-24-40 stale tuple": func(in *ReviewInput) { in.Inventory[3].ComponentDigest = in.Inventory[0].ComponentDigest },
		"missing evidence":     func(in *ReviewInput) { delete(in.Inventory[3].Sources, "web/pnpm-lock.yaml") },
		"missing rule":         func(in *ReviewInput) { delete(in.Rules, in.Preferences.Managers[0].Source) },
		"substituted choice":   func(in *ReviewInput) { in.Preferences.Managers[0].Values = []string{"npm"} },
		"invalid digest":       func(in *ReviewInput) { in.Inventory[3].Sources["web/package.json"] = "bad" },
		"host path":            func(in *ReviewInput) { in.Inventory[3].Sources["/outside"] = "" },
		"required unknown":     func(in *ReviewInput) { in.Inventory[1].Tests.Required = true },
	} {
		t.Run(name, func(t *testing.T) {
			in := reviewedInput(t)
			mutate(&in)
			if got, err := Review(in); err == nil || !reflect.DeepEqual(got, ReviewResult{}) {
				t.Fatal(got, err)
			}
		})
	}
}

func TestReviewSuppressedDefaults(t *testing.T) {
	in := reviewedInput(t)
	c := &in.Inventory[3]
	c.UnsupportedManagerSource = c.Manifest
	c.Managers = Facts{}
	in.Preferences.Managers = nil
	for _, v := range []string{"npm", "pnpm"} {
		ref := digest(v) + "#/manager"
		in.Rules[ref] = []string{v}
		in.Preferences.Managers = append(in.Preferences.Managers, Preference{Repository: c.Repository, Directory: "**", Stack: "node", Kind: Default, Scope: Factory, Source: ref, Values: []string{v}})
	}
	got := reviewed(t, in)
	d := got.Traces[3].Manager
	if len(got.Managers) != 1 || !d.Conflict || len(d.Configured) != 2 || len(d.Shadowed) != 2 || len(d.Effective) != 0 || d.Reason != "unsupported" {
		t.Fatal(got)
	}
	slices.Reverse(in.Preferences.Managers)
	if !reflect.DeepEqual(got, reviewed(t, in)) {
		t.Fatal("default order changed review")
	}
}
