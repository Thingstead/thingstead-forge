package readiness

import (
	"encoding/json"
	"os"
	"reflect"
	"slices"
	"testing"
)

// The checked-in routes stand for synthetic associations. Provider configuration
// and placement are explicit test inputs, never inferred from the host.
func fixture(t *testing.T) (Inventory, Workload, Workload) {
	t.Helper()
	data, err := os.ReadFile("../../../docs/bootstrap/m15-shared/workspace.json")
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Version Protocol
		Routes  []struct {
			Workload, Worker, Scope string
			Required, Advertised    []Control
		}
	}
	if err = json.Unmarshal(data, &f); err != nil {
		t.Fatal(err)
	}
	if len(f.Routes) != 2 || f.Routes[0].Workload != "deploy" || f.Routes[1].Workload != "preview" {
		t.Fatal("unexpected fixture")
	}
	d, p := f.Routes[0], f.Routes[1]
	inv := Inventory{
		Workers: []Worker{
			{ID: d.Worker, Protocol: f.Version, Placement: Remote, Workspaces: []string{"demo"}, Providers: []string{"org-api"}, Advertised: d.Advertised},
			{ID: p.Worker, Protocol: f.Version, Placement: Local, Workspaces: []string{"demo"}, Advertised: p.Advertised},
		},
		Providers: []Provider{{ID: "org-api", Kind: API}},
	}
	deploy := Workload{Name: Deploy, Workspace: "demo", Required: d.Required, Route: Route{Worker: d.Worker, Placement: Remote, Provider: "org-api", Scope: d.Scope}}
	preview := Workload{Name: Preview, Workspace: "demo", Required: p.Required, Route: Route{Worker: p.Worker, Placement: Local, Scope: p.Scope}}
	return inv, deploy, preview
}

func TestInventoryBoundary(t *testing.T) {
	t.Run("SF-26-01", func(t *testing.T) {
		i, _, p := fixture(t)
		i.Workers = i.Workers[1:]
		i.Providers = nil
		got := Check(p, i)
		if got.Reason != Compatible || got.Snapshot.Route != p.Route || !slices.Equal(got.Snapshot.Required, []Control{Read}) {
			t.Fatal(got)
		}
	})
	for _, tt := range []struct {
		name   string
		change func(*Workload, *Inventory)
		want   Reason
	}{
		{"SF-26-02", func(_ *Workload, i *Inventory) { i.Workers[0].Protocol = "future" }, Invalid},
		{"SF-26-03", func(_ *Workload, i *Inventory) { i.Workers = append(i.Workers, i.Workers[0]) }, Invalid},
		{"SF-26-04", func(_ *Workload, i *Inventory) { i.Workers[0].Advertised = nil }, Missing},
		{"SF-26-05", func(w *Workload, i *Inventory) {
			w.Required = []Control{"unknown"}
			i.Workers[0].Advertised = w.Required
		}, Unsupported},
		{"SF-26-06", func(_ *Workload, i *Inventory) { i.Workers[0].Workspaces = []string{"private"} }, OutOfScope},
		{"SF-26-07", func(_ *Workload, i *Inventory) { i.Workers[0].Providers = []string{"different"} }, Incompatible},
		{"SF-26-08", func(_ *Workload, i *Inventory) { i.Providers[0].Kind = CLI }, Incompatible},
		{"changed placement", func(_ *Workload, i *Inventory) { i.Workers[0].Placement = Local }, Incompatible},
		{"missing worker", func(_ *Workload, i *Inventory) { i.Workers = i.Workers[1:] }, OutOfScope},
		{"no provider", func(_ *Workload, i *Inventory) { i.Providers = nil }, Incompatible},
		{"duplicate provider", func(_ *Workload, i *Inventory) { i.Providers = append(i.Providers, i.Providers[0]) }, Invalid},
		{"missing mandatory controls", func(w *Workload, _ *Inventory) { w.Required = nil }, Invalid},
		{"no provider binding", func(w *Workload, _ *Inventory) { w.Route.Provider = "" }, Invalid},
		{"unknown operation", func(w *Workload, _ *Inventory) { w.Name = "future" }, Invalid},
		{"empty control", func(w *Workload, _ *Inventory) { w.Required = []Control{""} }, Invalid},
		{"remote preview", func(w *Workload, _ *Inventory) { w.Name = Preview }, Incompatible},
		{"malformed route", func(w *Workload, _ *Inventory) { w.Route.Scope = "" }, Invalid},
		{"unrelated control", func(w *Workload, i *Inventory) { w.Required = []Control{Read}; i.Workers[0].Advertised = w.Required }, Missing},
	} {
		t.Run(tt.name, func(t *testing.T) {
			i, w, _ := fixture(t)
			tt.change(&w, &i)
			want := Result{Reason: tt.want}
			if tt.want == Missing {
				want.Missing = []Control{Isolation}
			}
			if got := Check(w, i); !reflect.DeepEqual(got, want) {
				t.Fatalf("got %+v, want %+v", got, want)
			}
		})
	}
}

func TestCanonicalSnapshot(t *testing.T) {
	i, w, _ := fixture(t)
	w.Required = []Control{Read, Isolation, Read}
	i.Workers[0].Advertised = []Control{Isolation, Read}
	got := Check(w, i)
	if got.Reason != Compatible || !slices.Equal(got.Snapshot.Required, []Control{Isolation, Read}) || !slices.Equal(got.Snapshot.Advertised, got.Snapshot.Required) {
		t.Fatal(got)
	}
	if w.Required[0] != Read {
		t.Fatal("input mutated")
	}
	slices.Reverse(i.Workers)
	slices.Reverse(i.Workers[1].Advertised)
	w.Required = []Control{Isolation, Read}
	if !reflect.DeepEqual(Check(w, i), got) {
		t.Fatal("order dependence")
	}
	w.Required[0] = "changed"
	i.Workers[1].Advertised[0] = "changed"
	if got.Snapshot.Required[0] != Isolation || got.Snapshot.Advertised[0] != Isolation {
		t.Fatal("aliased snapshot")
	}
}

func TestSuppliedRoutes(t *testing.T) {
	i, deploy, preview := fixture(t)
	for _, w := range []Workload{deploy, preview} {
		got := Check(w, i)
		want := Result{Reason: Compatible, Snapshot: Snapshot{Workload: w, Protocol: InternalV1, Advertised: w.Required}}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("got %+v, want %+v", got, want)
		}
	}

	// A compatible alternative must not change the explicitly requested route.
	other := i.Workers[0]
	other.ID = "alternative"
	i.Workers = append(i.Workers, other)
	i.Workers[0].Providers = nil
	if got := Check(deploy, i); got.Reason != Incompatible {
		t.Fatal(got)
	}
	if got := Check(preview, i); got.Reason != Compatible {
		t.Fatal(got)
	}
}
