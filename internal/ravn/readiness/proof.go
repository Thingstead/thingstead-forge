package readiness

import (
	"slices"
	"strings"
)

// Pins identify the environment and policy selected by the caller.
type Pins struct {
	Platform, Image, Observer, Policy string
}

// Proof is a synthetic claim. The route's opaque scope cannot replace
// matching the underlying workload, worker and environment individually.
type Proof struct {
	Workload        Operation
	Workspace       string
	Route           Route
	Adapter         Protocol
	Pins            Pins
	Control         Control
	Verifier        string
	Issued, Expires int64
}

type RevocationStatus uint8

const (
	Current RevocationStatus = iota + 1
	Revoked
)

// Observation belongs to a separate verifier, never the worker inventory.
type Observation struct {
	Authentic bool
	Status    RevocationStatus
	CheckedAt int64
}

// ProofContext is supplied by the trusted evaluator for a single tick.
// Keying observations by the full claim prevents reuse after a field changes.
type ProofContext struct {
	Now             int64
	TimeKnown       bool
	TrustedVerifier string
	Observations    map[Proof]Observation
}

const (
	Verified          Reason = "verified"
	InvalidProof      Reason = "invalid_proof"
	ScopeMismatch     Reason = "scope_mismatch"
	SelfAttested      Reason = "self_attested"
	Untrusted         Reason = "untrusted_verifier"
	Unauthenticated   Reason = "unauthenticated"
	UnknownTime       Reason = "unknown_time"
	Future            Reason = "future"
	Expired           Reason = "expired"
	RevokedProof      Reason = "revoked"
	UnknownRevocation Reason = "unknown_revocation"
)

// CheckProof covers one required control from a compatible Check snapshot.
// Only Verified establishes coverage. No result authorizes execution.
func CheckProof(s Snapshot, pins Pins, control Control, p Proof, ctx ProofContext) Reason {
	switch s.Name {
	case Preview:
		if s.Route.Placement != Local || s.Route.Provider != "" || !slices.Contains(s.Required, Read) {
			return InvalidProof
		}
	case Deploy:
		if (s.Route.Placement != Local && s.Route.Placement != Remote) || strings.TrimSpace(s.Route.Provider) == "" || !slices.Contains(s.Required, Isolation) {
			return InvalidProof
		}
	default:
		return InvalidProof
	}
	if s.Protocol != InternalV1 ||
		(control != Isolation && control != Read) || !slices.Contains(s.Required, control) ||
		!slices.Contains(s.Advertised, control) || p.Issued < 0 || p.Expires <= p.Issued {
		return InvalidProof
	}
	for _, id := range []string{s.Workspace, s.Route.Worker, s.Route.Scope, pins.Platform, pins.Image, pins.Observer, pins.Policy, p.Verifier} {
		if strings.TrimSpace(id) == "" {
			return InvalidProof
		}
	}
	if p.Route != s.Route || p.Workload != s.Name || p.Workspace != s.Workspace ||
		p.Adapter != s.Protocol || p.Pins != pins || p.Control != control {
		return ScopeMismatch
	}
	if p.Verifier == s.Route.Worker {
		return SelfAttested
	}
	if p.Verifier != ctx.TrustedVerifier {
		return Untrusted
	}
	observation := ctx.Observations[p]
	if !observation.Authentic {
		return Unauthenticated
	}
	if observation.Status == Revoked {
		return RevokedProof
	}
	if !ctx.TimeKnown || ctx.Now < 0 {
		return UnknownTime
	}
	if ctx.Now < p.Issued {
		return Future
	}
	if ctx.Now >= p.Expires {
		return Expired
	}
	if observation.Status != Current || observation.CheckedAt != ctx.Now {
		return UnknownRevocation
	}
	return Verified
}
