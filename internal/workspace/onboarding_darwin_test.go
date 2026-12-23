package workspace

import (
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/unix"
)

// Replace the parent's name for the duration of each probe. A lookup via
// the pinned descriptor must still see only the original directory.
func TestOnboardingPinnedParent(t *testing.T) {
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	parent := filepath.Join(base, "selected")
	held := filepath.Join(base, "held")
	replacement := filepath.Join(base, "other")
	for _, dir := range []string{parent + "/child", replacement + "/child", replacement + "/.tforge"} {
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	pinned, err := os.Open(parent)
	if err != nil {
		t.Fatal(err)
	}
	defer pinned.Close()
	want, err := os.Stat(parent + "/child")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"child", ".tforge"} {
		t.Run(name, func(t *testing.T) {
			rename := func(from, to string) {
				t.Helper()
				if err := os.Rename(from, to); err != nil {
					t.Fatal(err)
				}
			}
			probed := false
			child, err := onboardingLookup(pinned, name, func(dir int, component string, flags int, mode uint32) (int, error) {
				probed = true
				rename(parent, held)
				rename(replacement, parent)
				fd, err := unix.Openat(dir, component, flags, mode)
				rename(parent, replacement)
				rename(held, parent)
				return fd, err
			})
			if child != nil {
				defer child.Close()
			}
			if !probed {
				t.Fatal("probe skipped")
			}
			if name == ".tforge" {
				if child != nil || !os.IsNotExist(err) {
					t.Fatalf("expected missing marker in pinned parent, got %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			got, err := child.Stat()
			if err != nil || !os.SameFile(want, got) {
				t.Fatal("lookup escaped pinned parent")
			}
		})
	}
}
