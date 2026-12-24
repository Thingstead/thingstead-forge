package engineering

import (
	"bytes"
	"encoding/json"
	"os"
	"reflect"
	"slices"
	"testing"

	"github.com/Thingstead/thingstead-forge/internal/ravn/readiness"
	"github.com/Thingstead/thingstead-forge/internal/rune"
)

func TestSF22D(t *testing.T) {
	for _, id := range []string{"SF-22-25", "SF-22-26", "SF-22-27", "SF-22-28", "SF-22-29", "SF-22-30", "SF-22-31", "SF-22-32"} {
		t.Run(id, func(t *testing.T) {
			in := extended(false)
			req := []Override{{Selector: webSelector, Manager: "pnpm"}}
			allowed := []string{"npm", "pnpm"}
			if id == "SF-22-31" {
				allowed = []string{"npm"}
			}
			p := practicePolicy(in, map[string][]string{"allowed": allowed}, true)
			want := Proposed
			switch id {
			case "SF-22-26", "SF-22-30", "SF-22-31":
				ref := hash("accepted") + "#/spec/overrides/0/manager"
				p.Rules[ref] = []string{"pnpm"}
				p.Preferences.Managers = []rune.Preference{{Repository: app, Directory: "web", Scope: rune.Repository, Kind: rune.Override, Source: ref, Values: p.Rules[ref]}}
				want = Observed
				if id == "SF-22-30" {
					in.Components[3].Locks = append(in.Components[3].Locks, "web/yarn.lock")
				}
				if id == "SF-22-31" {
					want = Blocked
				}
			}
			base := assess(t, in, p)
			switch id {
			case "SF-22-27":
				p.Digest = hash("changed")
			case "SF-22-28":
				in.Components[3].Locks = in.Components[3].Locks[1:]
			case "SF-22-29":
				slices.Reverse(in.Components)
			}
			got, err := Replay(check(t, in), p, base.Pins(), req)
			if id == "SF-22-27" || id == "SF-22-28" {
				if err != rune.ErrPin || !reflect.DeepEqual(got, Preview{}) {
					t.Fatal(got, err)
				}
				return
			}
			if err != nil || !reflect.DeepEqual(base, got.Baseline) || len(got.Findings) != 1 || got.Findings[0].Outcome != want {
				t.Fatal(got, err)
			}
			result := got.After.Resolution
			if !reflect.DeepEqual(result.Traces[:4], base.Resolution.Traces[:4]) || !reflect.DeepEqual(result.Traces[4].Tests, base.Resolution.Traces[4].Tests) {
				t.Fatal("unrelated practice changed")
			}
			admin, web := result.Traces[3], result.Traces[4]
			if !slices.Equal(admin.Manager.Effective, []string{"npm"}) || !slices.Equal(admin.Tests.Effective, []string{"jest"}) ||
				!slices.Equal(web.Tests.Effective, []string{"vitest"}) || !web.Manager.Conflict || !reflect.DeepEqual(web.Manager.Observed, base.Resolution.Traces[4].Manager.Observed) {
				t.Fatal(admin, web)
			}
			if want != Proposed {
				if len(got.Changes) != 0 || !reflect.DeepEqual(got.After, base) || p.Preferences.Managers[0].Values[0] != "pnpm" {
					t.Fatal(got)
				}
			} else {
				if !reflect.DeepEqual(got.Changes, []Override{{webSelector, "pnpm", []string{}}}) || result.InputPin == base.Resolution.InputPin {
					t.Fatal(got)
				}
				raw, _ := json.Marshal(got.Changes)
				if !slices.Contains(web.Manager.Rules, hash(string(raw))+"#/0/Manager") {
					t.Fatal(web)
				}
			}
			if want == Blocked {
				if result.Exit != 5 || web.Manager.State != rune.Blocked || len(web.Manager.Effective) != 0 || !slices.Equal(web.Manager.DeniedBy, []string{p.Digest + "#/allowed"}) {
					t.Fatal(web)
				}
				return
			}
			if result.Exit != 0 || !slices.Equal(web.Manager.Effective, []string{"pnpm"}) {
				t.Fatal(result)
			}
			switch id {
			case "SF-22-29":
				original, err := Replay(check(t, extended(false)), p, base.Pins(), req)
				wantBytes, errRead := os.ReadFile("../../docs/bootstrap/m15-shared/engineering.json")
				if errRead != nil {
					t.Fatal(errRead)
				}
				if err != nil || !reflect.DeepEqual(original, got) ||
					!bytes.Equal(profileBytes(t, original.Changes), wantBytes) || !bytes.Equal(profileBytes(t, got.Changes), wantBytes) {
					t.Fatal(original, err)
				}
			case "SF-22-30":
				if !reflect.DeepEqual(web.Manager.Observed[2], rune.Choice{Value: "yarn", Sources: []string{"web/yarn.lock"}}) {
					t.Fatal(web)
				}
			case "SF-22-32":
				checkExpiredDeployment(t)
			}
		})
	}
}

