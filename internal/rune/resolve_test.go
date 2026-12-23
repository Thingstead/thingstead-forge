package rune

import (
	"encoding/json"
	"os"
	"reflect"
	"slices"
	"testing"
)

func resolveForTest(t *testing.T, prefs Preferences, components ...Component) []Resolution {
	t.Helper()
	got, err := Resolve(components, prefs)
	if err != nil || len(got) != len(components) {
		t.Fatalf("Resolve: %v, %v", got, err)
	}
	return got
}

func TestResolveShared(t *testing.T) {
	api := Component{Repository: "demo/api", Manifest: "Api.csproj", Stack: "dotnet",
		Managers: Facts{Observed: []Evidence{{"nuget", "Api.csproj"}}}, Tests: Facts{Observed: []Evidence{{"xunit", "Api.csproj"}}}}
	web := Component{Repository: "demo/app", Manifest: "web/package.json", Stack: "node", Managers: Facts{
		Required: true, Observed: []Evidence{{"pnpm", "web/pnpm-lock.yaml"}, {"npm", "web/package-lock.json"}},
		Restrictions: []Restriction{{"policy#/allowed", []string{"npm", "pnpm"}}}}}
	overlay := Preference{Kind: Override, Scope: Repository, Repository: "demo/app", Directory: "web", Values: []string{"pnpm"}, Source: "overlay#/manager"}
	prefs := Preferences{Managers: []Preference{overlay}}
	// SF-24-21/22. Compare the practice fields of both checked-in projections.
	// Component digests and pinned rule pointer projection belong to SF-24D.
	for _, tc := range []struct {
		name  string
		prefs Preferences
		state State
	}{
		{"unresolved", Preferences{}, Ambiguous}, {"reviewed", prefs, Resolved},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data, err := os.ReadFile("../../docs/bootstrap/m15-shared/" + tc.name + ".json")
			if err != nil {
				t.Fatal(err)
			}
			var golden struct {
				Decisions []struct {
					Practice, Reason                string
					Observed, Configured, Effective []string
					Conflict                        bool
				}
			}
			if err := json.Unmarshal(data, &golden); err != nil || len(golden.Decisions) != 3 {
				t.Fatalf("golden decisions: %v", err)
			}
			r := resolveForTest(t, tc.prefs, api, web)
			if r[1].Manager.State != tc.state || r[1].Manager.Incomplete != (tc.state != Resolved) {
				t.Fatal(r)
			}
			values := func(choices []Choice) []string {
				var out []string
				for _, c := range choices {
					out = append(out, c.Value)
				}
				return out
			}
			for i, d := range []Decision{r[0].Manager, r[0].Tests, r[1].Manager} {
				want := golden.Decisions[i]
				if d.Conflict != want.Conflict || d.Reason != want.Reason || !slices.Equal(d.Effective, want.Effective) ||
					!slices.Equal(values(d.Observed), want.Observed) || !slices.Equal(values(d.Configured), want.Configured) {
					t.Fatalf("%s: %+v", want.Practice, d)
				}
			}
		})
	}
	// SF-24-23. Neither a prefix sibling nor a different repository matches.
	old := web
	old.Manifest = "web-old/package.json"
	old.Managers.Observed = web.Managers.Observed[1:]
	other := old
	other.Repository = "demo/other"
	other.Manifest = web.Manifest
	before := resolveForTest(t, Preferences{}, web, old, other)
	after := resolveForTest(t, prefs, web, old, other)
	if !reflect.DeepEqual(before[1:], after[1:]) || !reflect.DeepEqual(before[0].Manager.Observed, after[0].Manager.Observed) ||
		!slices.Equal(after[1].Manager.Effective, []string{"npm"}) {
		t.Fatal(after)
	}
	// SF-24-24. A shared directory cannot select either project.
	extra := api
	extra.Manifest = "Other.csproj"
	overlay.Repository, overlay.Directory, overlay.Values = "demo/api", ".", []string{"nuget"}
	for _, d := range resolveForTest(t, Preferences{Managers: []Preference{overlay}}, api, extra) {
		if d.Manager.State != Ambiguous || len(d.Manager.Effective) != 0 || d.Tests.State != Resolved {
			t.Fatal(d)
		}
	}
}

