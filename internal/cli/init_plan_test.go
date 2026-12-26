//go:build darwin || linux

package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/Thingstead/thingstead-forge/internal/onboarding"
	"github.com/Thingstead/thingstead-forge/internal/presets"
	"github.com/Thingstead/thingstead-forge/internal/ravn/readiness"
	"github.com/Thingstead/thingstead-forge/internal/review"
)

func initResources() onboarding.Resources {
	r := onboarding.Resources{Bundle: presets.BuiltinPin(), AllowedNode: []string{"npm", "pnpm"}, PolicyDigest: "730389c856ed372a05a86aa7d681dcf670648f6df53f57615516d1d4f98bed98"}
	r.Proofs = readiness.ProofContext{TimeKnown: true, Now: 100, TrustedVerifier: "observer", Observations: map[readiness.Proof]readiness.Observation{}}
	r.Workers.Providers = []readiness.Provider{{ID: "org-api", Kind: readiness.API}}
	pins := readiness.Pins{Platform: "offline", Image: "image", Observer: "observer", Policy: "policy"}
	for _, op := range []readiness.Operation{readiness.Preview, readiness.Deploy} {
		route := readiness.Route{Worker: "local", Scope: "local-v1", Placement: readiness.Local}
		control, expiry := readiness.Read, int64(150)
		if op == readiness.Deploy {
			route = readiness.Route{Worker: "remote", Scope: "remote-v1", Placement: readiness.Remote, Provider: "org-api"}
			control, expiry = readiness.Isolation, 100
		}
		worker := readiness.Worker{ID: route.Worker, Protocol: readiness.InternalV1, Placement: route.Placement, Workspaces: []string{"demo"}, Advertised: []readiness.Control{control}}
		if route.Provider != "" {
			worker.Providers = []string{route.Provider}
		}
		r.Workers.Workers = append(r.Workers.Workers, worker)
		proof := readiness.Proof{Workload: op, Workspace: "demo", Route: route, Adapter: readiness.InternalV1, Pins: pins, Control: control, Verifier: "observer", Issued: 50, Expires: expiry}
		r.Proofs.Observations[proof] = readiness.Observation{Authentic: true, Status: readiness.Current, CheckedAt: 100}
		r.Routes = append(r.Routes, readiness.Proposal{
			Workload: readiness.Workload{Name: op, Workspace: "demo", Route: route, Required: []readiness.Control{control}},
			Policy:   readiness.RoutePolicy{Workload: op, Workspace: "demo", Route: route, Pins: pins, Transfer: readiness.Allowed, Terms: readiness.ProviderTerms{CostKnown: true}, Capacity: readiness.Available},
			Claims:   map[readiness.Control]readiness.Proof{control: proof}})
	}
	return r
}

func planFixture(t *testing.T, extended bool) string {
	t.Helper()
	root := t.TempDir()
	var w struct{ Files map[string]string }
	if err := json.Unmarshal(shared(t, "workspace"), &w); err != nil {
		t.Fatal(err)
	}
	if extended {
		var x struct{ AddFiles map[string]string }
		if err := json.Unmarshal(shared(t, "onboarding"), &x); err != nil {
			t.Fatal(err)
		}
		for k, v := range x.AddFiles {
			w.Files[k] = v
		}
	}
	for name, data := range w.Files {
		p := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(root, "dest"), 0700); err != nil {
		t.Fatal(err)
	}
	return root
}

func planInput(t *testing.T, root, dest string) reviewInput {
	t.Helper()
	in, exit := parseInitPreview(root, []string{"--workspace", dest, "--name", "demo", "--repo", "demo/app=app", "--repo", "demo/api=api"})
	if exit != 0 {
		t.Fatal(exit)
	}
	return in
}
func planWire(t *testing.T, out reviewOutput, exit int) string {
	t.Helper()
	if out.Exit != exit || out.Stderr != "" {
		t.Fatalf("exit %d %s", out.Exit, out.Stderr)
	}
	lines := strings.Split(strings.TrimSuffix(out.Stdout, "\n"), "\n")
	wire := lines[len(lines)-1]
	if !json.Valid([]byte(wire)) {
		t.Fatal("missing wire plan")
	}
	return wire
}

