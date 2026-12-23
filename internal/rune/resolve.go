package rune

import (
	"cmp"
	"path"
	"regexp"
	"slices"
	"strings"
)

// Component identifies a manifest in the complete inventory. The mapper
// supplies normalized facts and applicable restrictions for each practice.
// Include other stacks when counting projects, even those with no facts.
type Component struct {
	Repository, Manifest, Stack string
	Managers, Tests             Facts
	Declaration                 *Evidence
	UnsupportedManagerSource    string
}

type Evidence struct{ Value, Source string }

type Facts struct {
	Observed     []Evidence
	Restrictions []Restriction
	Required     bool
}

// Preference selects one manager or a set of compatible test frameworks.
// Only defaults can target **. A directory override has no stack selector.
type Preference struct {
	Repository, Directory, Stack string
	Kind                         Kind
	Scope                        Scope
	Inherited                    bool
	Source                       string
	Values                       []string
}

type Preferences struct{ Managers, Tests []Preference }

type Decision struct {
	State                     State
	Reason                    string
	Observed, Configured, Top []Choice
	Effective                 []string
	Conflict, Incomplete      bool
	UnsupportedSource         string
}

type Resolution struct{ Manager, Tests Decision }

type target struct{ repository, directory string }

var repositoryID = regexp.MustCompile("^[a-z][a-z0-9-]{0,62}(/[a-z][a-z0-9-]{0,62})?$")

func portable(s string) bool {
	return validID(s) && !strings.ContainsAny(s, "\\:") && !strings.HasPrefix(s, "/") &&
		path.Clean(s) == s && s != ".." && !strings.HasPrefix(s, "../") && !strings.ContainsAny(s, "*?[]")
}

func (p Preference) candidate(value string) Candidate {
	return Candidate{Kind: p.Kind, Scope: p.Scope, Exact: p.Directory != "**", Inherited: p.Inherited, Value: value, Source: p.Source}
}

func (p Preference) valid(manager bool) bool {
	if !repositoryID.MatchString(p.Repository) || !p.candidate("value").valid() ||
		p.Directory != "**" && !portable(p.Directory) || manager && len(p.Values) != 1 {
		return false
	}
	if p.Kind == Default {
		if !validID(p.Stack) {
			return false
		}
	} else if p.Kind != Override || p.Stack != "" {
		return false
	}
	for _, v := range p.Values {
		if !validID(v) {
			return false
		}
	}
	return true
}

// Resolve returns one result per input, in inventory order. No partial
// results survive malformed inputs. Keep the original pinned inputs for D.
func Resolve(components []Component, prefs Preferences) ([]Resolution, error) {
	for _, p := range prefs.Managers {
		if !p.valid(true) {
			return nil, ErrProfile
		}
	}
	for _, p := range prefs.Tests {
		if !p.valid(false) {
			return nil, ErrProfile
		}
	}
	counts := map[target]int{}
	seen := map[[3]string]bool{}
	for _, c := range components {
		if !repositoryID.MatchString(c.Repository) || !portable(c.Manifest) || c.Manifest == "." || (c.Stack != "node" && c.Stack != "dotnet" && c.Stack != "go") ||
			c.UnsupportedManagerSource != "" && (!validID(c.UnsupportedManagerSource) || c.Declaration != nil) {
			return nil, ErrProfile
		}
		key := [3]string{c.Repository, c.Stack, c.Manifest}
		if seen[key] {
			return nil, ErrProfile
		}
		seen[key] = true
		counts[target{c.Repository, path.Dir(c.Manifest)}]++
	}
	out := make([]Resolution, len(components))
	for i, c := range components {
		t := target{c.Repository, path.Dir(c.Manifest)}
		r := resolver{target: t, stack: c.Stack, shared: counts[t] > 1}
		manager, err := r.decide(c.Managers, prefs.Managers, true, c.Declaration, c.UnsupportedManagerSource)
		if err != nil {
			return nil, err
		}
		tests, err := r.decide(c.Tests, prefs.Tests, false, nil, "")
		if err != nil {
			return nil, err
		}
		out[i] = Resolution{Manager: manager, Tests: tests}
	}
	return out, nil
}

type resolver struct {
	target
	stack  string
	shared bool
}

func (r resolver) decide(f Facts, prefs []Preference, manager bool, declared *Evidence, unsupported string) (Decision, error) {
	var observed, configured []Candidate
	for _, e := range f.Observed {
		observed = append(observed, Candidate{Kind: Observation, Value: e.Value, Source: e.Source})
	}
	if declared != nil {
		observed = append(observed, Candidate{Kind: Observation, Value: declared.Value, Source: declared.Source})
	}
	var best Candidate
	var selected []string
	tie := false
	for _, p := range prefs {
		if p.Repository != r.repository || p.Directory != "**" && p.Directory != r.directory ||
			p.Stack != "" && p.Stack != r.stack || len(p.Values) == 0 {
			continue
		}
		for _, v := range p.Values {
			configured = append(configured, p.candidate(v))
		}
		// Compare whole test sets, not their individual members. Equal
		// preferences coalesce even when their lists have different order.
		c := p.candidate(p.Values[0])
		values := slices.Clone(p.Values)
		slices.Sort(values)
		values = slices.Compact(values)
		switch compareRank(c, best) {
		case 1:
			best, selected, tie = c, values, false
		case 0:
			tie = tie || !slices.Equal(selected, values)
		}
	}
	override := best.Kind == Override
	// An unsupported declaration suppresses defaults. Keep them in
	// Configured but still apply policy to actual observations.
	candidates := observed
	if override || unsupported == "" {
		candidates = slices.Concat(observed, configured)
	}
	ranked, err := Rank(f.Restrictions, candidates)
	if err != nil {
		return Decision{}, err
	}
	d := Decision{Observed: choices(observed), Configured: choices(configured), Top: ranked.Top, UnsupportedSource: unsupported}
	competing := tie && (override || len(observed) == 0)
	d.Conflict = manager && len(d.Observed) > 1 || competing
	switch {
	case ranked.State == Blocked:
		d.State, d.Reason = Blocked, "blocked"
	case !override && unsupported != "":
		d.State, d.Reason = Unknown, "unsupported"
		d.Top = nil
	case override && r.shared || competing || manager && ranked.State == Ambiguous:
		d.State, d.Reason = Ambiguous, "ambiguous"
	case ranked.State == Unknown:
		d.State, d.Reason = Unknown, "unknown"
	default:
		d.State = Resolved
		for _, v := range ranked.Top {
			d.Effective = append(d.Effective, v.Value)
		}
		switch {
		case override:
			d.Reason = "override"
		case declared != nil:
			d.Reason = "declared"
		case len(observed) > 0:
			d.Reason = "observed"
		default:
			d.Reason = "default"
		}
	}
	d.Incomplete = f.Required && d.State != Resolved
	return d, nil
}

func choices(candidates []Candidate) []Choice {
	slices.SortFunc(candidates, func(a, b Candidate) int {
		return cmp.Or(cmp.Compare(a.Value, b.Value), cmp.Compare(a.Source, b.Source))
	})
	var out []Choice
	for _, c := range candidates {
		if len(out) == 0 || out[len(out)-1].Value != c.Value {
			out = append(out, Choice{Value: c.Value})
		}
		v := &out[len(out)-1]
		if len(v.Sources) == 0 || v.Sources[len(v.Sources)-1] != c.Source {
			v.Sources = append(v.Sources, c.Source)
		}
	}
	return out
}
