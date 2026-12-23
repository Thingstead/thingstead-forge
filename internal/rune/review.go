package rune

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"
)

// Item pairs a component with its inventory identity and raw evidence pins.
// Empty digests are presence markers. Evidence.Source uses relative paths.
type Item struct {
	Component
	ComponentDigest string
	Sources         map[string]string
}

// ReviewInput comes from the trusted mapper. Rules indexes reviewed values
// by document digest plus JSON pointer. No pointers are fetched here.
type ReviewInput struct {
	Inventory    []Item
	Preferences  Preferences
	PolicyDigest string
	Rules        map[string][]string
}

type PracticeTrace struct {
	Decision
	Rules, DeniedBy, Shadowed []string
}

type Trace struct {
	Repository, Stack, Manifest, ComponentDigest string
	Sources                                      map[string]string
	Manager, Tests                               PracticeTrace
}

// PlanManager contains just the SF-20 decision fields. Nil denotes null.
type PlanManager struct {
	Repository, ComponentDigest string
	Observed                    []string
	Configured, Effective       *string
	Reason                      string
}

type ReviewResult struct {
	InputPin, PolicyDigest string
	Traces                 []Trace
	Managers               []PlanManager
	Exit                   int
}

var (
	sourcePath    = regexp.MustCompile(`^[A-Za-z0-9_-][A-Za-z0-9._-]*(/[A-Za-z0-9_-][A-Za-z0-9._-]*)*$`)
	pinPattern    = regexp.MustCompile("^[a-f0-9]{64}$")
	rulePattern   = regexp.MustCompile(`^[a-f0-9]{64}#(/([a-zA-Z0-9_.-]|~[01])+)+$`)
	practiceToken = regexp.MustCompile(`^[a-z][a-z0-9._+-]{0,63}$`)
	ErrIncomplete = errors.New("incomplete practice evidence")
)

// digest only accepts internal scalar tuples and maps with string keys.
// Arrays preserve sequence order. The caller normalizes set-valued fields.
func digest(value any) string {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(value); err != nil {
		panic(err)
	}
	return fmt.Sprintf("%x", sha256.Sum256(bytes.TrimSuffix(b.Bytes(), []byte{'\n'})))
}

func set(values []string) []string {
	out := slices.Clone(values)
	slices.Sort(out)
	return slices.Compact(out)
}

func (in ReviewInput) hasRule(ref string, values []string) bool {
	v, ok := in.Rules[ref]
	return ok && rulePattern.MatchString(ref) && slices.Equal(set(v), set(values))
}

func validateItem(it Item) bool {
	if digest([]string{it.Repository, it.Stack, it.Manifest}) != it.ComponentDigest || !pinPattern.MatchString(it.Sources[it.Manifest]) {
		return false
	}
	for p, h := range it.Sources {
		if !sourcePath.MatchString(p) || path.Dir(p) != path.Dir(it.Manifest) || (h != "" && !pinPattern.MatchString(h)) {
			return false
		}
	}
	if it.Declaration != nil && it.Declaration.Source != it.Manifest || it.UnsupportedManagerSource != "" && it.UnsupportedManagerSource != it.Manifest {
		return false
	}
	for _, f := range []Facts{it.Managers, it.Tests} {
		for _, e := range f.Observed {
			if _, ok := it.Sources[e.Source]; !ok {
				return false
			}
		}
	}
	return true
}

func supportedManager(stack, value string) bool {
	switch stack {
	case "node":
		return value == "npm" || value == "pnpm" || value == "bun" || value == "yarn"
	case "dotnet":
		return value == "nuget"
	}
	return false
}

func tracePractice(d Decision, f Facts) PracticeTrace {
	t := PracticeTrace{Decision: d}
	for _, rule := range f.Restrictions {
		t.Rules = append(t.Rules, rule.Source)
		if d.State == Blocked {
			if len(d.Top) == 0 {
				t.DeniedBy = append(t.DeniedBy, rule.Source)
			}
			for _, c := range d.Top {
				if !slices.Contains(rule.Allowed, c.Value) {
					t.DeniedBy = append(t.DeniedBy, rule.Source)
				}
			}
		}
	}
	for _, choices := range [][]Choice{d.Configured, d.Observed} {
		for _, c := range choices {
			for _, s := range c.Sources {
				if rulePattern.MatchString(s) {
					t.Rules = append(t.Rules, s)
				}
				if !slices.ContainsFunc(d.Top, func(top Choice) bool { return top.Value == c.Value && slices.Contains(top.Sources, s) }) {
					t.Shadowed = append(t.Shadowed, s)
				}
			}
		}
	}
	t.Rules = set(t.Rules)
	t.DeniedBy = set(t.DeniedBy)
	t.Shadowed = set(t.Shadowed)
	return t
}

