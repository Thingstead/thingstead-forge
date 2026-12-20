//go:build darwin || linux

package workspace

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDecisionReplacement(t *testing.T) {
	for _, entry := range []string{".", "decisions", "decisions/D-001", "decisions/D-001/decision.yaml", "decisions/D-001/rationale.md"} {
		t.Run(entry, func(t *testing.T) {
			root := filepath.Join(t.TempDir(), "knowledge")
			if err := os.CopyFS(root, os.DirFS("../../docs/bootstrap/sf-07/knowledge")); err != nil {
				t.Fatal(err)
			}
			decision, prose, err := readDecision(root, "D-001", func() {
				path := filepath.Join(root, entry)
				if err := os.Rename(path, path+".old"); err != nil {
					t.Fatal(err)
				}
				// A link back to the original inode can fool a descriptor-only check.
				if err := os.Symlink(path+".old", path); err != nil {
					t.Fatal(err)
				}
			})
			if err != errUnsafe || decision != nil || prose != nil {
				t.Fatal("accepted replacement")
			}
		})
	}
}
