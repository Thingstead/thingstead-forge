// Package discovery observes a bounded inventory without reading any paths.
package discovery

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/Thingstead/thingstead-forge/internal/workspace"
)

type Repository struct {
	ID          string
	Complete    bool
	Components  []Component
	Markers     []Marker
	Diagnostics []workspace.Diagnostic
}

// Component records facts only. A future resolver applies reviewed settings.
type Component struct {
	Manifest, Stack    string
	DeclaredManager    string
	UnsupportedManager bool
	Managers, Tests    []string
	Evidence           []Evidence
}

type Evidence struct {
	Path, Kind, SHA256, Manager string
}

type Marker struct{ Path, Kind string }

var (
	invalidInventory = errors.New("invalid workspace inventory")
	repositoryID     = regexp.MustCompile(`^[a-z][a-z0-9-]{0,62}(/[a-z][a-z0-9-]{0,62})?$`)
	unsafeName       = regexp.MustCompile(`[\\:\x00-\x1f\x7f]`)
	locks            = map[string]string{"package-lock.json": "npm", "pnpm-lock.yaml": "pnpm", "yarn.lock": "yarn", "bun.lock": "bun", "bun.lockb": "bun"}
)

func portable(p string) bool { return fs.ValidPath(p) && !unsafeName.MatchString(p) }

// Observe consumes workspace.Scan output. No bytes or slices from the input
// are exposed in the result. Invalid bindings abort the whole query.
func Observe(inputs []workspace.Inventory) ([]Repository, error) {
	roots := slices.Clone(inputs)
	slices.SortFunc(roots, func(a, b workspace.Inventory) int { return strings.Compare(a.ID, b.ID) })
	var result []Repository
	for i, root := range roots {
		if !repositoryID.MatchString(root.ID) || i > 0 && root.ID == roots[i-1].ID {
			return nil, invalidInventory
		}
		r, err := observeRoot(root)
		if err != nil {
			return nil, err
		}
		result = append(result, r)
	}
	return result, nil
}

func observeRoot(root workspace.Inventory) (Repository, error) {
	r := Repository{ID: root.ID}
	if root.Limit != nil {
		switch root.Limit.Code {
		case "depth-limit", "entry-limit", "file-limit", "byte-limit":
		default:
			return Repository{}, invalidInventory
		}
		if !portable(root.Limit.Path) {
			return Repository{}, invalidInventory
		}
		r.Diagnostics = []workspace.Diagnostic{*root.Limit}
		return r, nil
	}
	files := slices.Clone(root.Files)
	slices.SortFunc(files, func(a, b workspace.File) int { return strings.Compare(a.Path, b.Path) })
	byDir := map[string][]Evidence{}
	for i, f := range files {
		if f.Path == "." || !portable(f.Path) || i > 0 && f.Path == files[i-1].Path {
			return Repository{}, invalidInventory
		}
		if manager, ok := locks[path.Base(f.Path)]; ok {
			dir := path.Dir(f.Path)
			byDir[dir] = append(byDir[dir], Evidence{Path: f.Path, Kind: "lock", Manager: manager})
		}
	}
	r.Complete = true
	for _, f := range files {
		name := path.Base(f.Path)
		c := Component{Manifest: f.Path}
		var valid bool
		switch {
		case name == "package.json":
			c.Stack = "node"
			valid = readNode(f.Data, &c)
			dir := path.Dir(f.Path)
			for _, lock := range byDir[dir] {
				c.Evidence = append(c.Evidence, lock)
				c.Managers = append(c.Managers, lock.Manager)
			}
			delete(byDir, dir)
		case path.Ext(name) == ".csproj" || path.Ext(name) == ".fsproj":
			c.Stack = "dotnet"
			valid = readProject(f.Data, &c)
		default:
			if kind := markerKind(name); kind != "" {
				r.Markers = append(r.Markers, Marker{Path: f.Path, Kind: kind})
			}
			continue
		}
		if !valid {
			// A bad manifest invalidates all observations for this root.
			return Repository{ID: r.ID, Diagnostics: []workspace.Diagnostic{{Code: "invalid-manifest", Path: f.Path}}}, nil
		}
		c.Evidence = append(c.Evidence, Evidence{Path: f.Path, Kind: "manifest", SHA256: fmt.Sprintf("%x", sha256.Sum256(f.Data))})
		slices.SortFunc(c.Evidence, func(a, b Evidence) int { return strings.Compare(a.Path, b.Path) })
		slices.Sort(c.Managers)
		c.Managers = slices.Compact(c.Managers)
		slices.Sort(c.Tests)
		c.Tests = slices.Compact(c.Tests)
		if c.UnsupportedManager {
			r.Diagnostics = append(r.Diagnostics, workspace.Diagnostic{Code: "unsupported-declaration", Path: f.Path})
		}
		r.Components = append(r.Components, c)
	}
	for _, orphaned := range byDir {
		for _, lock := range orphaned {
			r.Diagnostics = append(r.Diagnostics, workspace.Diagnostic{Code: "orphan-lock", Path: lock.Path})
		}
	}
	slices.SortFunc(r.Diagnostics, func(a, b workspace.Diagnostic) int { return strings.Compare(a.Path, b.Path) })
	return r, nil
}

func markerKind(name string) string {
	switch name {
	case "global.json":
		return "sdk"
	case "Directory.Packages.props":
		return "central-packages"
	case "mise.toml", ".mise.toml", ".tool-versions", ".nvmrc", ".node-version":
		return "environment"
	}
	if path.Ext(name) == ".sln" {
		return "solution"
	}
	return ""
}
