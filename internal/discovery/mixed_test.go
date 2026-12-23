//go:build darwin || linux

package discovery

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/Thingstead/thingstead-forge/internal/workspace"
)

func mixedFixture(t *testing.T, changes map[string]string) (string, []string) {
	t.Helper()
	raw, err := os.ReadFile("../../docs/bootstrap/m15-shared/workspace.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct{ Files map[string]string }
	if err = json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	for k, v := range changes {
		fixture.Files[k] = v
	}
	for name, data := range fixture.Files {
		if !filepath.IsLocal(name) || strings.Contains(name, "..") {
			t.Fatal("unsafe fixture")
		}
		p := filepath.Join(root, name)
		if err = os.MkdirAll(filepath.Dir(p), 0700); err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(p, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	return root, []string{"demo/app=" + root + "/app", "demo/api=" + root + "/api"}
}

func mixedScan(t *testing.T, changes map[string]string, reverse bool) MixedInventory {
	t.Helper()
	root, bindings := mixedFixture(t, changes)
	if reverse {
		slices.Reverse(bindings)
	}
	scope, err := workspace.BindOnboarding(root, bindings)
	if err != nil {
		t.Fatal(err)
	}
	defer scope.Close()
	result, err := DiscoverMixed(scope, workspace.DefaultLimits())
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func TestMixedInventory(t *testing.T) {
	baseline := mixedScan(t, nil, false)
	view, ok := baseline.Snapshot()
	if !ok || len(view.Components) != 4 {
		t.Fatal("missing inventory")
	}
	t.Run("SF-21-33", func(t *testing.T) {
		raw, err := os.ReadFile("../../docs/bootstrap/m15-shared/inventory.json")
		if err != nil {
			t.Fatal(err)
		}
		got, err := json.Marshal(view)
		if err != nil {
			t.Fatal(err)
		}
		var x, y any
		if json.Unmarshal(raw, &x) != nil || json.Unmarshal(got, &y) != nil || !reflect.DeepEqual(x, y) {
			t.Fatalf("shared inventory mismatch: %s", got)
		}
	})
	t.Run("SF-21-34", func(t *testing.T) {
		result := mixedScan(t, map[string]string{"app/yarn.lock": "ignored"}, false)
		next, ok := result.Snapshot()
		if !ok || !reflect.DeepEqual(next.Components, view.Components) || !slices.Contains(next.Diagnostics, "orphan-lock") {
			t.Fatal(next)
		}
	})
	t.Run("SF-21-35", func(t *testing.T) {
		next, ok := mixedScan(t, map[string]string{"api/B.csproj": "<Project/>"}, false).Snapshot()
		if !ok || len(next.Components) != 5 || next.Components[1].Path != "B.csproj" || next.Components[1].Stack != "dotnet" {
			t.Fatal(next)
		}
	})
	t.Run("SF-21-36", func(t *testing.T) {
		next, ok := mixedScan(t, map[string]string{"api/Api.csproj": "<Project><ItemGroup><PackageReference Include=\"$(CANARY)\"/></ItemGroup></Project>"}, false).Snapshot()
		if !ok || len(next.Components[0].Values) != 0 || !slices.Contains(next.Diagnostics, "unsupported-declaration") {
			t.Fatal(next)
		}
	})
	t.Run("SF-21-37", func(t *testing.T) {
		_, bindings := mixedFixture(t, nil)
		legacy, err := Query(bindings, "")
		if err != nil || !legacy.Complete || len(legacy.Repositories) != 2 {
			t.Fatal(err)
		}
		for i, stack := range []string{"dotnet", "node"} {
			cs := legacy.Repositories[i].Components
			if len(cs) != 1 || cs[0].Stack != stack {
				t.Fatal(cs)
			}
		}
	})
	t.Run("SF-21-38", func(t *testing.T) {
		if !reflect.DeepEqual(baseline, mixedScan(t, nil, true)) {
			t.Fatal("binding order or location escaped")
		}
	})
	t.Run("SF-21-39", func(t *testing.T) {
		facts, ok := mixedScan(t, map[string]string{"app/go.mod": "module example.test/app\n\ngo 1.26.12\n// comment\n"}, false).Snapshot()
		if !ok || *facts.Components[1].Sources[0].Digest == *view.Components[1].Sources[0].Digest {
			t.Fatal("stale pin")
		}
		facts.Components[1].Sources[0].Digest = view.Components[1].Sources[0].Digest
		if !reflect.DeepEqual(facts, view) {
			t.Fatal("identity changed")
		}
	})
	t.Run("SF-21-40", func(t *testing.T) {
		root, bindings := mixedFixture(t, nil)
		scope, err := workspace.BindOnboarding(root, bindings)
		if err != nil {
			t.Fatal(err)
		}
		scope.Close()
		if got, err := DiscoverMixed(scope, workspace.DefaultLimits()); err == nil || !reflect.DeepEqual(got, MixedInventory{}) {
			t.Fatal("lost scope returned data")
		}
	})
}

func TestMixedRefusals(t *testing.T) {
	for _, changes := range []map[string]string{
		{"app/go.mod": "invalid"},
		{"app/mise.toml": "[tools]\ngo=true\ngo=false"},
		{"app/web/package.json": "{"},
		{"app/.private/mise.toml": "[tools]\ngo='1'"},
		{"app/not portable/go.mod": "module test.local/demo\n"},
		{"api/.hidden.csproj": "<Project/>"},
	} {
		if view, ok := mixedScan(t, changes, false).Snapshot(); ok || !reflect.DeepEqual(view, InventorySnapshot{}) {
			t.Fatalf("partial projection: %v", view)
		}
	}
	root, bindings := mixedFixture(t, nil)
	scope, err := workspace.BindOnboarding(root, bindings)
	if err != nil {
		t.Fatal(err)
	}
	defer scope.Close()
	limits := workspace.DefaultLimits()
	limits.Entries = 1
	result, err := DiscoverMixed(scope, limits)
	if err != nil || !result.Roots[0].Native.Complete || result.Roots[1].Native.Complete || len(result.Roots[1].Native.Components) != 0 {
		t.Fatal("budget isolation", err)
	}
	if _, ok := result.Snapshot(); ok {
		t.Fatal("partial inventory")
	}
}

func TestMixedDetails(t *testing.T) {
	result := mixedScan(t, map[string]string{
		"app/web/.mise.toml":   "[tools]\nnode='24'",
		"app/web/package.json": "{\"packageManager\":\"pnpm@10\",\"dependencies\":{\"vitest\":\"1\"},\"devDependencies\":{\"jest\":\"2\"}}",
		"app/go.sum":           "ignored", "app/go.work": "use ../outside",
	}, false)
	view, ok := result.Snapshot()
	if !ok || len(view.Hints) != 2 || view.Hints[1].Path != "web/.mise.toml" || !slices.Equal(view.Components[3].Values, []string{"jest", "npm", "pnpm", "vitest"}) {
		t.Fatal(view)
	}
	app := result.Roots[1]
	if app.Native.Components[0].DeclaredManager != "pnpm" || len(app.Go.Sums) != 1 || app.Go.Sums[0].Digest != "" || len(app.Go.Workspaces) != 1 {
		t.Fatal("lost local evidence")
	}
	*view.Components[1].Sources[0].Digest = "changed"
	if app.Go.Components[0].Digest == "changed" {
		t.Fatal("aliased digest")
	}
}

func TestMixedManifestEvidence(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*Component)
	}{
		{"missing", func(c *Component) { c.Evidence = nil }},
		{"lock-only", func(c *Component) {
			c.Evidence = slices.DeleteFunc(c.Evidence, func(e Evidence) bool { return e.Kind == "manifest" })
		}},
		{"mismatch", func(c *Component) {
			for i, e := range c.Evidence {
				if e.Kind == "manifest" {
					c.Evidence[i].Path = "other/package.json"
				}
			}
		}},
		{"duplicate", func(c *Component) {
			for _, e := range c.Evidence {
				if e.Kind == "manifest" {
					c.Evidence = append(c.Evidence, e)
				}
			}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := mixedScan(t, nil, false)
			// Corrupt the later root so even the valid earlier one must be withheld.
			c := &m.Roots[1].Native.Components[0]
			if c.Manifest != "web/package.json" || len(c.Evidence) != 3 {
				t.Fatal("expected web manifest and two locks")
			}
			tc.change(c)
			if got, ok := m.Snapshot(); ok || !reflect.DeepEqual(got, InventorySnapshot{}) {
				t.Fatal("invalid evidence produced a snapshot")
			}
		})
	}
}
