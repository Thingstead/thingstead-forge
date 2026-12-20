package approval

import (
	"strconv"
	"strings"
)

// PublisherRequest must match both the authenticated workload and the
// enrollment outside the release. Effect is the exact committed step, never
// a URL. The upload route is fixed by the release ID and approved asset path.
type PublisherRequest struct {
	AppID, PublisherRevision      string
	Scope                         Scope
	Caller                        Principal
	Effect, UploadHost, ReleaseID string
}

func (p PublisherRequest) matches(in JournalInput, j *journal) bool {
	b := in.Snapshot.Bindings[0]
	id, err := strconv.ParseUint(b.AppID, 10, 64)
	if err != nil || id == 0 || strconv.FormatUint(id, 10) != b.AppID || p.AppID != b.AppID || p.Caller != in.Publisher ||
		p.Scope != b.Scope || p.PublisherRevision != b.PublisherRevision || p.Effect != j.steps[j.completed] {
		return false
	}
	if strings.HasPrefix(p.Effect, "assets/") {
		return p.UploadHost == "uploads.github.com" && p.ReleaseID != "" && p.ReleaseID == j.remote.ReleaseID
	}
	return p.UploadHost == "" && p.ReleaseID == ""
}

const minimumPermissions = "contents:write,metadata:read"

// These types model an isolated signer and installation endpoint. Only
// synthetic scope and lifetime exist here. No bearer material is generated.
type tokenRequest struct {
	app         string
	scope       Scope
	permissions string
	operation   string
	generation  uint64
}

type fakeToken struct {
	request         tokenRequest
	issued, expires int64
	verified        bool
}

type fakeBroker struct {
	token                           *fakeToken
	last                            tokenRequest
	signatures, tokens, revocations int
}

func (b *fakeBroker) discard() {
	if b.token != nil {
		b.revocations++
		b.token = nil
	}
}

// Only the broker calls this with a validated operation. Faults modify the
// synthetic response, never the permissions requested by the broker.
func (b *fakeBroker) exchange(req tokenRequest, now int64, fault string) fakeToken {
	b.signatures++
	b.last = req
	token := fakeToken{request: req, issued: now, expires: now + 10, verified: true}
	switch fault {
	case "":
	case "excess":
		token.request.permissions += ",workflows:write"
	case "wrong_repository":
		token.request.scope.Repository += "-other"
	case "wrong_installation":
		token.request.scope.Installation += "-other"
	case "expired":
		token.expires = now
	default:
		token.verified = false
	}
	return token
}

func (b *fakeBroker) authorize(in JournalInput, fault string) bool {
	now := in.Snapshot.Now
	req := tokenRequest{in.Snapshot.Bindings[0].AppID, in.Snapshot.Scope, minimumPermissions, in.OperationID, in.Generation}
	if t := b.token; t != nil && t.request == req && now >= t.issued && now < t.expires {
		return true
	}
	b.discard()
	t := b.exchange(req, now, fault)
	if !t.verified || t.request != req || now >= t.expires {
		return false
	}
	b.tokens++
	b.token = &t
	return true
}

// Issue checks the same bound intent as Dispatch and returns only a receipt.
func (s *ReviewStore) Issue(in JournalInput, key string, p PublisherRequest, fault string) JournalReceipt {
	return s.brokerCommand(in, key, p, fault, false)
}

// Dispatch serializes synthetic issuance and the single permitted effect.
// A cached token never substitutes for checking current authority.
func (s *ReviewStore) Dispatch(in JournalInput, key string, p PublisherRequest, fault string) JournalReceipt {
	return s.brokerCommand(in, key, p, fault, true)
}

func (s *ReviewStore) brokerCommand(in JournalInput, key string, p PublisherRequest, fault string, send bool) JournalReceipt {
	s.mu.Lock()
	defer s.mu.Unlock()
	op, q, fail := s.access(in, key)
	if fail.Status != "" {
		return fail
	}
	j := op.journal
	if in.Generation != j.generation || j.pending != key || !p.matches(in, j) {
		return journalReject()
	}
	if j.attempted || !j.writable(in, op, q) {
		j.broker.discard()
		return journalHold("write_suspended")
	}
	if !j.broker.authorize(in, fault) {
		return journalHold("invalid_installation_response")
	}
	if !send {
		return JournalReceipt{Status: "claimed", Reason: "broker_ready", OperationID: in.OperationID, Generation: j.generation, Effect: p.Effect}
	}
	result := j.send(in, op, q, key, "")
	if p.Effect == "publish" {
		j.broker.discard()
	}
	return result
}
