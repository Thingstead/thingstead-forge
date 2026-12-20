package approval

import (
	"encoding/json"
	"strings"
	"testing"
)

// The synthetic verifier has its own copy of the pins, separate from the
// mutable readback. No input is an executable or a live acceptance record.
type trial struct {
	s     Snapshot
	r     Request
	e     Evidence
	p     Verification
	store ReviewStore
}

func setupReview(mode Mode) *trial {
	s, r := fixture(mode)
	r.Submitter = worker
	s.Delegations = []Delegation{link(s.Scope, ari, worker)}
	s.Bindings[0].VerifierRevision = strings.Repeat("b", 40)
	s.Bindings[0].PublisherRevision = strings.Repeat("c", 40)
	e := Evidence{
		Files: map[string][]byte{}, Readback: true,
		Freeze: []byte("freeze\n"), Notes: []byte("notes\n"), Observation: []byte("observation\n"),
	}
	p := Verification{
		Scope: s.Scope, RepositoryName: "Thingstead/thingstead-forge",
		Commit: strings.Repeat("a", 40), Tag: "v0.1.0-alpha.1", Targets: []string{"linux/amd64"},
		Accepted: true, Cleanup: true, GatesPassed: true, ExpiresAt: 200,
		Files: map[string]Pin{}, Freeze: pin(e.Freeze), Observation: pin(e.Observation), Notes: pin(e.Notes),
	}
	for _, path := range []string{
		"assets/release-manifest.json", "assets/SHA256SUMS", "recipe.json",
		"linux_amd64-build.json", "linux_amd64-qualification.json",
		"assets/thingstead-forge_0.1.0-alpha.1_linux_amd64.tar.gz",
		"assets/thingstead-forge_0.1.0-alpha.1_source.tar.gz",
		"assets/thingstead-forge_0.1.0-alpha.1_source-offline.tar.gz",
	} {
		e.Files[path] = []byte("inert " + path + "\n")
		p.Files[path] = pin(e.Files[path])
	}
	return &trial{s: s, r: r, e: e, p: p}
}

func modes(t *testing.T, f func(*testing.T, Mode)) {
	for _, mode := range []Mode{Individual, Organization} {
		t.Run(string(mode), func(t *testing.T) { f(t, mode) })
	}
}

func (x *trial) submit(t *testing.T, want string) Receipt {
	t.Helper()
	got := x.store.Submit(x.s, x.r, "K", x.e, x.p)
	if got.Status != want || got.Reason == "" {
		t.Fatalf("want %s, got %s %s", want, got.Status, got.Reason)
	}
	return got
}

func (x *trial) present(t *testing.T) Confirmation {
	t.Helper()
	got := x.submit(t, "pending")
	return Confirmation{
		RequestID: got.RequestID, Digest: got.Digest, Challenge: got.Challenge,
		Reviewer: x.r.Approver, Authenticated: true, Proof: "proof", IssuedAt: x.s.Now, Grant: true,
	}
}

func (x *trial) decide(t *testing.T, key string, c Confirmation, want string) Receipt {
	t.Helper()
	got := x.store.Decide(x.s, x.r, key, x.e, x.p, c)
	if got.Status != want || got.Reason == "" {
		t.Fatalf("want %s, got %s %s", want, got.Status, got.Reason)
	}
	return got
}

func TestE01ImmutableRetry(t *testing.T) {
	modes(t, func(t *testing.T, mode Mode) {
		x := setupReview(mode)
		first := x.submit(t, "pending")
		if first != x.submit(t, "pending") || first.Digest != pin([]byte(first.Presentation)).SHA256 || first.Challenge == "" || first.RequestID == "" {
			t.Fatal("unstable submission")
		}
		var obj map[string]any
		if err := json.Unmarshal([]byte(first.Presentation), &obj); err != nil {
			t.Fatal(err)
		}
		if len(obj) != 11 || obj["submitterId"] != "jobs:W" || obj["initiatorId"] != "staff:ari" || !strings.HasSuffix(first.Presentation, "\n") {
			t.Fatal("unexpected presentation")
		}
		c := x.present(t)
		got := x.decide(t, "D", c, "approved")
		if got.DecisionID == "" || got != x.decide(t, "D", c, "approved") {
			t.Fatal("unstable grant")
		}
		c.Grant = false
		x.decide(t, "D", c, "reject")
		x.decide(t, "another", c, "reject")
	})
}

