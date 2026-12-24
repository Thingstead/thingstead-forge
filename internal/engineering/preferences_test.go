package engineering

import (
	"reflect"
	"slices"
	"testing"

	"github.com/Thingstead/thingstead-forge/internal/rune"
)

var webSelector = Selector{app, "web"}

func existingWeb(p *Policy) {
	pref := rune.Preference{Repository: app, Directory: "web", Kind: rune.Override, Scope: rune.Repository, Source: hash("existing") + "#/manager", Values: []string{"npm"}}
	p.Preferences.Managers = append(p.Preferences.Managers, pref)
	p.Rules[pref.Source] = pref.Values
	pref.Source, pref.Values = hash("existing")+"#/tests", []string{"vitest"}
	p.Preferences.Tests = []rune.Preference{pref}
	p.Rules[pref.Source] = pref.Values
}

func TestSF22C(t *testing.T) {
	for _, tc := range []struct {
		id      string
		outcome Outcome
		reason  string
	}{
		{"SF-22-17", Proposed, "scoped_override"},
		{"SF-22-18", Proposed, "scoped_override"},
		{"SF-22-19", Blocked, "restricted"},
		{"SF-22-20", Review, "deferred"},
		{"SF-22-21", Review, "ambiguous_selector"},
		{"SF-22-22", "", ""},
		{"SF-22-23", Review, "manager_required"},
		{"SF-22-24", Proposed, "scoped_override"},
	} {
		t.Run(tc.id, func(t *testing.T) {
			in := baseline()
			allowed := []string{"npm", "pnpm"}
			req := Override{Selector: webSelector, Manager: "pnpm"}
			wantTests := []string{}
			switch tc.id {
			case "SF-22-18":
				req.Manager = "npm"
			case "SF-22-19":
				allowed = []string{"npm"}
			case "SF-22-20":
				req.Manager = ""
			case "SF-22-21":
				in.Components = append(in.Components, Component{Key: Key{app, "go", "web/go.mod"}, Digest: hash("module demo")})
			case "SF-22-22":
				req.Repository = "demo/private"
			case "SF-22-23":
				req.Manager, req.Tests = "", []string{"vitest"}
			case "SF-22-24":
				in = extended(false)
				wantTests = []string{"vitest"}
			}
			p := practicePolicy(in, map[string][]string{"allowed": allowed}, true)
			if tc.id == "SF-22-24" {
				existingWeb(&p)
			}
			base := assess(t, in, p)
			got, err := Propose(check(t, in), p, base.Pins(), []Override{req})
			if tc.id == "SF-22-22" {
				if err != rune.ErrProfile || !reflect.DeepEqual(got, Proposal{}) {
					t.Fatal(got, err)
				}
				return
			}
			if err != nil || !reflect.DeepEqual(got.Baseline, base) || !reflect.DeepEqual(got.Findings, []Finding{{req, tc.outcome, tc.reason}}) {
				t.Fatal(got, err)
			}
			var want []Override
			if tc.outcome == Proposed {
				want = []Override{{webSelector, req.Manager, wantTests}}
			}
			if !reflect.DeepEqual(got.Changes, want) {
				t.Fatal(got.Changes)
			}
			web := got.Baseline.Resolution.Traces[len(base.Rows)-1]
			if !web.Manager.Conflict || !reflect.DeepEqual(web.Manager.Observed, []rune.Choice{{Value: "npm", Sources: []string{"web/package-lock.json"}}, {Value: "pnpm", Sources: []string{"web/pnpm-lock.yaml"}}}) {
				t.Fatal(web)
			}
			if tc.id == "SF-22-20" && (web.Manager.State != rune.Ambiguous || got.Baseline.Resolution.Exit != 5) {
				t.Fatal(web)
			}
			if tc.id == "SF-22-19" && len(web.Manager.Effective) != 0 {
				t.Fatal(web)
			}
			if tc.id == "SF-22-24" {
				p.Preferences.Tests[0].Values[0] = "jest"
				if !slices.Equal(got.Changes[0].Tests, wantTests) {
					t.Fatal("aliased tests")
				}
			}
		})
	}
}

func TestProposalBatch(t *testing.T) {
	in := extended(false)
	p := practicePolicy(in, map[string][]string{"allowed": {"npm", "pnpm"}}, true)
	existingWeb(&p)
	base := assess(t, in, p)
	idx := check(t, in)
	pin := base.Pins()
	web := Override{Selector: webSelector, Tests: []string{}}
	admin := Override{Selector: Selector{app, "admin"}, Manager: "pnpm", Tests: []string{"vitest", "jest", "jest"}}
	requests := []Override{web, admin}
	got, err := Propose(idx, p, pin, requests)
	want := []Override{{admin.Selector, "pnpm", []string{"jest", "vitest"}}, {webSelector, "npm", []string{}}}
	if err != nil || !reflect.DeepEqual(got.Changes, want) || requests[0].Directory != "web" || admin.Tests[0] != "vitest" {
		t.Fatal(got, err)
	}
	admin.Tests[0] = "changed"
	if !reflect.DeepEqual(got.Changes, want) {
		t.Fatal("aliased request")
	}
	web.Tests = nil
	web.Manager = "npm"
	same, err := Propose(idx, p, pin, []Override{web})
	if err != nil || len(same.Changes) != 0 || same.Findings[0].Outcome != Observed {
		t.Fatal(same, err)
	}
	for _, bad := range []Override{web, {Selector: Selector{app, "web/."}, Manager: "npm"}, {Selector: Selector{app, "missing"}, Manager: "npm"}, {Selector: Selector{app, "admin"}, Manager: "nuget"}} {
		if got, err := Propose(idx, p, pin, []Override{web, bad}); err == nil || !reflect.DeepEqual(got, Proposal{}) {
			t.Fatal(got, err)
		}
	}
	p.Digest = hash("new")
	if got, err := Propose(idx, p, pin, []Override{web}); err != rune.ErrPin || !reflect.DeepEqual(got, Proposal{}) {
		t.Fatal(got, err)
	}
}

func TestScopedRestrictionsAndFreshness(t *testing.T) {
	in := baseline()
	p := practicePolicy(in, map[string][]string{"tests": {"jest"}}, true)
	pins := assess(t, in, p).Pins()
	req := []Override{{webSelector, "pnpm", []string{"vitest"}}}
	got, err := Propose(check(t, in), p, pins, req)
	if err != nil || len(got.Changes) != 0 || got.Findings[0].Outcome != Blocked {
		t.Fatal(got, err)
	}
	bad := []Override{{Selector: webSelector, Tests: []string{"/private/test"}}}
	if got, err := Propose(check(t, in), p, pins, bad); err != rune.ErrProfile || !reflect.DeepEqual(got, Proposal{}) {
		t.Fatal(got, err)
	}
	in.Components[3].Locks = in.Components[3].Locks[:1]
	if got, err := Propose(check(t, in), p, pins, req); err != rune.ErrPin || !reflect.DeepEqual(got, Proposal{}) {
		t.Fatal(got, err)
	}
}
