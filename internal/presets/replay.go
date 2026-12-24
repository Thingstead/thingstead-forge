package presets

import "encoding/json"

// Proposal supplies one explicitly selected local document. There is no
// "latest" lookup. Accept requests a preview of a pending baseline change.
type Proposal struct {
	Pin      Pin
	Document []byte
	Decision string // preview, decline or accept
}

type Comparison struct {
	Key                    string
	Inherited              bool // the base changed, even if masked by an override
	Old, Edited, Candidate *Detail
}

type Replay struct {
	State                  string
	Retained, Pending      *Binding
	Old, Edited, Candidate Explanation
	Changes                []Comparison
	Missing                string
}

// ReplayUpgrade requires the accepted bytes even for the compiled version.
// Old omits local edits. Edited and Candidate carry the same explicit
// preferences. All three use the caller's current mandatory constraints.
func ReplayUpgrade(in ReviewInput, proposal *Proposal) (Replay, error) {
	accepted := in.Offline.Accepted
	if accepted == nil || in.Offline.NewUnconfigured || len(in.Offline.InitialIDs) != 0 || len(accepted.IDs) == 0 {
		return Replay{}, ErrBinding
	}
	if proposal != nil {
		switch proposal.Decision {
		case "preview", "accept", "decline":
		default:
			return Replay{}, ErrBinding
		}
	}
	if in.Document == nil {
		return Replay{State: "blocked", Missing: "accepted-bundle"}, nil
	}
	prior, err := decodeBundle(in.Document, accepted.Pin)
	if err != nil {
		return Replay{}, err
	}
	edited, err := prior.explain(in)
	if err != nil {
		return Replay{}, err
	}
	original := in
	original.RequestRemote, original.RequestMetered = false, false
	original.Offline.NativeEnvironment, original.Offline.DisableRetrospective = false, false
	old, err := prior.explain(original)
	if err != nil {
		return Replay{}, err
	}
	result := Replay{State: edited.State, Retained: &Binding{accepted.Pin, append([]string(nil), edited.Selected...)}, Old: old, Edited: edited}
	if proposal == nil || proposal.Decision == "decline" {
		return result, nil
	}
	if proposal.Document == nil {
		result.State = "blocked"
		result.Missing = "candidate-bundle"
		return result, nil
	}
	next, err := decodeBundle(proposal.Document, proposal.Pin)
	if err != nil {
		return Replay{}, err
	}
	in.Offline.Accepted = &Binding{proposal.Pin, accepted.IDs}
	candidate, err := next.explain(in)
	if err != nil {
		return Replay{}, err
	}
	result.Candidate = candidate
	// The closed schema has a fixed order with an optional environment
	// appended last. Only local edits can add a row to the original.
	for i := range edited.Settings {
		a, b := &edited.Settings[i], &candidate.Settings[i]
		var before *Detail
		if i < len(old.Settings) {
			before = &old.Settings[i]
		}
		inherited := a.Key == "retrospective" && prior.base.Retrospective != next.base.Retrospective ||
			a.Key == "remote" && prior.base.Remote != next.base.Remote ||
			a.Key == "metered" && prior.base.Metered != next.base.Metered
		if inherited || before == nil || before.Value != a.Value || !sameDenied(before.Denied, a.Denied) || a.Effective != b.Effective {
			result.Changes = append(result.Changes, Comparison{a.Key, inherited, before, a, b})
		}
	}
	if edited.State == "blocked" || candidate.State == "blocked" {
		result.State = "blocked"
		return result, nil
	}
	result.State = "review"
	if proposal.Decision == "accept" && edited.State == "resolved" && candidate.State == "resolved" {
		result.Pending = &Binding{proposal.Pin, append([]string(nil), candidate.Selected...)}
	}
	return result, nil
}

func sameDenied(a, b *Value) bool {
	return a == b || a != nil && b != nil && *a == *b
}

// Reconstruct only supported fields and require a second exact pin match.
// This rejects unknown or missing fields, changed layers and type coercion.
func decodeBundle(raw []byte, pin Pin) (bundle, error) {
	if !versionPattern.MatchString(pin.Version) || !validPin(pin) {
		return bundle{}, ErrPin
	}
	if err := checkDocument(raw, pin); err != nil {
		return bundle{}, err
	}
	var doc struct{ Base Base }
	if json.Unmarshal(raw, &doc) != nil {
		return bundle{}, ErrDocument
	}
	b := builtin()
	b.version = pin.Version
	b.base.Remote, b.base.Metered = doc.Base.Remote, doc.Base.Metered
	switch doc.Base.Retrospective {
	case "advisory", "disabled":
		b.base.Retrospective = doc.Base.Retrospective
	default:
		return bundle{}, ErrDocument
	}
	if actual, err := b.pin(); err != nil || actual != pin {
		return bundle{}, ErrPin
	}
	return b, nil
}
