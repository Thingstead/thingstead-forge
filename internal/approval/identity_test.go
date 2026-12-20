package approval

import "testing"

var (
	ari       = Principal{"staff", "ari"}
	alias     = Principal{"alternate", "ari"}
	bo        = Principal{"staff", "bo"}
	worker    = Principal{"jobs", "W"}
	middle    = Principal{"jobs", "M"}
	verifier  = Principal{"jobs", "V"}
	publisher = Principal{"jobs", "P"}
)

func fixture(mode Mode) (Snapshot, Request) {
	scope := Scope{"forge.invalid", "L", "T", "17"}
	b := Binding{
		Scope: scope, Mode: mode, OwnerID: "A", PolicyRevision: "policy",
		VerifierRevision: "verify", PublisherRevision: "publish",
		Requesters: []string{"A"}, Reviewers: []string{"A", "B"},
		Identities: []Identity{
			{Principal: ari, Role: Human, HumanID: "A"},
			{Principal: alias, Role: Human, HumanID: "A"},
			{Principal: bo, Role: Human, HumanID: "B"},
			{Principal: worker, Role: Worker},
			{Principal: middle, Role: Worker},
			{Principal: verifier, Role: Verifier},
			{Principal: publisher, Role: Publisher},
		},
	}
	s := Snapshot{Scope: scope, Bindings: []Binding{b}, Now: 100, Verified: true}
	r := Request{Scope: scope, Submitter: ari, Approver: bo}
	if mode == Individual {
		s.Delegations = []Delegation{link(scope, ari, worker)}
		r.Submitter, r.Approver = worker, ari
	}
	return s, r
}

func link(scope Scope, from, to Principal) Delegation {
	return Delegation{Scope: scope, From: from, To: to, Audience: Audience, IssuedAt: 90, ExpiresAt: 200}
}

func check(t *testing.T, s Snapshot, r Request, want string) Result {
	t.Helper()
	got := Evaluate(s, r)
	if got.Status != want || got.Reason == "" {
		t.Fatalf("expected %s, got %+v", want, got)
	}
	if want != "approved" && got != (Result{Status: want, Reason: got.Reason}) {
		t.Fatalf("unexpected attribution on failure: %+v", got)
	}
	return got
}

func TestI01OwnerApprovesWorker(t *testing.T) {
	s, r := fixture(Individual)
	got := check(t, s, r, "approved")
	if got.Submitter != worker || got.Initiator != ari || got.InitiatorID != "A" || got.ApproverID != "A" || got.Mode != Individual {
		t.Fatalf("attribution lost: %+v", got)
	}
	r.Approver = bo
	check(t, s, r, "reject")
	s.Bindings[0].OwnerID = "B"
	check(t, s, r, "reject")
}

func TestI02DirectOwner(t *testing.T) {
	s, r := fixture(Individual)
	s.Delegations = nil
	r.Submitter = ari
	check(t, s, r, "reject")
	r.Approver = alias
	check(t, s, r, "reject")
}

func TestI03NonHuman(t *testing.T) {
	s, r := fixture(Individual)
	for _, actor := range []Principal{worker, verifier, publisher, {"unknown", "ari"}} {
		r.Approver = actor
		check(t, s, r, "reject")
	}
}

func TestI04Organization(t *testing.T) {
	s, r := fixture(Organization)
	got := check(t, s, r, "approved")
	if got.Initiator != ari || got.InitiatorID != "A" || got.ApproverID != "B" || got.Mode != Organization {
		t.Fatalf("missing distinct humans: %+v", got)
	}
	r.Approver = ari
	check(t, s, r, "reject")
	s.Bindings[0].Requesters = nil
	r.Approver = bo
	check(t, s, r, "reject")
}

func TestI05ResolveAliases(t *testing.T) {
	s, r := fixture(Organization)
	r.Submitter = worker
	s.Delegations = []Delegation{link(s.Scope, middle, worker), link(s.Scope, ari, middle)}
	check(t, s, r, "approved")
	r.Approver = alias
	check(t, s, r, "reject")
}

