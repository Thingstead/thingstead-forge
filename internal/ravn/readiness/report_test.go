package readiness

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func reportPair(t *testing.T) (Inventory, []Proposal, ProofContext) {
	t.Helper()
	inv, d, p := fixture(t)
	remote := proofFor(Check(d, inv).Snapshot, Isolation)
	remote.Expires = 100
	local := proofFor(Check(p, inv).Snapshot, Read)
	ctx := observed(local, 100)
	ctx.Observations[remote] = ctx.Observations[local]
	return inv, []Proposal{
		{d, allowedPolicy(d), map[Control]Proof{Isolation: remote}},
		{p, allowedPolicy(p), map[Control]Proof{Read: local}},
	}, ctx
}

func TestEvaluate(t *testing.T) {
	inv, p, ctx := reportPair(t)
	run := func() Report {
		t.Helper()
		got, err := Evaluate("demo", inv, p, ctx)
		if err != nil || len(got.Findings) != 2 {
			t.Fatal(err, got)
		}
		return got
	}
	baseline := run()
	t.Run("SF-26-25", func(t *testing.T) {
		data, err := os.ReadFile("../../../docs/bootstrap/m15-shared/readiness.json")
		if err != nil {
			t.Fatal(err)
		}
		var want struct {
			Summary
			Findings []struct {
				Workload  Operation
				Worker    Placement
				Available bool
				Finding
			}
		}
		if err = json.Unmarshal(data, &want); err != nil || len(want.Findings) != 2 || want.Summary != baseline.Summary {
			t.Fatal(err, want)
		}
		for i, g := range baseline.Findings {
			v := want.Findings[i]
			if g.Workload != v.Workload || g.Placement != v.Worker || v.Available != (g.Capacity == Available) || g.Eligible != v.Eligible ||
				!slices.Equal(g.Required, v.Required) || !slices.Equal(g.Advertised, v.Advertised) || !slices.Equal(g.Verified, v.Verified) ||
				!slices.Equal(g.Denied, v.Denied) || !slices.Equal(g.Missing, v.Missing) || !slices.Equal(g.Reasons, v.Reasons) {
				t.Fatal(g)
			}
		}
	})
	t.Run("SF-26-30", func(t *testing.T) {
		slices.Reverse(p)
		slices.Reverse(inv.Workers)
		if got := run(); !reflect.DeepEqual(got, baseline) || p[0].Workload.Name != Preview {
			t.Fatal(got)
		}
		slices.Reverse(p)
		slices.Reverse(inv.Workers)
	})
	t.Run("SF-26-27", func(t *testing.T) {
		p[1].Policy.Capacity = 0
		if g := run(); g.Summary.Local != Unknown || !g.Findings[1].Eligible || !slices.Contains(g.Findings[1].Reasons, CapacityUnknown) {
			t.Fatal(g)
		}
		p[1].Policy.Capacity = Available
	})
	remote := p[0].Claims[Isolation]
	remote.Expires = 150
	p[0].Claims[Isolation] = remote
	ctx.Observations[remote] = Observation{Authentic: true, Status: Current, CheckedAt: 100}
	t.Run("SF-26-26", func(t *testing.T) {
		if g := run(); g.Summary != (Summary{Ready, Unknown}) || !g.Findings[0].Eligible {
			t.Fatal(g)
		}
	})
	t.Run("SF-26-28", func(t *testing.T) {
		p[0].Policy.Capacity = Disconnected
		if g := run(); g.Summary != (Summary{Ready, Blocked}) || !g.Findings[0].Eligible || !slices.Contains(g.Findings[0].Reasons, WorkerDisconnected) {
			t.Fatal(g)
		}
		p[0].Policy.Capacity = Available
	})
	t.Run("SF-26-32", func(t *testing.T) {
		bad := remote
		bad.Workload = Preview
		ctx.Observations[bad] = ctx.Observations[remote]
		p[0].Claims[Isolation] = bad
		if g := run(); g.Summary != (Summary{Ready, Blocked}) || !slices.Contains(g.Findings[0].Reasons, ScopeMismatch) {
			t.Fatal(g)
		}
		p[0].Claims[Isolation] = remote
	})
	t.Run("SF-26-31", func(t *testing.T) {
		ctx.Now = 151
		for claim, o := range ctx.Observations {
			o.CheckedAt = 151
			ctx.Observations[claim] = o
		}
		g := run()
		if g.Summary != (Summary{Blocked, Blocked}) || !slices.Contains(g.Findings[0].Reasons, Expired) || !slices.Contains(g.Findings[1].Reasons, Expired) {
			t.Fatal(g)
		}
	})
}

