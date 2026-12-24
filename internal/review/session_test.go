package review

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
)

func read(t *testing.T, name string, target any) {
	t.Helper()
	data, err := os.ReadFile("../../docs/bootstrap/m15-shared/" + name + ".json")
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(data, target); err != nil {
		t.Fatal(err)
	}
}

func fixture(t *testing.T) (Scope, Snapshot) {
	scope := Scope{"/demo", "demo", []Binding{{"demo/app", "/demo/app"}, {"demo/api", "/demo/api"}}}
	x := Snapshot{Safe: true, Complete: true, Baseline: "fresh"}
	read(t, "inventory", &x)
	read(t, "review-plan", &x.Plan)
	return scope, x
}

func unresolved(t *testing.T, x Snapshot) Snapshot {
	var resolution struct {
		Decisions []struct {
			Component, Practice, Reason string
			Observed                    []string
		}
	}
	read(t, "unresolved", &resolution)
	var inventory, choices map[string]any
	var onboarding struct{ Pin map[string]any }
	read(t, "inventory", &inventory)
	read(t, "unresolved", &choices)
	read(t, "onboarding", &onboarding)
	x.Plan.InputsDigest = digest(map[string]any{"inventory": inventory, "resolution": choices, "pin": onboarding.Pin})
	x.Plan.Outcome = "needs_decision"
	for _, d := range resolution.Decisions {
		if d.Practice == "manager" && d.Reason == "ambiguous" {
			for i, m := range x.Plan.Decisions {
				if m.ComponentDigest == d.Component {
					x.Plan.Decisions[i] = Decision{ComponentDigest: d.Component, Repository: m.Repository, Observed: d.Observed, Reason: "conflict"}
				}
			}
		}
	}
	return x
}

func inspect(t *testing.T, scope Scope) (Session, Inspection) {
	t.Helper()
	s, r := Reduce(Start(), Select{scope})
	if r != (Inspection{}) || s.View().Focus != "inspect" {
		t.Fatal(s.View())
	}
	s, r = Reduce(s, Confirm{s.View().Prompt, true})
	scopeForRequest, ok := s.ScopeFor(r)
	if !ok || s.View().Phase != "inspecting" || scopeForRequest.Bindings[0].ID != "demo/api" {
		t.Fatal(s.View())
	}
	return s, r
}
func display(t *testing.T, scope Scope, x Snapshot) View {
	t.Helper()
	s, r := inspect(t, scope)
	s, next := Reduce(s, Result{r, x})
	if next != (Inspection{}) {
		t.Fatal("unexpected effect")
	}
	return s.View()
}

