package discovery

import (
	"path"
	"slices"
	"strings"

	"github.com/Thingstead/thingstead-forge/internal/conventions"
)

type Result struct {
	SchemaVersion string               `json:"schemaVersion"`
	Complete      bool                 `json:"complete"`
	Repositories  []ResolvedRepository `json:"repositories"`
}

type ResolvedRepository struct {
	ID          string              `json:"id"`
	Complete    bool                `json:"complete"`
	Components  []ResolvedComponent `json:"components"`
	Markers     []ResultMarker      `json:"markers"`
	Diagnostics []ResultDiagnostic  `json:"diagnostics"`
}

type ResultMarker struct {
	Path string `json:"path"`
	Kind string `json:"kind"`
}

type ResultDiagnostic struct {
	Path string `json:"path"`
	Code string `json:"code"`
}

type ResolvedComponent struct {
	Manifest string               `json:"manifest"`
	Stack    string               `json:"stack"`
	Manager  conventions.Practice `json:"manager"`
	Tests    conventions.Practice `json:"tests"`
	Evidence []ResultEvidence     `json:"evidence"`
}

type ResultEvidence struct {
	Path    string `json:"path"`
	Kind    string `json:"kind"`
	SHA256  string `json:"sha256,omitempty"`
	Manager string `json:"manager,omitempty"`
}

// Resolve consumes the sorted output of Observe without reopening any files.
// A nil profile means no rules were supplied.
func Resolve(observations []Repository, profile []byte) (Result, error) {
	p, err := conventions.ParseProfile(profile)
	if err != nil {
		return Result{}, err
	}
	return resolve(observations, p)
}

func resolve(observations []Repository, p conventions.Profile) (Result, error) {
	if len(observations) == 0 {
		return Result{}, invalidInventory
	}
	result := Result{SchemaVersion: "v1alpha1", Complete: true}
	for _, r := range observations {
		repo := ResolvedRepository{
			ID: r.ID, Complete: r.Complete, Components: []ResolvedComponent{},
			Markers: []ResultMarker{}, Diagnostics: []ResultDiagnostic{},
		}
		for _, m := range r.Markers {
			repo.Markers = append(repo.Markers, ResultMarker{m.Path, m.Kind})
		}
		for _, d := range r.Diagnostics {
			repo.Diagnostics = append(repo.Diagnostics, ResultDiagnostic{d.Path, d.Code})
		}
		if r.Complete {
			counts := map[string]int{}
			for _, c := range r.Components {
				counts[path.Dir(c.Manifest)]++
			}
			for _, c := range r.Components {
				dir := path.Dir(c.Manifest)
				manager, tests := p.Resolve(conventions.Facts{
					Repository: r.ID, Directory: dir, Shared: counts[dir] > 1, Stack: c.Stack,
					Managers: c.Managers, Tests: c.Tests, DeclaredManager: c.DeclaredManager, UnsupportedManager: c.UnsupportedManager,
				})
				component := ResolvedComponent{Manifest: c.Manifest, Stack: c.Stack, Manager: manager, Tests: tests}
				for _, e := range c.Evidence {
					component.Evidence = append(component.Evidence, ResultEvidence{e.Path, e.Kind, e.SHA256, e.Manager})
				}
				repo.Components = append(repo.Components, component)
			}
		} else {
			result.Complete = false
		}
		result.Repositories = append(result.Repositories, repo)
	}
	slices.SortFunc(result.Repositories, func(a, b ResolvedRepository) int { return strings.Compare(a.ID, b.ID) })
	return result, nil
}
