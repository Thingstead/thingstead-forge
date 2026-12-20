package approval

import (
	"bytes"
	"crypto/rand"
	"slices"
	"sync"
)

// Confirmation is the authentication service's assertion over the named
// reviewer, request, displayed digest, challenge and grant/deny choice.
// The opaque proof reference alone has no authority.
type Confirmation struct {
	RequestID, Digest, Challenge, Proof string
	Reviewer                            Principal
	Authenticated                       bool
	IssuedAt                            int64
	Grant                               bool
}

// Receipt is a private synthetic result. It cannot be imported as authority.
type Receipt struct {
	Status, Reason, RequestID, Presentation, Digest, Challenge, DecisionID string
}

type commandKey struct {
	scope Scope
	actor Principal
	key   string
}

type review struct {
	actors                    Request
	identity                  Result
	delegations               []Delegation
	binding                   string
	created, decided, expires int64
	objects                   Evidence
	pending                   Receipt
	terminal                  Receipt
}

type decision struct {
	confirmation Confirmation
	receipt      Receipt
}

// ReviewStore is a disposable in-memory model. Its zero value is ready
// for use. One lock covers idempotency, immutable request installation
// and terminal decisions. Claim clients share this lock. No operation publishes anything.
type ReviewStore struct {
	mu          sync.Mutex
	submissions map[commandKey]string
	requests    map[string]*review
	decisions   map[commandKey]decision
	claims      claimLedger
}

func (e Evidence) clone() Evidence {
	objects := make(map[string][]byte, len(e.Files))
	for path, data := range e.Files {
		objects[path] = bytes.Clone(data)
	}
	return Evidence{Files: objects, Freeze: bytes.Clone(e.Freeze), Observation: bytes.Clone(e.Observation), Notes: bytes.Clone(e.Notes), Readback: true}
}

func preflight(s Snapshot, r Request, key string, e Evidence, v Verification) (Result, Receipt) {
	if !validID(key) {
		return Result{}, Receipt{Status: "reject", Reason: "invalid_key"}
	}
	identity := Evaluate(s, r)
	if identity.Status != "approved" {
		return Result{}, Receipt{Status: identity.Status, Reason: identity.Reason}
	}
	return identity, v.verify(s, e)
}

// Recheck the protected binding as well as the displayed fields. A roster
// change can invalidate a review even if both actors are still eligible.
func (q *review) matches(s Snapshot, r Request, identity Result, v Verification) bool {
	return q.actors == r && q.identity == identity && q.created <= s.Now &&
		q.binding == canonical(s.Bindings[0]) && q.pending.Presentation == v.presentation(q.pending.RequestID, s, identity)
}

// Submit targets one eligible reviewer. Replaying the same submission
// returns the original presentation and never resets a terminal decision.
func (store *ReviewStore) Submit(s Snapshot, r Request, key string, e Evidence, v Verification) Receipt {
	store.mu.Lock()
	defer store.mu.Unlock()
	identity, fail := preflight(s, r, key, e, v)
	if fail.Status != "" {
		return fail
	}
	k := commandKey{s.Scope, r.Submitter, key}
	if id, ok := store.submissions[k]; ok {
		q := store.requests[id]
		if !q.matches(s, r, identity, v) {
			return Receipt{Status: "reject", Reason: "submission_conflict"}
		}
		return q.pending
	}
	id := rand.Text()
	display := v.presentation(id, s, identity)
	receipt := Receipt{
		Status: "pending", Reason: "review_required", RequestID: id,
		Presentation: display, Digest: pin([]byte(display)).SHA256, Challenge: rand.Text(),
	}
	if store.requests == nil {
		store.submissions = make(map[commandKey]string)
		store.requests = make(map[string]*review)
		store.decisions = make(map[commandKey]decision)
	}
	store.requests[id] = &review{
		actors: r, identity: identity, delegations: slices.Clone(s.Delegations), binding: canonical(s.Bindings[0]),
		created: s.Now, expires: v.ExpiresAt, objects: e.clone(), pending: receipt,
	}
	store.submissions[k] = id
	return receipt
}

// Decide checks the current resolver snapshot and independent readback
// even on retries. Recording a terminal decision consumes the challenge.
func (store *ReviewStore) Decide(s Snapshot, r Request, key string, e Evidence, v Verification, c Confirmation) Receipt {
	store.mu.Lock()
	defer store.mu.Unlock()
	identity, fail := preflight(s, r, key, e, v)
	if fail.Status != "" {
		return fail
	}
	q := store.requests[c.RequestID]
	if q == nil || !q.matches(s, r, identity, v) || !c.Authenticated || !validID(c.Proof) ||
		c.Reviewer != r.Approver || c.Digest != q.pending.Digest || c.Challenge != q.pending.Challenge ||
		c.IssuedAt < q.created || c.IssuedAt > s.Now || s.Now >= q.expires {
		return Receipt{Status: "reject", Reason: "invalid_confirmation"}
	}
	k := commandKey{s.Scope, r.Approver, key}
	if prior, ok := store.decisions[k]; ok {
		if prior.confirmation != c {
			return Receipt{Status: "reject", Reason: "decision_conflict"}
		}
		return prior.receipt
	}
	if q.terminal.Status == "denied" {
		return q.terminal
	}
	if q.terminal.Status != "" {
		return Receipt{Status: "reject", Reason: "challenge_spent"}
	}
	receipt := Receipt{RequestID: c.RequestID, Digest: c.Digest, DecisionID: rand.Text(), Status: "denied", Reason: "review_denied"}
	if c.Grant {
		receipt.Status = "approved"
		receipt.Reason = "review_granted"
	}
	store.decisions[k] = decision{confirmation: c, receipt: receipt}
	q.terminal = receipt
	q.decided = s.Now
	return receipt
}
