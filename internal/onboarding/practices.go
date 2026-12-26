package onboarding

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"maps"
	"path"
	"slices"

	"github.com/Thingstead/thingstead-forge/internal/rune"
)

// ManagerSelection is the coordinator's projection of an active replan
// request. The zero value resolves the unedited inventory.
type ManagerSelection struct{ Component, Manager string }

// ResolvePractices always starts with the complete trusted input, including
// accepted siblings. Only a direct local manager override may be replaced.
func ResolvePractices(in rune.ReviewInput, choice ManagerSelection) (rune.ReviewResult, error) {
	base, err := rune.Review(in)
	if err != nil || choice == (ManagerSelection{}) {
		return base, err
	}
	if err := applyChoice(&in, base, choice); err != nil {
		return rune.ReviewResult{}, err
	}
	return rune.Review(in)
}

func applyChoice(in *rune.ReviewInput, base rune.ReviewResult, choice ManagerSelection) error {
	index := slices.IndexFunc(base.Traces, func(t rune.Trace) bool { return t.ComponentDigest == choice.Component })
	if index < 0 {
		return rune.ErrPin
	}
	selected := base.Traces[index]
	if !slices.ContainsFunc(selected.Manager.Observed, func(c rune.Choice) bool { return c.Value == choice.Manager }) {
		return rune.ErrProfile
	}
	dir := path.Dir(selected.Manifest)
	for i, t := range base.Traces {
		if i != index && t.Repository == selected.Repository && path.Dir(t.Manifest) == dir {
			return rune.ErrProfile
		}
	}
	overlay := map[string]string{"manager": choice.Manager, "path": dir, "repository": selected.Repository}
	raw, err := json.Marshal(overlay)
	if err != nil {
		return err
	}
	ref := fmt.Sprintf("%x#/manager", sha256.Sum256(raw))
	values := []string{choice.Manager}
	in.Rules = maps.Clone(in.Rules)
	if in.Rules == nil {
		in.Rules = map[string][]string{}
	}
	if prior, ok := in.Rules[ref]; ok && !slices.Equal(prior, values) {
		return rune.ErrPin
	}
	in.Rules[ref] = values
	var next []rune.Preference
	replaced := false
	for _, p := range in.Preferences.Managers {
		if p.Repository == selected.Repository && p.Directory == dir && p.Kind == rune.Override && p.Scope == rune.Repository && !p.Inherited {
			if replaced {
				return rune.ErrProfile
			}
			replaced = true
			continue
		}
		next = append(next, p)
	}
	in.Preferences.Managers = append(next, rune.Preference{Repository: selected.Repository, Directory: dir, Kind: rune.Override, Scope: rune.Repository, Values: values, Source: ref})
	return nil
}

// PracticeDigest binds the shared rehearsal's validated portable inventory,
// resolution and bundle pin. The coordinator supplies the inventory that
// produced the Rune input. This is distinct from Rune's internal InputPin.
func PracticeDigest(inventory map[string]any, pin map[string]string, result rune.ReviewResult) (string, error) {
	if inventory == nil || pin["version"] == "" || pin["digest"] == "" || result.InputPin == "" {
		return "", rune.ErrPin
	}
	rows := []any{}
	for _, t := range result.Traces {
		for _, p := range []struct {
			name  string
			trace rune.PracticeTrace
		}{{"manager", t.Manager}, {"tests", t.Tests}} {
			d := p.trace
			if d.State == rune.Unknown {
				continue
			}
			observed, configured := []string{}, []string{}
			for _, v := range d.Observed {
				observed = append(observed, v.Value)
			}
			for _, v := range d.Configured {
				configured = append(configured, v.Value)
			}
			rows = append(rows, map[string]any{
				"component": t.ComponentDigest, "practice": p.name, "observed": observed, "configured": configured,
				"effective": append([]string{}, d.Effective...), "conflict": d.Conflict, "reason": d.Reason, "rules": append([]string{}, d.Rules...),
			})
		}
	}
	resolution := map[string]any{"version": "internal/1", "kind": "Resolution", "policyDigest": result.PolicyDigest, "decisions": rows}
	b, err := json.Marshal(map[string]any{"inventory": inventory, "resolution": resolution, "pin": pin})
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", sha256.Sum256(b)), nil
}
