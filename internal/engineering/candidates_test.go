package engineering

import (
	"encoding/json"
	"reflect"
	"slices"
	"testing"

	"github.com/Thingstead/thingstead-forge/internal/rune"
)

func practicePolicy(in Inventory, rules map[string][]string, required bool) Policy {
	raw, _ := json.Marshal(rules)
	p := Policy{Digest: hash(string(raw)), Rules: map[string][]string{}, Components: map[Key]ComponentPolicy{}}
	for _, c := range in.Components {
		tuple, _ := json.Marshal([]string{c.Repository, c.Stack, c.Manifest})
		cp := ComponentPolicy{ComponentDigest: hash(string(tuple))}
		if c.Stack == "node" && c.Manifest == "web/package.json" {
			cp.Managers.Required = required
			for name, values := range rules {
				ref := p.Digest + "#/" + name
				p.Rules[ref] = values
				r := rune.Restriction{Source: ref, Allowed: values}
				switch name {
				case "default":
					p.Preferences.Managers = []rune.Preference{{Repository: app, Directory: "**", Stack: "node", Kind: rune.Default, Scope: rune.Workspace, Values: values, Source: ref}}
				case "tests":
					cp.Tests.Restrictions = []rune.Restriction{r}
				default:
					cp.Managers.Restrictions = append(cp.Managers.Restrictions, r)
				}
			}
		}
		p.Components[c.Key] = cp
	}
	return p
}

func assess(t *testing.T, in Inventory, p Policy) Candidates {
	t.Helper()
	got, err := Assess(check(t, in), p)
	if err != nil || len(got.Rows) != len(in.Components) || len(got.Resolution.Traces) != len(got.Rows) {
		t.Fatalf("assessment %+v, %v", got, err)
	}
	return got
}