// Evaluate deployment separately. The engineering package receives no proof
// and has no worker capability.
func checkExpiredDeployment(t *testing.T) {
	t.Helper()
	route := readiness.Route{Worker: "remote", Placement: readiness.Remote, Scope: "remote-v1", Provider: "org-api"}
	w := readiness.Workload{Name: readiness.Deploy, Workspace: "demo", Route: route, Required: []readiness.Control{readiness.Isolation}}
	inv := readiness.Inventory{
		Workers:   []readiness.Worker{{ID: route.Worker, Protocol: readiness.InternalV1, Placement: route.Placement, Workspaces: []string{"demo"}, Providers: []string{route.Provider}, Advertised: w.Required}},
		Providers: []readiness.Provider{{ID: route.Provider, Kind: readiness.API}}}
	pins := readiness.Pins{Platform: "linux/arm64", Image: "image-1", Observer: "observer/1", Policy: "policy-1"}
	proof := readiness.Proof{Workload: w.Name, Workspace: w.Workspace, Route: route, Adapter: readiness.InternalV1,
		Pins: pins, Control: readiness.Isolation, Verifier: "observer", Issued: 50, Expires: 100}
	ctx := readiness.ProofContext{TimeKnown: true, Now: 100, TrustedVerifier: "observer",
		Observations: map[readiness.Proof]readiness.Observation{proof: {Authentic: true, Status: readiness.Current, CheckedAt: 100}}}
	policy := readiness.RoutePolicy{Workload: w.Name, Workspace: w.Workspace, Route: route, Pins: pins,
		Transfer: readiness.Allowed, Terms: readiness.ProviderTerms{CostKnown: true}, Capacity: readiness.Available}
	f := readiness.Assess(w, inv, policy, map[readiness.Control]readiness.Proof{readiness.Isolation: proof}, ctx)
	if f.Eligible || !slices.Equal(f.Reasons, []readiness.Reason{readiness.Expired}) {
		t.Fatal(f)
	}
}

// Project only the empty destination used by the shared fixture.
func profileBytes(t *testing.T, changes []Override) []byte {
	t.Helper()
	type row struct {
		Repository string   `json:"repository"`
		Path       string   `json:"path"`
		Manager    string   `json:"manager"`
		Tests      []string `json:"tests"`
	}
	var rows []row
	for _, r := range changes {
		rows = append(rows, row{r.Repository, r.Directory, r.Manager, r.Tests})
	}
	doc := map[string]any{
		"apiVersion": "factory/v1alpha1", "kind": "Profile",
		"metadata": map[string]string{"name": "engineering", "version": "0.1.0"},
		"spec": struct {
			Practices []string `json:"practices"`
			Overrides []row    `json:"overrides"`
		}{[]string{}, rows},
	}
	raw, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	return append(raw, '\n')
}

func TestReplayPracticeIsolation(t *testing.T) {
	in := extended(false)
	p := practicePolicy(in, nil, true)
	existingWeb(&p)
	idx := check(t, in)
	base := assess(t, in, p)
	old := base.Resolution.Traces[4]
	req := []Override{{Selector: webSelector, Tests: []string{}}, {Selector: Selector{app, "admin"}, Manager: "pnpm", Tests: []string{"vitest", "jest"}}}
	got, err := Replay(idx, p, base.Pins(), req)
	if err != nil {
		t.Fatal(err)
	}
	admin, web := got.After.Resolution.Traces[3], got.After.Resolution.Traces[4]
	if !reflect.DeepEqual(old.Manager, web.Manager) || web.Tests.Reason != "observed" || !slices.Equal(web.Tests.Effective, []string{"vitest"}) ||
		!slices.Equal(admin.Tests.Effective, []string{"jest", "vitest"}) || !reflect.DeepEqual(assess(t, in, p), base) {
		t.Fatal(got)
	}
	got, err = Replay(idx, p, base.Pins(), []Override{{Selector: webSelector, Manager: "pnpm"}})
	if err != nil || !reflect.DeepEqual(got.After.Resolution.Traces[4].Tests, old.Tests) || !reflect.DeepEqual(assess(t, in, p), base) {
		t.Fatal(got, err)
	}

	// A higher scope can defeat an otherwise legal scoped preference.
	p.Preferences.Managers[0].Scope = rune.Initiative
	pins := assess(t, in, p).Pins()
	got, err = Replay(idx, p, pins, []Override{{Selector: webSelector, Manager: "pnpm"}})
	if err != rune.ErrProfile || !reflect.DeepEqual(got, Preview{}) {
		t.Fatal(got, err)
	}
}
