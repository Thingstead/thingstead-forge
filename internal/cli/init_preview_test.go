//go:build darwin || linux

package cli

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/Thingstead/thingstead-forge/internal/discovery"
	"github.com/Thingstead/thingstead-forge/internal/onboarding"
	"github.com/Thingstead/thingstead-forge/internal/review"
	"github.com/Thingstead/thingstead-forge/internal/workspace"
)

func parseInitPreview(cwd string, args []string) (reviewInput, int) {
	return parseInitArgs(args, func() (string, error) { return cwd, nil })
}

func TestInitSelection(t *testing.T) {
	base := []string{"--workspace", ".", "--name", "demo", "--repo", "demo/app=./app=x"}
	for _, extra := range [][]string{
		{"--apply"},
		{"--force", "yes"},
		{"--name", "other"},
		{"--workspace", "else"},
		{"--repo", "demo/app=other"},
		{"--repo", "bad/=other"},
		{"--repo", "other="},
		{"--repo", "other=x/../app"},
		{"--format", "yaml"},
		{"--format", "text", "--format", "json"},
		{"--plan", "file"},
		{"--repo"},
		{"--repo", "--force"},
		{"--name", ""},
	} {
		if _, exit := parseInitPreview("/example", append(base, extra...)); exit == 0 {
			t.Errorf("accepted %q", extra)
		}
	}
	for _, args := range [][]string{nil, base[:4], base[2:], {"--name", "BAD", "--workspace", ".", "--repo", "app=app"}} {
		if _, exit := parseInitPreview("/example", args); exit != 2 {
			t.Errorf("%q: exit %d", args, exit)
		}
	}
	in, exit := parseInitPreview("/example", base)
	if exit != 0 || in.Format != "text" || in.Scope.Bindings[0].Root != "/example/app=x" {
		t.Fatalf("unexpected selection %v %d", in, exit)
	}
}

func TestInitInventory(t *testing.T) {
	read := func(name string, target any) {
		raw, err := os.ReadFile("../../docs/bootstrap/m15-shared/" + name + ".json")
		if err != nil {
			t.Fatal(err)
		}
		if err = json.Unmarshal(raw, target); err != nil {
			t.Fatal(err)
		}
	}
	var fixture struct{ Files map[string]string }
	var want discovery.InventorySnapshot
	read("workspace", &fixture)
	read("inventory", &want)
	root := t.TempDir()
	for name, data := range fixture.Files {
		p := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(root, "dest"), 0700); err != nil {
		t.Fatal(err)
	}
	for _, dest := range []string{".", "dest"} {
		for _, format := range []string{"text", "json"} {
			for _, reverse := range []bool{true, false} {
				a, b := "demo/app=app", "demo/api=api"
				if reverse {
					a, b = b, a
				}
				in, exit := parseInitPreview(root, []string{"--name", "demo", "--workspace", dest, "--repo", a, "--repo", b, "--format", format})
				if exit != 0 || in.Format != format {
					t.Fatal(exit)
				}
				calls := 0
				out := runReview(context.Background(), in, reviewHost{observe: func(ctx context.Context, s review.Scope, _ selection) projection {
					calls++
					inventory, status := inspectInit(ctx, s, workspace.DefaultLimits())
					got, ok := inventory.Mixed.Snapshot()
					if len(inventory.Components) != 4 || len(inventory.Practices.Components) != 4 || !inventory.Practices.Valid {
						t.Fatal("incomplete indexes")
					}
					for i, c := range inventory.Components {
						component := review.Component{Repository: c.Repository, Stack: c.Stack, Path: c.Manifest}
						if c.ID != component.ID() {
							t.Fatal("identity differs from review")
						}
						evidence := inventory.Practices.Components[i]
						if evidence.Repository != c.Repository || evidence.Manifest != c.Manifest {
							t.Fatal("evidence misplaced")
						}
						if c.Stack == "node" && (len(evidence.Observations) != 2 ||
							evidence.Observations[0].Source.Path != "web/package-lock.json" || evidence.Observations[0].Value != "npm" ||
							evidence.Observations[1].Source.Path != "web/pnpm-lock.yaml" || evidence.Observations[1].Value != "pnpm") {
							t.Fatal("lost web locks")
						}
					}
					if status != 0 || !ok || !reflect.DeepEqual(got, want) {
						t.Fatalf("snapshot mismatch, status %d, components %d", status, len(got.Components))
					}
					return projection{snapshot: review.Snapshot{Safe: true}}
				}})
				if calls != 1 || out != refused(4) {
					t.Fatal("inventory alone cannot complete a plan", out)
				}
			}
		}
	}
}

