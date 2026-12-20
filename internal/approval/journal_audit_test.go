package approval

import "slices"

type JournalAudit struct {
	Entries                    []JournalEntry
	Effects                    []string
	Publications, Observations int
	Generation                 uint64
	ReleaseID                  string
	AssetIDs                   map[string]string
}

func (s *ReviewStore) InspectJournal(scope Scope, id string) JournalAudit {
	s.mu.Lock()
	defer s.mu.Unlock()
	op, ok := s.claims.operations[id]
	if !ok || op.key.scope != scope {
		return JournalAudit{}
	}
	j := op.journal
	a := JournalAudit{Observations: len(j.observations.records), Entries: slices.Clone(j.entries), Effects: slices.Clone(j.remote.writes), Generation: j.generation, ReleaseID: j.remote.ReleaseID, AssetIDs: map[string]string{}}
	for path, x := range j.remote.Assets {
		a.AssetIDs[path] = x.ID
	}
	if j.publication.Status == "published" {
		a.Publications = 1
	}
	return a
}