func TestI06InvalidDelegation(t *testing.T) {
	s, r := fixture(Organization)
	r.Submitter = worker
	first, last := link(s.Scope, ari, middle), link(s.Scope, middle, worker)
	for _, links := range [][]Delegation{
		nil, {last}, {first, last, last}, {last, link(s.Scope, worker, middle)},
		{link(s.Scope, publisher, worker)}, {link(s.Scope, verifier, worker)},
		{first, last, link(s.Scope, bo, ari)}, {last, link(s.Scope, ari, worker)},
	} {
		s.Delegations = links
		check(t, s, r, "reject")
	}
	for _, mutate := range []func(*Delegation){
		func(d *Delegation) { d.Audience = "other" },
		func(d *Delegation) { d.Scope.Tenant = "elsewhere" },
		func(d *Delegation) { d.Revoked = true },
		func(d *Delegation) { d.IssuedAt = 101 },
		func(d *Delegation) { d.ExpiresAt = 100 },
		func(d *Delegation) { d.From.Issuer = "unknown" },
	} {
		for i := range 2 {
			s.Delegations = []Delegation{first, last}
			mutate(&s.Delegations[i])
			check(t, s, r, "reject")
		}
	}
	s.Delegations = []Delegation{first, last}
	s.Now = first.IssuedAt
	check(t, s, r, "approved")
}

func TestI07NoFallback(t *testing.T) {
	s, r := fixture(Individual)
	s.Bindings[0].Reviewers = []string{"A"}
	s.Bindings[0].RequireOrganization = true
	check(t, s, r, "hold")
	s.Bindings[0].RequireOrganization = false
	s.Bindings[0].OrganizationOwned = true
	check(t, s, r, "hold")
	s.Bindings[0].Reviewers = []string{"A", "B"}
	check(t, s, r, "reject")
	r.Approver = bo
	if check(t, s, r, "approved").Mode != Organization {
		t.Fatal("organization minimum ignored")
	}
}

func TestI08OpaqueScopeFailure(t *testing.T) {
	for _, mode := range []Mode{Individual, Organization} {
		s, r := fixture(mode)
		b := s.Bindings[0]
		s.Bindings = nil
		missing := check(t, s, r, "reject")
		s.Bindings = []Binding{b, b}
		if check(t, s, r, "reject") != missing {
			t.Fatal("ambiguous lookup disclosed")
		}
		s.Bindings = []Binding{b}
		for _, part := range []*string{&r.Scope.Host, &r.Scope.Installation, &r.Scope.Tenant, &r.Scope.Repository} {
			original := *part
			*part = "foreign"
			if check(t, s, r, "reject") != missing {
				t.Fatal("foreign scope disclosed")
			}
			*part = original
		}
		s.Bindings[0].Scope.Tenant = "foreign"
		if check(t, s, r, "reject") != missing {
			t.Fatal("foreign binding disclosed")
		}
	}
}

func TestInvalidProtectedFacts(t *testing.T) {
	for _, mutate := range []func(*Binding){
		func(b *Binding) { b.Mode = "unknown" },
		func(b *Binding) { b.PolicyRevision = "" },
		func(b *Binding) { b.VerifierRevision = "" },
		func(b *Binding) { b.PublisherRevision = "" },
		func(b *Binding) { b.Identities[0].Shared = true },
		func(b *Binding) { b.Identities[1].Shared = true },
		func(b *Binding) { b.Identities[2].HumanID = " " },
		func(b *Binding) { b.Identities[0].Role = Worker },
		func(b *Binding) { b.Identities[2].Principal = ari },
		func(b *Binding) { b.Identities[0].Role = "unknown" },
	} {
		s, r := fixture(Organization)
		mutate(&s.Bindings[0])
		check(t, s, r, "reject")
	}
	s, r := fixture(Organization)
	s.Verified = false
	check(t, s, r, "hold")
	s.Verified = true
	s.Now = 0
	check(t, s, r, "hold")
}

func TestSnapshotAndEnrollment(t *testing.T) {
	s, r := fixture(Individual)
	s.Stale = true
	check(t, s, r, "hold")
	s.Stale = false
	s.Bindings[0].Revoked = true
	check(t, s, r, "reject")
	s.Bindings[0].Revoked = false
	s.Bindings[0].Identities[3].Revoked = true
	check(t, s, r, "reject")
	s.Bindings[0].Identities[3].Revoked = false
	s.Bindings[0].OwnerID = ""
	check(t, s, r, "reject")

	s, r = fixture(Organization)
	s.Scope.Repository = ""
	s.Bindings[0].Scope = s.Scope
	r.Scope = s.Scope
	check(t, s, r, "reject")
}

func TestPendingReview(t *testing.T) {
	for _, mode := range []Mode{Individual, Organization} {
		s, r := fixture(mode)
		approver := r.Approver
		r.Approver = Principal{}
		check(t, s, r, "hold")
		r.Approver = approver
		s.Bindings[0].Reviewers = nil
		check(t, s, r, "hold")
	}
}

func TestDelegationCannotPredateAuthority(t *testing.T) {
	s, r := fixture(Organization)
	r.Submitter = worker
	first, last := link(s.Scope, ari, middle), link(s.Scope, middle, worker)
	last.IssuedAt = first.IssuedAt - 1
	s.Delegations = []Delegation{first, last}
	check(t, s, r, "reject")
}