func TestInitWithholdsInventory(t *testing.T) {
	root := t.TempDir()
	app := filepath.Join(root, "app")
	if err := os.Mkdir(app, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(app, "package.json"), []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	in, exit := parseInitPreview(root, []string{"--workspace", ".", "--name", "demo", "--repo", "demo/app=app"})
	if exit != 0 {
		t.Fatal(exit)
	}
	check := func(ctx context.Context, limits workspace.Limits, want int) {
		t.Helper()
		got, exit := inspectInit(ctx, in.Scope, limits)
		if exit != want || !reflect.DeepEqual(got, onboarding.Inventory{}) {
			t.Fatalf("exit %d want %d, roots %d", exit, want, len(got.Mixed.Roots))
		}
	}
	limits := workspace.DefaultLimits()
	limits.FileBytes = 1
	check(context.Background(), limits, 4)
	if err := os.Rename(app, app+"-old"); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(app+"-old", app); err != nil {
		t.Fatal(err)
	}
	check(context.Background(), limits, 3)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	check(ctx, limits, 130)
}

func TestInitDeclineBeforeInspection(t *testing.T) {
	in, exit := parseInitPreview("/example", []string{"--workspace", ".", "--name", "demo", "--repo", "demo/app=app"})
	if exit != 0 {
		t.Fatal(exit)
	}
	r := prepareReview(t, "1")
	in.InputTTY, in.OutputTTY = true, true
	r.input = in
	r.run(t, 130)
	if r.reads != 0 || r.restored != 1 {
		t.Fatal("decline must restore without inspection")
	}
}

// inspectInit is the read side of a confirmed reviewHost observation.
// Rebind on each request. Only complete facts can cross the handle lifetime.
// A zero status here denotes inventory availability, never a process exit.
func inspectInit(ctx context.Context, scope review.Scope, limits workspace.Limits) (onboarding.Inventory, int) {
	var empty onboarding.Inventory
	if ctx.Err() != nil {
		return empty, 130
	}
	roots, err := bindInit(scope)
	if err != nil {
		return empty, 3
	}
	inventory, scanErr := onboarding.Inspect(roots, limits)
	current := roots.Current()
	if err := roots.Close(); err != nil || !current || (scanErr != nil && scanErr != onboarding.ErrIncompleteInventory) {
		return empty, 3
	}
	if ctx.Err() != nil {
		return empty, 130
	}
	if scanErr != nil {
		return empty, 4
	}
	return inventory, 0
}

func TestInitDirectoryLookup(t *testing.T) {
	for _, tc := range []struct {
		args        []string
		exit, calls int
	}{
		{[]string{"--apply"}, 2, 0},
		{[]string{"--workspace", ".", "--name", "demo", "--repo", "app=bad\xff"}, 2, 0},
		{[]string{"--workspace", "bad\x00", "--name", "demo", "--repo", "app=app"}, 2, 0},
		{[]string{"--workspace", ".", "--name", "BAD", "--repo", "app=app"}, 2, 0},
		{[]string{"--workspace", ".", "--name", "demo", "--repo", "app=app", "--repo", "app=other"}, 2, 0},
		{[]string{"--workspace", ".", "--name", "demo", "--repo", "app=../other"}, 2, 0},
		{[]string{"--workspace", "/dest", "--name", "demo", "--repo", "app=/app"}, 0, 0},
		{[]string{"--workspace", "/dest", "--name", "demo", "--repo", "app=app"}, 3, 1},
		{[]string{"--workspace", ".", "--name", "demo", "--repo", "app=/app"}, 3, 1},
	} {
		calls := 0
		_, exit := parseInitArgs(tc.args, func() (string, error) {
			calls++
			return "", os.ErrNotExist
		})
		if exit != tc.exit || calls != tc.calls {
			t.Errorf("%q: exit %d, lookups %d", tc.args, exit, calls)
		}
	}
}

func TestInitMixedPaths(t *testing.T) {
	for _, tc := range []struct{ dest, repo, wantDest, wantRepo string }{
		{"/dest", "app", "/dest", "/base/app"},
		{"dest", "/app", "/base/dest", "/app"},
	} {
		in, exit := parseInitPreview("/base", []string{"--workspace", tc.dest, "--name", "demo", "--repo", "app=" + tc.repo})
		if exit != 0 || in.Scope.Destination != tc.wantDest || len(in.Scope.Bindings) != 1 || in.Scope.Bindings[0].Root != tc.wantRepo {
			t.Errorf("mixed paths %v: exit %d, scope %+v", tc, exit, in.Scope)
		}
	}
}
