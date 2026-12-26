package onboarding

import (
	"errors"
	"slices"

	"github.com/Thingstead/thingstead-forge/internal/catalog"
	"github.com/Thingstead/thingstead-forge/internal/discovery"
	"github.com/Thingstead/thingstead-forge/internal/engineering"
	"github.com/Thingstead/thingstead-forge/internal/workspace"
)

var ErrIncompleteInventory = errors.New("incomplete inventory")

// Inventory carries local evidence for one observation. It contains neither
// checkout authority nor a decision about policy, relationships or readiness.
type Inventory struct {
	Mixed      discovery.MixedInventory
	Practices  engineering.Index
	Components []catalog.Component
}

// Inspect derives both indexes from a single bounded read. The caller owns
// scope and checks its freshness again before releasing the handles.
func Inspect(scope *workspace.OnboardingScope, limits workspace.Limits) (Inventory, error) {
	mixed, err := discovery.DiscoverMixed(scope, limits)
	if err != nil {
		return Inventory{}, err
	}
	if _, ok := mixed.Snapshot(); !ok {
		return Inventory{}, ErrIncompleteInventory
	}
	ids := scope.IDs()
	if len(ids) != len(mixed.Roots) {
		return Inventory{}, ErrIncompleteInventory
	}
	facts := engineering.Inventory{Complete: true}
	roots := make([]catalog.Root, len(ids))
	for i, r := range mixed.Roots {
		id := ids[i]
		if r.Native.ID != id {
			return Inventory{}, ErrIncompleteInventory
		}
		// Havn has already established pairwise physical disjointness. Ordinals
		// are equality tokens only within this binding, never portable identity.
		root := catalog.Root{Repository: id, Checkout: uint64(i + 1), Complete: true}
		for _, c := range r.Native.Components {
			item := engineering.Component{
				Key:             engineering.Key{Repository: id, Stack: c.Stack, Manifest: c.Manifest},
				ManifestManager: c.DeclaredManager, UnsupportedManager: c.UnsupportedManager, Tests: slices.Clone(c.Tests),
			}
			if c.Stack == "dotnet" && slices.Contains(c.Managers, "nuget") {
				item.ManifestManager = "nuget"
			}
			for _, e := range c.Evidence {
				switch e.Kind {
				case "manifest":
					item.Digest = e.SHA256
				case "lock":
					item.Locks = append(item.Locks, e.Path)
				}
			}
			facts.Components = append(facts.Components, item)
			root.Projects = append(root.Projects, catalog.Project{Stack: c.Stack, Manifest: c.Manifest})
		}
		for _, g := range r.Go.Components {
			if g.Repository != id {
				return Inventory{}, ErrIncompleteInventory
			}
			facts.Components = append(facts.Components, engineering.Component{Key: engineering.Key{Repository: id, Stack: g.Stack, Manifest: g.Path}, Digest: g.Digest, Minimum: g.Minimum, Toolchain: g.Toolchain})
			root.Projects = append(root.Projects, catalog.Project{Stack: g.Stack, Manifest: g.Path})
		}
		for _, h := range r.Mise.Hints {
			if h.Repository != id {
				return Inventory{}, ErrIncompleteInventory
			}
			facts.Hints = append(facts.Hints, engineering.Hint{Repository: id, Path: h.Path, Digest: h.Digest, Tool: h.Tool, Value: h.Value})
		}
		for _, group := range [][]workspace.Diagnostic{r.Diagnostics, r.Native.Diagnostics, r.Go.Diagnostics, r.Mise.Diagnostics} {
			for _, d := range group {
				facts.Diagnostics = append(facts.Diagnostics, engineering.Diagnostic{Repository: id, Path: d.Path, Code: d.Code})
			}
		}
		roots[i] = root
	}
	practices := engineering.Partition(facts)
	components, err := catalog.Index(roots)
	if err != nil || !practices.Valid {
		return Inventory{}, ErrIncompleteInventory
	}
	return Inventory{Mixed: mixed, Practices: practices, Components: components}, nil
}