func TestInitPlan(t *testing.T) {
	root := planFixture(t, false)
	in := planInput(t, root, ".")
	r := initResources()
	supply := func() onboarding.Resources { return r }
	in.Format = "json"
	unresolved := planWire(t, runInitPreview(t.Context(), in, reviewHost{}, supply), 5)
	var p review.Plan
	if err := json.Unmarshal([]byte(unresolved), &p); err != nil || p.Outcome != "needs_decision" || len(p.Changes) != 0 || p.Readiness.Local != "ready" || p.Readiness.Deployment != "blocked" {
		t.Fatal(unresolved)
	}
	in.Format = "text"
	if planWire(t, runInitPreview(t.Context(), in, reviewHost{}, supply), 5) != unresolved {
		t.Fatal("redirected parity")
	}
	in.InputTTY, in.OutputTTY = true, true
	run := func(exit int, keys ...string) reviewOutput {
		t.Helper()
		host := prepareReview(t, keys...)
		out := runInitPreview(t.Context(), in, host.host, supply)
		if out.Exit != exit || host.restored != 1 || len(host.offers) != 0 || len(host.keys) != 0 {
			t.Fatalf("unexpected finish %v, remaining %v", out, host.keys)
		}
		for _, frame := range host.frames {
			if strings.Contains(frame, "request write") || strings.Contains(frame, "Write workspace") {
				t.Fatal("write prompt")
			}
		}
		return out
	}
	run(130, "1")
	run(130, "2", "2", "D", "A", "Enter")
	if planWire(t, run(5, "2", "3"), 5) != unresolved {
		t.Fatal("deferred decision")
	}
	wire := planWire(t, run(0, "2", "2", "D", "A", "2"), 0)
	var want map[string]any
	if err := json.Unmarshal(shared(t, "review-plan"), &want); err != nil {
		t.Fatal(err)
	}
	golden, _ := json.Marshal(want)
	if wire != string(golden) {
		t.Fatalf("different reviewed plan %s", wire)
	}
	other := planWire(t, run(0, "2", "1", "D", "A", "2"), 0)
	if other == wire || !strings.Contains(other, `"configured":"npm"`) {
		t.Fatal("choice ignored")
	}
	r.Proofs.Now = 150
	expired := planWire(t, run(0, "2", "2", "D", "A", "2"), 0)
	var before, after review.Plan
	if json.Unmarshal([]byte(wire), &before) != nil || json.Unmarshal([]byte(expired), &after) != nil {
		t.Fatal("bad wire")
	}
	before.Readiness.Local = "blocked"
	if !reflect.DeepEqual(before, after) {
		t.Fatal("expiry changed practices or failed to block local")
	}
	if _, err := os.Stat(filepath.Join(root, ".tforge")); !os.IsNotExist(err) {
		t.Fatal("destination modified")
	}
}

func TestInitScopeAndPins(t *testing.T) {
	root := planFixture(t, false)
	in := planInput(t, root, ".")
	in.Format = "json"
	run := func(in reviewInput, r onboarding.Resources) reviewOutput {
		return runInitPreview(t.Context(), in, reviewHost{}, func() onboarding.Resources { return r })
	}
	r := initResources()
	parent := planWire(t, run(in, r), 5)
	in.Scope.Bindings[0], in.Scope.Bindings[1] = in.Scope.Bindings[1], in.Scope.Bindings[0]
	if planWire(t, run(in, r), 5) != parent {
		t.Fatal("order changed plan")
	}
	independent := planWire(t, run(planInput(t, root, "dest"), r), 5)
	var a, b struct {
		review.Plan
		PlanDigest string
	}
	if json.Unmarshal([]byte(parent), &a) != nil || json.Unmarshal([]byte(independent), &b) != nil || a.PlanDigest == b.PlanDigest || a.Layout != "parent" || b.Layout != "independent" {
		t.Fatal("layout identity")
	}
	a.Layout = b.Layout
	if !reflect.DeepEqual(a.Plan, b.Plan) {
		t.Fatal("layout changed portable evidence")
	}
	for name, edit := range map[string]func(*onboarding.Resources){
		"missing policy":     func(r *onboarding.Resources) { r.PolicyDigest = "" },
		"changed policy":     func(r *onboarding.Resources) { r.AllowedNode = []string{"npm"} },
		"bundle":             func(r *onboarding.Resources) { r.Bundle.Digest = "invalid" },
		"missing local":      func(r *onboarding.Resources) { r.Routes = r.Routes[1:] },
		"missing deployment": func(r *onboarding.Resources) { r.Routes = r.Routes[:1] },
		"foreign workspace":  func(r *onboarding.Resources) { r.Routes[0].Workload.Workspace = "elsewhere" },
	} {
		t.Run(name, func(t *testing.T) {
			bad := initResources()
			edit(&bad)
			if got := run(in, bad); got != refused(4) {
				t.Fatal(got)
			}
		})
	}
	if err := os.Mkdir(filepath.Join(root, ".tforge"), 0700); err != nil {
		t.Fatal(err)
	}
	if got := run(in, r); got != refused(3) {
		t.Fatal("accepted unverified baseline", got)
	}
}

