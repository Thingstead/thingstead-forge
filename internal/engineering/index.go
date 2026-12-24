// Package engineering indexes passive inventory values for practice review.
package engineering

import (
	"cmp"
	"path"
	"regexp"
	"slices"
	"strings"
)

// Inventory is the practice subset of SF-21. The coordinator must combine
// completeness across all roots and readers, including failed empty roots.
type Inventory struct {
	Complete    bool
	Components  []Component
	Hints       []Hint
	Diagnostics []Diagnostic
}

type Key struct{ Repository, Stack, Manifest string }

type Component struct {
	Key
	Digest             string
	Minimum, Toolchain string
	ManifestManager    string // literal Node declaration or NuGet package reference
	UnsupportedManager bool
	Tests, Locks       []string // test names and same-directory presence paths
}

type Hint struct{ Repository, Path, Digest, Tool, Value string }
type Diagnostic struct{ Repository, Path, Code string }

// A Source without a digest is a presence-only lock.
type Source struct{ Path, Digest string }
type Observation struct {
	Practice, Value string
	Source          Source
}

type Evidence struct {
	Key
	Digest             string
	UnsupportedManager bool
	Observations       []Observation
}

// Disagreement identifies differing literals, without selecting or applying
// a hint. The key and practice locate the native declaration.
type Disagreement struct {
	Key
	Practice string
	Hint     Hint
}

type Index struct {
	Valid         bool
	Components    []Evidence
	Hints         []Hint
	Disagreements []Disagreement
	Diagnostics   []Diagnostic
}

const directory = `(?:[A-Za-z0-9_-][A-Za-z0-9._-]*/)*`

var (
	repository  = regexp.MustCompile(`^[a-z][a-z0-9-]{0,62}(/[a-z][a-z0-9-]{0,62})?$`)
	relative    = regexp.MustCompile("^" + directory + `[A-Za-z0-9_-][A-Za-z0-9._-]*$`)
	mise        = regexp.MustCompile("^" + directory + `\.?mise\.toml$`)
	marker      = regexp.MustCompile("^" + directory + `\.tool-versions$`)
	digest      = regexp.MustCompile(`^[0-9a-f]{64}$`)
	version     = regexp.MustCompile(`^[0-9]+(\.[0-9]+)*$`)
	minimum     = regexp.MustCompile(`^1\.(0|[1-9][0-9]*)(\.(0|[1-9][0-9]*))?$`)
	code        = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)
	lockManager = map[string]string{"package-lock.json": "npm", "pnpm-lock.yaml": "pnpm", "yarn.lock": "yarn", "bun.lock": "bun", "bun.lockb": "bun"}
)

// Partition withholds all components and hints on failure. Safe upstream
// diagnostics survive even when the failed reader returned no components.
func Partition(in Inventory) Index {
	var failed Index
	valid := in.Complete
	for _, d := range in.Diagnostics {
		if !repository.MatchString(d.Repository) || !code.MatchString(d.Code) ||
			(d.Path != "" && d.Path != "." && !relative.MatchString(d.Path) && !mise.MatchString(d.Path) && !marker.MatchString(d.Path)) {
			valid = false
			continue
		}
		switch d.Code {
		case "invalid-manifest", "invalid-or-unsupported-module", "invalid-or-unsupported-mise",
			"depth-limit", "entry-limit", "file-limit", "byte-limit":
			valid = false
		}
		failed.Diagnostics = append(failed.Diagnostics, d)
	}
	slices.SortFunc(failed.Diagnostics, func(a, b Diagnostic) int {
		return cmp.Or(cmp.Compare(a.Repository, b.Repository), cmp.Compare(a.Path, b.Path), cmp.Compare(a.Code, b.Code))
	})
	failed.Diagnostics = slices.Compact(failed.Diagnostics)
	if !valid {
		return failed
	}
	out := failed
	seen := map[Key]bool{}
	for _, c := range in.Components {
		e, ok := project(c)
		k := c.Key
		k.Manifest = strings.ToLower(k.Manifest)
		if !ok || seen[k] {
			return failed
		}
		seen[k] = true
		out.Components = append(out.Components, e)
	}
	slices.SortFunc(out.Components, func(a, b Evidence) int {
		return cmp.Or(cmp.Compare(a.Repository, b.Repository), cmp.Compare(a.Stack, b.Stack), cmp.Compare(a.Manifest, b.Manifest))
	})
	out.Hints = slices.Clone(in.Hints)
	slices.SortFunc(out.Hints, func(a, b Hint) int {
		return cmp.Or(cmp.Compare(a.Repository, b.Repository), cmp.Compare(a.Path, b.Path), cmp.Compare(a.Tool, b.Tool))
	})
	for i, h := range out.Hints {
		if !repository.MatchString(h.Repository) || !mise.MatchString(h.Path) || !digest.MatchString(h.Digest) ||
			(h.Tool != "go" && h.Tool != "node") || len(h.Value) > 64 || !version.MatchString(h.Value) {
			return failed
		}
		if i > 0 {
			prev := out.Hints[i-1]
			if prev.Repository == h.Repository && prev.Path == h.Path && (prev.Tool == h.Tool || prev.Digest != h.Digest) {
				return failed
			}
		}
		if h.Tool == "go" {
			out.compareGo(h)
		}
	}
	out.Valid = true
	return out
}