func TestSession(t *testing.T) {
	t.Run("SF-27-01", func(t *testing.T) {
		s, r := Reduce(Start(), Confirm{Inspect: true})
		if r != (Inspection{}) || !slices.Equal(s.View().Fields, []string{"destination", "name", "bindings"}) || s.View().Focus != "destination" || s.View().Phase != "scope" {
			t.Fatal(s.View())
		}
		for _, sc := range []Scope{{Destination: "/demo"}, {Destination: "/demo", Name: "demo"}} {
			if state, r := Reduce(Start(), Select{sc}); r != (Inspection{}) || state.View().Exit != 2 {
				t.Fatal(state.View())
			}
		}
	})
	t.Run("SF-27-02", func(t *testing.T) {
		sc, _ := fixture(t)
		s, _ := Reduce(Start(), Select{sc})
		s, r := Reduce(s, Confirm{s.View().Prompt, false})
		if r != (Inspection{}) || s.View().Exit != 130 || len(s.View().Scope.Bindings) != 0 {
			t.Fatal(s.View())
		}
	})
	t.Run("SF-27-03", func(t *testing.T) {
		sc, x := fixture(t)
		v := display(t, sc, unresolved(t, x))
		if v.Phase != "practices" || len(v.Components) != 4 || !slices.Equal(v.Questions, []string{"05e944ce24ce6141b30a624c4853808093f8657068c2dbc13020e7a09db98435"}) || v.Focus != v.Questions[0] || !slices.Equal(v.Managers[1].Observed, []string{"npm", "pnpm"}) {
			t.Fatal(v)
		}
	})
	t.Run("SF-27-04", func(t *testing.T) {
		sc, x := fixture(t)
		a := display(t, sc, x)
		sc.Destination = "/other"
		x.Plan.Layout = "independent"
		b := display(t, sc, x)
		if b.Layout != "independent" || b.PlanDigest == "" || a.PlanDigest == b.PlanDigest || !slices.Equal(a.Components, b.Components) {
			t.Fatal(b)
		}
	})
	t.Run("SF-27-05", func(t *testing.T) {
		sc, _ := fixture(t)
		sc.Bindings[1].Root = "/api"
		if s, r := Reduce(Start(), Select{sc}); r != (Inspection{}) || s.View().Exit != 3 {
			t.Fatal(s.View())
		}
	})
	t.Run("SF-27-06", func(t *testing.T) {
		sc, _ := fixture(t)
		sc.Bindings[1] = sc.Bindings[0]
		if s, r := Reduce(Start(), Select{sc}); r != (Inspection{}) || s.View().Exit != 2 {
			t.Fatal(s.View())
		}
	})
	t.Run("SF-27-07", func(t *testing.T) {
		sc, x := fixture(t)
		var golden struct{ PlanDigest string }
		read(t, "review-plan", &golden)
		a := display(t, sc, x)
		slices.Reverse(sc.Bindings)
		if a.PlanDigest != golden.PlanDigest || display(t, sc, x).PlanDigest != golden.PlanDigest {
			t.Fatal(a)
		}
	})
	t.Run("SF-27-08", func(t *testing.T) {
		sc, x := fixture(t)
		x.Baseline = "verified"
		x.Revision = x.Plan.BaselineDigest
		v := display(t, sc, x)
		if v.Phase != "overview" || v.Readiness.Deployment != "blocked" || v.Readiness.Local != "ready" || v.Revision != x.Revision {
			t.Fatal(v)
		}
	})
	t.Run("SF-27-09", func(t *testing.T) {
		sc, x := fixture(t)
		x.Baseline = "missing"
		v := display(t, sc, x)
		if v.Phase != "scope" || v.Focus != "bindings" || v.PlanDigest != "" || v.Reason != "missing_baseline" {
			t.Fatal(v)
		}
	})
	t.Run("SF-27-10", func(t *testing.T) {
		sc, x := fixture(t)
		x.Complete = false
		v := display(t, sc, x)
		if v.Exit != 4 || v.Reason != "incomplete" || len(v.Components) != 0 || v.Scope.Name != "" {
			t.Fatal(v)
		}
	})
}

func TestIsolation(t *testing.T) {
	sc, x := fixture(t)
	s, old := inspect(t, sc)
	_, foreign := inspect(t, sc)
	s, _ = Reduce(s, Select{sc})
	s, current := Reduce(s, Confirm{s.View().Prompt, true})
	for _, event := range []Event{Confirm{s.View().Prompt, true}, Result{old, x}, Result{foreign, x}, Result{Inspection{}, x}} {
		if next, r := Reduce(s, event); r != (Inspection{}) || next.View().Phase != "inspecting" {
			t.Fatal("stale event")
		}
	}
	sc.Bindings[0].ID = "changed"
	returned, _ := s.ScopeFor(current)
	returned.Bindings[0].ID = "changed"
	s, _ = Reduce(s, Result{current, unresolved(t, x)})
	v := s.View()
	if len(v.Questions) != 1 {
		t.Fatal(v)
	}
	v.Questions[0] = "changed"
	v.Components[0].Path = "changed"
	v.Scope.Bindings[0].ID = "changed"
	x.Components[0].Path = "changed"
	s, _ = Reduce(s, Result{current, Snapshot{}})
	v = s.View()
	if v.Phase != "practices" || v.Questions[0] == "changed" || v.Components[0].Path == "changed" || v.Scope.Bindings[0].ID != "demo/api" {
		t.Fatal(v)
	}
}