func TestInitScopedReplan(t *testing.T) {
	root := planFixture(t, true)
	in := planInput(t, root, ".")
	in.InputTTY, in.OutputTTY = true, true
	run := func(keys ...string) review.Plan {
		host := prepareReview(t, keys...)
		out := runInitPreview(t.Context(), in, host.host, initResources)
		var plan review.Plan
		if json.Unmarshal([]byte(planWire(t, out, 0)), &plan) != nil || len(plan.Decisions) != 3 || len(host.offers) != 0 {
			t.Fatal("extended plan")
		}
		return plan
	}
	web := review.Component{Repository: "demo/app", Stack: "node", Path: "web/package.json"}.ID()
	pnpm := run("2", "2", "D", "A", "2")
	npm := run("2", "2", "1", "1", "D", "A", "2")
	if pnpm.InputsDigest == npm.InputsDigest || pnpm.Changes[1].After == nil || *pnpm.Changes[1].After == *npm.Changes[1].After {
		t.Fatal("choice did not change practices")
	}
	for i, d := range pnpm.Decisions {
		if d.ComponentDigest == web {
			if *d.Effective != "pnpm" || *npm.Decisions[i].Effective != "npm" {
				t.Fatal("wrong web choice")
			}
		} else if !reflect.DeepEqual(d, npm.Decisions[i]) {
			t.Fatal("sibling changed")
		}
	}
	for _, i := range []int{0, 2} {
		if !reflect.DeepEqual(pnpm.Changes[i], npm.Changes[i]) {
			t.Fatal("unrelated changes")
		}
	}
}

func TestInitFinishRefresh(t *testing.T) {
	for _, kind := range []string{"proof", "inventory", "baseline"} {
		t.Run(kind, func(t *testing.T) {
			root := planFixture(t, false)
			in := planInput(t, root, ".")
			in.InputTTY, in.OutputTTY = true, true

			host := prepareReview(t, "2", "2", "D", "A", "2")
			calls, want := 0, 6
			out := runInitPreview(t.Context(), in, host.host, func() onboarding.Resources {
				r := initResources()
				calls++
				if calls == 3 {
					switch kind {
					case "proof":
						r.Proofs.Now = 150
					case "inventory":
						if err := os.WriteFile(filepath.Join(root, "app/web/package.json"), []byte("{ }"), 0600); err != nil {
							t.Fatal(err)
						}
					case "baseline":
						want = 3
						if err := os.Mkdir(filepath.Join(root, ".tforge"), 0700); err != nil {
							t.Fatal(err)
						}
					}
				}
				return r
			})
			if calls != 3 || out != refused(want) || host.restored != 1 || len(host.offers) != 0 {
				t.Fatal(out, calls)
			}
		})
	}
}

func TestInitIndependentChoices(t *testing.T) {
	root := planFixture(t, true)
	if err := os.WriteFile(filepath.Join(root, "app/admin/pnpm-lock.yaml"), []byte("lockfileVersion: '9.0'\n"), 0600); err != nil {
		t.Fatal(err)
	}
	in := planInput(t, root, ".")
	in.InputTTY, in.OutputTTY = true, true
	// SF-20 orders questions by repository and digest, web before admin.
	host := prepareReview(t, "2", "2", "1", "D", "A", "2")
	out := runInitPreview(t.Context(), in, host.host, initResources)
	var p review.Plan
	if err := json.Unmarshal([]byte(planWire(t, out, 0)), &p); err != nil {
		t.Fatal(err)
	}
	for dir, want := range map[string]string{"admin": "npm", "web": "pnpm"} {
		key := review.Component{Repository: "demo/app", Stack: "node", Path: dir + "/package.json"}
		found := false
		for _, d := range p.Decisions {
			if d.ComponentDigest == key.ID() && d.Configured != nil && *d.Configured == want {
				found = true
			}
		}
		if !found {
			t.Fatal("missing scoped choice", dir)
		}
	}
}

func TestInitMissingOrRevokedProof(t *testing.T) {
	in := planInput(t, planFixture(t, false), ".")
	in.Format = "json"
	for _, mode := range []string{"missing", "revoked", "stale"} {
		r := initResources()
		proof := r.Routes[0].Claims[readiness.Read]
		obs := r.Proofs.Observations[proof]
		switch mode {
		case "missing":
			r.Routes[0].Claims = nil
		case "revoked":
			obs.Status = readiness.Revoked
		case "stale":
			obs.CheckedAt--
		}
		r.Proofs.Observations[proof] = obs
		out := runInitPreview(t.Context(), in, reviewHost{}, func() onboarding.Resources { return r })
		wire := planWire(t, out, 5)
		if !strings.Contains(wire, `"local":"blocked"`) || strings.Contains(wire, "observer") || strings.Contains(wire, "local-v1") {
			t.Fatal(mode)
		}
	}
}