// Review resolves and projects in one pass. No caller-supplied decision or
// stale component reference can be substituted between the two steps.
func Review(in ReviewInput) (ReviewResult, error) {
	if !pinPattern.MatchString(in.PolicyDigest) || len(in.Inventory) == 0 {
		return ReviewResult{}, ErrPin
	}
	items := slices.Clone(in.Inventory)
	slices.SortFunc(items, func(a, b Item) int {
		return cmp.Or(cmp.Compare(a.Repository, b.Repository), cmp.Compare(a.Stack, b.Stack), cmp.Compare(a.Manifest, b.Manifest))
	})
	components := make([]Component, len(items))
	var inputs []any
	for i, it := range items {
		if !validateItem(it) {
			return ReviewResult{}, ErrPin
		}
		components[i] = it.Component
		for _, f := range []Facts{it.Managers, it.Tests} {
			for _, r := range f.Restrictions {
				if !in.hasRule(r.Source, r.Allowed) {
					return ReviewResult{}, ErrPin
				}
			}
		}
	}
	for _, prefs := range [][]Preference{in.Preferences.Managers, in.Preferences.Tests} {
		var keys []string
		for _, p := range prefs {
			if !in.hasRule(p.Source, p.Values) {
				return ReviewResult{}, ErrPin
			}
			keys = append(keys, digest([]any{p.Repository, p.Directory, p.Stack, p.Kind, p.Scope, p.Inherited, p.Source, set(p.Values)}))
		}
		inputs = append(inputs, set(keys))
	}
	decisions, err := Resolve(components, in.Preferences)
	if err != nil {
		return ReviewResult{}, err
	}
	out := ReviewResult{PolicyDigest: in.PolicyDigest}
	for i, it := range items {
		pair := decisions[i]
		t := Trace{Repository: it.Repository, Stack: it.Stack, Manifest: it.Manifest, ComponentDigest: it.ComponentDigest, Sources: maps.Clone(it.Sources),
			Manager: tracePractice(pair.Manager, it.Managers), Tests: tracePractice(pair.Tests, it.Tests)}
		out.Traces = append(out.Traces, t)
		inputs = append(inputs, it.ComponentDigest, it.Sources, it.UnsupportedManagerSource, it.Managers.Required, it.Tests.Required)
		for _, p := range []PracticeTrace{t.Manager, t.Tests} {
			inputs = append(inputs, p.State, p.Reason, p.Effective, p.Conflict, p.Incomplete, p.Rules)
			for _, group := range [][]Choice{p.Observed, p.Configured, p.Top} {
				var list []any
				for _, c := range group {
					if !practiceToken.MatchString(c.Value) {
						return ReviewResult{}, ErrProfile
					}
					list = append(list, []any{c.Value, c.Sources})
				}
				inputs = append(inputs, list)
			}
		}
	}
	out.InputPin = digest(inputs)
	for _, t := range out.Traces {
		if t.Tests.Incomplete || t.Tests.State == Blocked || t.Tests.State == Ambiguous || t.Manager.State == Unknown && t.Manager.Incomplete {
			return ReviewResult{}, ErrIncomplete
		}
		if t.Manager.State == Unknown {
			continue
		}
		m := PlanManager{Repository: t.Repository, ComponentDigest: t.ComponentDigest, Reason: t.Manager.Reason, Observed: []string{}}
		for _, c := range t.Manager.Observed {
			if !supportedManager(t.Stack, c.Value) {
				return ReviewResult{}, ErrProfile
			}
			m.Observed = append(m.Observed, c.Value)
		}
		switch t.Manager.State {
		case Blocked:
			m.Reason = "restricted"
			out.Exit = 5
		case Ambiguous:
			m.Reason = "conflict"
			out.Exit = 5
		case Resolved:
			effective := t.Manager.Effective[0]
			if !supportedManager(t.Stack, effective) {
				return ReviewResult{}, ErrProfile
			}
			m.Effective = &effective
			if m.Reason == "declared" {
				m.Reason = "observed"
			}
			if m.Reason == "override" || m.Reason == "default" {
				configured := effective
				m.Configured = &configured
			}
		}
		out.Managers = append(out.Managers, m)
	}
	slices.SortFunc(out.Managers, func(a, b PlanManager) int {
		return cmp.Or(cmp.Compare(a.Repository, b.Repository), strings.Compare(a.ComponentDigest, b.ComponentDigest))
	})
	return out, nil
}
