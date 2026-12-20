package approval

// ClaimAudit counts committed records independently of the command response.
// Keep test inspection out of the service interface.
type ClaimAudit struct {
	Claims, Consumptions, Operations, Receipts, Revocations int
	Consumed                                                map[string]string
	Blocked                                                 map[string]bool
}

func (store *ReviewStore) InspectClaims(scope Scope) ClaimAudit {
	store.mu.Lock()
	defer store.mu.Unlock()
	l := store.claims
	out := ClaimAudit{Consumed: map[string]string{}, Blocked: map[string]bool{}}
	for _, id := range l.versions {
		if l.operations[id].key.scope == scope {
			out.Claims++
		}
	}
	for d, id := range l.consumed {
		if l.operations[id].key.scope == scope {
			out.Consumptions++
			out.Consumed[d] = id
		}
	}
	for id, op := range l.operations {
		if op.key.scope == scope {
			out.Operations++
			out.Blocked[id] = op.blocked
		}
	}
	for k := range l.receipts {
		if k.scope == scope {
			out.Receipts++
		}
	}
	for k := range l.revocations {
		if k.scope == scope {
			out.Revocations++
		}
	}
	return out
}
