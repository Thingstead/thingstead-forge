// Package presets composes reviewed local defaults and review checklists.
// Results describe configuration only. They confer no authority.
package presets

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
)

var (
	ErrPin       = errors.New("invalid preset bundle pin")
	ErrSelection = errors.New("unknown preset")
	ErrReview    = errors.New("preset selection requires review")
)

type Pin struct {
	Version, Digest string
}

// BuiltinPin identifies the only reviewed bundle in this build.
func BuiltinPin() Pin {
	return Pin{"0.1.0", "a99f2b6144c03043c85e065c44c1dd07c07f237c0ddbdfa8fee0b2146556b32e"}
}

type Base struct {
	Mode, Method, Engineering  string
	Remote, Metered            bool
	Publication, Retrospective string
}

type Selection struct {
	IDs             []string
	NewUnconfigured bool
}

type Preview struct {
	Pin                 Pin
	Base                Base
	Selected, Checklist []string
}

type bundle struct {
	version string
	base    Base
	layers  map[string][]string
}

func builtin() bundle {
	return bundle{
		version: "0.1.0",
		base: Base{
			Mode: "local", Method: "STEAD", Engineering: "adaptive",
			Remote: false, Metered: false, Publication: "unconfigured", Retrospective: "advisory",
		},
		layers: map[string][]string{
			"Personal":     {},
			"Open Source":  {"contributor-checks", "disclosure-review", "release-review"},
			"Team":         {"shared-practices", "review-owners"},
			"Organization": {"policy-binding", "worker-proof", "approval-gates"},
		},
	}
}

// The fixture hashes only the bundle. Marshal sorts map keys and preserves
// checklist order. All strings in this closed vocabulary are plain ASCII.
func (b bundle) pin() (Pin, error) {
	data, err := json.Marshal(map[string]any{
		"version": b.version, "layers": b.layers,
		"base": map[string]any{
			"mode": b.base.Mode, "method": b.base.Method, "engineering": b.base.Engineering,
			"remote": b.base.Remote, "metered": b.base.Metered,
			"publication": b.base.Publication, "retrospective": b.base.Retrospective,
		},
	})
	if err != nil {
		return Pin{}, err
	}
	return Pin{b.version, fmt.Sprintf("%x", sha256.Sum256(data))}, nil
}

// Compose verifies the expected pin before expanding any layer. Personal's
// base applies to every selection without adding an implicit selection ID.
func Compose(expected Pin, selection Selection) (Preview, error) {
	if expected != BuiltinPin() {
		return Preview{}, ErrPin
	}
	return builtin().compose(expected, selection)
}

func (b bundle) compose(expected Pin, selection Selection) (Preview, error) {
	actual, err := b.pin()
	if err != nil || expected != actual {
		return Preview{}, ErrPin
	}
	ids := selection.IDs
	if len(ids) == 0 {
		if !selection.NewUnconfigured {
			return Preview{}, ErrReview
		}
		ids = []string{"Personal"}
	}
	selected := make(map[string]bool)
	for _, id := range ids {
		if _, ok := b.layers[id]; !ok {
			return Preview{}, ErrSelection
		}
		selected[id] = true
	}
	result := Preview{Pin: actual, Base: b.base, Checklist: []string{}}
	for _, id := range []string{"Personal", "Open Source", "Team", "Organization"} {
		if !selected[id] {
			continue
		}
		result.Selected = append(result.Selected, id)
		for _, entry := range b.layers[id] {
			if !slices.Contains(result.Checklist, entry) {
				result.Checklist = append(result.Checklist, entry)
			}
		}
	}
	return result, nil
}