func TestE02ChangedNotes(t *testing.T) {
	modes(t, func(t *testing.T, mode Mode) {
		x := setupReview(mode)
		before := x.submit(t, "pending")
		x.e.Notes[0] = 'N'
		x.p.Notes = pin(x.e.Notes)
		x.submit(t, "reject")
		if string(x.store.requests[before.RequestID].objects.Notes) != "notes\n" {
			t.Fatal("stored bytes changed")
		}
		x.e.Notes[0] = 'n'
		x.p.Notes = pin(x.e.Notes)
		if before != x.submit(t, "pending") {
			t.Fatal("original lost")
		}
	})
}

func TestE03EqualLength(t *testing.T) {
	modes(t, func(t *testing.T, mode Mode) {
		for path := range setupReview(mode).e.Files {
			t.Run(path, func(t *testing.T) {
				x := setupReview(mode)
				x.e.Files[path][0] ^= 1
				x.submit(t, "reject")
				if len(x.store.requests) != 0 {
					t.Fatal("bad request retained")
				}
			})
		}
	})
}

func TestE04AdjacentChecksums(t *testing.T) {
	modes(t, func(t *testing.T, mode Mode) {
		x := setupReview(mode)
		x.e.Files["assets/release-manifest.json"][0] ^= 1
		x.e.Files["assets/SHA256SUMS"] = []byte(pin(x.e.Files["assets/release-manifest.json"]).SHA256 + "  release-manifest.json\n")
		x.submit(t, "reject")
	})
}

func TestE05IncompleteVerification(t *testing.T) {
	modes(t, func(t *testing.T, mode Mode) {
		for _, change := range []func(*trial){
			func(x *trial) { x.p.Simulated = true }, func(x *trial) { x.p.Cleanup = false }, func(x *trial) { x.p.GatesPassed = false },
			func(x *trial) { x.p.Accepted = false }, func(x *trial) { x.p.Scope.Tenant = "other" }, func(x *trial) { x.p.Commit = "main" },
			func(x *trial) { x.e.Files["extra"] = []byte("extra") }, func(x *trial) { x.e.Freeze[0] ^= 1 }, func(x *trial) { x.e.Observation[0] ^= 1 },
			func(x *trial) { x.e.Notes[0] ^= 1 }, func(x *trial) { x.p.ExpiresAt = x.s.Now },
		} {
			x := setupReview(mode)
			change(x)
			x.submit(t, "reject")
		}
	})
}

func TestE06ChangedReview(t *testing.T) {
	modes(t, func(t *testing.T, mode Mode) {
		for _, change := range []func(*trial, *Confirmation){
			func(x *trial, c *Confirmation) { x.p.Tag = "v0.2.0" },
			func(x *trial, c *Confirmation) { x.p.Commit = strings.Repeat("d", 40) },
			func(x *trial, c *Confirmation) { x.p.Targets[0] = "linux/arm64" },
			func(x *trial, c *Confirmation) { x.e.Notes[0] ^= 1; x.p.Notes = pin(x.e.Notes) },
			func(x *trial, c *Confirmation) { x.s.Bindings[0].PolicyRevision = "other" },
			func(x *trial, c *Confirmation) { x.s.Bindings[0].PublisherRevision = strings.Repeat("f", 40) },
			func(x *trial, c *Confirmation) { x.s.Bindings[0].VerifierRevision = strings.Repeat("f", 40) },
			func(x *trial, c *Confirmation) { x.s.Now = 200 },
			func(x *trial, c *Confirmation) { c.Challenge += "x" },
			func(x *trial, c *Confirmation) { c.Digest += "x" },
			func(x *trial, c *Confirmation) { c.Reviewer = worker },
			func(x *trial, c *Confirmation) { c.Proof = "" },
			func(x *trial, c *Confirmation) { c.Authenticated = false },
			func(x *trial, c *Confirmation) { c.IssuedAt++ },
			func(x *trial, c *Confirmation) { c.IssuedAt-- },
		} {
			x := setupReview(mode)
			c := x.present(t)
			change(x, &c)
			x.decide(t, "D", c, "reject")
			if len(x.store.decisions) != 0 {
				t.Fatal("failure committed")
			}
		}
	})
}

