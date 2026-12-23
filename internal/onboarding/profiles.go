// Package onboarding coordinates explicitly supplied onboarding inputs.
package onboarding

import (
	"github.com/Thingstead/thingstead-forge/internal/rune"
	"github.com/Thingstead/thingstead-forge/internal/workspace"
)

// ProfileSource names a reviewed local file and the expected SHA-256 of its bytes.
// Only the caller supplies paths. An extends reference is never a file name.
type ProfileSource struct {
	ID, Path, Digest string
}

// LoadProfiles applies SF-05 checkout exclusions before passing data to Rune.
// No profiles are discovered or fetched to satisfy missing references.
func LoadProfiles(selection workspace.Selection, sources []ProfileSource) ([]rune.Document, error) {
	return loadProfiles(selection, sources, selection.ReadProfile)
}

func loadProfiles(selection workspace.Selection, sources []ProfileSource, read func(string) ([]byte, error)) ([]rune.Document, error) {
	inputs := make([]rune.Input, 0, len(sources))
	for _, source := range sources {
		data, err := read(source.Path)
		if err != nil {
			return nil, err
		}
		inputs = append(inputs, rune.Input{ID: source.ID, Digest: source.Digest, Data: data})
	}
	graph, err := rune.Expand(inputs)
	if err != nil {
		return nil, err
	}
	if err := selection.CheckCurrent(); err != nil {
		return nil, err
	}
	return graph, nil
}
