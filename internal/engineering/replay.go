package engineering

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"maps"
	"path"
	"reflect"
	"slices"

	"github.com/Thingstead/thingstead-forge/internal/rune"
)

// Preview keeps both sets of explanations. Changes is the entire Profile
// patch. A successful replay may still contain blocked or unresolved rows.
type Preview struct {
	Proposal
	After Candidates
}

// Replay reconstructs the patch from fresh inputs, never from a caller's
// precomputed changes or decisions. Reassess even an empty patch.
func Replay(index Index, policy Policy, pins ReviewPins, requests []Override) (Preview, error) {
	proposal, err := Propose(index, policy, pins, requests)
	if err != nil {
		return Preview{}, err
	}
	next, edits, err := overlay(policy, proposal.Changes)
	if err != nil {
		return Preview{}, err
	}
	after, err := Assess(index, next)
	if err != nil {
		return Preview{}, err
	}
	if !preserved(proposal.Baseline.Resolution.Traces, after.Resolution.Traces, edits) {
		return Preview{}, rune.ErrProfile
	}
	return Preview{proposal, after}, nil
}

// A nil practice retains its original rule and provenance. A non-nil
// empty test list removes the explicit choice and allows Rune's fallback.
type edit struct{ manager, tests []string }

func overlay(p Policy, changes []Override) (Policy, map[Selector]edit, error) {
	// Pin the in-memory patch itself. These pointers describe the local
	// review document, not a future serialized Profile.
	raw, err := json.Marshal(changes)
	if err != nil {
		return Policy{}, nil, err
	}
	digest := sha256.Sum256(raw)
	p.Rules = maps.Clone(p.Rules)
	if p.Rules == nil {
		p.Rules = make(map[string][]string)
	}
	p.Preferences.Managers = slices.Clone(p.Preferences.Managers)
	p.Preferences.Tests = slices.Clone(p.Preferences.Tests)
	edits := make(map[Selector]edit)
	for i, row := range changes {
		ref := fmt.Sprintf("%x#/%d/", digest, i)
		update := func(prefs *[]rune.Preference, field string, values []string) ([]string, error) {
			old, err := row.editable(*prefs)
			if err != nil || slices.Equal(normalizedTests(old), values) {
				return nil, err
			}
			source := ref + field
			if prior, ok := p.Rules[source]; ok && !slices.Equal(prior, values) {
				return nil, rune.ErrPin
			}
			p.Rules[source] = values
			next := rune.Preference{Repository: row.Repository, Directory: row.Directory, Kind: rune.Override, Scope: rune.Repository, Source: source, Values: values}
			for j, prior := range *prefs {
				if row.matches(prior) {
					(*prefs)[j] = next
					return values, nil
				}
			}
			*prefs = append(*prefs, next)
			return values, nil
		}
		manager, err := update(&p.Preferences.Managers, "Manager", []string{row.Manager})
		if err != nil {
			return Policy{}, nil, err
		}
		tests, err := update(&p.Preferences.Tests, "Tests", row.Tests)
		if err != nil {
			return Policy{}, nil, err
		}
		edits[row.Selector] = edit{manager, tests}
	}
	return p, edits, nil
}

func preserved(before, after []rune.Trace, edits map[Selector]edit) bool {
	if len(before) != len(after) {
		return false
	}
	for i, old := range before {
		now := after[i]
		e := edits[Selector{old.Repository, path.Dir(old.Manifest)}]
		if old.Repository != now.Repository || old.Stack != now.Stack || old.Manifest != now.Manifest ||
			old.ComponentDigest != now.ComponentDigest || !maps.Equal(old.Sources, now.Sources) ||
			!matchesPractice(old.Manager, now.Manager, e.manager) || !matchesPractice(old.Tests, now.Tests, e.tests) {
			return false
		}
	}
	return true
}

func matchesPractice(old, now rune.PracticeTrace, values []string) bool {
	if values == nil {
		return reflect.DeepEqual(old, now)
	}
	if !reflect.DeepEqual(old.Observed, now.Observed) || old.UnsupportedSource != now.UnsupportedSource {
		return false
	}
	return len(values) == 0 || now.Reason == "override" && slices.Equal(now.Effective, values)
}
