package presets

import (
	"errors"
	"slices"

	"github.com/Thingstead/thingstead-forge/internal/rune"
)

// Binding is the reviewed selection supplied in memory by the caller.
// An existing workspace never inherits the currently installed pin.
type Binding struct {
	Pin Pin
	IDs []string
}

// OfflineInput contains only the relevant projection of a validated Workspace.
// Repository names and ambient settings are deliberately outside the boundary.
type OfflineInput struct {
	NewUnconfigured                                   bool
	InitialIDs                                        []string
	Accepted                                          *Binding
	PolicyRequired, PolicyVerified, ReviewersAssigned bool
	NativeEnvironment, DisableRetrospective           bool
	EnvironmentRules, RetrospectiveRules              []rune.Restriction
}

type Resolution struct {
	Preview                    Preview
	State                      string
	Missing                    []string
	Environment, Retrospective rune.Ranking
}

var ErrBinding = errors.New("inconsistent preset binding")

// ResolveOffline returns a preview only. Verified bindings and assignments
// must come from the caller, never from the selected presets.
func ResolveOffline(in OfflineInput) (Resolution, error) {
	return builtin().resolve(in)
}

func (b bundle) resolve(in OfflineInput) (Resolution, error) {
	binding := Binding{BuiltinPin(), in.InitialIDs}
	if in.NewUnconfigured {
		if in.Accepted != nil {
			return Resolution{}, ErrBinding
		}
	} else {
		if len(in.InitialIDs) > 0 {
			return Resolution{}, ErrBinding
		}
		if in.Accepted == nil {
			r := Resolution{State: "review", Missing: []string{"baseline"}}
			if in.PolicyRequired && !in.PolicyVerified {
				r.State = "blocked"
				r.Missing = append(r.Missing, "policy-binding")
			}
			return r, nil
		}
		binding = *in.Accepted
		if len(binding.IDs) == 0 {
			return Resolution{}, ErrBinding
		}
	}
	p, err := b.compose(binding.Pin, Selection{IDs: binding.IDs, NewUnconfigured: in.NewUnconfigured})
	if err != nil {
		return Resolution{}, err
	}
	r := Resolution{Preview: p, State: "resolved"}
	if slices.Contains(p.Checklist, "review-owners") && !in.ReviewersAssigned {
		r.State = "review"
		r.Missing = append(r.Missing, "review-owners")
	}
	if (in.PolicyRequired || slices.Contains(p.Checklist, "policy-binding")) && !in.PolicyVerified {
		r.State = "blocked"
		r.Missing = append(r.Missing, "policy-binding")
	}
	var environment []rune.Candidate
	if in.NativeEnvironment {
		environment = append(environment, userPreference("native", "user/environment"))
	}
	retro := []rune.Candidate{{Kind: rune.Default, Scope: rune.Factory, Value: p.Base.Retrospective, Source: p.Pin.Digest + "#/base/retrospective"}}
	if in.DisableRetrospective {
		retro = append(retro, userPreference("disabled", "user/retrospective"))
	}
	r.Environment, err = rune.Rank(in.EnvironmentRules, environment)
	if err != nil {
		return Resolution{}, err
	}
	r.Retrospective, err = rune.Rank(in.RetrospectiveRules, retro)
	if err != nil {
		return Resolution{}, err
	}
	if r.Environment.State == rune.Blocked || r.Retrospective.State == rune.Blocked {
		r.State = "blocked"
	}
	return r, nil
}

func userPreference(value, source string) rune.Candidate {
	return rune.Candidate{Kind: rune.Override, Scope: rune.Workspace, Exact: true, Value: value, Source: source}
}
