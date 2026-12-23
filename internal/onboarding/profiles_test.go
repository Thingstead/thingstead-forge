//go:build darwin || linux

package onboarding

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/Thingstead/thingstead-forge/internal/workspace"
)

func TestProfileSourceBoundary(t *testing.T) {
	app := t.TempDir()
	selection, err := workspace.Bind([]string{"demo/app=" + app})
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile("../../docs/bootstrap/sf-05/reviewed.json")
	if err != nil {
		t.Fatal(err)
	}
	pin := fmt.Sprintf("%x", sha256.Sum256(data))
	outside := filepath.Join(t.TempDir(), "reviewed.json")
	inside := filepath.Join(app, "reviewed.json")
	for _, path := range []string{outside, inside} {
		if err := os.WriteFile(path, data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	source := ProfileSource{ID: "reviewed", Path: outside, Digest: pin}
	graph, err := LoadProfiles(selection, []ProfileSource{source})
	if err != nil || len(graph) != 1 || graph[0].Digest != pin {
		t.Fatalf("external profile: %v", err)
	}
	// SF-24-09. Identical pinned bytes inside the checkout must never enter Rune.
	local := ProfileSource{ID: "local", Path: inside, Digest: pin}
	if graph, err := LoadProfiles(selection, []ProfileSource{source, local}); err == nil || graph != nil {
		t.Fatal("checkout profile or partial graph accepted")
	}
	if err := os.WriteFile(outside, append(data, ' '), 0600); err != nil {
		t.Fatal(err)
	}
	if graph, err := LoadProfiles(selection, []ProfileSource{source}); err == nil || graph != nil {
		t.Fatal("changed bytes accepted")
	}
}

func TestReplacedCheckoutProfile(t *testing.T) {
	root := t.TempDir()
	app := filepath.Join(root, "app")
	if err := os.Mkdir(app, 0700); err != nil {
		t.Fatal(err)
	}
	selection, err := workspace.Bind([]string{"demo/app=" + app})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(app, app+".old"); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(app, 0700); err != nil {
		t.Fatal(err)
	}
	local := writeProfile(t, app, "base")
	if graph, err := LoadProfiles(selection, []ProfileSource{local}); err == nil || graph != nil {
		t.Fatal("accepted pinned bytes from replacement checkout")
	}
}

func writeProfile(t *testing.T, dir, id string) ProfileSource {
	t.Helper()
	data := []byte(fmt.Sprintf(`{"apiVersion":"factory/v1alpha1","kind":"Profile","metadata":{"name":"%s"},"spec":{"practices":[]}}`, id))
	path := filepath.Join(dir, id+".json")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	return ProfileSource{ID: id, Path: path, Digest: fmt.Sprintf("%x", sha256.Sum256(data))}
}

func TestCheckoutChangesDuringLoad(t *testing.T) {
	root := t.TempDir()
	sources := []ProfileSource{writeProfile(t, root, "first"), writeProfile(t, root, "second")}
	for _, when := range []string{"unchanged", "between", "after"} {
		t.Run(when, func(t *testing.T) {
			app := filepath.Join(t.TempDir(), "app")
			if err := os.Mkdir(app, 0700); err != nil {
				t.Fatal(err)
			}
			selection, err := workspace.Bind([]string{"demo/app=" + app})
			if err != nil {
				t.Fatal(err)
			}
			successful := 0
			graph, err := loadProfiles(selection, sources, func(path string) ([]byte, error) {
				data, err := selection.ReadProfile(path)
				if err != nil {
					return nil, err
				}
				successful++
				if (successful == 1 && when == "between") || (successful == 2 && when == "after") {
					if err := os.Rename(app, app+".old"); err != nil {
						t.Fatal(err)
					}
					if err := os.Mkdir(app, 0700); err != nil {
						t.Fatal(err)
					}
				}
				return data, nil
			})
			if when == "unchanged" {
				if err != nil || len(graph) != 2 {
					t.Fatalf("external sources rejected: %v", err)
				}
				return
			}
			if err == nil || graph != nil || (when == "between" && successful != 1) || (when == "after" && successful != 2) {
				t.Fatalf("unexpected result after %d successful reads: %v", successful, err)
			}
		})
	}
}

func TestRedirectedCheckoutAncestor(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"original", "replacement"} {
		if err := os.MkdirAll(filepath.Join(root, name, "app"), 0700); err != nil {
			t.Fatal(err)
		}
	}
	link := filepath.Join(root, "active")
	if err := os.Symlink("original", link); err != nil {
		t.Fatal(err)
	}
	app := filepath.Join(link, "app")
	selection, err := workspace.Bind([]string{"demo/app=" + app})
	if err != nil {
		t.Fatal(err)
	}
	external := writeProfile(t, root, "base")
	if graph, err := LoadProfiles(selection, []ProfileSource{external}); err != nil || len(graph) != 1 {
		t.Fatalf("unchanged binding failed: %v", err)
	}
	if err := os.Remove(link); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("replacement", link); err != nil {
		t.Fatal(err)
	}
	local := writeProfile(t, app, "local")
	if data, err := selection.ReadProfile(local.Path); err == nil || data != nil {
		t.Fatal("read profile under redirected checkout")
	}
}
