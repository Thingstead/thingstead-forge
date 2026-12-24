package presets

import (
	"cmp"
	"regexp"
	"slices"

	"github.com/Thingstead/thingstead-forge/internal/rune"
)

// ReviewInput contains trusted projections, never access credentials.
// Supply the same mandatory policy on every selection, including Personal.
// A nil Document selects the compiled bundle alone.
type ReviewInput struct {
	// RulePins maps the opaque source IDs of offline Rune restrictions to their reviewed documents.
	RulePins                      map[string]Pin
	Offline                       OfflineInput
	Document                      []byte
	Preferences                   Pin
	RequestRemote, RequestMetered bool
	Restrictions                  []Denial
	Availability                  Availability
	ForDeployment                 bool
}

// Availability is the coordinator's projection of the two Ravn statuses.
// Empty means no assessment. A status never conveys execution permission.
type Availability struct{ Local, Deployment string }

// Denial records a verified mandatory false value. Multiple policies can
// independently deny the same setting. No layer can remove another's veto.
type Denial struct {
	Pin             Pin
	Remote, Metered bool
}

type Reference struct {
	Pin     Pin
	Pointer string
}

type Value struct {
	Key       string
	Effective any // string, boolean or nil when Rune withholds the value
	Source    Reference
}

type Detail struct {
	Value
	Scope, Reason string
	// Mutable means policy permits a different effective value.
	Mutable          bool
	Denied, Shadowed *Value
	Mandatory        []Reference
}

type Explanation struct {
	State                        string
	Missing, Selected, Checklist []string
	Availability                 Availability
	Settings                     []Detail
}

// Compact projects exactly the same typed values and source pins.
func (e Explanation) Compact() []Value {
	out := make([]Value, len(e.Settings))
	for i, s := range e.Settings {
		out[i] = s.Value
	}
	return out
}

