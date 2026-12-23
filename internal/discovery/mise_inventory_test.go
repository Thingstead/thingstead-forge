//go:build darwin || linux

package discovery

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Thingstead/thingstead-forge/internal/workspace"
)

func TestMiseInventory(t *testing.T) {
	const shared = "[tools]\ngo = \"1.26.12\"\n[tasks.canary]\nrun = \"DO_NOT_EXECUTE\"\n"
	for _, tc := range []struct {
		name, body, extraPath, extraBody, code string
		count                                  int
	}{
		{"SF-21-25", shared, "", "", "task-ignored", 1},
		{"SF-21-26", "[tools]\nnode='20'", "web/.mise.toml", "[tools]\nnode='24'", "", 2},
		{"SF-21-27", "[tools]\ngo='1.26'", ".mise.toml", "[tools]\ngo='1.25'", "conflicting-hints", 2},
		{"SF-21-28", "[tools]\ngo='{{env.SENTINEL}}'", "", "", "unsupported-hint", 0},
		{"SF-21-29", "[tools]\ngo='1.26'\n[env]\nTOKEN='SENTINEL'", "", "", "env-ignored", 1},
		{"SF-21-30", "include = ['../SENTINEL']\n[tools]\nnode='24'", "", "", "include-ignored", 1},
		{"SF-21-31", "[tools]\nnode=['24']", "", "", "unsupported-hint", 0},
		{"SF-21-32", "[tools]\ngo='1'\ngo='2'", "", "", "invalid-or-unsupported-mise", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			for name, data := range map[string]string{"mise.toml": tc.body, tc.extraPath: tc.extraBody} {
				if name == "" {
					continue
				}
				p := filepath.Join(root, name)
				if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(p, []byte(data), 0600); err != nil {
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
			got := ReadMise(batches[0])
			if strings.Contains(fmt.Sprint(got), "SENTINEL") || strings.Contains(fmt.Sprint(got), "DO_NOT_EXECUTE") {
				t.Fatal("leaked contents")
			}
			if got.Complete != (tc.name != "SF-21-32") || len(got.Hints) != tc.count {
				t.Fatal("wrong inventory")
			}
			if tc.code == "" {
				if len(got.Diagnostics) != 0 {
					t.Fatal("unexpected diagnostic")
				}
			} else if len(got.Diagnostics) != 1 || got.Diagnostics[0].Code != tc.code {
				t.Fatal("wrong diagnostic")
			}
			switch tc.name {
			case "SF-21-25":
				h := got.Hints[0]
				if h.Tool != "go" || h.Value != "1.26.12" || h.Path != "mise.toml" || h.Directory != "." || h.Repository != "demo/app" || h.Digest != "dc4c8e484189e0d64952f25a669f7f65938aecb1606d192848c982ace7de0f45" {
					t.Fatal("shared projection")
				}
			case "SF-21-26":
				if got.Hints[1].Directory != "web" || got.Hints[1].Value != "24" || got.Hints[1].Tool != "node" {
					t.Fatal("child scope")
				}
			case "SF-21-27":
				a, b := got.Hints[0], got.Hints[1]
				if a.Path == b.Path || a.Digest == b.Digest || a.Value == b.Value || a.Directory != b.Directory {
					t.Fatal("lost conflict")
				}
			}
		})
	}
	if ReadMise(ReaderBatch{}).Complete {
		t.Fatal("incomplete batch")
	}
}
