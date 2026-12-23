package readiness

import (
	"cmp"
	"errors"
	"slices"
	"strings"
)

// Proposal binds one coordinator-selected route to its private inputs.
type Proposal struct {
	Workload Workload
	Policy   RoutePolicy
	Claims   map[Control]Proof
}

type Status string

const (
	Ready   Status = "ready"
	Blocked Status = "blocked"
	Unknown Status = "unknown"
)

// Summary is the entire SF-20 projection. Preview does not consume proof
// for authorization. Neither claims nor issuance times enter the plan.
type Summary struct {
	Local, Deployment Status
}

// RouteFinding carries a placement label only after validating the route.
// Keep the ordered association with private worker IDs at the coordinator.
type RouteFinding struct {
	Workload  Operation
	Placement Placement
	Finding
}

type Report struct {
	Findings []RouteFinding
	Summary  Summary
}

var ErrProposal = errors.New("invalid readiness proposal")

// Evaluate refreshes all findings at one tick. Each proposed route is a
// requirement, never a fallback. No caller-provided identifier is echoed.
func Evaluate(workspace string, inv Inventory, proposals []Proposal, ctx ProofContext) (Report, error) {
	if strings.TrimSpace(workspace) == "" {
		return Report{}, ErrProposal
	}
	ordered := slices.Clone(proposals)
	slices.SortFunc(ordered, func(a, b Proposal) int {
		x, y := a.Workload, b.Workload
		return cmp.Or(cmp.Compare(x.Name, y.Name), cmp.Compare(x.Route.Worker, y.Route.Worker),
			cmp.Compare(x.Route.Provider, y.Route.Provider), cmp.Compare(x.Route.Scope, y.Route.Scope), cmp.Compare(x.Route.Placement, y.Route.Placement))
	})
	var result Report
	for i, p := range ordered {
		w := p.Workload
		if w.Workspace != workspace || (w.Name != Preview && w.Name != Deploy) {
			return Report{}, ErrProposal
		}
		if i > 0 && ordered[i-1].Workload.Name == w.Name && ordered[i-1].Workload.Route == w.Route {
			return Report{}, ErrProposal
		}
		f := Assess(w, inv, p.Policy, p.Claims, ctx)
		item := RouteFinding{Workload: w.Name, Finding: f}
		if len(f.Required) > 0 {
			item.Placement = w.Route.Placement
		}
		result.Findings = append(result.Findings, item)
	}
	result.Summary.Local = project(result.Findings, Preview)
	result.Summary.Deployment = project(result.Findings, Deploy)
	return result, nil
}

func project(items []RouteFinding, op Operation) Status {
	found, uncertain := false, false
	for _, item := range items {
		if item.Workload != op {
			continue
		}
		found = true
		if !item.Eligible || item.Capacity == Busy || item.Capacity == Disconnected {
			return Blocked
		}
		if item.Capacity != Available {
			uncertain = true
		}
	}
	if op == Preview && found && !uncertain {
		return Ready
	}
	return Unknown
}