func TestResolveDeclarations(t *testing.T) {
	c := Component{Repository: "demo/app", Manifest: "package.json", Stack: "node", Managers: Facts{Required: true, Observed: []Evidence{{"npm", "lock"}}}}
	prefs := Preferences{Managers: []Preference{{Kind: Default, Stack: "node", Scope: Factory, Repository: c.Repository, Directory: "**", Values: []string{"npm"}, Source: "default"}}}
	// SF-24-25 and 26.
	c.Declaration = &Evidence{"npm", "manifest"}
	d := resolveForTest(t, prefs, c)[0].Manager
	if d.Reason != "declared" || !slices.Equal(d.Effective, []string{"npm"}) || !reflect.DeepEqual(d.Observed, []Choice{{"npm", []string{"lock", "manifest"}}}) {
		t.Fatal(d)
	}
	c.Declaration.Value = "pnpm"
	d = resolveForTest(t, prefs, c)[0].Manager
	if d.State != Ambiguous || !d.Conflict || len(d.Effective) != 0 || len(d.Observed) != 2 {
		t.Fatal(d)
	}
	// SF-24-30. Unsupported evidence suppresses the default.
	c.Declaration = nil
	c.Managers.Observed = nil
	c.UnsupportedManagerSource = "manifest"
	d = resolveForTest(t, prefs, c)[0].Manager
	if d.State != Unknown || d.Reason != "unsupported" || !d.Incomplete || d.UnsupportedSource != "manifest" || len(d.Effective) != 0 {
		t.Fatal(d)
	}
}

func TestResolveFrameworks(t *testing.T) {
	c := Component{Repository: "demo/api", Stack: "dotnet", Manifest: "Api.csproj", Tests: Facts{
		Observed: []Evidence{{"xunit", "x"}, {"nunit", "n"}}, Restrictions: []Restriction{{"policy", []string{"xunit", "nunit"}}}}}
	// SF-24-27 through 29.
	both := []string{"nunit", "xunit"}
	d := resolveForTest(t, Preferences{}, c)[0].Tests
	if d.State != Resolved || d.Conflict || !slices.Equal(d.Effective, both) {
		t.Fatal(d)
	}
	c.Tests.Observed = nil
	d = resolveForTest(t, Preferences{}, c)[0].Tests
	if d.State != Unknown || d.Incomplete || len(d.Effective) != 0 {
		t.Fatal(d)
	}
	c.Tests.Observed = []Evidence{{"xunit", "x"}}
	selection := Preference{Repository: c.Repository, Directory: ".", Scope: Repository, Kind: Override, Source: "selected", Values: []string{}}
	prefs := Preferences{Tests: []Preference{selection}}
	d = resolveForTest(t, prefs, c)[0].Tests
	if d.Reason != "observed" || !slices.Equal(d.Effective, []string{"xunit"}) {
		t.Fatal(d)
	}
	selection.Values = []string{"xunit", "nunit"}
	second := selection
	second.Source = "other"
	second.Values = both
	prefs.Tests = []Preference{selection, second}
	d = resolveForTest(t, prefs, c)[0].Tests
	if d.Reason != "override" || !slices.Equal(d.Effective, both) || len(d.Top[0].Sources) != 2 || selection.Values[0] != "xunit" {
		t.Fatal(d)
	}
	prefs.Tests[1].Values = []string{"xunit"}
	d = resolveForTest(t, prefs, c)[0].Tests
	if d.State != Ambiguous || len(d.Effective) != 0 {
		t.Fatal(d)
	}
	c.Tests.Restrictions[0].Allowed = []string{"xunit"}
	d = resolveForTest(t, prefs, c)[0].Tests
	if d.State != Blocked || len(d.Effective) != 0 || len(d.Observed) != 1 {
		t.Fatal(d)
	}
}

