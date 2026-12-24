package catalog

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
)

func fixture(t *testing.T, name string, dst any) {
	t.Helper()
	data, err := os.ReadFile("../../docs/bootstrap/m15-shared/" + name + ".json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, dst); err != nil {
		t.Fatal(err)
	}
}

func baseline(t *testing.T) []Root {
	t.Helper()
	var inventory struct {
		Components []struct{ Repository, Stack, Path string }
	}
	fixture(t, "inventory", &inventory)
	roots := []Root{{Repository: "demo/api", Checkout: 1, Complete: true}, {Repository: "demo/app", Checkout: 2, Complete: true}}
	for _, c := range inventory.Components {
		i := slices.IndexFunc(roots, func(r Root) bool { return r.Repository == c.Repository })
		if i < 0 {
			t.Fatal("unexpected repository")
		}
		roots[i].Projects = append(roots[i].Projects, Project{c.Stack, c.Path})
	}
	return roots
}

func TestPortableIndex(t *testing.T) {
	var catalog struct {
		Spec struct{ Components []Component }
	}
	fixture(t, "catalog", &catalog)
	expected := catalog.Spec.Components
	if len(expected) != 4 {
		t.Fatal("expected four components")
	}
	for i, p := range []string{"Api.csproj", "go.mod", "tools/go.mod", "web/package.json"} {
		expected[i].Manifest = p
	}
	for _, tc := range []struct {
		name   string
		change func([]Root)
	}{
		{"SF-23-01 baseline", func([]Root) {}},
		{"SF-23-02 reverse", func(roots []Root) { slices.Reverse(roots[1].Projects); slices.Reverse(roots) }},
		{"SF-23-03 rebound", func(roots []Root) { roots[0].Checkout = 30; roots[1].Checkout = 40 }},
		// An independent workspace supplies the same facts. It has no representation here.
		{"SF-23-04 independent", func(roots []Root) { roots[0].Checkout = 50; roots[1].Checkout = 60; slices.Reverse(roots) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			roots := baseline(t)
			tc.change(roots)
			before := slices.Clone(roots[0].Projects)
			got, err := Index(roots)
			if err != nil || !slices.Equal(got, expected) {
				t.Fatalf("Index = %+v, %v, want %+v", got, err, expected)
			}
			if !slices.Equal(before, roots[0].Projects) {
				t.Fatal("input mutated")
			}
			roots[0].Projects[0] = Project{}
			if !slices.Equal(got, expected) {
				t.Fatal("output aliases input")
			}
		})
	}
}

func TestNestedModules(t *testing.T) {
	t.Run("SF-23-05 nested modules", func(t *testing.T) {
		got, err := Index(baseline(t))
		if err != nil || len(got) != 4 {
			t.Fatalf("got %+v, %v", got, err)
		}
		root, tools := got[1], got[2]
		if root.Manifest != "go.mod" || tools.Manifest != "tools/go.mod" || root.Path != "." || tools.Path != "tools" || root.ID == tools.ID {
			t.Fatalf("unexpected modules %+v and %+v", root, tools)
		}
	})
}

func TestRejectIndex(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func([]Root)
		want   error
	}{
		{"SF-23-06 duplicate", func(r []Root) { r[1].Projects = append(r[1].Projects, r[1].Projects[0]) }, ErrDuplicate},
		{"SF-23-08 alias", func(r []Root) { r[1].Checkout = r[0].Checkout }, ErrAlias},
		{"duplicate repository", func(r []Root) { r[1].Repository = r[0].Repository }, ErrInventory},
		{"invalid repository", func(r []Root) { r[1].Repository = "file:///app" }, ErrInventory},
		{"missing binding", func(r []Root) { r[1].Checkout = 0 }, ErrInventory},
		{"partial", func(r []Root) { r[1].Complete = false }, ErrInventory},
		{"unknown stack", func(r []Root) { r[1].Projects[0].Stack = "other" }, ErrInventory},
		{"wrong stack", func(r []Root) { r[1].Projects[0].Stack = "node" }, ErrInventory},
		{"absolute", func(r []Root) { r[1].Projects[0].Manifest = "/private/go.mod" }, ErrInventory},
		{"traversal", func(r []Root) { r[1].Projects[0].Manifest = "tools/../go.mod" }, ErrInventory},
	} {
		t.Run(tc.name, func(t *testing.T) {
			roots := baseline(t)
			tc.change(roots)
			got, err := index(roots, func(Component) string { t.Fatal("unexpected digest"); return "" })
			if got != nil || err != tc.want {
				t.Fatalf("got %+v, %v", got, err)
			}
		})
	}
	if got, err := Index(nil); got != nil || err != ErrInventory {
		t.Fatal("accepted absent inventory")
	}
}

func TestCollision(t *testing.T) {
	t.Run("SF-23-07 collision", func(t *testing.T) {
		got, err := index(baseline(t), func(c Component) string {
			if c.Stack == "go" {
				c.Manifest = "go.mod"
			}
			return componentDigest(c)
		})
		if got != nil || err != ErrCollision {
			t.Fatalf("got %+v, %v", got, err)
		}
	})
}

func TestSharedDirectory(t *testing.T) {
	roots := baseline(t)
	roots[0].Projects = append(roots[0].Projects, Project{"dotnet", "Api.fsproj"})
	got, err := Index(roots)
	if err != nil || len(got) != 5 || got[0].Path != got[1].Path || got[0].ID == got[1].ID {
		t.Fatalf("got %+v, %v", got, err)
	}
}
