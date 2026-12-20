// Package approval models the proposed D25 identity checks in isolation.
// It neither authenticates callers nor issues a release authorization.
package approval

import "slices"

type Principal struct {
	Issuer, Subject string
}

type Scope struct {
	Host, Installation, Tenant, Repository string
}

type Role string

const (
	Human     Role = "human"
	Worker    Role = "worker"
	Verifier  Role = "verifier"
	Publisher Role = "publisher"
)

type Identity struct {
	Principal       Principal
	Role            Role
	HumanID         string
	Shared, Revoked bool
}

type Mode string

const (
	Individual   Mode = "individual"
	Organization Mode = "organization"
)

// Binding contains protected enrollment facts. Rosters use stable human IDs
// so multiple logins for one person cannot supply independent review.
type Binding struct {
	AppID                                  string // Protected synthetic publisher enrollment, empty for journal-only trials.
	Generation                             uint64
	Scope                                  Scope
	Mode                                   Mode
	OrganizationOwned, RequireOrganization bool
	OwnerID                                string
	PolicyRevision                         string
	VerifierRevision                       string
	PublisherRevision                      string
	Identities                             []Identity
	Requesters, Reviewers                  []string
	Revoked                                bool
}

const Audience = "thingstead-forge/approval/submit"

type Delegation struct {
	Scope               Scope
	From, To            Principal
	Audience            string
	IssuedAt, ExpiresAt int64
	Revoked             bool
}

// Snapshot is supplied by a trusted resolver. Bindings is the complete
// lookup result for Scope. Delegations contains only the presented chain,
// in any order. All times are Unix seconds from the same trusted clock.
type Snapshot struct {
	Scope       Scope
	Bindings    []Binding
	Now         int64
	Verified    bool
	Delegations []Delegation
	Stale       bool
}

// Request names authenticated actors. An absent approver means pending review.
type Request struct {
	Scope               Scope
	Submitter, Approver Principal
}

// Result reports eligibility only. A hold or rejection includes no identity
// or scope data. Even "approved" still needs evidence and a human decision.
type Result struct {
	Status, Reason          string
	Mode                    Mode
	Submitter, Initiator    Principal
	InitiatorID, ApproverID string
}

func validID(id string) bool {
	for i := range len(id) {
		if id[i] < '!' || id[i] > '~' {
			return false
		}
	}
	return id != ""
}

func (s Scope) valid() bool {
	return validID(s.Host) && validID(s.Installation) && validID(s.Tenant) && validID(s.Repository)
}

func (b Binding) resolve() (Mode, map[Principal]Identity) {
	if b.Revoked || (b.Mode != Individual && b.Mode != Organization) ||
		!validID(b.PolicyRevision) || !validID(b.VerifierRevision) || !validID(b.PublisherRevision) {
		return "", nil
	}
	mode := b.Mode
	if b.OrganizationOwned || b.RequireOrganization {
		mode = Organization
	}
	if mode == Individual && !validID(b.OwnerID) {
		return "", nil
	}
	actors := make(map[Principal]Identity, len(b.Identities))
	for _, id := range b.Identities {
		p := id.Principal
		if _, duplicate := actors[p]; duplicate || id.Shared || id.Revoked || !validID(p.Issuer) || !validID(p.Subject) {
			return "", nil
		}
		switch id.Role {
		case Human:
			if !validID(id.HumanID) {
				return "", nil
			}
		case Worker, Verifier, Publisher:
			if id.HumanID != "" {
				return "", nil
			}
		default:
			return "", nil
		}
		actors[p] = id
	}
	return mode, actors
}

// sponsor consumes one incoming edge per worker. A repeated worker runs
// out of edges, and a disconnected or extra edge cannot survive the walk.
func (s Snapshot) sponsor(submitter Principal, actors map[Principal]Identity) (Identity, bool) {
	links := make(map[Principal]Delegation, len(s.Delegations))
	for _, d := range s.Delegations {
		if _, duplicate := links[d.To]; duplicate || d.Scope != s.Scope || d.Audience != Audience ||
			d.Revoked || d.IssuedAt <= 0 || d.IssuedAt > s.Now || s.Now >= d.ExpiresAt {
			return Identity{}, false
		}
		links[d.To] = d
	}
	actor := actors[submitter]
	latest := s.Now
	for actor.Role == Worker {
		d, ok := links[actor.Principal]
		if !ok || d.IssuedAt > latest {
			return Identity{}, false
		}
		delete(links, actor.Principal)
		latest = d.IssuedAt
		actor = actors[d.From]
	}
	return actor, actor.Role == Human && len(links) == 0
}

// Evaluate compares only current, protected facts. Candidate metadata cannot
// select a mode, provide an alias mapping or change the delegation audience.
func Evaluate(s Snapshot, r Request) Result {
	unavailable := Result{Status: "reject", Reason: "binding_unavailable"}
	if !s.Scope.valid() || s.Scope != r.Scope || len(s.Bindings) != 1 || s.Bindings[0].Scope != s.Scope {
		return unavailable
	}
	if !s.Verified || s.Stale || s.Now <= 0 {
		return Result{Status: "hold", Reason: "snapshot_unverified"}
	}
	b := s.Bindings[0]
	mode, actors := b.resolve()
	if actors == nil {
		return unavailable
	}
	sponsor, ok := s.sponsor(r.Submitter, actors)
	if !ok || !slices.Contains(b.Requesters, sponsor.HumanID) ||
		(mode == Individual && (actors[r.Submitter].Role != Worker || sponsor.HumanID != b.OwnerID)) {
		return Result{Status: "reject", Reason: "invalid_sponsorship"}
	}

	// An organization without a second eligible human must wait, even
	// when a candidate tries to fall back to individual review.
	eligible := make(map[string]bool)
	for _, id := range b.Reviewers {
		if (mode == Individual && id == b.OwnerID) || (mode == Organization && id != sponsor.HumanID) {
			eligible[id] = true
		}
	}
	reviewer := actors[r.Approver]
	if reviewer.Role != Human || !eligible[reviewer.HumanID] {
		if r.Approver != (Principal{}) {
			for _, actor := range actors {
				if actor.Role == Human && eligible[actor.HumanID] {
					return Result{Status: "reject", Reason: "ineligible_approver"}
				}
			}
		}
		return Result{Status: "hold", Reason: "reviewer_unavailable"}
	}
	return Result{
		Status: "approved", Reason: "identity_eligible", Mode: mode,
		Submitter: r.Submitter, Initiator: sponsor.Principal,
		InitiatorID: sponsor.HumanID, ApproverID: reviewer.HumanID,
	}
}
