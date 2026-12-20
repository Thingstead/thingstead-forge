// Command oracle generates synthetic reference traces for the storage spike.
// It is outside the application build. No trace is an importable approval.
package main

import (
	"encoding/json"
	"os"
	"strings"

	a "github.com/Thingstead/thingstead-forge/internal/approval"
)

type input struct {
	Mode         a.Mode
	Count        int
	Evidence     a.Evidence
	Verification a.Verification
}

type trace struct {
	Request, Decision, Operation, Digest, Reviewer, Presentation string
	Effects                                                      []string
}

func run(i input) trace {
	scope := a.Scope{Host: "forge.invalid", Installation: "L", Tenant: "T", Repository: "17"}
	who := func(id string) a.Principal { return a.Principal{Issuer: "fixture", Subject: id} }
	ari, bo, w, p := who("Ari"), who("Bo"), who("W"), who("P")
	b := a.Binding{Generation: 1, Scope: scope, Mode: i.Mode, OwnerID: "Ari", PolicyRevision: "policy1",
		VerifierRevision: strings.Repeat("b", 40), PublisherRevision: strings.Repeat("c", 40),
		Requesters: []string{"Ari"}, Reviewers: []string{"Ari", "Bo"},
		Identities: []a.Identity{{Principal: ari, Role: a.Human, HumanID: "Ari"}, {Principal: bo, Role: a.Human, HumanID: "Bo"},
			{Principal: w, Role: a.Worker}, {Principal: p, Role: a.Publisher}, {Principal: who("V"), Role: a.Verifier}}}
	s := a.Snapshot{Scope: scope, Now: 100, Verified: true, Bindings: []a.Binding{b},
		Delegations: []a.Delegation{{Scope: scope, From: ari, To: w, Audience: a.Audience, IssuedAt: 90, ExpiresAt: 200}}}
	r := a.Request{Scope: scope, Submitter: w, Approver: bo}
	if i.Mode == a.Individual {
		r.Approver = ari
	}
	v, e := i.Verification, i.Evidence
	v.Scope = scope
	var store a.ReviewStore
	q := store.Submit(s, r, "request", e, v)
	d := store.Decide(s, r, "decision", e, v, a.Confirmation{RequestID: q.RequestID, Digest: q.Digest,
		Challenge: q.Challenge, Reviewer: r.Approver, Authenticated: true, IssuedAt: 100, Grant: true, Proof: "synthetic"})
	claim := store.Claims("").Claim(s, r, "K", e, v, a.ClaimInput{RequestID: q.RequestID, DecisionID: d.DecisionID,
		Publisher: p, Remote: a.RemoteState{Scope: scope, Main: v.Commit, Tag: v.Tag, ObservedAt: 100, Generation: 1, Verified: true}})
	if q.Status != "pending" || d.Status != "approved" || claim.Status != "claimed" {
		panic("invalid synthetic prerequisites")
	}
	t := trace{q.RequestID, d.DecisionID, claim.OperationID, q.Digest, r.Approver.Subject, q.Presentation, []string{}}
	j := a.JournalInput{Snapshot: s, Request: r, Evidence: e, Verification: v, Main: v.Commit, Publisher: p,
		OperationID: claim.OperationID, Generation: 1, LeaseUntil: 190, ObservedAt: 100, Verified: true}
	for n := range i.Count {
		k := string(rune('a' + n))
		if store.Begin(j, k).Status != "intent" {
			panic("missing intent")
		}
		sent := store.Send(j, k, "")
		if sent.Status != "sent" {
			panic("missing effect")
		}
		t.Effects = append(t.Effects, sent.Effect)
		// Leave the first send outstanding for the failover trial.
		if i.Count == 1 {
			break
		}
		want := "staged"
		if n == 7 {
			want = "published"
		}
		if store.Reconcile(j, k).Status != want {
			panic("missing readback")
		}
	}
	return t
}

func main() {
	var batch []input
	if err := json.NewDecoder(os.Stdin).Decode(&batch); err != nil {
		panic(err)
	}
	for _, i := range batch {
		if err := json.NewEncoder(os.Stdout).Encode(run(i)); err != nil {
			panic(err)
		}
	}
}
