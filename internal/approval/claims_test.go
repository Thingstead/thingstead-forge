package approval

import (
	"fmt"
	"testing"
)

func claimTrial(mode Mode) *trial {
	x := setupReview(mode)
	x.s.Bindings[0].Generation = 1
	return x
}

func (x *trial) grant(t *testing.T, key string) ClaimInput {
	t.Helper()
	p := x.store.Submit(x.s, x.r, key, x.e, x.p)
	c := Confirmation{RequestID: p.RequestID, Digest: p.Digest, Challenge: p.Challenge, Proof: key, Reviewer: x.r.Approver, Authenticated: true, IssuedAt: x.s.Now, Grant: true}
	d := x.decide(t, key, c, "approved")
	return ClaimInput{RequestID: p.RequestID, DecisionID: d.DecisionID, Publisher: publisher,
		Remote: RemoteState{Scope: x.s.Scope, Main: x.p.Commit, Tag: x.p.Tag, Verified: true, ObservedAt: x.s.Now, Generation: 1}}
}

func (x *trial) claim(c ClaimInput, key string, fault ClaimFault) ClaimReceipt {
	return x.store.Claims(fault).Claim(x.s, x.r, key, x.e, x.p, c)
}

func (x *trial) audit(t *testing.T, n int) ClaimAudit {
	t.Helper()
	a := x.store.InspectClaims(x.s.Scope)
	if a.Claims != n || a.Consumptions != n || a.Operations != n || a.Receipts != n || len(a.Consumed) != n {
		t.Fatalf("expected %d complete transactions, got %+v", n, a)
	}
	return a
}

func TestC01IdenticalRetry(t *testing.T) {
	modes(t, func(t *testing.T, mode Mode) {
		x := claimTrial(mode)
		c := x.grant(t, "D")
		x.s.Now = 199
		c.Remote.ObservedAt = 199
		first := x.claim(c, "K", "")
		if first.Status != "claimed" || first.OperationID == "" || first.Generation != 1 || first.DecisionID != c.DecisionID || first.Digest == "" || first != x.claim(c, "K", "") {
			t.Fatal(first)
		}
		if x.audit(t, 1).Consumed[c.DecisionID] != first.OperationID {
			t.Fatal("lost consumption")
		}
	})
}

func (x *trial) race(t *testing.T, inputs []ClaimInput) {
	t.Helper()
	start := make(chan struct{})
	results := make(chan ClaimReceipt, len(inputs))
	for i, c := range inputs {
		client := x.store.Claims("")
		go func() {
			<-start
			results <- client.Claim(x.s, x.r, fmt.Sprint(i), x.e, x.p, c)
		}()
	}
	close(start)
	winners := 0
	for range inputs {
		got := <-results
		switch got.Status {
		case "claimed":
			winners++
			if x.audit(t, 1).Consumed[got.DecisionID] != got.OperationID {
				t.Fatal("wrong winner")
			}
		case "reject":
			if got.OperationID != "" {
				t.Fatal("foreign receipt")
			}
		default:
			t.Fatal(got)
		}
	}
	if winners != 1 {
		t.Fatalf("%d winners", winners)
	}
	x.audit(t, 1)
}

func TestC02CompetingKeys(t *testing.T) {
	modes(t, func(t *testing.T, mode Mode) {
		x := claimTrial(mode)
		c := x.grant(t, "D")
		x.race(t, []ClaimInput{c, c, c, c, c, c, c, c})
	})
}

func TestC03CompetingDecisions(t *testing.T) {
	modes(t, func(t *testing.T, mode Mode) {
		x := claimTrial(mode)
		x.race(t, []ClaimInput{x.grant(t, "one"), x.grant(t, "two")})
	})
}

func TestC04ExclusiveExpiry(t *testing.T) {
	modes(t, func(t *testing.T, mode Mode) {
		for _, now := range []int64{200, 201} {
			x := claimTrial(mode)
			x.s.Delegations[0].ExpiresAt = 300
			c := x.grant(t, "D")
			// Isolate decision expiry from the worker delegation boundary.
			x.s.Now = now
			c.Remote.ObservedAt = now
			if got := x.claim(c, "K", ""); got.Status != "reject" {
				t.Fatal(got)
			}
			x.audit(t, 0)
		}
	})
}

