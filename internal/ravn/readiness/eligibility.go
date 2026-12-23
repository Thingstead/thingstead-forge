package readiness

import "slices"

type Permission uint8

const (
	Allowed Permission = iota + 1
	Denied
)

type Capacity uint8

const (
	Available Capacity = iota + 1
	Busy
	Disconnected
)

// ProviderTerms describe a specific proposed use. Costs and limits are in
// the same synthetic units. Known zero cost is distinct from absent terms.
type ProviderTerms struct {
	CostKnown                     bool
	Cost, Allowance               uint64
	NeedsInteraction, Interactive bool
}

// RoutePolicy is supplied by the trusted coordinator for exactly one
// workload and destination. Pins.Policy identifies the current rules.
type RoutePolicy struct {
	Workload  Operation
	Workspace string
	Route     Route
	Pins      Pins
	Transfer  Permission
	Terms     ProviderTerms
	Capacity  Capacity
}

const (
	AbsentProof        Reason = "missing_proof"
	TransferDenied     Reason = "transfer_denied"
	TransferUnknown    Reason = "transfer_unknown"
	BillingDenied      Reason = "billing_denied"
	BillingUnknown     Reason = "billing_unknown"
	ContextRequired    Reason = "interactive_context_required"
	WorkerDisconnected Reason = "worker_disconnected"
	NoCapacity         Reason = "no_capacity"
	CapacityUnknown    Reason = "capacity_unknown"
)

// Finding contains no route identifiers or raw policy or verifier inputs.
// Denied records route-wide restrictions independently of proof coverage.
type Finding struct {
	Required, Advertised, Verified, Missing []Control
	Denied                                  []Reason
	Reasons                                 []Reason
	Eligible                                bool
	Capacity                                Capacity
}

// Assess evaluates only the requested route. Even an eligible finding
// with available capacity grants no authority to execute.
func Assess(w Workload, inv Inventory, policy RoutePolicy, claims map[Control]Proof, ctx ProofContext) Finding {
	result := checkAssociation(w, inv)
	if result.Reason != Compatible {
		return Finding{Missing: result.Missing, Reasons: []Reason{result.Reason}}
	}
	if policy.Workload != w.Name || policy.Workspace != w.Workspace || policy.Route != w.Route {
		return Finding{Reasons: []Reason{ScopeMismatch}}
	}
	s := result.Snapshot
	f := Finding{Required: s.Required}
	// Workers may advertise private inventory outside this vocabulary.
	for _, c := range s.Advertised {
		if c == Isolation || c == Read {
			f.Advertised = append(f.Advertised, c)
		}
	}
	for _, c := range s.Required {
		reason := AbsentProof
		if !slices.Contains(f.Advertised, c) {
			reason = Missing
		} else if p, ok := claims[c]; ok {
			reason = CheckProof(s, policy.Pins, c, p, ctx)
		}
		if reason == Verified {
			f.Verified = append(f.Verified, c)
		} else {
			f.Missing = append(f.Missing, c)
		}
		f.Reasons = append(f.Reasons, reason)
	}

	unknown := false
	switch policy.Transfer {
	case Allowed:
	case Denied:
		f.Denied = append(f.Denied, TransferDenied)
	default:
		unknown = true
		f.Reasons = append(f.Reasons, TransferUnknown)
	}
	if w.Route.Provider != "" {
		terms := policy.Terms
		if !terms.CostKnown {
			unknown = true
			f.Reasons = append(f.Reasons, BillingUnknown)
		} else if terms.Cost > terms.Allowance {
			f.Denied = append(f.Denied, BillingDenied)
		}
		if terms.NeedsInteraction && !terms.Interactive {
			f.Denied = append(f.Denied, ContextRequired)
		}
	}
	f.Eligible = len(f.Missing) == 0 && len(f.Denied) == 0 && !unknown
	switch policy.Capacity {
	case Available:
		f.Capacity = Available
	case Disconnected:
		f.Capacity = Disconnected
		f.Reasons = append(f.Reasons, WorkerDisconnected)
	case Busy:
		f.Capacity = Busy
		f.Reasons = append(f.Reasons, NoCapacity)
	default:
		f.Reasons = append(f.Reasons, CapacityUnknown)
	}
	slices.Sort(f.Denied)
	f.Reasons = append(f.Reasons, f.Denied...)
	slices.Sort(f.Reasons)
	f.Reasons = slices.Compact(f.Reasons)
	return f
}
