package readiness

import (
	"reflect"
	"slices"
	"testing"
)

func allowedPolicy(w Workload) RoutePolicy {
	return RoutePolicy{Workload: w.Name, Workspace: w.Workspace, Route: w.Route, Pins: fixturePins,
		Transfer: Allowed, Terms: ProviderTerms{CostKnown: true}, Capacity: Available}
}

func TestAssessRoute(t *testing.T) {
	inv, deploy, preview := fixture(t)
	inv.Workers[0].Advertised = append(inv.Workers[0].Advertised, "private-canary")
	p := proofFor(Check(deploy, inv).Snapshot, Isolation)
	for _, tc := range []struct {
		name            string
		change          func(*RoutePolicy, map[Control]Proof, *ProofContext)
		reason          Reason
		missing, denied bool
	}{
		{"SF-26-17", func(_ *RoutePolicy, c map[Control]Proof, _ *ProofContext) { delete(c, Isolation) }, AbsentProof, true, false},
		{"SF-26-18", func(r *RoutePolicy, _ map[Control]Proof, _ *ProofContext) { r.Pins.Policy = "new" }, ScopeMismatch, true, false},
		{"SF-26-19", func(_ *RoutePolicy, _ map[Control]Proof, c *ProofContext) {
			c.Observations[p] = Observation{Authentic: true, CheckedAt: 100}
		}, UnknownRevocation, true, false},
		{"SF-26-20", func(r *RoutePolicy, _ map[Control]Proof, _ *ProofContext) { r.Transfer = Denied }, TransferDenied, false, true},
		{"SF-26-21", func(r *RoutePolicy, _ map[Control]Proof, _ *ProofContext) { r.Terms.Cost = 1 }, BillingDenied, false, true},
		{"SF-26-22", func(r *RoutePolicy, _ map[Control]Proof, _ *ProofContext) { r.Terms.NeedsInteraction = true }, ContextRequired, false, true},
		{"unknown billing", func(r *RoutePolicy, _ map[Control]Proof, _ *ProofContext) { r.Terms.CostKnown = false }, BillingUnknown, false, false},
		{"unknown transfer", func(r *RoutePolicy, _ map[Control]Proof, _ *ProofContext) { r.Transfer = 0 }, TransferUnknown, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, claims, ctx := allowedPolicy(deploy), map[Control]Proof{Isolation: p}, observed(p, 100)
			tc.change(&r, claims, &ctx)
			f := Assess(deploy, inv, r, claims, ctx)
			if f.Eligible || f.Capacity != Available || !slices.Contains(f.Reasons, tc.reason) ||
				!slices.Equal(f.Advertised, []Control{Isolation}) || slices.Contains(f.Missing, Isolation) != tc.missing ||
				slices.Contains(f.Verified, Isolation) == tc.missing || slices.Contains(f.Denied, tc.reason) != tc.denied {
				t.Fatal(f)
			}
		})
	}
	t.Run("SF-26-24", func(t *testing.T) {
		r := allowedPolicy(deploy)
		r.Terms = ProviderTerms{CostKnown: true, Cost: 1, Allowance: 1, NeedsInteraction: true, Interactive: true}
		for _, cap := range []Capacity{Busy, 0, Available} {
			r.Capacity = cap
			f := Assess(deploy, inv, r, map[Control]Proof{Isolation: p}, observed(p, 100))
			if !f.Eligible || f.Capacity != cap || slices.Contains(f.Reasons, NoCapacity) != (cap == Busy) ||
				slices.Contains(f.Reasons, CapacityUnknown) != (cap == 0) {
				t.Fatal(f)
			}
		}
	})
	t.Run("denial survives uncertainty", func(t *testing.T) {
		r := allowedPolicy(deploy)
		r.Transfer = Denied
		r.Terms.CostKnown = false
		r.Capacity = 0
		f := Assess(deploy, inv, r, nil, ProofContext{})
		if f.Eligible || !slices.Equal(f.Denied, []Reason{TransferDenied}) || !slices.Contains(f.Reasons, BillingUnknown) {
			t.Fatal(f)
		}
	})
	t.Run("local without provider", func(t *testing.T) {
		r := allowedPolicy(preview)
		r.Terms = ProviderTerms{}
		p := proofFor(Check(preview, inv).Snapshot, Read)
		f := Assess(preview, inv, r, map[Control]Proof{Read: p}, observed(p, 100))
		if !f.Eligible || !slices.Equal(f.Reasons, []Reason{Verified}) {
			t.Fatal(f)
		}
	})
}

