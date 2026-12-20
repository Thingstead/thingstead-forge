//go:build darwin || linux

package workspace

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestUnsafePaths(t *testing.T) {
	parent := t.TempDir()
	prod, tap := filepath.Join(parent, "producer"), filepath.Join(parent, "tap")
	for _, name := range []string{prod, tap, filepath.Join(tap, "Formula")} {
		if err := os.Mkdir(name, 0700); err != nil {
			t.Fatal(err)
		}
	}
	fifo := filepath.Join(tap, "Formula", "item.rb")
	if err := syscall.Mkfifo(fifo, 0600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(parent, "alias")
	if err := os.Symlink(tap, link); err != nil {
		t.Fatal(err)
	}
	for _, pair := range [][2]string{{prod, tap}, {tap, tap}, {parent, tap}, {tap, parent}, {prod, link}, {fifo, tap}} {
		if _, err := ReadFormula(pair[0], pair[1], "item"); err == nil {
			t.Errorf("accepted unsafe roots %q", pair)
		}
	}
}

func TestRootResolution(t *testing.T) {
	parent := t.TempDir()
	prod := filepath.Join(parent, "prod")
	tap := filepath.Join(parent, "tap")
	for _, path := range []string{prod, tap, filepath.Join(prod, "nested"), filepath.Join(prod, "tap")} {
		if err := os.Mkdir(path, 0700); err != nil {
			t.Fatal(err)
		}
	}
	alias := filepath.Join(parent, "alias")
	if err := os.Symlink(filepath.Join(prod, "nested"), alias); err != nil {
		t.Fatal(err)
	}
	// alias/../tap is within prod. Cleaning the string would silently bind a different tap.
	if _, err := ReadFormula(prod, alias+"/../tap", "item"); err == nil {
		t.Fatal("accepted ambiguous, overlapping path")
	}
	if _, err := ReadFormula(prod, filepath.Join(parent, "missing")+"/../tap", "item"); err == nil {
		t.Fatal("accepted missing ancestor")
	}
}

func TestFormulaBoundaries(t *testing.T) {
	prod, tap := t.TempDir(), t.TempDir()
	dir := filepath.Join(tap, "Formula")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	data, err := ReadFormula(prod, tap, "item")
	if err != nil || data != nil {
		t.Fatal("missing file", err)
	}
	file := filepath.Join(dir, "item.rb")
	for _, size := range []int{0, 65536} {
		if err := os.WriteFile(file, make([]byte, size), 0600); err != nil {
			t.Fatal(err)
		}
		data, err = ReadFormula(prod, tap, "item")
		if err != nil || data == nil || len(data) != size {
			t.Fatal("file size", size, err)
		}
	}
	if err := os.Symlink("item.rb", filepath.Join(dir, "alias.rb")); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadFormula(prod, tap, "alias"); err == nil {
		t.Fatal("accepted symlink to sibling")
	}
}
