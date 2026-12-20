package approval

import "strings"

// JournalInput represents protected resolver and supervisor facts. The writer
// generation may advance independently of the original binding generation.
// Stopped and NoFlight must refer to the previous writer for this operation.
type JournalInput struct {
	Snapshot                    Snapshot
	Request                     Request
	Evidence                    Evidence
	Verification                Verification
	Publisher                   Principal
	OperationID, Main           string
	Generation                  uint64
	LeaseUntil, ObservedAt      int64
	Verified, Stopped, NoFlight bool
}

type JournalReceipt struct {
	Status, Reason, OperationID, Effect, ReleaseID string
	Generation                                     uint64
}

type JournalEntry struct {
	OperationID, Digest, Key, Effect, Kind string
	ReleaseID, AssetID, Proof              string
	Sequence                               int
	Generation                             uint64
	At                                     int64
}

type journal struct {
	broker       fakeBroker
	observations observationLog
	generation   uint64
	commit       string
	steps        []string
	entries      []JournalEntry
	completed    int
	pending      string
	attempted    bool
	remote       fakeRelease
	publication  JournalReceipt
}

func newJournal(receipt ClaimReceipt, v Verification) *journal {
	steps := []string{"draft"}
	for _, name := range v.paths() {
		if strings.HasPrefix(name, "assets/") {
			steps = append(steps, name)
		}
	}
	return &journal{generation: receipt.Generation, commit: v.Commit, steps: append(steps, "tag", "publish")}
}

func (j *journal) append(in JournalInput, op operation, key, kind, effect string) {
	e := JournalEntry{OperationID: in.OperationID, Digest: op.receipt.Digest, Key: key, Effect: effect, Kind: kind,
		Sequence: len(j.entries) + 1, Generation: j.generation, At: in.Snapshot.Now}
	if kind == "confirmed" {
		e.ReleaseID = j.remote.ReleaseID
		e.AssetID = j.remote.Assets[effect].ID
		e.Proof = pin([]byte(canonical(j.remote))).SHA256
	}
	j.entries = append(j.entries, e)
}

func (e JournalEntry) receipt() JournalReceipt {
	status := e.Kind
	switch e.Kind {
	case "takeover":
		status = "owned"
	case "confirmed":
		status = "staged"
		if e.Effect == "publish" {
			status = "published"
		}
	}
	return JournalReceipt{Status: status, Reason: e.Kind, OperationID: e.OperationID, Effect: e.Effect, ReleaseID: e.ReleaseID, Generation: e.Generation}
}

func (j *journal) previous(key, kind string) (JournalReceipt, bool) {
	for _, e := range j.entries {
		if e.Kind == kind && e.Key == key {
			return e.receipt(), true
		}
	}
	return JournalReceipt{}, false
}

func journalReject() JournalReceipt {
	return JournalReceipt{Status: "reject", Reason: "journal_unavailable"}
}
func journalHold(reason string) JournalReceipt { return JournalReceipt{Status: "hold", Reason: reason} }

// Access to readback survives withdrawal of write authority. The original
// publisher must still authenticate and have current, scoped read access.
func (s *ReviewStore) access(in JournalInput, key string) (operation, *review, JournalReceipt) {
	b := in.Snapshot
	op, ok := s.claims.operations[in.OperationID]
	if !ok || !validID(key) || op.key.scope != b.Scope || op.key.actor != in.Publisher || in.Request.Scope != b.Scope ||
		len(b.Bindings) != 1 || b.Bindings[0].Scope != b.Scope {
		return operation{}, nil, journalReject()
	}
	if !b.Verified || b.Stale {
		return operation{}, nil, journalHold("snapshot_unverified")
	}
	_, actors := b.Bindings[0].resolve()
	if actors[in.Publisher].Role != Publisher {
		return operation{}, nil, journalReject()
	}
	q := s.requests[op.requestID]
	j := op.journal
	if !in.Verified || in.ObservedAt != b.Now || b.Now < q.decided || len(j.entries) > 0 && b.Now < j.entries[len(j.entries)-1].At {
		return operation{}, nil, journalHold("readback_unavailable")
	}
	return op, q, JournalReceipt{}
}

// Every writer boundary repeats the policy and byte checks. No checked
// receipt substitutes for fresh authority at the synthetic broker.
func (j *journal) writable(in JournalInput, op operation, q *review) bool {
	if op.blocked || in.Main != j.commit || in.Snapshot.Now >= in.LeaseUntil {
		return false
	}
	identity, fail := preflight(in.Snapshot, in.Request, op.key.key, in.Evidence, in.Verification)
	return fail.Status == "" && q.matches(in.Snapshot, in.Request, identity, in.Verification) && j.matches(op, q, j.completed)
}