var (
	versionPattern = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+$`)
	digestPattern  = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

func validPin(p Pin) bool {
	return (p.Version == "internal/1" || versionPattern.MatchString(p.Version)) && digestPattern.MatchString(p.Digest)
}

func Explain(in ReviewInput) (Explanation, error) {
	if in.Document != nil {
		if err := checkDocument(in.Document, BuiltinPin()); err != nil {
			return Explanation{}, err
		}
	}
	return builtin().explain(in)
}

func (b bundle) explain(in ReviewInput) (Explanation, error) {
	for _, status := range []string{in.Availability.Local, in.Availability.Deployment} {
		switch status {
		case "", "ready", "blocked", "unknown":
		default:
			return Explanation{}, ErrBinding
		}
	}
	if (in.RequestRemote || in.RequestMetered || in.Offline.NativeEnvironment || in.Offline.DisableRetrospective) && !validPin(in.Preferences) {
		return Explanation{}, ErrPin
	}
	for _, rule := range in.Restrictions {
		if !validPin(rule.Pin) || (!rule.Remote && !rule.Metered) {
			return Explanation{}, ErrBinding
		}
	}
	r, err := b.resolve(in.Offline)
	if err != nil {
		return Explanation{}, err
	}
	p := r.Preview
	e := Explanation{State: r.State, Missing: r.Missing, Selected: p.Selected, Checklist: p.Checklist, Availability: in.Availability}
	if in.ForDeployment && in.Availability.Deployment != "ready" {
		e.State = "blocked"
	}
	if p.Pin == (Pin{}) {
		return e, nil
	}
	base := p.Base
	for _, v := range []struct {
		key   string
		value any
	}{
		{"mode", base.Mode}, {"method", base.Method}, {"engineering", base.Engineering},
		{"remote", base.Remote}, {"metered", base.Metered}, {"publication", base.Publication}, {"retrospective", base.Retrospective},
	} {
		d := Detail{Value: Value{v.key, v.value, Reference{p.Pin, "/base/" + v.key}}, Scope: "factory", Reason: "built-in", Mutable: true}
		switch v.key {
		case "remote", "metered":
			if err := d.applyPolicy(in, slices.Contains(r.Missing, "policy-binding")); err != nil {
				return Explanation{}, err
			}
			if d.Denied != nil {
				e.State = "blocked"
			}
		case "retrospective":
			if err := d.applyRanking(r.Retrospective, in.Offline.DisableRetrospective, "disabled", in, in.Offline.RetrospectiveRules); err != nil {
				return Explanation{}, err
			}
		}
		e.Settings = append(e.Settings, d)
	}
	if in.Offline.NativeEnvironment || r.Environment.State == rune.Blocked {
		d := Detail{Value: Value{Key: "environment"}, Mutable: true}
		if err := d.applyRanking(r.Environment, in.Offline.NativeEnvironment, "native", in, in.Offline.EnvironmentRules); err != nil {
			return Explanation{}, err
		}
		e.Settings = append(e.Settings, d)
	}
	return e, nil
}

func (d *Detail) prefer(pin Pin, value any, blocked bool) {
	user := Value{d.Key, value, Reference{pin, "/request/" + d.Key}}
	if blocked {
		d.Denied = &user
		return
	}
	if d.Effective != nil {
		previous := d.Value
		d.Shadowed = &previous
	}
	d.Value = user
	d.Scope, d.Reason = "user", "explicit"
}

func (d *Detail) applyRanking(rank rune.Ranking, requested bool, value string, in ReviewInput, rules []rune.Restriction) error {
	// Keep every applicable rule, but attribute a veto only to a rule
	// that excludes a top candidate. Rune has already decided the outcome.
	var vetoes []Reference
	for _, rule := range rules {
		pin := in.RulePins[rule.Source]
		if !validPin(pin) {
			return ErrPin
		}
		ref := Reference{pin, "/restriction/" + d.Key}
		d.Mandatory = append(d.Mandatory, ref)
		if rank.State == rune.Blocked && slices.ContainsFunc(rank.Top, func(choice rune.Choice) bool {
			return !slices.Contains(rule.Allowed, choice.Value)
		}) {
			vetoes = append(vetoes, ref)
		}
	}
	d.orderRules()
	blocked := rank.State == rune.Blocked
	d.Mutable = !blocked && (rank.Allowed == nil || len(rank.Allowed) > 1)
	if requested {
		d.prefer(in.Preferences, value, blocked)
	}
	if blocked {
		d.Effective = nil
		d.Scope, d.Reason = "organization", "mandatory"
		if len(vetoes) > 0 {
			d.Source = slices.MinFunc(vetoes, compareReferences)
		} else {
			// Without a candidate, an empty intersection has no individual veto.
			d.Source = Reference{}
			d.Reason = "empty-intersection"
		}
	}
	return nil
}

func compareReferences(a, b Reference) int {
	return cmp.Or(cmp.Compare(a.Pin.Digest, b.Pin.Digest), cmp.Compare(a.Pin.Version, b.Pin.Version), cmp.Compare(a.Pointer, b.Pointer))
}

func (d *Detail) orderRules() {
	slices.SortFunc(d.Mandatory, compareReferences)
	d.Mandatory = slices.Compact(d.Mandatory)
}

func (d *Detail) applyPolicy(in ReviewInput, missing bool) error {
	remote := d.Key == "remote"
	requested := remote && in.RequestRemote || !remote && in.RequestMetered
	var rules []rune.Restriction
	for _, rule := range in.Restrictions {
		if remote && !rule.Remote || !remote && !rule.Metered {
			continue
		}
		ref := Reference{rule.Pin, "/restriction/" + d.Key}
		d.Mandatory = append(d.Mandatory, ref)
		rules = append(rules, rune.Restriction{Source: ref.Pin.Digest + "#" + ref.Pointer, Allowed: []string{"false"}})
	}
	// A replayed default is also subject to the current veto. Keep
	// the bundle reference when no explicit preference supersedes it.
	if d.Effective == true && (missing || len(rules) > 0) {
		original := d.Value
		d.Denied = &original
		d.Effective = false
		// The bundle requested true. Only a verified rule below can
		// supply a source for the enforced false value.
		d.Source = Reference{}
		d.Scope = "organization"
	}
	if len(rules) > 0 {
		d.orderRules()
		d.Source = d.Mandatory[0]
		d.Scope, d.Reason, d.Mutable = "organization", "mandatory", false
	}
	if missing && len(rules) == 0 {
		d.Reason, d.Mutable = "missing-policy", false
		if requested {
			d.prefer(in.Preferences, true, true)
		}
		return nil
	}
	if !requested {
		return nil
	}
	rank, err := rune.Rank(rules, []rune.Candidate{userPreference("true", "user/"+d.Key)})
	if err != nil {
		return err
	}
	d.prefer(in.Preferences, true, rank.State == rune.Blocked)
	return nil
}
