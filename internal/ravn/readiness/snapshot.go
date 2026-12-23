// Package readiness checks supplied inventory values offline. Compatibility
// is a prerequisite for proof verification, never a grant or a dispatch.
package readiness

import "slices"

type Protocol string
type Placement string
type ProviderKind string
type Control string
type Operation string

const (
	InternalV1 Protocol     = "internal/1"
	Local      Placement    = "local"
	Remote     Placement    = "remote"
	API        ProviderKind = "api"
	CLI        ProviderKind = "cli"
	Read       Control      = "read"
	Isolation  Control      = "isolation"
	Preview    Operation    = "preview"
	Deploy     Operation    = "deploy"
)

// Workload and Route are supplied by the coordinator independently of
// worker advertisements. Scope is an opaque reference for the proof stage.
type Workload struct {
	Name      Operation
	Workspace string
	Required  []Control
	Route     Route
}

type Route struct {
	Worker, Provider, Scope string
	Placement               Placement
}

type Inventory struct {
	Workers   []Worker
	Providers []Provider
}

type Worker struct {
	ID                    string
	Protocol              Protocol
	Placement             Placement
	Workspaces, Providers []string
	Advertised            []Control
}

type Provider struct {
	ID   string
	Kind ProviderKind
}

type Reason string

const (
	Invalid      Reason = "invalid_inventory"
	OutOfScope   Reason = "out_of_scope"
	Incompatible Reason = "incompatible_route"
	Unsupported  Reason = "unsupported_control"
	Missing      Reason = "missing_control"
	Compatible   Reason = "compatible"
)

// Result contains a snapshot only for a compatible route. Rejections omit
// worker and provider details, including whether a hidden worker exists.
type Result struct {
	Reason   Reason
	Missing  []Control
	Snapshot Snapshot
}

type Snapshot struct {
	Workload
	Protocol   Protocol
	Advertised []Control
}

// Check validates a single requested association. It never looks for
// another worker or substitutes an advertised provider.
func Check(w Workload, inventory Inventory) Result {
	route := checkAssociation(w, inventory)
	if route.Reason != Compatible {
		return route
	}
	var missing []Control
	for _, c := range route.Snapshot.Required {
		if !slices.Contains(route.Snapshot.Advertised, c) {
			missing = append(missing, c)
		}
	}
	if len(missing) > 0 {
		return Result{Reason: Missing, Missing: missing}
	}
	return route
}

// checkAssociation checks scope, route compatibility and the workload's
// mandatory baseline. Check requires all advertisements before releasing a
// snapshot. Assess uses this intermediate result to diagnose each control.
func checkAssociation(w Workload, inventory Inventory) Result {
	r := w.Route
	if w.Workspace == "" || r.Worker == "" || r.Scope == "" || len(w.Required) == 0 ||
		(r.Placement != Local && r.Placement != Remote) {
		return Result{Reason: Invalid}
	}
	var mandatory Control
	switch w.Name {
	case Preview:
		if r.Placement != Local || r.Provider != "" {
			return Result{Reason: Incompatible}
		}
		mandatory = Read
	case Deploy:
		if r.Provider == "" {
			return Result{Reason: Invalid}
		}
		mandatory = Isolation
	default:
		return Result{Reason: Invalid}
	}
	workers := make(map[string]Worker, len(inventory.Workers))
	for _, v := range inventory.Workers {
		if _, exists := workers[v.ID]; exists || v.ID == "" || v.Protocol != InternalV1 ||
			(v.Placement != Local && v.Placement != Remote) || slices.Contains(v.Workspaces, "") ||
			slices.Contains(v.Providers, "") || slices.Contains(v.Advertised, "") {
			return Result{Reason: Invalid}
		}
		workers[v.ID] = v
	}
	providers := make(map[string]ProviderKind, len(inventory.Providers))
	for _, p := range inventory.Providers {
		if _, exists := providers[p.ID]; exists || p.ID == "" || (p.Kind != API && p.Kind != CLI) {
			return Result{Reason: Invalid}
		}
		providers[p.ID] = p.Kind
	}
	worker, ok := workers[r.Worker]
	if !ok || !slices.Contains(worker.Workspaces, w.Workspace) {
		return Result{Reason: OutOfScope}
	}
	if worker.Placement != r.Placement {
		return Result{Reason: Incompatible}
	}
	if r.Provider != "" {
		kind, known := providers[r.Provider]
		// This boundary supplies no trusted remote CLI session context.
		if !known || !slices.Contains(worker.Providers, r.Provider) || (kind == CLI && worker.Placement == Remote) {
			return Result{Reason: Incompatible}
		}
	}

	// The shared workload cannot silently drop its baseline requirement.
	required := canonical(w.Required)
	for _, c := range required {
		if c == "" {
			return Result{Reason: Invalid}
		}
		if c != Read && c != Isolation {
			return Result{Reason: Unsupported}
		}
	}
	if !slices.Contains(required, mandatory) {
		return Result{Reason: Missing, Missing: []Control{mandatory}}
	}
	w.Required = required
	return Result{Reason: Compatible, Snapshot: Snapshot{Workload: w, Protocol: worker.Protocol, Advertised: canonical(worker.Advertised)}}
}

func canonical(controls []Control) []Control {
	out := slices.Clone(controls)
	slices.Sort(out)
	return slices.Compact(out)
}