func (out *Index) compareGo(h Hint) {
	dir := path.Dir(h.Path)
	for _, e := range out.Components {
		if e.Repository != h.Repository || e.Stack != "go" || (dir != "." && !strings.HasPrefix(e.Manifest, dir+"/")) {
			continue
		}
		for _, o := range e.Observations {
			if strings.TrimPrefix(o.Value, "go") != h.Value {
				out.Disagreements = append(out.Disagreements, Disagreement{e.Key, o.Practice, h})
			}
		}
	}
}

func project(c Component) (Evidence, bool) {
	if !repository.MatchString(c.Repository) || !relative.MatchString(c.Manifest) || !digest.MatchString(c.Digest) {
		return Evidence{}, false
	}
	e := Evidence{Key: c.Key, Digest: c.Digest, UnsupportedManager: c.UnsupportedManager}
	add := func(practice, value string) {
		if value != "" {
			e.Observations = append(e.Observations, Observation{practice, value, Source{c.Manifest, c.Digest}})
		}
	}
	name := path.Base(c.Manifest)
	if c.Stack == "go" {
		if name != "go.mod" || c.ManifestManager != "" || c.UnsupportedManager || len(c.Tests)+len(c.Locks) != 0 ||
			(c.Minimum != "" && !minimum.MatchString(c.Minimum)) ||
			(c.Toolchain != "" && (!strings.HasPrefix(c.Toolchain, "go") || !minimum.MatchString(c.Toolchain[2:]))) {
			return Evidence{}, false
		}
		add("minimum", c.Minimum)
		add("toolchain", c.Toolchain)
		return e, true
	}
	if c.Minimum != "" || c.Toolchain != "" {
		return Evidence{}, false
	}
	var allowed []string
	switch c.Stack {
	case "node":
		if name != "package.json" || !slices.Contains([]string{"", "npm", "pnpm", "yarn", "bun"}, c.ManifestManager) ||
			(c.UnsupportedManager && c.ManifestManager != "") {
			return Evidence{}, false
		}
		allowed = []string{"jest", "vitest"}
	case "dotnet":
		if (path.Ext(name) != ".csproj" && path.Ext(name) != ".fsproj") || len(c.Locks) != 0 ||
			(c.ManifestManager != "nuget" && (c.ManifestManager != "" || len(c.Tests) != 0)) {
			return Evidence{}, false
		}
		allowed = []string{"xunit", "nunit", "mstest"}
	default:
		return Evidence{}, false
	}
	add("manager", c.ManifestManager)
	locks := slices.Clone(c.Locks)
	slices.Sort(locks)
	for i, p := range locks {
		manager := lockManager[path.Base(p)]
		if manager == "" || !relative.MatchString(p) || path.Dir(p) != path.Dir(c.Manifest) || i > 0 && locks[i-1] == p {
			return Evidence{}, false
		}
		e.Observations = append(e.Observations, Observation{"manager", manager, Source{Path: p}})
	}
	tests := slices.Clone(c.Tests)
	slices.Sort(tests)
	for _, test := range slices.Compact(tests) {
		if !slices.Contains(allowed, test) {
			return Evidence{}, false
		}
		add("test", test)
	}
	return e, true
}
