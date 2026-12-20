package conventions

import (
	"fmt"
	"slices"
	"strings"
)

type Rule struct {
	ProfileSHA256 string   `json:"profileSha256"`
	Pointer       string   `json:"pointer"`
	Role          string   `json:"role"`
	Values        []string `json:"values"`
}

type Practice struct {
	Observed   []string `json:"observed"`
	Configured []Rule   `json:"configured"`
	Effective  []string `json:"effective"`
	Resolution string   `json:"resolution"`
	Conflict   bool     `json:"conflict"`
}

// Facts contains observations for exactly one component. Shared is true
// when an override for the directory would address more than one project.
type Facts struct {
	Repository, Directory, Stack string
	Managers, Tests              []string
	DeclaredManager              string
	UnsupportedManager, Shared   bool
}

func unique(in []string) []string {
	out := append([]string{}, in...)
	slices.Sort(out)
	return slices.Compact(out)
}

type selection struct {
	Practice
	allowed   map[string]bool
	overrides [][]string
	defaults  []string
	exact     bool
}

func newSelection(observed []string) selection {
	return selection{Practice: Practice{Observed: unique(observed), Configured: []Rule{}, Effective: []string{}}}
}

func (s *selection) add(digest, pointer, role string, values []string) {
	v := unique(values)
	s.Configured = append(s.Configured, Rule{digest, pointer, role, v})
	switch role {
	case "allow":
		// nil means no constraint. An explicitly empty set prohibits selection.
		intersection := map[string]bool{}
		for _, value := range v {
			if s.allowed == nil || s.allowed[value] {
				intersection[value] = true
			}
		}
		s.allowed = intersection
	case "override":
		s.overrides = append(s.overrides, v)
	}
}

// Resolve leaves the supplied facts and profile untouched. Constraints
// accumulate across scopes, while only the closest defaults compete.
func (p Profile) Resolve(f Facts) (Practice, Practice) {
	manager, tests := newSelection(f.Managers), newSelection(f.Tests)
	manager.Conflict = len(manager.Observed) > 1
	for i, r := range p.practices {
		if r.stack != f.Stack || r.path != "**" && r.path != f.Directory {
			continue
		}
		base := fmt.Sprintf("/spec/practices/%d/", i)
		manager.add(p.digest, base+"allowedManagers", "allow", r.managers)
		manager.add(p.digest, base+"defaultManager", "default", []string{r.fallback})
		tests.add(p.digest, base+"testFrameworks", "allow", r.tests)
		if r.path != "**" && !manager.exact {
			manager.exact = true
			manager.defaults = nil
		}
		if !manager.exact || r.path != "**" {
			manager.defaults = append(manager.defaults, r.fallback)
		}
	}
	for i, o := range p.overrides {
		if o.repository != f.Repository || o.path != f.Directory {
			continue
		}
		base := fmt.Sprintf("/spec/overrides/%d/", i)
		manager.add(p.digest, base+"manager", "override", []string{o.manager})
		if len(o.tests) > 0 {
			tests.add(p.digest, base+"tests", "override", o.tests)
		}
	}
	return manager.choose(f.Shared, f.UnsupportedManager, f.DeclaredManager != ""), tests.choose(f.Shared, false, false)
}

func (s *selection) choose(shared, unsupported, declared bool) Practice {
	slices.SortFunc(s.Configured, func(a, b Rule) int { return strings.Compare(a.Pointer, b.Pointer) })
	if s.allowed != nil && len(s.allowed) == 0 {
		s.Resolution = "blocked"
		return s.Practice
	}
	var candidate []string
	switch {
	case len(s.overrides) > 0:
		candidate = s.overrides[0]
		ambiguous := shared
		for _, other := range s.overrides[1:] {
			if !slices.Equal(candidate, other) {
				s.Conflict = true
				ambiguous = true
			}
		}
		if ambiguous {
			s.Resolution = "ambiguous"
			return s.Practice
		}
		s.Resolution = "override"
	case s.Conflict:
		s.Resolution = "ambiguous"
	case unsupported:
		s.Resolution = "unsupported"
	case len(s.Observed) > 0:
		candidate = s.Observed
		s.Resolution = "observed"
		if declared {
			s.Resolution = "declared"
		}
	case len(s.defaults) > 0:
		candidate = unique(s.defaults)
		if len(candidate) > 1 {
			s.Conflict = true
			s.Resolution = "ambiguous"
			return s.Practice
		}
		s.Resolution = "default"
	default:
		s.Resolution = "unknown"
	}
	for _, v := range candidate {
		if s.allowed != nil && !s.allowed[v] {
			s.Resolution = "blocked"
			return s.Practice
		}
	}
	s.Effective = append(s.Effective, candidate...)
	return s.Practice
}
