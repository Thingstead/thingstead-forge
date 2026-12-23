//go:build darwin || linux

package workspace

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestOnboardingScope(t *testing.T) {
	base := t.TempDir()
	parent, independent := filepath.Join(base, "parent"), filepath.Join(base, "other")
	app, api := filepath.Join(parent, "app"), filepath.Join(parent, "api")
	seed := filepath.Join(app, ".tforge")
	for _, d := range []string{independent, seed, filepath.Join(app, "tools"), api, filepath.Join(parent, ".tforge", "repo"), filepath.Join(parent, "private")} {
		if err := os.MkdirAll(d, 0700); err != nil {
			t.Fatal(err)
		}
	}
	for _, p := range []string{filepath.Join(seed, "project.yaml"), filepath.Join(seed, "design.yaml"), filepath.Join(app, "mise.toml")} {
		if err := os.WriteFile(p, []byte("inert"), 0000); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Chmod(filepath.Join(parent, "private"), 0000); err != nil {
		t.Fatal(err)
	}
	// SF-21-01, 02 and 08. The two layouts supply identical logical roots.
	for _, w := range []string{parent, independent} {
		ids := []string{"api=" + api, "app=" + app}
		if w == independent {
			slices.Reverse(ids)
		}
		s, err := BindOnboarding(w, ids)
		if err != nil {
			t.Fatal(err)
		}
		if !s.Current() || !slices.Equal(s.IDs(), []string{"api", "app"}) {
			t.Error("unexpected selection")
		}
		if err := s.Close(); err != nil {
			t.Fatal(err)
		}
		if s.Current() {
			t.Fatal("closed roots still valid")
		}
	}
	for _, tc := range []struct {
		name, w  string
		bindings []string
		want     error
	}{
		{"SF-21-03", parent, []string{"app=" + app, "tools=" + app + "/tools"}, errUnsafe},
		{"SF-21-04", parent, []string{"app=" + api, "api=" + api}, errUnsafe},
		{"SF-21-05", app + "/tools", []string{"app=" + app}, errUnsafe},
		{"SF-21-06", parent, []string{"repo=" + parent + "/.tforge/repo"}, errUnsafe},
		{"mixed", parent, []string{"app=" + app, "api=" + independent}, errUnsafe},
		{"equal", app, []string{"app=" + app}, errUnsafe},
		{"syntax first", base + "/missing", []string{"app=" + app, "app=" + api}, ErrInvalidBinding},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if s, err := BindOnboarding(tc.w, tc.bindings); err != tc.want || s != nil {
				t.Fatalf("got %v", err)
			}
		})
	}
}

func TestOnboardingRedirect(t *testing.T) {
	w := t.TempDir()
	app := w + "/child/app"
	if err := os.MkdirAll(app, 0700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{app, w + "/child", w + "/.tforge", app + "/.tforge"} {
		t.Run(filepath.Base(name), func(t *testing.T) {
			s, err := BindOnboarding(w, []string{"app=" + app})
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			if name == app || name == w+"/child" {
				if err := os.Rename(name, name+".old"); err != nil {
					t.Fatal(err)
				}
				defer os.Rename(name+".old", name)
			}
			if err := os.Symlink(name+".old", name); err != nil {
				t.Fatal(err)
			}
			defer os.Remove(name)
			if s.Current() {
				t.Fatal("link substitution retained authority")
			}
			if _, err := BindOnboarding(w, []string{"app=" + app}); err != errUnsafe {
				t.Fatal("link accepted")
			}
		})
	}
}

func TestOnboardingNestedAuthority(t *testing.T) {
	w := t.TempDir()
	app := w + "/child/app"
	for _, d := range []string{app, w + "/child"} {
		if err := os.MkdirAll(d+"/.tforge", 0700); err != nil {
			t.Fatal(err)
		}
		marker := d + "/.tforge/workspace.yaml"
		if err := os.WriteFile(marker, nil, 0000); err != nil {
			t.Fatal(err)
		}
		if _, err := BindOnboarding(w, []string{"app=" + app}); err != errUnsafe {
			t.Fatal("nested marker accepted")
		}
		if err := os.Remove(marker); err != nil {
			t.Fatal(err)
		}
	}
}

func TestOnboardingReplacement(t *testing.T) {
	w := t.TempDir()
	app := w + "/app"
	if err := os.Mkdir(app, 0700); err != nil {
		t.Fatal(err)
	}
	s, err := BindOnboarding(w, []string{"app=" + app})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := os.Rename(app, app+".old"); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(app, 0700); err != nil {
		t.Fatal(err)
	}
	if s.Current() {
		t.Fatal("replacement directory retained scope")
	}
}

func TestOnboardingPreservesCanaries(t *testing.T) {
	w := t.TempDir()
	app := w + "/app"
	for _, d := range []string{app + "/.tforge", w + "/.tforge", w + "/private"} {
		if err := os.MkdirAll(d, 0700); err != nil {
			t.Fatal(err)
		}
	}
	canaries := []string{app + "/.tforge/project.yaml", app + "/.tforge/design.yaml", w + "/.tforge/project.yaml", app + "/mise.toml", w + "/private/canary"}
	for _, p := range canaries {
		if err := os.WriteFile(p, []byte("unchanged"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	s, err := BindOnboarding(w, []string{"app=" + app})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	for _, p := range canaries {
		if b, err := os.ReadFile(p); err != nil || string(b) != "unchanged" {
			t.Fatal("canary modified")
		}
	}
}
