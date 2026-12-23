//go:build darwin || linux

package discovery

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/Thingstead/thingstead-forge/internal/workspace"
)

func collectGo(t *testing.T, files map[string]string) GoInventory {
	t.Helper()
	root := t.TempDir()
	for name, content := range files {
		file := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	scope, err := workspace.BindOnboarding(t.TempDir(), []string{"demo/app=" + root})
	if err != nil {
		t.Fatal(err)
	}
	defer scope.Close()
	batches, err := CollectInputs(scope, workspace.DefaultLimits())
	if err != nil {
		t.Fatal(err)
	}
	return ReadGo(batches[0])
}

func TestGoInventory(t *testing.T) {
	const mod = "module demo.test/app\ngo 1.26.12\ntoolchain go1.26.13\n"
	got := collectGo(t, map[string]string{
		"go.mod":       mod,
		"tools/go.mod": "// module not-real\nmodule demo.test/tools\nreplace demo.test/dep => ../../outside\n",
		"go.work":      "use ../outside\n",
		"go.sum":       "never read this",
	})
	if !got.Complete || len(got.Components) != 2 || got.Components[0].Path != "go.mod" || got.Components[1].Path != "tools/go.mod" {
		t.Fatalf("17,23 nested modules %+v", got)
	}
	c := got.Components[0]
	if c.Minimum != "1.26.12" || c.Toolchain != "go1.26.13" || c.Digest != fmt.Sprintf("%x", sha256.Sum256([]byte(mod))) || got.Components[1].Minimum != "" {
		t.Fatal("18 declarations")
	}
	if len(got.Diagnostics) != 2 || got.Diagnostics[0] != (workspace.Diagnostic{Code: "workspace-marker-only", Path: "go.work"}) || got.Diagnostics[1] != (workspace.Diagnostic{Code: "ignored-replace", Path: "tools/go.mod"}) || len(got.Workspaces) != 1 || got.Workspaces[0].Path != "go.work" {
		t.Fatal("19,20 ignored references", got)
	}
	if len(got.Sums) != 1 || got.Sums[0] != (Source{Repository: "demo/app", Path: "go.sum"}) {
		t.Fatal("21 presence only")
	}
	bad := collectGo(t, map[string]string{"go.mod": "go 1.26.12", "tools/go.mod": mod})
	if bad.Complete || len(bad.Components) != 1 || bad.Components[0].Path != "tools/go.mod" || len(bad.Diagnostics) != 1 || bad.Diagnostics[0].Code != "invalid-or-unsupported-module" {
		t.Fatal("22 invalid module", bad)
	}
	if ReadGo(ReaderBatch{}).Complete {
		t.Fatal("incomplete batch")
	}
}

func TestGoInventorySixModules(t *testing.T) {
	files := map[string]string{}
	for _, p := range []string{"go.mod", "dev/aspire/lab/go.mod", "dev/aspire/x2/go.mod", "spikes/sf09a/catalog/go.mod", "spikes/sf09a/peer/go.mod", "spikes/sf09b/gopeer/go.mod"} {
		files[p] = "module demo.test/same\n"
	}
	got := collectGo(t, files)
	if !got.Complete || len(got.Components) != 6 {
		t.Fatal("24 expected six components", got)
	}
	for _, c := range got.Components {
		if c.Repository != "demo/app" || c.Stack != "go" || files[c.Path] == "" {
			t.Fatal("24 wrong tuple", c)
		}
		delete(files, c.Path)
	}
}

func TestGoInventoryConflictingReplacements(t *testing.T) {
	got := collectGo(t, map[string]string{
		"go.mod":       "module example.org/app\nreplace example.org/x => ../one\nreplace example.org/x => ../two\n",
		"tools/go.mod": "module example.org/tools\n",
	})
	want := workspace.Diagnostic{Path: "go.mod", Code: "invalid-or-unsupported-module"}
	if got.Complete || len(got.Components) != 1 || got.Components[0].Path != "tools/go.mod" ||
		len(got.Diagnostics) != 1 || got.Diagnostics[0] != want {
		t.Fatalf("expected only sibling facts and redacted diagnostic, got %+v", got)
	}
}
