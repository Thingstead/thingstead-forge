package review

import (
	"crypto/sha256"
	"fmt"
	"os"
	"strings"
	"testing"
)

func managerSnapshot(t *testing.T, manager string) Snapshot {
	t.Helper()
	_, x := fixture(t)
	api, web := &x.Plan.Decisions[0], &x.Plan.Decisions[1]
	x.Details = &Details{Sources: []Source{
		{api.ComponentDigest, "nuget", "Api.csproj"},
		{web.ComponentDigest, "npm", "web/package-lock.json"},
		{web.ComponentDigest, "pnpm", "web/pnpm-lock.yaml"},
	}}
	if manager == "restricted" {
		web.Configured, web.Effective, web.Reason = nil, nil, manager
		x.Plan.Changes, x.Plan.Outcome = []Change{}, "needs_decision"
		return x
	}
	web.Configured, web.Effective = &manager, &manager
	for i, name := range []string{"catalog", "engineering", "configured"} {
		b, err := os.ReadFile("../../docs/bootstrap/m15-shared/" + name + ".json")
		if err != nil {
			t.Fatal(err)
		}
		c := x.Plan.Changes[i]
		body := string(b)
		if c.Reason == "practices" {
			body = strings.Replace(body, `"manager": "pnpm"`, `"manager": "`+manager+`"`, 1)
			*c.After = fmt.Sprintf("%x", sha256.Sum256([]byte(body)))
		}
		x.Details.Files = append(x.Details.Files, Document{Path: c.Path, After: body, Owned: true, Cleared: true})
	}
	return x
}

func TestManagerEditChangeScope(t *testing.T) {
	scope, _ := fixture(t)
	start, req := inspect(t, scope)
	original := managerSnapshot(t, "pnpm")
	reviewed, _ := Reduce(start, Result{req, original})
	v := reviewed.View()
	web := v.Managers[1].ComponentDigest
	edit, _ := Reduce(reviewed, Edit{web, v.Generation})
	if edit.View().Phase != "practices" || len(edit.View().Diffs) != 0 {
		t.Fatal("expected a fresh manager prompt")
	}
	answer := func(s Session, x Snapshot) Session {
		t.Helper()
		v := s.View()
		pending, request := s.Choose(Answer{Generation: v.Generation, PlanDigest: v.PlanDigest, Component: web, Manager: "npm"})
		next, _ := Reduce(pending, Replanned{request, x})
		return next
	}
	denied := answer(edit, managerSnapshot(t, "restricted"))
	if denied.View().Phase != "practices" || len(denied.View().Diffs) != 0 {
		t.Fatal("expected retry after restriction")
	}
	for name, i := range map[string]int{"catalog": 0, "workspace": 2} {
		t.Run(name, func(t *testing.T) {
			x := managerSnapshot(t, "npm")
			x.Details.Files[i].After += "\n"
			*x.Plan.Changes[i].After = fmt.Sprintf("%x", sha256.Sum256([]byte(x.Details.Files[i].After)))
			// A fresh inspection may adopt this valid change. An edit may not,
			// even if the original coordinator mutates its pointers after review.
			*original.Plan.Changes[i].After = *x.Plan.Changes[i].After
			fresh, _ := Reduce(reviewed, Select{scope})
			fresh, token := Reduce(fresh, Confirm{fresh.View().Prompt, true})
			fresh, _ = Reduce(fresh, Result{token, x})
			if fresh.View().Phase != "review" {
				t.Fatal("pin survived fresh inspection")
			}
			for _, s := range []Session{edit, denied} {
				got := answer(s, x).View()
				if got.Exit != 4 || got.Phase != "stopped" || len(got.Diffs) != 0 || got.PlanDigest != "" {
					t.Fatal("unrelated replacement reached review")
				}
			}
		})
	}
	dropped := managerSnapshot(t, "npm")
	dropped.Plan.Changes = dropped.Plan.Changes[1:]
	dropped.Details.Files = dropped.Details.Files[1:]
	if answer(edit, dropped).View().Exit != 4 {
		t.Fatal("unrelated change disappeared")
	}
	for _, s := range []Session{edit, denied} {
		got := answer(s, managerSnapshot(t, "npm")).View()
		if got.Phase != "review" || len(got.Diffs) != 3 || got.Diffs[0] != v.Diffs[0] || got.Diffs[2] != v.Diffs[2] || got.Diffs[1] == v.Diffs[1] {
			t.Fatal("profile-only edit failed")
		}
	}

	t.Run("empty set", func(t *testing.T) {
		initial := managerSnapshot(t, "pnpm")
		initial.Plan.Changes, initial.Plan.Outcome = []Change{}, "unchanged"
		initial.Details.Files = nil
		ready, _ := Reduce(start, Result{req, initial})
		prompt, _ := Reduce(ready, Edit{web, ready.View().Generation})
		x := managerSnapshot(t, "npm")
		if answer(prompt, x).View().Exit != 4 {
			t.Fatal("new unrelated changes reached review")
		}
		x.Plan.Changes = x.Plan.Changes[1:2]
		x.Details.Files = x.Details.Files[1:2]
		if answer(prompt, x).View().Phase != "review" {
			t.Fatal("new profile-only change rejected")
		}
	})
}