func TestEvaluateRedaction(t *testing.T) {
	const secret = "DO_NOT_SHOW"
	inv, p, ctx := reportPair(t)
	t.Run("SF-26-29", func(t *testing.T) {
		bad := inv
		bad.Providers = []Provider{{ID: secret, Kind: ProviderKind(secret)}}
		got, err := Evaluate("demo", bad, p, ctx)
		if err != nil || strings.Contains(fmt.Sprintf("%#v", got), secret) || got.Summary != (Summary{Blocked, Blocked}) || !slices.Equal(got.Findings[0].Reasons, []Reason{Invalid}) {
			t.Fatal("invalid provider exposed or accepted")
		}
	})
	hidden := inv
	hidden.Workers = slices.Clone(inv.Workers)
	hidden.Workers[0].Workspaces = []string{secret}
	if got, err := Evaluate("demo", hidden, p, ctx); err != nil || got.Summary != (Summary{Ready, Blocked}) || got.Findings[0].Placement != "" || !slices.Equal(got.Findings[0].Reasons, []Reason{OutOfScope}) {
		t.Fatal("hidden route exposed")
	}
	for _, bad := range [][]Proposal{{p[1], p[1]}, {{Workload: Workload{Workspace: secret, Name: Deploy}}}, {{Workload: Workload{Workspace: "demo", Name: Operation(secret)}}}} {
		got, err := Evaluate("demo", inv, bad, ctx)
		if err != ErrProposal || !reflect.DeepEqual(got, Report{}) || strings.Contains(err.Error(), secret) {
			t.Fatal("invalid proposal exposed")
		}
	}
}

func TestEvaluateRefresh(t *testing.T) {
	inv, p, ctx := reportPair(t)
	run := func() Report {
		g, err := Evaluate("demo", inv, p[1:], ctx)
		if err != nil {
			t.Fatal(err)
		}
		return g
	}
	before := run()
	if before.Summary != (Summary{Ready, Unknown}) {
		t.Fatal(before)
	}
	claim := p[1].Claims[Read]
	claim.Issued++
	p[1].Claims[Read] = claim
	if got := run(); got.Summary.Local != Blocked {
		t.Fatal(got)
	}
	ctx.Observations[claim] = Observation{Authentic: true, Status: Current, CheckedAt: 100}
	if got := run(); !reflect.DeepEqual(got, before) {
		t.Fatal(got)
	}
	p[1].Policy.Pins.Policy = "new"
	p[1].Policy.Capacity = 0
	if got := run(); got.Summary.Local != Blocked || !slices.Contains(got.Findings[0].Reasons, ScopeMismatch) {
		t.Fatal(got)
	}
}

func TestEvaluateBoundaries(t *testing.T) {
	inv, p, ctx := reportPair(t)
	for _, id := range []string{"", " "} {
		if _, err := Evaluate(id, inv, nil, ctx); err != ErrProposal {
			t.Fatal("accepted missing workspace")
		}
	}
	if got, err := Evaluate("demo", inv, nil, ctx); err != nil || len(got.Findings) != 0 || got.Summary != (Summary{Unknown, Unknown}) {
		t.Fatal(got, err)
	}
	mismatch := p[1]
	mismatch.Policy.Workspace = "other"
	if got, err := Evaluate("demo", inv, []Proposal{mismatch}, ctx); err != nil || got.Summary.Local != Blocked || got.Findings[0].Placement != "" || !slices.Equal(got.Findings[0].Reasons, []Reason{ScopeMismatch}) {
		t.Fatal(got, err)
	}
	const private = "DO_NOT_SHOW"
	worker := inv.Workers[1]
	worker.ID = private
	inv.Workers = append(inv.Workers, worker)
	other := p[1]
	other.Workload.Route.Worker = private
	other.Policy.Route = other.Workload.Route
	other.Claims = nil
	routes := []Proposal{p[1], other}
	got, err := Evaluate("demo", inv, routes, ctx)
	if err != nil || got.Summary.Local != Blocked || got.Findings[0].Eligible || !got.Findings[1].Eligible || strings.Contains(fmt.Sprintf("%#v", got), private) {
		t.Fatal("sibling ordering or disclosure")
	}
	slices.Reverse(routes)
	if reversed, err := Evaluate("demo", inv, routes, ctx); err != nil || !reflect.DeepEqual(got, reversed) {
		t.Fatal("unstable sibling order")
	}
}
