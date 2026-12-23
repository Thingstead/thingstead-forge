package rune

import (
	"cmp"
	"maps"
	"slices"
)

type Scope uint8

const (
	Factory Scope = iota + 1
	Organization
	Workspace
	Blueprint
	Repository
	Initiative
)

type Kind uint8

const (
	Default Kind = iota + 1
	Observation
	Override
)

// Candidate is one applicable scalar preference or observed value.
// Source identifies the pinned rule or inventory evidence. The caller
// matches components before ranking. Observations have no policy scope.
type Candidate struct {
	Kind             Kind
	Scope            Scope
	Exact, Inherited bool
	Value, Source    string
}

// Each supplied restriction is mandatory, including an empty list.
// Omit the restriction altogether when the policy imposes no limit.
type Restriction struct {
	Source  string
	Allowed []string
}

type State string

const (
	Unknown   State = "unknown"
	Blocked   State = "blocked"
	Resolved  State = "resolved"
	Ambiguous State = "ambiguous"
)

type Choice struct {
	Value   string
	Sources []string
}

type Ranking struct {
	State     State
	Effective string
	Allowed   []string // nil means unrestricted
	Top       []Choice // equally ranked choices, including any vetoed by policy
}

// Rank resolves one scalar practice without changing the caller's facts.
// Keep the original candidates and rules alongside the ranking for later
// provenance. A veto of any top choice blocks the entire tie. Keep all
// top sources for review and never promote a lower-ranked alternative.
func Rank(rules []Restriction, candidates []Candidate) (Ranking, error) {
	var allowed map[string]bool
	for _, rule := range rules {
		if !validID(rule.Source) {
			return Ranking{}, ErrProfile
		}
		next := make(map[string]bool)
		for _, value := range rule.Allowed {
			if !validID(value) {
				return Ranking{}, ErrProfile
			}
			if allowed == nil || allowed[value] {
				next[value] = true
			}
		}
		allowed = next
	}
	result := Ranking{State: Unknown}
	if allowed != nil {
		result.Allowed = slices.Sorted(maps.Keys(allowed))
		if len(allowed) == 0 {
			result.Allowed = []string{}
			result.State = Blocked
		}
	}
	top := make(map[string][]string)
	var best Candidate
	for _, c := range candidates {
		if !c.valid() {
			return Ranking{}, ErrProfile
		}
		switch compareRank(c, best) {
		case -1:
			continue
		case 1:
			clear(top)
			best = c
		}
		top[c.Value] = append(top[c.Value], c.Source)
	}
	for _, value := range slices.Sorted(maps.Keys(top)) {
		sources := top[value]
		slices.Sort(sources)
		result.Top = append(result.Top, Choice{Value: value, Sources: slices.Compact(sources)})
		if allowed != nil && !allowed[value] {
			result.State = Blocked
		}
	}
	if result.State == Blocked || len(result.Top) == 0 {
		return result, nil
	}
	if len(result.Top) == 1 {
		result.State = Resolved
		result.Effective = result.Top[0].Value
	} else {
		result.State = Ambiguous
	}
	return result, nil
}

func (c Candidate) valid() bool {
	if !validID(c.Source) || !validID(c.Value) {
		return false
	}
	if c.Kind == Observation {
		return c.Scope == 0 && !c.Inherited && !c.Exact
	}
	return c.Scope >= Factory && c.Scope <= Initiative && (c.Kind == Default || c.Kind == Override && c.Exact)
}

// Compare only semantic precedence. A source ID never breaks a tie.
func compareRank(a, b Candidate) int {
	if order := cmp.Compare(a.Kind, b.Kind); order != 0 {
		return order
	}
	if order := cmp.Compare(a.Scope, b.Scope); order != 0 {
		return order
	}
	if a.Exact != b.Exact {
		if a.Exact {
			return 1
		}
		return -1
	}
	if a.Inherited != b.Inherited {
		if a.Inherited {
			return -1
		}
		return 1
	}
	return 0
}
