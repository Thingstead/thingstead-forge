package terminal

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/Thingstead/thingstead-forge/internal/catalog"
	"github.com/Thingstead/thingstead-forge/internal/onboarding"
	"github.com/Thingstead/thingstead-forge/internal/review"
	"github.com/Thingstead/thingstead-forge/internal/rune"
)

func hash(text string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(text))) }

func candidate(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile("../../docs/bootstrap/m15-shared/" + name + ".json")
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// rehearse is the synthetic coordinator. Use the public fixture encoding
// only here. The terminal receives no document paths to open or policy rules.
func rehearse(t *testing.T, a review.Answer, deny bool) review.Snapshot {
	t.Helper()
	x := review.Snapshot{Safe: true, Complete: true, Baseline: "fresh", Details: &review.Details{}}
	x.Plan = review.Plan{APIVersion: "factory/v1alpha1", Kind: "AdoptionPlan", Workspace: "demo", Layout: "parent",
		Repositories: []string{"demo/api", "demo/app"}, BaselineDigest: hash(`["absent","absent","absent"]`), Outcome: "planned",
		Changes: []review.Change{
			{Path: ".tforge/catalog.yaml", Action: "create", Reason: "catalog"},
			{Path: ".tforge/profiles/engineering.yaml", Action: "create", Reason: "practices"},
			{Path: ".tforge/workspace.yaml", Action: "create", Reason: "workspace"},
		}}

	fixture(t, "inventory", &x)
	var inventory map[string]any
	var pin struct{ Pin map[string]string }
	var data struct {
		Components []struct {
			Sources []struct{ Path, Digest string }
		}
	}
	fixture(t, "inventory", &inventory)
	fixture(t, "inventory", &data)
	fixture(t, "onboarding", &pin)
	allowed := []string{"npm", "pnpm"}
	if deny {
		allowed = []string{"npm"}
	}
	policy, err := json.Marshal(map[string][]string{"allowed": allowed})
	if err != nil {
		t.Fatal(err)
	}
	policyPin := hash(string(policy))
	ref := policyPin + "#/allowed"
	in := rune.ReviewInput{PolicyDigest: policyPin, Rules: map[string][]string{ref: allowed}}
	var nodes []catalog.Component
	for i, c := range x.Components {
		item := rune.Item{Component: rune.Component{Repository: c.Repository, Stack: c.Stack, Manifest: c.Path}, ComponentDigest: c.ID(), Sources: map[string]string{}}
		for _, src := range data.Components[i].Sources {
			item.Sources[src.Path] = src.Digest
		}
		switch c.Stack {
		case "dotnet":
			item.Managers.Observed = []rune.Evidence{{Value: "nuget", Source: c.Path}}
			item.Tests.Observed = []rune.Evidence{{Value: "xunit", Source: c.Path}}
		case "node":
			item.Managers = rune.Facts{Required: true, Observed: []rune.Evidence{{Value: "npm", Source: "web/package-lock.json"}, {Value: "pnpm", Source: "web/pnpm-lock.yaml"}}, Restrictions: []rune.Restriction{{Source: ref, Allowed: allowed}}}
		}
		nodes = append(nodes, catalog.Component{ID: c.ID(), Repository: c.Repository, Stack: c.Stack, Manifest: c.Path})
		in.Inventory = append(in.Inventory, item)
	}
	result, err := onboarding.ResolvePractices(in, onboarding.ManagerSelection{Component: a.Component, Manager: a.Manager})
	if err != nil {
		t.Fatal(err)
	}
	x.Plan.PolicyDigest = result.PolicyDigest
	x.Plan.InputsDigest, err = onboarding.PracticeDigest(inventory, pin.Pin, result)
	if err != nil {
		t.Fatal(err)
	}
	x.Plan.Decisions = nil
	for _, m := range result.Managers {
		x.Plan.Decisions = append(x.Plan.Decisions, review.Decision{Repository: m.Repository, ComponentDigest: m.ComponentDigest, Observed: m.Observed, Configured: m.Configured, Effective: m.Effective, Reason: m.Reason})
	}
	for _, tr := range result.Traces {
		for _, obs := range tr.Manager.Observed {
			for _, p := range obs.Sources {
				x.Details.Sources = append(x.Details.Sources, review.Source{Component: tr.ComponentDigest, Manager: obs.Value, Path: p})
			}
		}
	}
	var readiness struct {
		Local, Deployment string
		Findings          []struct {
			Workload string
			Reasons  []string
		}
	}
	fixture(t, "readiness", &readiness)
	x.Plan.Readiness = review.Readiness{Local: readiness.Local, Deployment: readiness.Deployment}
	for _, f := range readiness.Findings {
		if f.Workload == "deploy" && len(f.Reasons) == 1 && f.Reasons[0] == "expired" {
			x.Details.DeploymentExpired = true
		}
	}
	link := catalog.Edge{Source: nodes[3].ID, Relation: "consumesApi", Target: nodes[0].ID}
	relationships := catalog.ReviewRelationships(nodes, []catalog.Claim{{Edge: link, Evidence: "inferred"}}, catalog.DeclarationReview{})
	if len(relationships.Edges) != 0 || relationships.Findings[0].Reason != "suggestion" {
		t.Fatal(relationships)
	}
	x.Details.Suggestions = []review.Suggestion{{Source: link.Source, Target: link.Target}}
	if result.Exit == 5 {
		x.Plan.Outcome = "needs_decision"
		x.Plan.Changes = []review.Change{}
		return x
	}
	for i, name := range []string{"catalog", "engineering", "configured"} {
		text := candidate(t, name)
		if name == "engineering" {
			text = strings.Replace(text, `"manager": "pnpm"`, `"manager": "`+*result.Managers[1].Effective+`"`, 1)
		}
		change := &x.Plan.Changes[i]
		after := hash(text)
		change.After = &after
		x.Details.Files = append(x.Details.Files, review.Document{Path: change.Path, After: text, Owned: true, Cleared: true})
	}
	return x
}

func begin(t *testing.T) review.Session {
	s := selected(scope())
	s, r := review.Reduce(s, review.Confirm{Prompt: s.View().Prompt, Inspect: true})
	s, _ = review.Reduce(s, review.Result{Request: r, Snapshot: rehearse(t, review.Answer{}, false)})
	if s.View().Phase != "practices" {
		t.Fatal(s.View())
	}
	return s
}

func answer(t *testing.T, s review.Session, key string, deny bool) review.Session {
	t.Helper()
	_, choice := Open(s).Key(key, false)
	pending, request := s.Choose(choice.Answer)
	if request == (review.Replan{}) || pending.View().PlanDigest != "" || len(pending.View().Diffs) > 0 {
		t.Fatal("missing invalidation")
	}
	next, _ := review.Reduce(pending, review.Replanned{Request: request, Snapshot: rehearse(t, request.Answer(), deny)})
	return next
}

func TestReviewDetails(t *testing.T) {
	t.Run("SF-27-21", func(t *testing.T) {
		s := Open(begin(t))
		panel := navigate(t, s, "E")
		text := panel.Render(100, true)
		for _, v := range []string{"web/package-lock.json", "web/pnpm-lock.yaml", "Effective unset", "Reason conflict"} {
			if !strings.Contains(text, v) {
				t.Fatal(text)
			}
		}
		if navigate(t, panel, "Esc").Render(60, false) != s.Render(60, false) {
			t.Fatal("changed focus")
		}
	})
	t.Run("SF-27-22", func(t *testing.T) {
		start := begin(t)
		next := answer(t, start, "2", false).View()
		var want struct{ PlanDigest string }
		fixture(t, "review-plan", &want)
		if next.PlanDigest != want.PlanDigest || next.Phase != "review" || !reflect.DeepEqual(start.View().Components, next.Components) || !reflect.DeepEqual(start.View().Managers[0], next.Managers[0]) {
			t.Fatal(next.PlanDigest, next.Phase, next.Reason)
		}
	})
	t.Run("SF-27-23", func(t *testing.T) {
		s := answer(t, begin(t), "2", false)
		prev := s.View()
		_, change := Open(s).Key("1", false)
		edit, _ := review.Reduce(s, change.Edit)
		if len(edit.View().Diffs) != 0 {
			t.Fatal("old diff")
		}
		next := answer(t, edit, "1", false).View()
		if next.Phase != "review" || next.PlanDigest == prev.PlanDigest || *next.Managers[1].Effective != "npm" || next.Diffs[0] != prev.Diffs[0] || next.Diffs[2] != prev.Diffs[2] || !strings.Contains(next.Diffs[1].After, `"manager": "npm"`) {
			t.Fatal(next.Phase)
		}
	})
	t.Run("SF-27-24", func(t *testing.T) {
		s := begin(t)
		_, choice := Open(s).Key("3", false)
		next, e := s.Choose(choice.Answer)
		if next.View().Exit != 5 || next.View().Reason != "needs_decision" || e != (review.Replan{}) || len(next.View().Diffs) > 0 {
			t.Fatal(next.View())
		}
	})
	t.Run("SF-27-25", func(t *testing.T) {
		s := answer(t, begin(t), "2", true)
		v := s.View()
		if v.Phase != "practices" || v.Managers[1].Effective != nil || v.Managers[1].Reason != "restricted" || !strings.Contains(Open(s).Render(90, true), "Restricted by policy") || len(v.Diffs) != 0 {
			t.Fatal(v)
		}
	})
	t.Run("SF-27-26", func(t *testing.T) {
		s := Open(answer(t, begin(t), "2", false))
		d := navigate(t, s, "D")
		text := d.Render(160, true)
		if len(d.ExpandedFiles()) != 3 || strings.Count(text, "Owner   Forge") != 3 || s.ExpandedFiles() != nil {
			t.Fatal(text)
		}
		for i, name := range []string{"catalog", "engineering", "configured"} {
			raw := candidate(t, name)
			if d.ExpandedFiles()[i].After != raw || !strings.Contains(text, raw) {
				t.Fatal(name)
			}
		}
	})
	t.Run("SF-27-27", func(t *testing.T) {
		s := answer(t, begin(t), "2", false)
		text := Open(s).Render(80, true)
		if s.View().Phase != "review" || !strings.Contains(text, "Local preview   ready") || !strings.Contains(text, "Deployment      blocked") || !strings.Contains(text, "proof expired") {
			t.Fatal(text)
		}
	})
	t.Run("SF-27-28", func(t *testing.T) {
		s := answer(t, begin(t), "2", false)
		text := navigate(t, Open(s), "L").Render(90, true)
		if !strings.Contains(text, "No declared evidence") || !strings.Contains(text, "web/package.json") || !strings.Contains(text, "Api.csproj") || s.View().Diffs[0].After != candidate(t, "catalog") {
			t.Fatal(text)
		}
	})
	t.Run("SF-27-29", func(t *testing.T) {
		s := begin(t)
		_, a := Open(s).Key("2", false)
		pending, r := s.Choose(a.Answer)
		for _, raw := range []string{"CANARY\x1b[2J", "CANARY secret"} {
			x := rehearse(t, a.Answer, false)
			x.Details.Files[2].After = raw
			x.Details.Files[2].Cleared = strings.Contains(raw, "\x1b")
			hash := hash(raw)
			x.Plan.Changes[2].After = &hash
			bad, _ := review.Reduce(pending, review.Replanned{Request: r, Snapshot: x})
			if bad.View().Exit != 3 || len(bad.View().Diffs) > 0 || strings.Contains(Open(bad).Render(80, true), "CANARY") {
				t.Fatal("unsafe preview")
			}
		}
	})
	t.Run("SF-27-30", func(t *testing.T) {
		s := answer(t, begin(t), "2", false)
		sc := scope()
		sc.Destination = "/elsewhere"
		back, e := review.Reduce(s, review.Select{Scope: sc})
		if e != (review.Inspection{}) || back.View().PlanDigest != "" || len(back.View().Diffs) > 0 || back.View().Prompt == nil || back.View().Focus != "inspect" {
			t.Fatal(back.View())
		}
	})
}

func TestReplanGeneration(t *testing.T) {
	s := begin(t)
	_, choice := Open(s).Key("2", false)
	another := begin(t)
	if _, r := another.Choose(choice.Answer); r != (review.Replan{}) {
		t.Fatal("foreign answer with same digest")
	}
	pending, r := s.Choose(choice.Answer)
	changed, _ := review.Reduce(pending, review.Select{Scope: scope()})
	reply := review.Replanned{Request: r, Snapshot: rehearse(t, r.Answer(), false)}
	delayed, _ := review.Reduce(changed, reply)
	if delayed.View().Prompt != changed.View().Prompt || delayed.View().PlanDigest != "" {
		t.Fatal("late response")
	}
	done, _ := review.Reduce(pending, reply)
	replay, _ := review.Reduce(done, review.Replanned{Request: r})
	if replay.View().Phase != "review" || replay.View().PlanDigest != done.View().PlanDigest {
		t.Fatal("response reused")
	}
	stale, _ := review.Reduce(done, review.Edit{Generation: choice.Generation, Component: choice.Component})
	if stale.View().Phase != "review" {
		t.Fatal("stale edit")
	}
}

func TestReplanIntegrity(t *testing.T) {
	s := begin(t)
	_, choice := Open(s).Key("2", false)
	pending, r := s.Choose(choice.Answer)
	for name, mutate := range map[string]func(*review.Snapshot){
		"missing source":  func(x *review.Snapshot) { x.Details.Sources = x.Details.Sources[:2] },
		"wrong directory": func(x *review.Snapshot) { x.Details.Sources[1].Path = "admin/package-lock.json" },
		"wrong manager":   func(x *review.Snapshot) { bad := "npm"; x.Plan.Decisions[1].Effective = &bad },
		"sibling":         func(x *review.Snapshot) { x.Plan.Decisions[0].Reason = "default" },
		"unowned":         func(x *review.Snapshot) { x.Details.Files[1].Owned = false },
		"stale digest":    func(x *review.Snapshot) { x.Details.Files[2].After += " " },
		"missing row":     func(x *review.Snapshot) { x.Details.Files = x.Details.Files[:2] },
		"path":            func(x *review.Snapshot) { x.Details.Files[0].Path = "../catalog.yaml" },
	} {
		t.Run(name, func(t *testing.T) {
			x := rehearse(t, r.Answer(), false)
			mutate(&x)
			bad, _ := review.Reduce(pending, review.Replanned{Request: r, Snapshot: x})
			if bad.View().Phase != "stopped" || len(bad.View().Diffs) != 0 || bad.View().PlanDigest != "" {
				t.Fatal("partial review")
			}
		})
	}
}

func TestPriorBytes(t *testing.T) {
	s := begin(t)
	_, c := Open(s).Key("2", false)
	pending, r := s.Choose(c.Answer)
	x := rehearse(t, r.Answer(), false)
	old := strings.Replace(candidate(t, "engineering"), "pnpm", "npm", 1)
	pin := hash(old)
	x.Plan.Changes[1].Action = "update"
	x.Plan.Changes[1].Before = &pin
	x.Details.Files[1].Before = old
	reply := review.Replanned{Request: r, Snapshot: x}
	ready, _ := review.Reduce(pending, reply)
	panel := navigate(t, Open(ready), "D")
	text := panel.Render(160, true)
	if !strings.Contains(text, old) || !strings.Contains(text, candidate(t, "engineering")) {
		t.Fatal("inexact diff")
	}
	reply.Snapshot.Details.Files[1].Before = "tampered"
	rows := panel.ExpandedFiles()
	rows[1].Before = "alias"
	if panel.ExpandedFiles()[1].Before != old || ready.View().Diffs[1].Before != old {
		t.Fatal("diff mutated")
	}
	if bad, _ := review.Reduce(pending, reply); bad.View().Exit != 3 {
		t.Fatal("bad preimage")
	}
}

func TestDiffWrapBoundaries(t *testing.T) {
	for _, width := range []int{1, 7, 8, 32, 60, 160} {
		part := func(ch string) string { return "#" + strings.Repeat(ch, width-1) }
		a, b, c := part("a"), part("b"), part("c")
		one, two := a+"\n"+b+c+"\n", a+b+"\n"+c+"\n"
		for _, linear := range []bool{false, true} {
			render := func(before, after string) string {
				file := review.Diff{Action: "update", Document: review.Document{Before: before, After: after}}
				panel := Screen{panel: "D", view: review.View{Diffs: []review.Diff{file}}}
				frame := panel.Render(width, linear)
				for line := range strings.SplitSeq(frame, "\n") {
					if len(line) > width {
						t.Fatalf("width %d exceeded by %q", width, line)
					}
				}
				if panel.ExpandedFiles()[0] != file {
					t.Fatal("wrapped source bytes")
				}
				return frame
			}
			base := render(one, two)
			if base == render(two, two) || base == render(one, one) {
				t.Errorf("ambiguous newline at width %d linear %t", width, linear)
			}
		}
	}
}

func TestDiffLiteralRows(t *testing.T) {
	raw := "More |literal|\n\nLine |end|  \n[no final newline]"
	panel := Screen{panel: "D", view: review.View{Diffs: []review.Diff{{Action: "create", Document: review.Document{After: raw}}}}}
	frame := panel.Render(32, true)
	for _, row := range []string{"Line |More |literal||", "Line ||", "Line |Line |end|  |", "Line |[no final newline]|", "[no final newline]"} {
		if !strings.Contains(frame, "\n"+row+"\n") {
			t.Fatalf("missing %q in %q", row, frame)
		}
	}
	if !strings.Contains(panel.Render(16, false), "Line |More |lit|\nMore |eral||") {
		t.Fatal("missing continuation")
	}
}

func TestDiffMarkerCompatibility(t *testing.T) {
	for _, raw := range []string{"Line |start|", "More |tail|", "[no final newline]", "end  "} {
		file := review.Diff{Action: "update", Document: review.Document{Before: "simple\n\nplain\n", After: raw + "\n"}}
		panel := Screen{panel: "D", view: review.View{Diffs: []review.Diff{file}}}
		frame := panel.Render(80, true)
		if !strings.Contains(frame, "\nLine |"+raw+"|\n") {
			t.Fatalf("ambiguous literal in %q", frame)
		}
		if !strings.Contains(frame, "\nBefore (14 bytes)\nsimple\n\nplain\nAfter ") {
			t.Fatalf("ordinary rows changed %q", frame)
		}
	}
}
