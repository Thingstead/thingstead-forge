package terminal

import (
	"strings"
	"testing"

	"github.com/Thingstead/thingstead-forge/internal/review"
)

// Both identities flatten to demo/app/web/package.json if the repository
// boundary is lost. Only the requested component needs a manager.
func boundaryScreen(t *testing.T, focus int, path string, dashboard bool) (Screen, string) {
	t.Helper()
	sc := scope()
	sc.Bindings[1].ID = "demo"
	state := selected(sc)
	state, req := review.Reduce(state, review.Confirm{Prompt: state.View().Prompt, Inspect: true})
	x := review.Snapshot{Safe: true, Complete: true, Baseline: "fresh", Components: []review.Component{
		{Repository: "demo", Path: path, Stack: "node"},
		{Repository: "demo/app", Path: "web/package.json", Stack: "node"},
	}}
	fixture(t, "review-plan", &x.Plan)
	x.Plan.Repositories[0] = "demo"
	x.Plan.Decisions[0] = x.Plan.Decisions[1]
	for i, c := range x.Components {
		m := &x.Plan.Decisions[i]
		m.Repository = c.Repository
		m.ComponentDigest = c.ID()
		if i == focus {
			m.Configured, m.Effective, m.Reason = nil, nil, "conflict"
		}
	}
	x.Plan.Outcome = "needs_decision"
	if dashboard {
		x.Baseline = "verified"
		x.Revision = x.Plan.BaselineDigest
	}
	state, _ = review.Reduce(state, review.Result{Request: req, Snapshot: x})
	if state.View().PlanDigest == "" {
		t.Fatal("invalid test snapshot")
	}
	return Open(state), x.Components[focus].ID()
}

func TestComponentBoundary(t *testing.T) {
	for i, want := range []string{"Repository demo\nManifest app/web/package.json", "Repository demo/app\nManifest web/package.json"} {
		s, id := boundaryScreen(t, i, "app/web/package.json", false)
		for _, w := range []int{32, 60, 120} {
			frame := s.Render(w, false)
			checkText(t, frame, w)
			prompt, _, _ := strings.Cut(frame, "Which manager")
			rows := strings.Split(prompt, "\n")
			for j, row := range rows {
				left, _, _ := strings.Cut(row, " | ")
				rows[j] = strings.TrimRight(left, " ")
			}
			if !strings.Contains(strings.Join(rows, "\n"), want+"\n") {
				t.Fatalf("identity missing at %d: %s", w, prompt)
			}
			_, choice := s.Key("1", false)
			if choice.Component != id || choice.Manager != "npm" {
				t.Fatal(choice)
			}
		}
		dashboard, _ := boundaryScreen(t, i, "app/web/package.json", true)
		for _, page := range []string{"2", "3"} {
			text := navigate(t, dashboard, page).Render(60, true)
			if !strings.Contains(text, want) {
				t.Fatal(text)
			}
		}
	}
}

func TestSpokenFocus(t *testing.T) {
	for _, s := range []Screen{Open(selected(scope())), screen(t, false), screen(t, true)} {
		for _, width := range []int{32, 120} {
			spoken := func(s Screen) string {
				text := s.Render(width, width == 120)
				return strings.Join(strings.FieldsFunc(text, func(r rune) bool { return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9') }), " ")
			}
			before := spoken(s)
			after := spoken(navigate(t, s, "Tab"))
			if before == after || !strings.Contains(before, "Focused") || !strings.Contains(after, "Focused") {
				t.Fatalf("focus not announced at %d", width)
			}
		}
	}
}

func TestManagerDisplayLimit(t *testing.T) {
	for _, n := range []int{4096, 4097} {
		suffix := "/package.json"
		path := strings.Repeat("x", n-len(suffix)) + suffix
		s, id := boundaryScreen(t, 0, path, false)
		text := s.Render(32, true)
		if n == 4096 {
			_, c := s.Key("1", false)
			if c.Component != id || c.Manager != "npm" || !strings.Contains(strings.ReplaceAll(text, "\n", ""), path) {
				t.Fatal("lost valid boundary")
			}
			continue
		}
		if !strings.Contains(text, "Manager choice unavailable") || strings.Contains(text, "Decide later") {
			t.Fatal("misleading prompt")
		}
		for _, key := range []string{"1", "2", "3", "Tab", "Enter", "Down"} {
			s = navigate(t, s, key)
		}
		other, otherID := boundaryScreen(t, 1, path, false)
		if _, c := other.Key("1", false); c.Component != otherID {
			t.Fatal("unrelated component blocked")
		}
	}
}
