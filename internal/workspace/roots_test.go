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
		if _, err := readOnce(pair[0], pair[1], "item"); err == nil {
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
	if _, err := readOnce(prod, alias+"/../tap", "item"); err == nil {
		t.Fatal("accepted ambiguous, overlapping path")
	}
	if _, err := readOnce(prod, filepath.Join(parent, "missing")+"/../tap", "item"); err == nil {
		t.Fatal("accepted missing ancestor")
	}
}

func TestFormulaBoundaries(t *testing.T) {
	prod, tap := t.TempDir(), t.TempDir()
	dir := filepath.Join(tap, "Formula")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	data, err := readOnce(prod, tap, "item")
	if err != nil || data != nil {
		t.Fatal("missing file", err)
	}
	file := filepath.Join(dir, "item.rb")
	for _, size := range []int{0, 65536} {
		if err := os.WriteFile(file, make([]byte, size), 0600); err != nil {
			t.Fatal(err)
		}
		data, err = readOnce(prod, tap, "item")
		if err != nil || data == nil || len(data) != size {
			t.Fatal("file size", size, err)
		}
	}
	if err := os.Symlink("item.rb", filepath.Join(dir, "alias.rb")); err != nil {
		t.Fatal(err)
	}
	if _, err := readOnce(prod, tap, "alias"); err == nil {
		t.Fatal("accepted symlink to sibling")
	}
}

func readOnce(producer, tap, subject string) ([]byte, error) {
	roots, err := BindFormula(producer, tap)
	if err != nil {
		return nil, err
	}
	defer roots.Close()
	return roots.ReadFormula(subject)
}

func TestReplaceRootDuringOpen(t *testing.T) {
	for _, role := range []string{"producer", "tap"} {
		t.Run(role, func(t *testing.T) {
			parent := t.TempDir()
			prod, tap := filepath.Join(parent, "producer"), filepath.Join(parent, "tap")
			if err := os.Mkdir(prod, 0700); err != nil {
				t.Fatal(err)
			}
			writeTap := func() {
				if err := os.MkdirAll(filepath.Join(tap, "Formula"), 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(tap, "Formula", "item.rb"), []byte("same bytes"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			writeTap()
			roots, err := BindFormula(prod, tap)
			if err != nil {
				t.Fatal(err)
			}
			defer roots.Close()
			var probe *os.File
			data, err := roots.readFormula("item", func(path string, flags int, mode os.FileMode) (*os.File, error) {
				name := filepath.Join(parent, role)
				if err := os.Rename(name, name+".old"); err != nil {
					t.Fatal(err)
				}
				if role == "tap" {
					writeTap()
				} else if err := os.Mkdir(prod, 0700); err != nil {
					t.Fatal(err)
				}
				file, err := roots.tap.root.OpenFile(path, flags, mode)
				if err != nil {
					t.Fatal(err)
				}
				// A duplicate descriptor shares the offset even after the reader closes.
				fd, err := syscall.Dup(int(file.Fd()))
				if err != nil {
					t.Fatal(err)
				}
				probe = os.NewFile(uintptr(fd), "probe")
				t.Cleanup(func() { probe.Close() })
				return file, nil
			})
			if err != errUnsafe || data != nil || probe == nil {
				t.Fatalf("replacement returned %q, %v", data, err)
			}
			if n, err := probe.Seek(0, 1); err != nil || n != 0 {
				t.Fatalf("read after replacement: offset %d, %v", n, err)
			}
		})
	}
}