func TestAssessSeparateWorkers(t *testing.T) {
	t.Run("SF-26-23", func(t *testing.T) {
		inv, a, _ := fixture(t)
		a.Required = []Control{Read, Isolation}
		inv.Workers[0].Advertised = a.Required
		other := inv.Workers[0]
		other.ID = "second"
		inv.Workers = append(inv.Workers, other)
		b := a
		b.Route.Worker = other.ID
		p, q := proofFor(Check(a, inv).Snapshot, Isolation), proofFor(Check(b, inv).Snapshot, Read)
		ctx := observed(p, 100)
		ctx.Observations[q] = ctx.Observations[p]
		claims := map[Control]Proof{Isolation: p, Read: q}
		for _, w := range []Workload{a, b} {
			f := Assess(w, inv, allowedPolicy(w), claims, ctx)
			if f.Eligible || len(f.Missing) != 1 || len(f.Verified) != 1 || !slices.Contains(f.Reasons, ScopeMismatch) ||
				claims[f.Verified[0]].Route != w.Route {
				t.Fatal(f)
			}
		}
		if f := Assess(b, inv, allowedPolicy(a), claims, ctx); f.Eligible || len(f.Verified) != 0 || f.Capacity == Available {
			t.Fatal(f)
		}
		inv.Workers = inv.Workers[1:]
		if f := Assess(a, inv, allowedPolicy(a), claims, ctx); f.Eligible || !slices.Equal(f.Reasons, []Reason{OutOfScope}) || len(f.Advertised) != 0 {
			t.Fatal(f)
		}
	})
}

func TestAssessPartialAdvertisement(t *testing.T) {
	inv, w, _ := fixture(t)
	w.Required = []Control{Read, Isolation}
	inv.Workers[0].Advertised = []Control{Read, Isolation}
	s := Check(w, inv).Snapshot
	p, q := proofFor(s, Isolation), proofFor(s, Read)
	ctx := observed(p, 100)
	ctx.Observations[q] = ctx.Observations[p]
	claims := map[Control]Proof{Isolation: p}
	policy := allowedPolicy(w)
	policy.Transfer = Denied
	want := Finding{Required: []Control{Isolation, Read}, Advertised: []Control{Isolation, Read},
		Verified: []Control{Isolation}, Missing: []Control{Read}, Denied: []Reason{TransferDenied},
		Reasons: []Reason{AbsentProof, TransferDenied, Verified}, Capacity: Available}
	if got := Assess(w, inv, policy, claims, ctx); !reflect.DeepEqual(got, want) {
		t.Fatalf("missing proof: %+v", got)
	}

	inv.Workers[0].Advertised = []Control{Isolation}
	if got := Check(w, inv); !reflect.DeepEqual(got, Result{Reason: Missing, Missing: []Control{Read}}) {
		t.Fatalf("compatibility gate: %+v", got)
	}
	want.Advertised = []Control{Isolation}
	want.Reasons[0] = Missing
	if got := Assess(w, inv, policy, claims, ctx); !reflect.DeepEqual(got, want) {
		t.Errorf("partial evidence: %+v", got)
	}

	// Even authentic proof cannot supply a missing advertisement.
	claims[Read] = q
	policy.Transfer = Allowed
	want.Denied = nil
	want.Reasons = []Reason{Missing, Verified}
	slices.Reverse(w.Required)
	got := Assess(w, inv, policy, claims, ctx)
	w.Required[0] = Read
	inv.Workers[0].Advertised[0] = Read
	if !reflect.DeepEqual(got, want) {
		t.Errorf("unadvertised claim or aliased evidence: %+v", got)
	}
}

func TestAssessPartialRedaction(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*Worker, *Workload)
		want   Finding
	}{
		{"hidden", func(v *Worker, _ *Workload) { v.Workspaces = nil }, Finding{Reasons: []Reason{OutOfScope}}},
		{"incompatible", func(v *Worker, _ *Workload) { v.Providers = nil }, Finding{Reasons: []Reason{Incompatible}}},
		{"invalid", func(v *Worker, _ *Workload) { v.Protocol = "" }, Finding{Reasons: []Reason{Invalid}}},
		{"missing baseline", func(_ *Worker, w *Workload) { w.Required = []Control{Read} }, Finding{Reasons: []Reason{Missing}, Missing: []Control{Isolation}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			inv, w, _ := fixture(t)
			w.Required = []Control{Isolation, Read}
			tc.change(&inv.Workers[0], &w)
			policy := allowedPolicy(w)
			policy.Transfer = Denied
			if got := Assess(w, inv, policy, nil, ProofContext{}); !reflect.DeepEqual(got, tc.want) {
				t.Fatal(got)
			}
		})
	}
}
