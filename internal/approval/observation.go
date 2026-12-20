package approval

import (
	"crypto/rand"
	"strings"
)

// ObservationInput comes from an independent synthetic verifier. Downloads
// are bytes returned by the five advertised URLs, keyed by exact asset path.
// Private contains the three restored evidence files. No writer credential
// or arbitrary destination is part of this interface.
type ObservationInput struct {
	Snapshot                Snapshot
	OperationID             string
	Observer                Principal
	Main                    string
	Downloads, Private      map[string][]byte
	ControlsPassed, Cleanup bool
}

type ObservationReceipt struct {
	Status, Reason, ReleaseID, ObservationID, Digest string
	Recommended, NewVersion                          bool
}

// Export is a diagnostic projection. No command accepts it as authorization.
func (r ObservationReceipt) Export() []byte {
	return []byte(canonical(object{"observationId": r.ObservationID, "status": r.Status, "reason": r.Reason, "digest": r.Digest, "recommended": r.Recommended, "newVersion": r.NewVersion}))
}

type observation struct {
	observer          Principal
	at                int64
	receipt           ObservationReceipt
	urls              map[string]string
	public, private   map[string]Pin
	main              string
	controls, cleanup bool
}

type observationLog struct {
	latest                  int64
	records                 map[string]observation
	downloads               int
	recommended, newVersion bool
}

func observedPins(files map[string][]byte) map[string]Pin {
	pins := make(map[string]Pin, len(files))
	for name, data := range files {
		pins[name] = pin(data)
	}
	return pins
}

// Observe is read-only with respect to publication. It records failures
// even when write authority has expired or been withdrawn.
func (s *ReviewStore) Observe(in ObservationInput, key string) ObservationReceipt {
	s.mu.Lock()
	defer s.mu.Unlock()
	reject := ObservationReceipt{Status: "reject", Reason: "observation_unavailable"}
	hold := ObservationReceipt{Status: "hold", Reason: "observation_pending"}
	snap := in.Snapshot
	op, ok := s.claims.operations[in.OperationID]
	if !ok || op.key.scope != snap.Scope || !validID(key) || len(snap.Bindings) != 1 || snap.Bindings[0].Scope != snap.Scope {
		return reject
	}
	if !snap.Verified || snap.Stale {
		return hold
	}
	b := snap.Bindings[0]
	_, actors := b.resolve()
	if actors[in.Observer].Role != Verifier || in.Observer == op.key.actor {
		return reject
	}
	j := op.journal
	if j.broker.tokens == 0 {
		return reject
	}
	if snap.Now < j.observations.latest || j.publication.Status != "published" || j.broker.token != nil || snap.Now < j.entries[len(j.entries)-1].At {
		return hold
	}
	q := s.requests[op.requestID]
	log := &j.observations
	public, private := observedPins(in.Downloads), observedPins(in.Private)
	digest := pin([]byte(canonical(object{
		"operation": in.OperationID, "release": j.publication.ReleaseID, "tuple": op.receipt.Digest,
		"public": public, "private": private, "controls": in.ControlsPassed, "cleanup": in.Cleanup, "main": in.Main,
	}))).SHA256
	if prior, ok := log.records[key]; ok {
		if prior.observer != in.Observer || prior.receipt.Digest != digest {
			return reject
		}
		return prior.receipt
	}

	urls := make(map[string]string, 5)
	changed := false
	complete := len(public) == 5 && len(private) == 3
	for name, data := range q.objects.Files {
		actual, found := private[name]
		if strings.HasPrefix(name, "assets/") {
			urls[name] = "https://" + snap.Scope.Host + "/Thingstead/thingstead-forge/releases/download/" + op.version.tag + "/" + strings.TrimPrefix(name, "assets/")
			actual, found = public[name]
			if found {
				log.downloads++
				if actual != pin(data) {
					changed = true
				}
			}
		}
		if !found || actual != pin(data) {
			complete = false
		}
	}
	// A corrected download cannot erase evidence of a previously changed asset.
	log.newVersion = log.newVersion || changed
	result := ObservationReceipt{ObservationID: rand.Text(), ReleaseID: j.publication.ReleaseID, Digest: digest, NewVersion: log.newVersion}
	switch {
	case log.newVersion:
		result.Status, result.Reason = "warning", "public_bytes_changed"
	case !complete || !in.ControlsPassed || !in.Cleanup:
		result.Status, result.Reason = "warning", "verification_failed"
	case in.Main != j.commit || canonical(b) != q.binding || !j.matches(op, q, len(j.steps)):
		result.Status, result.Reason = "hold", "review_required"
	default:
		result.Status, result.Reason, result.Recommended = "observed", "verification_passed", true
	}
	log.latest = snap.Now
	log.recommended = result.Recommended
	if log.records == nil {
		log.records = make(map[string]observation)
	}
	log.records[key] = observation{observer: in.Observer, at: snap.Now, receipt: result, urls: urls, public: public, private: private, main: in.Main, controls: in.ControlsPassed, cleanup: in.Cleanup}
	return result
}
