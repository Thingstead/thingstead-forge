package engineering

import (
	"cmp"
	"path"
	"slices"

	"github.com/Thingstead/thingstead-forge/internal/rune"
)

const Proposed Outcome = "proposed"

type Selector struct{ Repository, Directory string }

// Override describes one Profile row. For a review request, omitted Tests
// preserve existing selections, an explicit empty slice clears them, and
// omitting both fields defers the choice.
type Override struct {
	Selector
	Manager string
	Tests   []string
}

type Finding struct {
	Request Override
	Outcome Outcome
	Reason  string
}

// Proposal is a provisional patch. Only Changes upsert Profile rows.
// Baseline retains the original explanations for every practice.
type Proposal struct {
	Baseline Candidates
	Findings []Finding
	Changes  []Override
}

// ReviewPins captures both values from the reviewed baseline.
type ReviewPins struct{ InputPin, PolicyDigest string }

func (c Candidates) Pins() ReviewPins {
	return ReviewPins{c.Resolution.InputPin, c.Resolution.PolicyDigest}
}

// Propose binds the entire batch to the reviewed Rune input. The trusted
// mapper supplies editable Profile rows as direct repository overrides.
// Other scopes and inherited preferences never become editable rows.
func Propose(index Index, policy Policy, pins ReviewPins, requests []Override) (Proposal, error) {
	base, err := Assess(index, policy)
	if err != nil {
		return Proposal{}, err
	}
	if base.Pins() != pins {
		return Proposal{}, rune.ErrPin
	}
	targets := map[Selector][]Evidence{}
	for _, e := range index.Components {
		s := Selector{e.Repository, path.Dir(e.Manifest)}
		targets[s] = append(targets[s], e)
	}
	ordered := slices.Clone(requests)
	slices.SortFunc(ordered, func(a, b Override) int {
		return cmp.Or(cmp.Compare(a.Repository, b.Repository), cmp.Compare(a.Directory, b.Directory))
	})
	out := Proposal{Baseline: base}
	for i, r := range ordered {
		matches := targets[r.Selector]
		if !r.validNames() || len(matches) == 0 || i > 0 && ordered[i-1].Selector == r.Selector {
			return Proposal{}, rune.ErrProfile
		}
		r.Tests = normalizedTests(r.Tests)
		f := Finding{Request: r, Outcome: Review}
		switch {
		case len(matches) > 1:
			f.Reason = "ambiguous_selector"
		case r.Manager == "" && r.Tests == nil:
			f.Reason = "deferred"
		default:
			change, err := f.evaluate(matches[0], policy)
			if err != nil {
				return Proposal{}, err
			}
			if f.Outcome == Proposed {
				out.Changes = append(out.Changes, change)
			}
		}
		out.Findings = append(out.Findings, f)
	}
	return out, nil
}

// Pending requests also appear in findings. Reject unsafe values before
// returning even a deferred or ambiguous result.
func (r Override) validNames() bool {
	if r.Manager != "" && (len(r.Manager) > 64 || !code.MatchString(r.Manager)) {
		return false
	}
	for _, test := range r.Tests {
		if len(test) > 64 || !code.MatchString(test) {
			return false
		}
	}
	return true
}

func normalizedTests(tests []string) []string {
	values := slices.Clone(tests)
	slices.Sort(values)
	return slices.Compact(values)
}

func (s Selector) matches(p rune.Preference) bool {
	return p.Repository == s.Repository && p.Directory == s.Directory && p.Scope == rune.Repository && p.Kind == rune.Override && !p.Inherited
}

func (s Selector) editable(prefs []rune.Preference) ([]string, error) {
	var values []string
	for _, p := range prefs {
		if s.matches(p) {
			if values != nil {
				return nil, rune.ErrProfile
			}
			values = append([]string{}, p.Values...)
		}
	}
	return values, nil
}

func (f *Finding) evaluate(e Evidence, policy Policy) (Override, error) {
	r := f.Request
	managers, err := r.editable(policy.Preferences.Managers)
	if err != nil {
		return Override{}, err
	}
	tests, err := r.editable(policy.Preferences.Tests)
	if err != nil {
		return Override{}, err
	}
	next := Override{Selector: r.Selector, Manager: r.Manager, Tests: append([]string{}, tests...)}
	if next.Manager == "" {
		if len(managers) == 0 {
			f.Reason = "manager_required"
			return Override{}, nil
		}
		next.Manager = managers[0]
	}
	if r.Tests != nil {
		next.Tests = slices.Clone(r.Tests)
	}
	// Validate stack vocabulary without treating the choice as evidence.
	if e.Stack == "go" {
		f.Reason = "manager_unavailable"
		return Override{}, nil
	}
	if _, ok := project(Component{Key: e.Key, Digest: e.Digest, ManifestManager: next.Manager, Tests: next.Tests}); !ok {
		return Override{}, rune.ErrProfile
	}
	p := policy.Components[e.Key]
	for _, practice := range []struct {
		rules  []rune.Restriction
		values []string
	}{
		{p.Managers.Restrictions, []string{next.Manager}},
		{p.Tests.Restrictions, next.Tests},
	} {
		for _, value := range practice.values {
			rank, err := rune.Rank(practice.rules, []rune.Candidate{{Kind: rune.Override, Scope: rune.Repository, Exact: true, Value: value, Source: "review"}})
			if err != nil {
				return Override{}, err
			}
			if rank.State == rune.Blocked {
				f.Outcome, f.Reason = Blocked, "restricted"
				return Override{}, nil
			}
		}
	}
	if len(managers) > 0 && managers[0] == next.Manager && slices.Equal(normalizedTests(tests), normalizedTests(next.Tests)) {
		f.Outcome, f.Reason = Observed, "unchanged"
		return Override{}, nil
	}
	f.Outcome, f.Reason = Proposed, "scoped_override"
	return next, nil
}
