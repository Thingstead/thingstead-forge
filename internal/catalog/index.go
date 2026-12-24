// Package catalog derives portable component identities from inventory values.
package catalog

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"path"
	"regexp"
	"slices"
)

// Root is a local input from the coordinator. Checkout is a nonzero,
// run-local equality token for a verified physical root. It is never an
// access grant. Equal roots must receive the same token before indexing.
type Root struct {
	Repository string
	Checkout   uint64
	Complete   bool
	Projects   []Project
}

type Project struct {
	Stack, Manifest string
}

type Component struct {
	Repository, Stack, Manifest string
	ID, Path                    string
}

var (
	repositoryID = regexp.MustCompile(`^[a-z][a-z0-9-]{0,62}(/[a-z][a-z0-9-]{0,62})?$`)
	relativePath = regexp.MustCompile(`^[A-Za-z0-9_-][A-Za-z0-9._-]*(/[A-Za-z0-9_-][A-Za-z0-9._-]*)*$`)

	ErrInventory = errors.New("invalid_inventory")
	ErrAlias     = errors.New("aliased_checkout")
	ErrDuplicate = errors.New("duplicate_component")
	ErrCollision = errors.New("component_collision")
)

func valid(p Project) bool {
	if !relativePath.MatchString(p.Manifest) {
		return false
	}
	switch p.Stack {
	case "go":
		return path.Base(p.Manifest) == "go.mod"
	case "node":
		return path.Base(p.Manifest) == "package.json"
	case "dotnet":
		return path.Ext(p.Manifest) == ".csproj" || path.Ext(p.Manifest) == ".fsproj"
	}
	return false
}

func componentDigest(c Component) string {
	// SF-20 compact JSON. Validated ASCII strings require no escaping.
	data, _ := json.Marshal([3]string{c.Repository, c.Stack, c.Manifest})
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// Index returns the complete tuple-ordered candidate or no components on error.
// The caller must establish fresh scope and supply complete SF-21 facts.
func Index(roots []Root) ([]Component, error) {
	return index(roots, componentDigest)
}

func index(roots []Root, digest func(Component) string) ([]Component, error) {
	if len(roots) == 0 {
		return nil, ErrInventory
	}
	repositories := make(map[string]bool)
	checkouts := make(map[uint64]bool)
	for _, r := range roots {
		if !r.Complete || r.Checkout == 0 || !repositoryID.MatchString(r.Repository) || repositories[r.Repository] {
			return nil, ErrInventory
		}
		if checkouts[r.Checkout] {
			return nil, ErrAlias
		}
		repositories[r.Repository] = true
		checkouts[r.Checkout] = true
	}

	components := []Component{}
	for _, r := range roots {
		for _, p := range r.Projects {
			if !valid(p) {
				return nil, ErrInventory
			}
			components = append(components, Component{Repository: r.Repository, Stack: p.Stack, Manifest: p.Manifest})
		}
	}
	slices.SortFunc(components, func(a, b Component) int {
		return cmp.Or(cmp.Compare(a.Repository, b.Repository), cmp.Compare(a.Stack, b.Stack), cmp.Compare(a.Manifest, b.Manifest))
	})
	for i := 1; i < len(components); i++ {
		if components[i] == components[i-1] {
			return nil, ErrDuplicate
		}
	}
	seen := make(map[string]bool, len(components))
	for i, c := range components {
		id := digest(c)
		if seen[id] {
			return nil, ErrCollision
		}
		seen[id] = true
		components[i].ID = id
		components[i].Path = path.Dir(c.Manifest)
	}
	return components, nil
}
