//go:build darwin || linux

package workspace

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func bindReaderRoots(t *testing.T, root string) *OnboardingScope {
	t.Helper()
	other := t.TempDir()
	put(t, other, "go.work", []byte("go 1.26"))
	s, err := BindOnboarding(t.TempDir(), []string{"other=" + other, "app=" + root})
	must(t, err)
	t.Cleanup(func() { s.Close() })
	return s
}

func TestOnboardingBudget(t *testing.T) {
	for _, tc := range []struct {
		id, code, at string
		count, size  int
	}{
		{"09", "file-limit", "00/go.mod", 1, 1<<20 + 1},
		{"10", "depth-limit", strings.Repeat("d/", 12) + "go.mod", 1, 1},
		{"12", "byte-limit", "16/go.mod", 17, 1 << 20},
	} {
		t.Run(tc.id, func(t *testing.T) {
			root := t.TempDir()
			s := bindReaderRoots(t, root)
			for i := range tc.count {
				name := fmt.Sprintf("%02d/go.mod", i)
				if tc.id == "10" {
					name = tc.at
				}
				put(t, root, name, nil)
				must(t, os.Truncate(filepath.Join(root, name), int64(tc.size)))
			}
			inputs, err := s.scanInputs(DefaultLimits(), func(id, path string) {
				if id == "app" && path == tc.at {
					t.Fatal("oversized manifest opened")
				}
			})
			must(t, err)
			checkLimit(t, inputs[0], tc.code, tc.at)
			if len(inputs[1].Files) != 1 || string(inputs[1].Files[0].Data) != "go 1.26" {
				t.Fatal("other root lost")
			}
		})
	}
}

func TestOnboardingSelection(t *testing.T) {
	root := t.TempDir()
	s := bindReaderRoots(t, root)
	for _, name := range []string{".tforge/go.mod", "nested/.tforge/mise.toml", "other/.TFORGE/go.mod", "other/.GIT/go.mod", "node_modules/package.json", "vendor/go.mod", "go.sum"} {
		put(t, root, name, []byte("ignored"))
		must(t, os.Chmod(filepath.Join(root, name), 0))
	}
	for _, name := range []string{"go.mod", "go.work", "mise.toml", ".mise.toml"} {
		put(t, root, name, []byte("literal"))
	}
	files, err := s.ScanInputs(DefaultLimits())
	must(t, err)
	if len(files[0].Files) != 5 {
		t.Fatal("unexpected selection")
	}
	for _, f := range files[0].Files {
		if f.Path == "go.sum" {
			if f.Data != nil {
				t.Fatal("read presence marker")
			}
		} else if string(f.Data) != "literal" {
			t.Fatal("missing bytes")
		}
	}
	put(t, root, "nested/.tforge/workspace.yaml", nil)
	if got, err := s.ScanInputs(DefaultLimits()); err != errUnsafe || got != nil {
		t.Fatal("nested workspace admitted")
	}
}

func TestOnboardingCaseCollision(t *testing.T) {
	if distinctNames([]string{"app", "other", "APP"}) {
		t.Fatal("ambiguous listing")
	}
	root := t.TempDir()
	put(t, root, "app/go.mod", nil)
	if _, err := os.Stat(filepath.Join(root, "APP")); err == nil {
		t.Skip("filesystem aliases case variants")
	}
	put(t, root, "APP/go.mod", nil)
	if got, err := bindReaderRoots(t, root).ScanInputs(DefaultLimits()); err != errUnsafe || got != nil {
		t.Fatal("ambiguous scope retained")
	}
}

func TestOnboardingHardLinks(t *testing.T) {
	for _, when := range []string{"existing", "before-open", "single"} {
		t.Run(when, func(t *testing.T) {
			root := t.TempDir()
			outside := filepath.Join(t.TempDir(), "canary")
			manifest := filepath.Join(root, "go.mod")
			put(t, root, "go.mod", []byte("synthetic"))
			if when == "existing" {
				must(t, os.Link(manifest, outside))
			}
			reached := false
			got, err := bindReaderRoots(t, root).scanInputs(DefaultLimits(), func(id, path string) {
				if id != "app" || path != "go.mod" {
					return
				}
				reached = true
				if when == "existing" {
					t.Fatal("reached open for aliased file")
				}
				if when == "before-open" {
					must(t, os.Link(manifest, outside))
				}
			})
			if when == "single" {
				must(t, err)
				if !reached || len(got[0].Files) != 1 || string(got[0].Files[0].Data) != "synthetic" {
					t.Fatal("single-link content missing")
				}
			} else if err != errUnsafe || got != nil || reached != (when == "before-open") {
				t.Fatal("linked content admitted or mutation not exercised")
			}
		})
	}
}

func TestOnboardingAuthorityBeforeChildren(t *testing.T) {
	for _, dir := range []string{"!first", "zlast"} {
		for _, config := range []string{".tforge", ".TFORGE"} {
			t.Run(dir+"/"+config, func(t *testing.T) {
				root := t.TempDir()
				put(t, root, "nested/"+dir+"/go.mod", []byte("outside"))
				put(t, root, "nested/"+config+"/workspace.yaml", nil)
				got, err := bindReaderRoots(t, root).scanInputs(DefaultLimits(), func(id, path string) {
					if id == "app" && strings.HasPrefix(path, "nested/") {
						t.Fatal("entered child before authority check")
					}
				})
				if err != errUnsafe || got != nil {
					t.Fatal("nested workspace admitted")
				}
			})
		}
	}
}
