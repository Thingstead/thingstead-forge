package approval

import (
	"crypto/rand"
	"maps"
	"slices"
)

// ClaimTransactions is the transaction boundary shared by independent clients.
// All arguments come from synthetic authenticated services in this pilot.
// Remote observations must be obtained before opening the transaction.
type ClaimTransactions interface {
	Claim(Snapshot, Request, string, Evidence, Verification, ClaimInput) ClaimReceipt
	Revoke(s Snapshot, r Request, key, requestID, decisionID, reason string) ClaimReceipt
}

type RemoteState struct {
	Scope                                                     Scope
	Main, Tag                                                 string
	ObservedAt                                                int64
	Generation                                                uint64
	Verified, TagExists, DraftExists, ReleaseExists, Reserved bool
}

type ClaimInput struct {
	RequestID, DecisionID string
	Publisher             Principal
	Remote                RemoteState
}

// A receipt identifies a historical transaction. It cannot authorize an effect.
type ClaimReceipt struct {
	Status, Reason, OperationID, DecisionID, Digest string
	Generation                                      uint64
}

// The version survives changes of installation, tenant, and repository name.
type version struct{ host, repository, tag string }

type operation struct {
	key       commandKey
	requestID string
	version   version
	receipt   ClaimReceipt
	blocked   bool
	journal   *journal
}

type revocation struct {
	requestID, decisionID, reason string
	at                            int64
}

type claimLedger struct {
	versions    map[version]string
	consumed    map[string]string
	operations  map[string]operation
	receipts    map[commandKey]ClaimReceipt
	revocations map[commandKey]revocation
}

// ClaimFault is a test-only injection point in the disposable memory model.
type ClaimFault string

type memoryClient struct {
	store *ReviewStore
	fault ClaimFault
}

// Claims opens a new client over the same committed in-memory records.
// Losing the ReviewStore itself loses those records.
func (store *ReviewStore) Claims(fault ClaimFault) ClaimTransactions {
	return memoryClient{store, fault}
}

func (client memoryClient) Claim(s Snapshot, r Request, key string, e Evidence, v Verification, c ClaimInput) ClaimReceipt {
	store := client.store
	store.mu.Lock()
	defer store.mu.Unlock()

	reject := ClaimReceipt{Status: "reject", Reason: "claim_unavailable"}
	identity, fail := preflight(s, r, key, e, v)
	if fail.Status != "" {
		if fail.Status == "hold" && fail.Reason != "reviewer_unavailable" {
			return ClaimReceipt{Status: "hold", Reason: fail.Reason}
		}
		return reject
	}
	b := s.Bindings[0]
	_, actors := b.resolve()
	q := store.requests[c.RequestID]
	if actors[c.Publisher].Role != Publisher || b.Generation == 0 || q == nil ||
		q.terminal.Status != "approved" || q.terminal.DecisionID != c.DecisionID ||
		q.decided > s.Now || s.Now >= q.expires || !q.matches(s, r, identity, v) {
		return reject
	}
	ledger := &store.claims
	for _, event := range ledger.revocations {
		if event.decisionID == c.DecisionID {
			return reject
		}
	}

	// An authenticated retry recovers its original result before any new
	// reservation check. Its own reservation may now be visible remotely.
	k := commandKey{s.Scope, c.Publisher, key}
	if prior, ok := ledger.receipts[k]; ok {
		if prior.DecisionID != c.DecisionID {
			return reject
		}
		return prior
	}
	m := c.Remote
	if !m.Verified || m.ObservedAt != s.Now {
		return ClaimReceipt{Status: "hold", Reason: "remote_unverified"}
	}
	if m.Scope != s.Scope || m.Main != v.Commit || m.Tag != v.Tag || m.Generation != b.Generation ||
		m.TagExists || m.DraftExists || m.ReleaseExists || m.Reserved {
		return reject
	}
	ver := version{s.Scope.Host, s.Scope.Repository, v.Tag}
	if ledger.versions[ver] != "" || ledger.consumed[c.DecisionID] != "" {
		return reject
	}
	receipt := ClaimReceipt{Status: "claimed", Reason: "version_reserved", OperationID: rand.Text(), DecisionID: c.DecisionID,
		Digest: q.terminal.Digest, Generation: b.Generation}
	return ledger.commit(operation{key: k, requestID: c.RequestID, version: ver, receipt: receipt, journal: newJournal(receipt, v)}, client.fault)
}

// Stage four independent writes in a private copy. Only the final assignment
// makes them visible to another client. Staging never changes existing journals.
func (l *claimLedger) commit(op operation, fault ClaimFault) ClaimReceipt {
	rollback := ClaimReceipt{Status: "rollback", Reason: "transaction_aborted"}
	next := *l
	r := op.receipt
	next.versions = withRow(l.versions, op.version, r.OperationID)
	if fault == "reserve" {
		return rollback
	}
	next.consumed = withRow(l.consumed, r.DecisionID, r.OperationID)
	if fault == "consume" {
		return rollback
	}
	next.operations = withRow(l.operations, r.OperationID, op)
	if fault == "operation" {
		return rollback
	}
	next.receipts = withRow(l.receipts, op.key, r)
	if fault != "" && fault != "lost_response" {
		return rollback
	}
	*l = next
	if fault == "lost_response" {
		return ClaimReceipt{Status: "hold", Reason: "acknowledgement_lost"}
	}
	return r
}

func withRow[K comparable, V any](rows map[K]V, key K, value V) map[K]V {
	out := make(map[K]V, len(rows)+1)
	maps.Copy(out, rows)
	out[key] = value
	return out
}

// Revoke requires the original reviewer to remain enrolled. Evidence
// availability and worker delegation are irrelevant. Withdrawal fences any
// existing operation without releasing the version or erasing its receipt.
func (client memoryClient) Revoke(s Snapshot, r Request, key, requestID, decisionID, reason string) ClaimReceipt {
	store := client.store
	store.mu.Lock()
	defer store.mu.Unlock()
	reject := ClaimReceipt{Status: "reject", Reason: "revocation_unavailable"}
	q := store.requests[requestID]
	if q == nil || q.actors != r || q.terminal.Status != "approved" || q.terminal.DecisionID != decisionID ||
		!validID(key) || !validID(reason) || !s.Verified || s.Stale || s.Now < q.decided ||
		s.Scope != r.Scope || len(s.Bindings) != 1 || s.Bindings[0].Scope != s.Scope {
		return reject
	}
	_, actors := s.Bindings[0].resolve()
	reviewer := actors[r.Approver]
	if reviewer.Role != Human || reviewer.HumanID != q.identity.ApproverID ||
		!slices.Contains(s.Bindings[0].Reviewers, reviewer.HumanID) {
		return reject
	}
	k := commandKey{s.Scope, r.Approver, key}
	l := &store.claims
	receipt := ClaimReceipt{Status: "revoked", Reason: "grant_withdrawn", DecisionID: decisionID, Digest: q.terminal.Digest}
	if prior, ok := l.revocations[k]; ok {
		if prior.decisionID != decisionID || prior.reason != reason {
			return reject
		}
		return receipt
	}
	for _, event := range l.revocations {
		if event.decisionID == decisionID {
			return reject
		}
	}
	if l.revocations == nil {
		l.revocations = make(map[commandKey]revocation)
	}
	l.revocations[k] = revocation{requestID, decisionID, reason, s.Now}
	if id, ok := l.consumed[decisionID]; ok {
		op := l.operations[id]
		op.blocked = true
		op.journal.broker.discard()
		l.operations[id] = op
	}
	return receipt
}