func (x *trial) revoke(c ClaimInput) ClaimReceipt {
	return x.store.Claims("").Revoke(x.s, x.r, "R", c.RequestID, c.DecisionID, "withdrawn")
}

func TestC05AuthorityRemoved(t *testing.T) {
	modes(t, func(t *testing.T, mode Mode) {
		for _, revoke := range []bool{true, false} {
			x := claimTrial(mode)
			c := x.grant(t, "D")
			if revoke {
				if got := x.revoke(c); got.Status != "revoked" || got != x.revoke(c) {
					t.Fatal(got)
				}
				if x.audit(t, 0).Revocations != 1 {
					t.Fatal("expected one revocation")
				}
			} else {
				x.s.Bindings[0].Reviewers = nil
			}
			if got := x.claim(c, "K", ""); got.Status != "reject" {
				t.Fatal(got)
			}
			x.audit(t, 0)
		}
	})
}

func TestC06ForeignOperation(t *testing.T) {
	modes(t, func(t *testing.T, mode Mode) {
		for _, mutate := range []func(*RemoteState){
			func(m *RemoteState) { m.TagExists = true },
			func(m *RemoteState) { m.DraftExists = true },
			func(m *RemoteState) { m.ReleaseExists = true },
			func(m *RemoteState) { m.Reserved = true },
		} {
			x := claimTrial(mode)
			c := x.grant(t, "D")
			mutate(&c.Remote)
			if got := x.claim(c, "K", ""); got.Status != "reject" {
				t.Fatal(got)
			}
			x.audit(t, 0)
		}
	})
}

func TestC07Rollback(t *testing.T) {
	modes(t, func(t *testing.T, mode Mode) {
		for _, fault := range []ClaimFault{"reserve", "consume", "operation", "receipt"} {
			t.Run(string(fault), func(t *testing.T) {
				x := claimTrial(mode)
				c := x.grant(t, "D")
				if got := x.claim(c, "K", fault); got.Status != "rollback" || got.OperationID != "" {
					t.Fatal(got)
				}
				x.audit(t, 0)
				// Inspect raw indexes too. An orphaned reservation cannot be
				// attributed to a tenant by joining against a missing operation.
				l := x.store.claims
				if len(l.versions)+len(l.consumed)+len(l.operations)+len(l.receipts) != 0 {
					t.Fatal("partial transaction remained after rollback")
				}
				if got := x.claim(c, "K", ""); got.Status != "claimed" {
					t.Fatal(got)
				}
				x.audit(t, 1)
			})
		}
	})
}

func TestC08LostResponse(t *testing.T) {
	modes(t, func(t *testing.T, mode Mode) {
		x := claimTrial(mode)
		c := x.grant(t, "D")
		if got := x.claim(c, "K", "lost_response"); got.Status != "hold" || got.OperationID != "" {
			t.Fatal(got)
		}
		committed := x.audit(t, 1).Consumed[c.DecisionID]
		c.Remote.Reserved = true
		if got := x.claim(c, "K", ""); got.Status != "claimed" || got.OperationID != committed {
			t.Fatal(got)
		}
		x.audit(t, 1)
	})
}

func TestClaimPreconditions(t *testing.T) {
	for _, mutate := range []func(*trial, *ClaimInput){
		func(x *trial, c *ClaimInput) { x.s.Stale = true },
		func(x *trial, c *ClaimInput) { x.s.Bindings[0].Generation++; c.Remote.Generation++ },
		func(x *trial, c *ClaimInput) { x.s.Bindings[0].PublisherRevision = x.p.Commit },
		func(x *trial, c *ClaimInput) { x.e.Notes[0] ^= 1 },
		func(x *trial, c *ClaimInput) { x.e.Readback = false },
		func(x *trial, c *ClaimInput) { c.Publisher = verifier },
		func(x *trial, c *ClaimInput) { c.RequestID = "not-found" },
		func(x *trial, c *ClaimInput) { c.DecisionID = "not-found" },
		func(x *trial, c *ClaimInput) { c.Remote.Scope.Installation = "other" },
		func(x *trial, c *ClaimInput) { c.Remote.Generation++ },
		func(x *trial, c *ClaimInput) { c.Remote.Main = "different" },
		func(x *trial, c *ClaimInput) { c.Remote.Tag = "other" },
		func(x *trial, c *ClaimInput) { c.Remote.Verified = false },
		func(x *trial, c *ClaimInput) { c.Remote.ObservedAt-- },
	} {
		x := claimTrial(Organization)
		c := x.grant(t, "D")
		mutate(x, &c)
		if got := x.claim(c, "K", ""); got.Status != "reject" && got.Status != "hold" {
			t.Fatal(got)
		}
		x.audit(t, 0)
	}
}

