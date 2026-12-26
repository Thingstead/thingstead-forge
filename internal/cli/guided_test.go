package cli

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/Thingstead/thingstead-forge/internal/review"
)

func shared(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile("../../docs/bootstrap/m15-shared/" + name + ".json")
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func proposalFixture(t *testing.T, unresolved bool) projection {
	x := review.Snapshot{Safe: true, Complete: true, Baseline: "fresh", Details: &review.Details{DeploymentExpired: true}}
	for name, dst := range map[string]any{"inventory": &x, "review-plan": &x.Plan} {
		if err := json.Unmarshal(shared(t, name), dst); err != nil {
			t.Fatal(err)
		}
	}
	api, web := x.Plan.Decisions[0].ComponentDigest, x.Plan.Decisions[1].ComponentDigest
	x.Details.Sources = []review.Source{
		{Component: api, Manager: "nuget", Path: "Api.csproj"},
		{Component: web, Manager: "npm", Path: "web/package-lock.json"},
		{Component: web, Manager: "pnpm", Path: "web/pnpm-lock.yaml"},
	}
	if unresolved {
		// Canonical inventory, unresolved resolution and onboarding pin.
		x.Plan.InputsDigest = "b323d14d86de02bfe8e974b630741b54b3cb1974b03ce494711621ca8ad77b86"
		d := &x.Plan.Decisions[1]
		d.Configured, d.Effective, d.Reason = nil, nil, "conflict"
		x.Plan.Outcome, x.Plan.Changes = "needs_decision", []review.Change{}
	} else {
		for i, name := range []string{"catalog", "engineering", "configured"} {
			x.Details.Files = append(x.Details.Files, review.Document{Path: x.Plan.Changes[i].Path, After: string(shared(t, name)), Owned: true, Cleared: true})
		}
	}
	return projection{snapshot: x, pins: localPins{"demo-actor", "api:1,app:2", "demo:3/absent", "grant:1", "bundle:1"}}
}

type rehearsal struct {
	input                       reviewInput
	host                        reviewHost
	keys, frames, pendingFrames []string
	entered, restored, reads    int
	offers                      []intent
	received                    boundReview
}

func prepareReview(t *testing.T, keys ...string) *rehearsal {
	r := &rehearsal{keys: keys}
	r.input = reviewInput{InputTTY: true, OutputTTY: true, Scope: review.Scope{Name: "demo", Destination: "/demo", Bindings: []review.Binding{{ID: "demo/app", Root: "/demo/app"}, {ID: "demo/api", Root: "/demo/api"}}}}
	r.host = reviewHost{
		width: 160, linear: true,
		pending: func(frame string, _ func(string)) (func() error, error) {
			r.pendingFrames = append(r.pendingFrames, frame)
			return func() error { return nil }, nil
		},
		enter: func() (func(), error) { r.entered++; return func() { r.restored++ }, nil },
		observe: func(_ context.Context, sc review.Scope, _ selection) projection {
			if sc.Bindings[0].ID != "demo/api" {
				t.Fatal("unordered scope")
			}
			r.reads++
			return proposalFixture(t, false)
		},
		readKey: func(_ context.Context, frame string) (string, bool, error) {
			r.frames = append(r.frames, frame)
			if len(r.keys) == 0 {
				t.Fatal("unexpected input request", frame)
			}
			k := r.keys[0]
			r.keys = r.keys[1:]
			return strings.TrimPrefix(k, "repeat:"), strings.HasPrefix(k, "repeat:"), nil
		},
		offer: func(i intent) handoffState {
			r.offers = append(r.offers, i)
			var ok bool
			r.received, ok = i()
			if !ok {
				t.Fatal("missing intent")
			}
			if _, ok = i(); ok {
				t.Fatal("duplicate intent")
			}
			return waiting
		},
	}
	return r
}

func (r *rehearsal) run(t *testing.T, exit int) reviewOutput {
	t.Helper()
	got := runReview(t.Context(), r.input, r.host)
	if got.Exit != exit || r.entered != r.restored || (exit != awaitingVerification && len(r.offers) != 0) {
		t.Fatalf("exit %d, entered %d restored %d offers %d", got.Exit, r.entered, r.restored, len(r.offers))
	}
	if exit != 0 && exit != 5 && got.Stdout != "" {
		t.Fatal("unexpected output")
	}
	if exit > 0 && exit != 5 && (got.Stderr == "" || len(got.Stderr) > 64 || strings.Contains(got.Stderr, "/")) {
		t.Fatal("diagnostic")
	}
	return got
}

func TestGuidedReview(t *testing.T) {
	t.Run("SF-27-31", func(t *testing.T) {
		r := prepareReview(t, "2", "D", "A", "2")
		r.run(t, awaitingVerification)
		b := r.received
		auto := prepareReview(t)
		auto.input.Format = "json"
		out := auto.run(t, 0)
		var golden map[string]any
		if err := json.Unmarshal(shared(t, "review-plan"), &golden); err != nil {
			t.Fatal(err)
		}
		expected, _ := json.Marshal(golden)
		if b.plan != string(expected) || out.Stdout != b.plan+"\n" || out.Stderr != "" || auto.entered != 0 {
			t.Fatal("plan parity")
		}
	})
	t.Run("SF-27-32", func(t *testing.T) {
		r := prepareReview(t)
		r.input.OutputTTY = false
		r.host.observe = func(context.Context, review.Scope, selection) projection { return proposalFixture(t, true) }
		text := r.run(t, 5)
		r.input.Format = "json"
		j := r.run(t, 5)
		if !strings.HasSuffix(text.Stdout, j.Stdout) || strings.Count(j.Stdout, "\n") != 1 || !json.Valid([]byte(j.Stdout)) || !strings.Contains(text.Stdout, "unset (conflict)") || j.Stderr != "" || r.entered != 0 {
			t.Fatal("unresolved parity")
		}
	})
	t.Run("SF-27-33", func(t *testing.T) {
		r := prepareReview(t)
		r.input.Format = "json"
		r.input.Scope.Bindings = nil
		r.run(t, 2)
		if r.reads != 0 || r.entered != 0 {
			t.Fatal("inspected")
		}
	})
	t.Run("SF-27-34", func(t *testing.T) {
		for _, streams := range [][2]bool{{false, false}, {true, false}, {false, true}} {
			r := prepareReview(t, "yes")
			r.input.InputTTY, r.input.OutputTTY = streams[0], streams[1]
			out := r.run(t, 0)
			if r.entered != 0 || len(r.frames) != 0 || len(r.keys) != 1 || !strings.Contains(out.Stdout, "Preview only") {
				t.Fatal("read from pipe")
			}
		}
	})
	t.Run("SF-27-35", func(t *testing.T) {
		r := prepareReview(t, "2", "D", "Esc")
		r.run(t, 130)
		if r.reads != 1 || !strings.Contains(r.frames[2], "Local diff") {
			t.Fatal("missed diff")
		}
	})
	t.Run("SF-27-36", func(t *testing.T) {
		r := prepareReview(t, "2", "D", "A", "Enter")
		r.run(t, 130)
		for _, label := range []string{"No, cancel (Focused)", "Create 3", "Repositories remain unchanged", "Destination /demo", "demo/api = /demo/api"} {
			if !strings.Contains(r.frames[3], label) {
				t.Fatal(label)
			}
		}
		if r.reads != 1 {
			t.Fatal("decline dispatched")
		}
	})
	t.Run("SF-27-37", func(t *testing.T) {
		r := prepareReview(t, "2", "D", "A", "Ctrl+C")
		r.run(t, 130)
		if r.restored != 1 || r.reads != 1 {
			t.Fatal("interrupt")
		}
	})
	t.Run("SF-27-38", func(t *testing.T) {
		r := prepareReview(t)
		r.input.ExternalPlan = shared(t, "review-plan")
		r.run(t, 2)
		if r.entered != 0 || r.reads != 0 {
			t.Fatal("accepted external plan")
		}
	})
	t.Run("SF-27-39", func(t *testing.T) {
		r := prepareReview(t, "2", "A", "D", "?", "Esc", "A", "repeat:2", "Tab", "repeat:Enter", "Enter")
		r.run(t, awaitingVerification)
		if len(r.keys) != 0 || r.reads != 2 || len(r.offers) != 1 {
			t.Fatal("missing review or repeat")
		}
		b := r.received
		if len(b.files) != 3 || b.scope.Destination != "/demo" || b.pins != proposalFixture(t, false).pins || !strings.Contains(b.plan, "planDigest") {
			t.Fatal("unbound")
		}
		if _, ok := r.offers[0](); ok {
			t.Fatal("replay")
		}
	})
	t.Run("SF-27-40", func(t *testing.T) {
		r := prepareReview(t, "2", "D", "A", "2")
		observe := r.host.observe
		r.host.observe = func(ctx context.Context, sc review.Scope, a selection) projection {
			p := observe(ctx, sc, a)
			if r.reads == 2 {
				p.pins.Roots = "api:1,app:9"
			}
			return p
		}
		r.run(t, 6)
	})
}

func TestGuidedBoundaries(t *testing.T) {
	for name, mutate := range map[string]func(*projection){
		"policy":      func(p *projection) { p.snapshot.Plan.PolicyDigest = strings.Repeat("1", 64) },
		"inputs":      func(p *projection) { p.snapshot.Plan.InputsDigest = strings.Repeat("2", 64) },
		"baseline":    func(p *projection) { p.snapshot.Plan.BaselineDigest = strings.Repeat("3", 64) },
		"readiness":   func(p *projection) { p.snapshot.Plan.Readiness.Local = "blocked" },
		"destination": func(p *projection) { p.pins.Destination = "other" },
		"actor":       func(p *projection) { p.pins.Actor = "other" },
		"resources":   func(p *projection) { p.pins.Resources = "other" },
		"grants":      func(p *projection) { p.pins.Grants = "" },
	} {
		t.Run(name, func(t *testing.T) {
			r := prepareReview(t, "2", "D", "A", "2")
			observe := r.host.observe
			r.host.observe = func(ctx context.Context, sc review.Scope, a selection) projection {
				p := observe(ctx, sc, a)
				if r.reads == 2 {
					mutate(&p)
				}
				return p
			}
			r.run(t, 6)
		})
	}
	t.Run("choose and refresh", func(t *testing.T) {
		r := prepareReview(t, "2", "2", "D", "A", "2")
		var choices []selection
		r.host.observe = func(_ context.Context, _ review.Scope, a selection) projection {
			choices = append(choices, a)
			return proposalFixture(t, a.Manager == "")
		}
		r.run(t, awaitingVerification)
		if len(choices) != 3 || choices[1].Manager != "pnpm" || choices[1].Component == "" || !reflect.DeepEqual(choices[1], choices[2]) {
			t.Fatal("stale selection")
		}
	})
	t.Run("interrupt refresh", func(t *testing.T) {
		r := prepareReview(t, "2", "D", "A", "2")
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		observe := r.host.observe
		r.host.observe = func(ctx context.Context, sc review.Scope, a selection) projection {
			p := observe(ctx, sc, a)
			if r.reads == 2 {
				cancel()
			}
			return p
		}
		if runReview(ctx, r.input, r.host).Exit != 130 || len(r.offers) != 0 || r.restored != 1 {
			t.Fatal("late dispatch")
		}
	})
	t.Run("clipped", func(t *testing.T) {
		r := prepareReview(t, "2", "D")
		read := r.host.readKey
		r.host.readKey = func(ctx context.Context, frame string) (string, bool, error) {
			if strings.Contains(frame, "Local diff") {
				return "A", false, errors.New("private /demo")
			}
			return read(ctx, frame)
		}
		r.run(t, 3)
	})
	t.Run("recovery", func(t *testing.T) {
		r := prepareReview(t, "2", "D", "A", "2")
		r.host.offer = func(intent) handoffState { return recoveryRequired }
		r.run(t, 7)
	})
}

func TestGuidedFailurePaths(t *testing.T) {
	for _, tc := range []struct {
		name           string
		safe, complete bool
		exit           int
	}{
		{"unsafe before incomplete", false, false, 3}, {"incomplete", true, false, 4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, format := range []string{"text", "json"} {
				r := prepareReview(t)
				r.input.Format = format
				r.input.InputTTY = false
				r.host.observe = func(context.Context, review.Scope, selection) projection {
					p := proposalFixture(t, true)
					p.snapshot.Safe = tc.safe
					p.snapshot.Complete = tc.complete
					return p
				}
				r.run(t, tc.exit)
			}
		})
	}
	t.Run("interrupt inspection", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		r := prepareReview(t, "2")
		r.host.observe = func(context.Context, review.Scope, selection) projection { cancel(); return projection{} }
		if got := runReview(ctx, r.input, r.host); got.Exit != 130 || r.restored != 1 || len(r.offers) != 0 {
			t.Fatal("inspection not cancelled")
		}
	})
	t.Run("partial terminal setup", func(t *testing.T) {
		r := prepareReview(t)
		r.host.enter = func() (func(), error) { r.entered++; return func() { r.restored++ }, errors.New("private /demo") }
		r.run(t, 3)
		if r.restored != 1 || r.reads != 0 {
			t.Fatal("terminal leak")
		}
	})
	t.Run("unclaimed", func(t *testing.T) {
		r := prepareReview(t, "2", "D", "A", "2")
		var copy intent
		r.host.offer = func(i intent) handoffState { copy = i; return waiting }
		r.run(t, 6)
		if _, ok := copy(); ok {
			t.Fatal("late claim")
		}
	})
	t.Run("blocked local", func(t *testing.T) {
		r := prepareReview(t, "2", "D", "A", "2", "Esc")
		r.host.observe = func(context.Context, review.Scope, selection) projection {
			p := proposalFixture(t, false)
			p.snapshot.Plan.Readiness.Local = "blocked"
			return p
		}
		r.run(t, 130)
		if strings.Contains(strings.Join(r.frames, ""), "Yes, request write") {
			t.Fatal("offered blocked write")
		}
	})
	t.Run("no changes", func(t *testing.T) {
		r := prepareReview(t, "2")
		r.host.observe = func(context.Context, review.Scope, selection) projection {
			p := proposalFixture(t, false)
			p.snapshot.Plan.Changes = []review.Change{}
			p.snapshot.Plan.Outcome = "unchanged"
			p.snapshot.Details.Files = nil
			return p
		}
		if r.run(t, 0).Stdout != "No changes.\n" {
			t.Fatal("no-op")
		}
	})
	t.Run("defer", func(t *testing.T) {
		r := prepareReview(t, "2", "3")
		r.host.observe = func(context.Context, review.Scope, selection) projection { return proposalFixture(t, true) }
		r.run(t, 5)
	})
}