func TestSF22B(t *testing.T) {
	base := baseline()
	baselineResult := assess(t, base, practicePolicy(base, map[string][]string{"allowed": {"npm", "pnpm"}}, true))
	pnpm := rune.Choice{Value: "pnpm", Sources: []string{"web/pnpm-lock.yaml"}}
	npm := rune.Choice{Value: "npm", Sources: []string{"web/package-lock.json"}}
	locks := []rune.Choice{npm, pnpm}
	for _, tc := range []struct {
		id        string
		lockCount int
		fallback  string
		outcome   Outcome
		reason    string
		observed  []rune.Choice
		effective []string
	}{
		{"SF-22-09", 1, "", Observed, "observed", []rune.Choice{pnpm}, []string{"pnpm"}},
		{"SF-22-10", 2, "", Review, "ambiguous", locks, nil},
		{"SF-22-11", 2, "pnpm", Review, "ambiguous", locks, nil},
		{"SF-22-12", 0, "npm", Observed, "default", nil, []string{"npm"}},
		{"SF-22-13", 0, "", Observed, "unknown", nil, nil},
		{"SF-22-14", 1, "", Review, "ambiguous", []rune.Choice{{Value: "npm", Sources: []string{"web/package.json"}}, pnpm}, nil},
		{"SF-22-15", 2, "", Review, "ambiguous", locks, nil},
		{"SF-22-16", 2, "", Blocked, "blocked", locks, nil},
	} {
		t.Run(tc.id, func(t *testing.T) {
			in := baseline()
			web := &in.Components[3]
			web.Locks = web.Locks[:tc.lockCount]
			rules := map[string][]string{"allowed": {"npm", "pnpm"}}
			if tc.fallback != "" {
				rules["default"] = []string{tc.fallback}
			}
			switch tc.id {
			case "SF-22-14":
				web.ManifestManager = "npm"
				web.Digest = hash(`{"name":"web","packageManager":"npm@10.0.0"}`)
			case "SF-22-15":
				rules["tests"] = []string{"jest", "vitest"}
			case "SF-22-16":
				rules["allowed"] = []string{"npm"}
				rules["mandatory"] = []string{"pnpm"}
			}
			p := practicePolicy(in, rules, tc.id != "SF-22-13")
			got := assess(t, in, p)
			if !reflect.DeepEqual(got.Resolution.Traces[:3], baselineResult.Resolution.Traces[:3]) || !slices.Equal(got.Rows[:3], baselineResult.Rows[:3]) {
				t.Fatal("changed sibling", got)
			}
			row, tr := got.Rows[3], got.Resolution.Traces[3]
			m := tr.Manager
			if row.Key != web.Key || row.Manager != tc.outcome || row.EmptyManagerIntersection != (tc.id == "SF-22-16") ||
				m.Reason != tc.reason || !reflect.DeepEqual(m.Observed, tc.observed) || !slices.Equal(m.Effective, tc.effective) ||
				m.Conflict != (len(tc.observed) > 1) || tr.Sources[web.Manifest] != web.Digest {
				t.Fatal(row, tr)
			}
			refs := []string{p.Digest + "#/allowed"}
			var configured []rune.Choice
			if tc.fallback != "" {
				ref := p.Digest + "#/default"
				refs = append(refs, ref)
				configured = []rune.Choice{{Value: tc.fallback, Sources: []string{ref}}}
			}
			if tc.id == "SF-22-16" {
				refs = append(refs, p.Digest+"#/mandatory")
				if !slices.Equal(m.DeniedBy, refs) {
					t.Fatal(m)
				}
			}
			if !slices.Equal(m.Rules, refs) || !reflect.DeepEqual(m.Configured, configured) {
				t.Fatal(m)
			}
			if row.Tests != Observed || tr.Tests.State != rune.Unknown || len(tr.Tests.Effective)+len(tr.Tests.Configured) != 0 ||
				tc.id == "SF-22-15" && !slices.Equal(tr.Tests.Rules, []string{p.Digest + "#/tests"}) {
				t.Fatal(row, tr.Tests)
			}
			plans := got.Resolution.Managers
			if tc.id == "SF-22-13" {
				if len(plans) != 1 || plans[0].Repository != "demo/api" {
					t.Fatal(plans)
				}
			} else if len(plans) != 2 || plans[1].ComponentDigest != tr.ComponentDigest || (plans[1].Effective == nil) != (tc.effective == nil) {
				t.Fatal(plans)
			}
		})
	}
}

func TestAssessmentPinsAndOwnership(t *testing.T) {
	in := extended(true)
	p := practicePolicy(in, map[string][]string{"allowed": {"npm"}}, true)
	got := assess(t, in, p)
	web := got.Rows[4]
	if web.Manager != Blocked || web.EmptyManagerIntersection || !slices.Equal(got.Resolution.Traces[4].Tests.Effective, []string{"jest", "vitest"}) {
		t.Fatal(got)
	}
	slices.Reverse(in.Components)
	replay := assess(t, in, p)
	in.Components[1].Tests[0] = "changed"
	p.Rules[p.Digest+"#/allowed"][0] = "pnpm"
	if !reflect.DeepEqual(got, replay) || got.Resolution.Traces[4].Tests.Effective[0] != "jest" {
		t.Fatal(replay)
	}

	in = baseline()
	index := check(t, in)
	for _, failure := range []string{"missing", "pin", "rule", "incomplete"} {
		p = practicePolicy(in, map[string][]string{"allowed": {"npm", "pnpm"}}, true)
		key := in.Components[3].Key
		switch failure {
		case "missing":
			delete(p.Components, key)
		case "pin":
			p.Components[key] = ComponentPolicy{ComponentDigest: hash("different")}
		case "rule":
			delete(p.Rules, p.Digest+"#/allowed")
		case "incomplete":
			index.Valid = false
		}
		if out, err := Assess(index, p); err == nil || !reflect.DeepEqual(out, Candidates{}) {
			t.Fatal(failure, out, err)
		}
	}
}
