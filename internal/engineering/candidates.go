package engineering

import "github.com/Thingstead/thingstead-forge/internal/rune"

// Policy supplies the trusted mapper's current pins and applicable rules.
// Require an entry even for unrestricted components so omissions fail closed.
type Policy struct {
	Digest      string
	Rules       map[string][]string
	Preferences rune.Preferences
	Components  map[Key]ComponentPolicy
}

type ComponentPolicy struct {
	ComponentDigest string
	Managers, Tests Requirements
}

type Requirements struct {
	Required     bool
	Restrictions []rune.Restriction
}

type Outcome string

const (
	Observed Outcome = "observed"
	Review   Outcome = "review"
	Blocked  Outcome = "blocked"
)

type Candidate struct {
	Key
	Manager, Tests           Outcome
	EmptyManagerIntersection bool
}

// Candidates preserves Rune's explanations and SF-20 projection. Each row
// corresponds to the trace at the same position, including optional unknowns.
type Candidates struct {
	Resolution rune.ReviewResult
	Rows       []Candidate
}

func classify(state rune.State) Outcome {
	switch state {
	case rune.Resolved, rune.Unknown:
		return Observed
	case rune.Ambiguous:
		return Review
	default:
		return Blocked
	}
}

// Assess consumes a fresh Partition result and evaluates the whole inventory
// without adding preferences. Keep the original index for hints and diagnostics.
func Assess(index Index, policy Policy) (Candidates, error) {
	in, err := PracticeInput(index, policy)
	if err != nil {
		return Candidates{}, err
	}
	result, err := rune.Review(in)
	if err != nil {
		return Candidates{}, err
	}
	out := Candidates{Resolution: result}
	for _, t := range result.Traces {
		row := Candidate{Key: Key{t.Repository, t.Stack, t.Manifest}, Manager: classify(t.Manager.State), Tests: classify(t.Tests.State)}
		if row.Manager == Blocked {
			// Ask Rune about restrictions alone to distinguish an impossible
			// policy from a veto of a particular observation or preference.
			rank, err := rune.Rank(policy.Components[row.Key].Managers.Restrictions, nil)
			if err != nil {
				return Candidates{}, err
			}
			row.EmptyManagerIntersection = rank.State == rune.Blocked
		}
		out.Rows = append(out.Rows, row)
	}
	return out, nil
}

func (e Evidence) item(p ComponentPolicy) rune.Item {
	it := rune.Item{
		Component: rune.Component{
			Repository: e.Repository, Stack: e.Stack, Manifest: e.Manifest,
			Managers: rune.Facts{Required: p.Managers.Required, Restrictions: p.Managers.Restrictions},
			Tests:    rune.Facts{Required: p.Tests.Required, Restrictions: p.Tests.Restrictions},
		},
		ComponentDigest: p.ComponentDigest,
		Sources:         map[string]string{e.Manifest: e.Digest},
	}
	if e.UnsupportedManager {
		it.UnsupportedManagerSource = e.Manifest
	}
	for _, o := range e.Observations {
		fact := rune.Evidence{Value: o.Value, Source: o.Source.Path}
		switch o.Practice {
		case "manager":
			if e.Stack == "node" && fact.Source == e.Manifest {
				it.Declaration = &fact
			} else {
				it.Managers.Observed = append(it.Managers.Observed, fact)
			}
		case "test":
			it.Tests.Observed = append(it.Tests.Observed, fact)
		default:
			continue // Go versions remain separate in the index.
		}
		it.Sources[fact.Source] = o.Source.Digest
	}
	return it
}

// PracticeInput maps a complete index for both assessment and scoped replanning.
func PracticeInput(index Index, policy Policy) (rune.ReviewInput, error) {
	if !index.Valid || len(index.Components) != len(policy.Components) {
		return rune.ReviewInput{}, rune.ErrIncomplete
	}
	in := rune.ReviewInput{PolicyDigest: policy.Digest, Rules: policy.Rules, Preferences: policy.Preferences}
	for _, e := range index.Components {
		p, ok := policy.Components[e.Key]
		if !ok {
			return rune.ReviewInput{}, rune.ErrIncomplete
		}
		in.Inventory = append(in.Inventory, e.item(p))
	}
	return in, nil
}