func TestClaimAcrossTransfer(t *testing.T) {
	x := claimTrial(Organization)
	c := x.grant(t, "D")
	if got := x.claim(c, "K", ""); got.Status != "claimed" {
		t.Fatal(got)
	}
	original := x.s.Scope
	x.s.Scope.Installation = "moved"
	x.s.Scope.Tenant = "new"
	x.s.Bindings[0].Scope = x.s.Scope
	x.s.Delegations[0].Scope = x.s.Scope
	x.r.Scope = x.s.Scope
	x.p.Scope = x.s.Scope
	next := x.grant(t, "D")
	if got := x.claim(next, "K", ""); got.Status != "reject" || got.OperationID != "" {
		t.Fatal(got)
	}
	x.audit(t, 0)
	if prior := x.store.InspectClaims(original); prior.Claims != 1 || prior.Consumed[c.DecisionID] == "" {
		t.Fatal(prior)
	}
}

func TestRevokeConsumedGrant(t *testing.T) {
	x := claimTrial(Organization)
	c := x.grant(t, "D")
	d := x.grant(t, "other")
	got := x.claim(c, "K", "")
	if got.Status != "claimed" {
		t.Fatal(got)
	}
	if x.claim(d, "K", "").Status != "reject" {
		t.Fatal("key rebound to another decision")
	}
	if x.revoke(c).Status != "revoked" || x.claim(c, "K", "").Status != "reject" {
		t.Fatal("revoked decision replayed")
	}
	if x.claim(d, "second", "").Status != "reject" {
		t.Fatal("version reused")
	}
	if x.revoke(d).Status != "reject" {
		t.Fatal("revocation key rebound")
	}
	if x.store.Claims("").Revoke(x.s, x.r, "other", c.RequestID, c.DecisionID, "other").Status != "reject" {
		t.Fatal("revocation replaced")
	}
	audit := x.audit(t, 1)
	if !audit.Blocked[got.OperationID] || audit.Revocations != 1 {
		t.Fatal(audit)
	}
}

func TestRevocationAuthority(t *testing.T) {
	x := claimTrial(Organization)
	c := x.grant(t, "D")
	x.s.Bindings[0].Reviewers = nil
	if got := x.revoke(c); got.Status != "reject" {
		t.Fatal(got)
	}
	x.s.Bindings[0].Reviewers = []string{"B"}
	x.r.Approver = ari
	if got := x.revoke(c); got.Status != "reject" {
		t.Fatal(got)
	}
	if x.audit(t, 0).Revocations != 0 {
		t.Fatal("unauthorized revocation persisted")
	}
}

func TestClaimAndRevokeSerialize(t *testing.T) {
	x := claimTrial(Organization)
	c := x.grant(t, "D")
	start := make(chan struct{})
	claim, withdraw := make(chan ClaimReceipt, 1), make(chan ClaimReceipt, 1)
	go func() { <-start; claim <- x.claim(c, "K", "") }()
	go func() { <-start; withdraw <- x.revoke(c) }()
	close(start)
	a, b := <-claim, <-withdraw
	if b.Status != "revoked" {
		t.Fatal(b)
	}
	switch a.Status {
	case "reject":
		x.audit(t, 0)
	case "claimed":
		if !x.audit(t, 1).Blocked[a.OperationID] {
			t.Fatal("revocation failed to fence writer")
		}
	default:
		t.Fatal(a)
	}
}
