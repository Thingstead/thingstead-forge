//go:build darwin || linux

package discovery

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"github.com/Thingstead/thingstead-forge/internal/workspace"
)

func TestOnboardingReaderInputs(t *testing.T) {
	files := []string{"go.sum", "sub/go.sum", "go.mod", ".tool-versions", "node_modules/go.mod"}
	run := func() []ReaderBatch {
		root := t.TempDir()
		for _, name := range files {
			p := filepath.Join(root, name)
			if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(p, []byte("abc"), 0600); err != nil {
				t.Fatal(err)
			}
		}
		scope, err := workspace.BindOnboarding(t.TempDir(), []string{"app=" + root})
		if err != nil {
			t.Fatal(err)
		}
		defer scope.Close()
		batches, err := CollectInputs(scope, workspace.DefaultLimits())
		if err != nil {
			t.Fatal(err)
		}
		return batches
	}
	a := run()
	slices.Reverse(files)
	if !reflect.DeepEqual(a, run()) {
		t.Fatal("13 order dependent")
	}
	b := a[0]
	if len(b.Inputs) != 4 || !b.Complete {
		t.Fatal("14 unexpected selection")
	}
	if len(b.Diagnostics) != 1 || b.Diagnostics[0] != (workspace.Diagnostic{Code: "unsupported-hint", Path: ".tool-versions"}) {
		t.Fatal("16 optional diagnostic")
	}
	if b.Inputs[1].Path != "go.mod" || b.Inputs[1].Digest != "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad" || b.Inputs[1].Content() != "abc" {
		t.Fatal("content pin")
	}
	m, n := b.Inputs[2], b.Inputs[3]
	if m.Digest != "" || m.Content() != "" || n.Path != "sub/go.sum" || m.Path != "go.sum" {
		t.Fatal("marker")
	}
	if got := MergeSources([]Source{m.Source, n.Source}, []Source{m.Source}); !slices.Equal(got, []Source{m.Source, n.Source}) {
		t.Fatal("15 marker provenance")
	}
}