func TestE07TerminalDenial(t *testing.T) {
	modes(t, func(t *testing.T, mode Mode) {
		x := setupReview(mode)
		c := x.present(t)
		c.Grant = false
		denied := x.decide(t, "D", c, "denied")
		if denied != x.decide(t, "D", c, "denied") {
			t.Fatal("denial lost")
		}
		c.Grant = true
		if x.decide(t, "retry", c, "denied") != denied || len(x.store.decisions) != 1 {
			t.Fatal("denial reopened")
		}
	})
}

func TestE08Readback(t *testing.T) {
	modes(t, func(t *testing.T, mode Mode) {
		for _, change := range []func(*trial){
			func(x *trial) { x.e.Readback = false }, func(x *trial) { delete(x.e.Files, "recipe.json") },
		} {
			x := setupReview(mode)
			change(x)
			x.submit(t, "hold")
			if len(x.store.requests) != 0 {
				t.Fatal("partial request persisted")
			}
			x = setupReview(mode)
			c := x.present(t)
			change(x)
			x.decide(t, "D", c, "hold")
			if len(x.store.requests[c.RequestID].objects.Files) != 8 {
				t.Fatal("existing bytes lost")
			}
		}
	})
}

func TestAuthorizationOnRetry(t *testing.T) {
	x := setupReview(Organization)
	c := x.present(t)
	x.decide(t, "D", c, "approved")
	x.s.Stale = true
	x.submit(t, "hold")
	x.decide(t, "D", c, "hold")
	x.s.Stale = false
	x.p.Cleanup = false
	x.decide(t, "D", c, "reject")
	x.p.Cleanup = true
	x.s.Bindings[0].Revoked = true
	x.decide(t, "D", c, "reject")
	x.s.Bindings[0].Revoked = false
	x.s.Bindings[0].Reviewers = []string{"B"}
	x.decide(t, "D", c, "reject")
}

func TestChallengeBoundToRequestAndReviewer(t *testing.T) {
	x := setupReview(Individual)
	c := x.present(t)
	other := x.store.Submit(x.s, x.r, "other", x.e, x.p)
	if other.Status != "pending" || other.RequestID == c.RequestID || other.Challenge == c.Challenge {
		t.Fatal("reused request or challenge")
	}
	transfer := c
	transfer.RequestID = other.RequestID
	transfer.Digest = other.Digest
	x.decide(t, "transfer", transfer, "reject")
	x.r.Approver = alias
	c.Reviewer = alias
	x.decide(t, "alias", c, "reject")
	if len(x.store.decisions) != 0 {
		t.Fatal("transferred proof accepted")
	}
}

func TestConcurrentConfirmations(t *testing.T) {
	x := setupReview(Organization)
	c := x.present(t)
	results := make(chan Receipt, 2)
	for _, key := range []string{"first", "second"} {
		go func() { results <- x.store.Decide(x.s, x.r, key, x.e, x.p, c) }()
	}
	a, b := <-results, <-results
	if a.Status == "reject" {
		a, b = b, a
	}
	if a.Status != "approved" || b.Reason != "challenge_spent" || len(x.store.decisions) != 1 {
		t.Fatal("challenge consumption was not atomic")
	}
}

func TestCanonicalDelegation(t *testing.T) {
	if delegationDigest(nil) != pin([]byte("[]\n")).SHA256 {
		t.Fatal("direct submission must encode empty array")
	}
	x := setupReview(Organization)
	x.s.Delegations = []Delegation{link(x.s.Scope, ari, middle), link(x.s.Scope, middle, worker)}
	first := x.submit(t, "pending")
	x.s.Delegations[0], x.s.Delegations[1] = x.s.Delegations[1], x.s.Delegations[0]
	if x.submit(t, "pending") != first {
		t.Fatal("delegation order changed presentation")
	}
	x.s.Delegations[0].IssuedAt++
	x.submit(t, "reject")
	if qualified(Principal{"a:b", "c"}) == qualified(Principal{"a", "b:c"}) {
		t.Fatal("ambiguous principal")
	}
}

// Computed independently with tools.sf08.rehearsal.encode using the fields
// specified in docs/bootstrap/approval-store and a fixed synthetic request ID.
func TestPresentationMatchesPythonEncoding(t *testing.T) {
	x := setupReview(Organization)
	display := x.p.presentation("request-1", x.s, Evaluate(x.s, x.r))
	const want = "7581c96c1e09cd1e16d43e4a68d07bcc3481937a86a53fa5babc52704ae408ac"
	if got := pin([]byte(display)).SHA256; got != want {
		t.Fatalf("presentation digest %s, want %s", got, want)
	}
}
