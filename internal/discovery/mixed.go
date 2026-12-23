package discovery

import (
	"cmp"
	"path"
	"regexp"
	"slices"

	"github.com/Thingstead/thingstead-forge/internal/workspace"
)

// MixedRoot preserves declarations, lock attribution, marker provenance and
// path-specific diagnostics for downstream inference without a second scan.
type MixedRoot struct {
	Native      Repository
	Go          GoInventory
	Mise        MiseInventory
	Diagnostics []workspace.Diagnostic
}

type MixedInventory struct{ Roots []MixedRoot }

// DiscoverMixed shares one bounded scan among all readers. Unsafe access
// returns no data. Incomplete roots remain available only for diagnosis.
func DiscoverMixed(scope *workspace.OnboardingScope, limits workspace.Limits) (MixedInventory, error) {
	roots, err := scope.ScanInputs(limits)
	if err != nil {
		return MixedInventory{}, err
	}
	var result MixedInventory
	for _, root := range roots {
		native, err := observeRoot(root)
		if err != nil {
			return MixedInventory{}, err
		}
		batch := readerBatch(root)
		result.Roots = append(result.Roots, MixedRoot{Native: native, Go: ReadGo(batch), Mise: ReadMise(batch), Diagnostics: batch.Diagnostics})
	}
	return result, nil
}

// InventorySnapshot is the internal rehearsal adapter. Keep the richer
// MixedRoot facts for inference. This is not the SF-05 response.
type InventorySnapshot struct {
	Version     string               `json:"version"`
	Kind        string               `json:"kind"`
	Components  []InventoryComponent `json:"components"`
	Hints       []InventoryHint      `json:"hints"`
	Diagnostics []string             `json:"diagnostics"`
}

type InventoryComponent struct {
	Repository string            `json:"repository"`
	Stack      string            `json:"stack"`
	Path       string            `json:"path"`
	Values     []string          `json:"values"`
	Sources    []InventorySource `json:"sources"`
}

type InventorySource struct {
	Path   string  `json:"path"`
	Digest *string `json:"digest"`
}

type InventoryHint struct {
	Repository string `json:"repository"`
	Path       string `json:"path"`
	Digest     string `json:"digest"`
	Tool       string `json:"tool"`
	Value      string `json:"value"`
}

// These rules apply only to the shared internal snapshot. Leave SF-05
// filename handling and richer local observations unchanged.
const portableDirectory = `(?:[A-Za-z0-9_-][A-Za-z0-9._-]*/)*`

var (
	manifestDigest = regexp.MustCompile(`^[0-9a-f]{64}$`)
	inventoryPath  = regexp.MustCompile("^" + portableDirectory + `[A-Za-z0-9_-][A-Za-z0-9._-]*$`)
	hintPath       = regexp.MustCompile("^" + portableDirectory + `\.?mise\.toml$`)
)

// Native facts are mutable after discovery. Check for empty evidence before
// reserving the manifest slot, even for a component marked complete.
func nativeSources(c Component) ([]InventorySource, bool) {
	if len(c.Evidence) == 0 {
		return nil, false
	}
	sources := make([]InventorySource, 1, len(c.Evidence))
	for _, e := range c.Evidence {
		if !inventoryPath.MatchString(e.Path) {
			return nil, false
		}
		switch e.Kind {
		case "manifest":
			if sources[0].Digest != nil || e.Path != c.Manifest || !manifestDigest.MatchString(e.SHA256) {
				return nil, false
			}
			sources[0] = InventorySource{Path: e.Path, Digest: &e.SHA256}
		case "lock":
			if c.Stack != "node" || path.Dir(e.Path) != path.Dir(c.Manifest) || locks[path.Base(e.Path)] == "" || e.SHA256 != "" {
				return nil, false
			}
			sources = append(sources, InventorySource{Path: e.Path})
		default:
			return nil, false
		}
	}
	if sources[0].Digest == nil {
		return nil, false
	}
	markers := sources[1:]
	slices.SortFunc(markers, func(a, b InventorySource) int { return cmp.Compare(a.Path, b.Path) })
	for i := 1; i < len(markers); i++ {
		if markers[i].Path == markers[i-1].Path {
			return nil, false
		}
	}
	return sources, true
}

// Snapshot withholds the whole projection on incomplete evidence. Put
// the manifest first as in inventory.json, then its path-ordered locks.
func (m MixedInventory) Snapshot() (InventorySnapshot, bool) {
	if len(m.Roots) == 0 {
		return InventorySnapshot{}, false
	}
	out := InventorySnapshot{Version: "internal/1", Kind: "Inventory", Components: []InventoryComponent{}, Hints: []InventoryHint{}, Diagnostics: []string{}}
	for _, root := range m.Roots {
		if !root.Native.Complete || !root.Go.Complete || !root.Mise.Complete {
			return InventorySnapshot{}, false
		}
		for _, c := range root.Native.Components {
			values := append([]string{}, c.Managers...)
			values = append(values, c.Tests...)
			slices.Sort(values)
			sources, ok := nativeSources(c)
			if !ok {
				return InventorySnapshot{}, false
			}
			out.Components = append(out.Components, InventoryComponent{Repository: root.Native.ID, Stack: c.Stack, Path: c.Manifest, Values: slices.Compact(values), Sources: sources})
		}
		for _, g := range root.Go.Components {
			if !inventoryPath.MatchString(g.Path) || !manifestDigest.MatchString(g.Digest) {
				return InventorySnapshot{}, false
			}
			values := []string{}
			if g.Minimum != "" {
				values = append(values, g.Minimum)
			}
			if g.Toolchain != "" {
				values = append(values, g.Toolchain)
			}
			out.Components = append(out.Components, InventoryComponent{Repository: g.Repository, Stack: g.Stack, Path: g.Path, Values: values, Sources: []InventorySource{{Path: g.Path, Digest: &g.Digest}}})
		}
		for _, h := range root.Mise.Hints {
			if !hintPath.MatchString(h.Path) {
				return InventorySnapshot{}, false
			}
			out.Hints = append(out.Hints, InventoryHint{Repository: h.Repository, Path: h.Path, Digest: h.Digest, Tool: h.Tool, Value: h.Value})
		}
		for _, group := range [][]workspace.Diagnostic{root.Diagnostics, root.Native.Diagnostics, root.Go.Diagnostics, root.Mise.Diagnostics} {
			for _, d := range group {
				out.Diagnostics = append(out.Diagnostics, d.Code)
			}
		}
	}
	slices.SortFunc(out.Components, func(a, b InventoryComponent) int {
		return cmp.Or(cmp.Compare(a.Repository, b.Repository), cmp.Compare(a.Stack, b.Stack), cmp.Compare(a.Path, b.Path))
	})
	slices.SortFunc(out.Hints, func(a, b InventoryHint) int {
		return cmp.Or(cmp.Compare(a.Repository, b.Repository), cmp.Compare(a.Path, b.Path), cmp.Compare(a.Tool, b.Tool))
	})
	slices.Sort(out.Diagnostics)
	out.Diagnostics = slices.Compact(out.Diagnostics)
	return out, true
}
