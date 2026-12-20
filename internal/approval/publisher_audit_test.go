package approval

type PublisherAudit struct {
	Signatures, Tokens, Revocations, Observations, Downloads int
	HasToken, Recommended, NewVersion                        bool
	Repository, Permissions                                  string
}

func (s *ReviewStore) InspectPublisher(scope Scope, id string) PublisherAudit {
	s.mu.Lock()
	defer s.mu.Unlock()
	op, ok := s.claims.operations[id]
	if !ok || op.key.scope != scope {
		return PublisherAudit{}
	}
	b := op.journal.broker
	o := op.journal.observations
	return PublisherAudit{Signatures: b.signatures, Tokens: b.tokens, Revocations: b.revocations, HasToken: b.token != nil, Repository: b.last.scope.Repository, Permissions: b.last.permissions, Observations: len(o.records), Downloads: o.downloads, Recommended: o.recommended, NewVersion: o.newVersion}
}