func TestResolveRejectsMalformed(t *testing.T) {
	c := Component{Repository: "demo/app", Manifest: "web/package.json", Stack: "node"}
	for _, dir := range []string{"../web", "/web", "C:/web", "web/../web", "**", "we?", "w[eb]", "web/", "web\\sub"} {
		p := Preference{Kind: Override, Scope: Repository, Repository: c.Repository, Directory: dir, Values: []string{"npm"}, Source: "rule"}
		if got, err := Resolve([]Component{c}, Preferences{Managers: []Preference{p}}); err == nil || got != nil {
			t.Fatalf("%q: %+v", dir, got)
		}
	}
	if got, err := Resolve([]Component{c, c}, Preferences{}); err == nil || got != nil {
		t.Fatalf("duplicate component: %+v", got)
	}
	bad := c
	bad.Manifest = "other/package.json"
	bad.Tests.Observed = []Evidence{{"jest", ""}}
	if got, err := Resolve([]Component{c, bad}, Preferences{}); err == nil || got != nil {
		t.Fatalf("partial output: %+v", got)
	}
}

func TestResolveUnsupportedManagerPolicy(t *testing.T) {
	npm, pnpm := Evidence{"npm", "lock1"}, Evidence{"pnpm", "lock2"}
	c := Component{Repository: "demo/app", Manifest: "web/package.json", Stack: "node",
		UnsupportedManagerSource: "manifest", Managers: Facts{Required: true,
			Restrictions: []Restriction{{"policy", []string{"pnpm"}}}}}
	prefs := Preferences{Managers: []Preference{{Repository: c.Repository, Directory: "**", Stack: c.Stack,
		Kind: Default, Scope: Factory, Source: "default", Values: []string{"npm"}}}}
	both := []Choice{{"npm", []string{"lock1"}}, {"pnpm", []string{"lock2"}}}
	for _, tc := range []struct {
		name  string
		locks []Evidence
		top   []Choice
	}{
		{"single veto", []Evidence{npm}, both[:1]},
		{"mixed", []Evidence{npm, pnpm}, both},
		{"mixed reversed", []Evidence{pnpm, npm}, both},
	} {
		t.Run(tc.name, func(t *testing.T) {
			component := c
			component.Managers.Observed = tc.locks
			d := resolveForTest(t, prefs, component)[0].Manager
			if d.State != Blocked || d.Reason != "blocked" || !d.Incomplete || len(d.Effective) != 0 ||
				d.UnsupportedSource != "manifest" || d.Conflict != (len(tc.top) > 1) ||
				!reflect.DeepEqual(d.Top, tc.top) || !reflect.DeepEqual(d.Observed, tc.top) {
				t.Fatal(d)
			}
		})
	}
	for _, locks := range [][]Evidence{nil, {pnpm}} {
		c.Managers.Observed = locks
		d := resolveForTest(t, prefs, c)[0].Manager
		if d.State != Unknown || d.Reason != "unsupported" || !d.Incomplete || len(d.Effective)+len(d.Top) != 0 {
			t.Fatal(d)
		}
	}
	c.Managers.Observed = []Evidence{npm}
	prefs.Managers = append(prefs.Managers, Preference{Repository: c.Repository, Directory: "web", Kind: Override, Scope: Repository, Source: "review", Values: []string{"pnpm"}})
	d := resolveForTest(t, prefs, c)[0].Manager
	if d.State != Resolved || d.Reason != "override" || !slices.Equal(d.Effective, []string{"pnpm"}) || d.UnsupportedSource != "manifest" {
		t.Fatal(d)
	}
	c.Managers.Observed = nil
	c.Managers.Restrictions = append(c.Managers.Restrictions, Restriction{"other", []string{"npm"}})
	d = resolveForTest(t, Preferences{}, c)[0].Manager
	if d.State != Blocked || len(d.Effective) != 0 {
		t.Fatal(d)
	}
}