// Begin records an intent in the in-memory journal. A retry cannot
// reinterpret an earlier key as the next effect.
func (s *ReviewStore) Begin(in JournalInput, key string) JournalReceipt {
	s.mu.Lock()
	defer s.mu.Unlock()
	op, q, fail := s.access(in, key)
	if fail.Status != "" {
		return fail
	}
	j := op.journal
	if in.Generation != j.generation {
		return journalReject()
	}
	if prior, ok := j.previous(key, "intent"); ok {
		return prior
	}
	if j.completed == len(j.steps) {
		return journalReject()
	}
	if j.pending != "" || !j.writable(in, op, q) {
		return journalHold("write_suspended")
	}
	j.pending = key
	j.append(in, op, key, "intent", j.steps[j.completed])
	return j.entries[len(j.entries)-1].receipt()
}

// Send models a serialized, in-process broker. Its fake mutation performs no
// I/O. A real adapter must commit the attempt before leaving for remote I/O.
func (s *ReviewStore) Send(in JournalInput, key, fault string) JournalReceipt {
	s.mu.Lock()
	defer s.mu.Unlock()
	op, q, fail := s.access(in, key)
	if fail.Status != "" {
		return fail
	}
	j := op.journal
	if in.Snapshot.Bindings[0].AppID != "" || in.Generation != j.generation || j.pending != key {
		return journalReject()
	}
	if j.attempted || !j.writable(in, op, q) {
		return journalHold("reconcile_required")
	}
	return j.send(in, op, q, key, fault)
}

// Caller holds the store lock and has authorized this exact pending step.
func (j *journal) send(in JournalInput, op operation, q *review, key, fault string) JournalReceipt {
	effect := j.steps[j.completed]
	if fault != "" && fault != "lost_response" && !(fault == "starter" && strings.HasPrefix(effect, "assets/")) {
		return journalReject()
	}
	j.append(in, op, key, "attempt", effect)
	j.attempted = true
	j.remote.apply(op, q, effect, fault == "starter")
	if fault != "" {
		return journalHold("reconcile_required")
	}
	return JournalReceipt{Status: "sent", Reason: "awaiting_readback", OperationID: in.OperationID, Generation: j.generation, Effect: effect}
}

// Reconcile never sends. Only a complete, independently matching remote
// prefix can confirm an attempt, including after grant expiry or revocation.
func (s *ReviewStore) Reconcile(in JournalInput, key string) JournalReceipt {
	s.mu.Lock()
	defer s.mu.Unlock()
	op, q, fail := s.access(in, key)
	if fail.Status != "" {
		return fail
	}
	j := op.journal
	if in.Generation != j.generation {
		return journalReject()
	}
	if prior, ok := j.previous(key, "confirmed"); ok {
		return prior
	}
	if j.pending != key {
		return journalReject()
	}
	if !j.attempted || !j.matches(op, q, j.completed+1) {
		return journalHold("unconfirmed_effect")
	}
	j.append(in, op, key, "confirmed", j.steps[j.completed])
	j.completed++
	j.pending = ""
	j.attempted = false
	receipt := j.entries[len(j.entries)-1].receipt()
	if receipt.Status == "published" {
		j.publication = receipt
	}
	return receipt
}

// Takeover reuses a pending intent only when the complete previous prefix
// proves absence before any dispatch. After dispatch, an apparently missing
// effect could have been reverted externally. Require reconciliation first.
func (s *ReviewStore) Takeover(in JournalInput, key string) JournalReceipt {
	s.mu.Lock()
	defer s.mu.Unlock()
	op, q, fail := s.access(in, key)
	if fail.Status != "" {
		return fail
	}
	j := op.journal
	if prior, ok := j.previous(key, "takeover"); ok {
		if in.Generation+1 == prior.Generation && in.Stopped && in.NoFlight {
			return prior
		}
		return journalReject()
	}
	if in.Generation != j.generation || j.generation == ^uint64(0) || j.completed == len(j.steps) {
		return journalReject()
	}
	if j.attempted || !in.Stopped || !in.NoFlight || !j.writable(in, op, q) {
		return journalHold("ownership_uncertain")
	}
	j.broker.discard()
	j.generation++
	j.append(in, op, key, "takeover", j.steps[j.completed])
	return j.entries[len(j.entries)-1].receipt()
}