func TestRefusals(t *testing.T) {
	sc, x := fixture(t)
	for _, root := range []string{"/demo", "/", "/demo/.tforge/x", "/demo/api/sub", "/demo/api"} {
		sc.Bindings[0].Root = root
		if s, r := Reduce(Start(), Select{sc}); s.View().Exit != 3 || r != (Inspection{}) {
			t.Fatal(root)
		}
	}
	sc, x = fixture(t)
	x.Safe = false
	x.Complete = false
	if display(t, sc, x).Exit != 3 {
		t.Fatal("unsafe must win")
	}
	x.Safe = true
	x.Complete = true
	x.Plan.Repositories[0] = "unselected"
	if display(t, sc, x).Exit != 3 {
		t.Fatal("wrong bindings")
	}
	for _, mutate := range []func(*Snapshot){
		func(x *Snapshot) { x.Plan.InputsDigest = "" },
		func(x *Snapshot) { x.Baseline = "verified" },
		func(x *Snapshot) { x.Components = x.Components[:3] },
		func(x *Snapshot) { x.Plan.Decisions[1] = x.Plan.Decisions[0] },
		func(x *Snapshot) { x.Plan.Decisions[1].Effective = nil },
		func(x *Snapshot) { x.Plan.Readiness.Local = "" },
	} {
		sc, x := fixture(t)
		mutate(&x)
		if display(t, sc, x).Exit != 4 {
			t.Fatal("accepted incomplete projection")
		}
	}
}

func TestConfirmationBoundToDisplay(t *testing.T) {
	sc, x := fixture(t)
	s, _ := Reduce(Start(), Select{sc})
	delayed := Confirm{s.View().Prompt, true}
	sc.Bindings[0].Root = "/demo/changed"
	s, _ = Reduce(s, Select{sc})
	s, r := Reduce(s, delayed)
	if r != (Inspection{}) || s.View().Focus != "inspect" {
		t.Fatal("old prompt authorized a new root")
	}
	s, r = Reduce(s, Confirm{s.View().Prompt, true})
	scopeForRequest, ok := s.ScopeFor(r)
	if !ok || scopeForRequest.Bindings[1].Root != "/demo/changed" {
		t.Fatal("fresh confirmation failed")
	}
	s, _ = Reduce(s, Result{r, x})
	*x.Plan.Decisions[1].Configured = "mutated"
	m := s.View().Managers[1]
	*m.Effective = "mutated"
	m.Observed[0] = "mutated"
	m = s.View().Managers[1]
	if *m.Effective != "pnpm" || *m.Configured != "pnpm" || m.Observed[0] != "npm" {
		t.Fatal("manager view aliased")
	}
}

func TestInspectionSubstitution(t *testing.T) {
	sc, x := fixture(t)
	s, first := inspect(t, sc)
	sc.Bindings[1].Root = "/demo/other"
	other, second := inspect(t, sc)
	original := first
	first = second
	for _, bad := range []Inspection{first, {}} {
		if scope, ok := s.ScopeFor(bad); ok || scope.Name != "" || len(scope.Bindings) != 0 {
			t.Fatal("foreign scope before dispatch")
		}
		var effect Inspection
		s, effect = Reduce(s, Result{bad, x})
		if effect != (Inspection{}) || s.View().Phase != "inspecting" {
			t.Fatal("foreign result accepted")
		}
	}
	a, ok := s.ScopeFor(original)
	b, otherOK := other.ScopeFor(second)
	if !ok || !otherOK || a.Bindings[0].Root != "/demo/api" || b.Bindings[0].Root != "/demo/other" {
		t.Fatal("confirmed scopes changed")
	}
	done, _ := Reduce(s, Result{original, x})
	if done.View().Phase != "practices" {
		t.Fatal("original result lost")
	}
	edited, _ := Reduce(s, Select{sc})
	for _, state := range []Session{done, edited} {
		if _, ok := state.ScopeFor(original); ok {
			t.Fatal("expired inspection resolved")
		}
	}
}

func TestMissingBaselinePrecedence(t *testing.T) {
	for _, tc := range []struct {
		name           string
		safe, complete bool
		exit           int
		reason         string
	}{
		{"unsafe", false, false, 3, "unsafe_or_unreadable"},
		{"incomplete", true, false, 4, "incomplete"},
		{"complete", true, true, 0, "missing_baseline"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sc, x := fixture(t)
			x.Safe, x.Complete, x.Baseline = tc.safe, tc.complete, "missing"
			v := display(t, sc, x)
			if v.Exit != tc.exit || v.Reason != tc.reason || v.PlanDigest != "" || len(v.Components) != 0 {
				t.Fatal(v)
			}
			if tc.exit != 0 && (v.Phase != "stopped" || v.Scope.Name != "") {
				t.Fatal("exposed scope")
			}
			if tc.exit == 0 && (v.Phase != "scope" || v.Focus != "bindings" || v.Prompt != nil) {
				t.Fatal("expected binding review")
			}
		})
	}
}
