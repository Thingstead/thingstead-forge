package discovery

import (
	"github.com/Thingstead/thingstead-forge/internal/conventions"
	"github.com/Thingstead/thingstead-forge/internal/workspace"
)

// Query validates all caller inputs before enumerating any checkout.
func Query(bindings []string, profilePath string) (Result, error) {
	selection, err := workspace.Bind(bindings)
	if err != nil {
		return Result{}, err
	}
	var raw []byte
	if profilePath != "" {
		raw, err = selection.ReadProfile(profilePath)
		if err != nil {
			return Result{}, err
		}
	}
	profile, err := conventions.ParseProfile(raw)
	if err != nil {
		return Result{}, err
	}
	inventory, err := selection.Scan(workspace.DefaultLimits())
	if err != nil {
		return Result{}, err
	}
	observations, err := Observe(inventory)
	if err != nil {
		return Result{}, err
	}
	return resolve(observations, profile)
}
