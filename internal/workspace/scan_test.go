//go:build darwin || linux

package workspace

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"syscall"
	"testing"
)

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestRejectEscapeAndOverlap(t *testing.T) {
	root, outside, overlap := t.TempDir(), t.TempDir(), t.TempDir()
	must(t, os.WriteFile(filepath.Join(outside, "package.json"), []byte("canary"), 0600))
	must(t, os.Mkdir(filepath.Join(overlap, "child"), 0700))
	must(t, os.Symlink(outside, filepath.Join(root, "web")))
	for _, tc := range []struct {
		name     string
		bindings []string
	}{
		{"A01", []string{"demo/app=" + root}},
		{"A09", []string{"demo/app=" + overlap, "demo/child=" + filepath.Join(overlap, "child")}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Scan(tc.bindings, DefaultLimits())
			if err != errUnsafe || got != nil {
				t.Fatalf("got %#v, %v", got, err)
			}
		})
	}
}

func put(t *testing.T, root, rel string, b []byte) {
	t.Helper()
	name := filepath.Join(root, rel)
	must(t, os.MkdirAll(filepath.Dir(name), 0700))
	must(t, os.WriteFile(name, b, 0600))
}

func one(t *testing.T, root string, limits Limits) Inventory {
	t.Helper()
	got, err := Scan([]string{"demo/app=" + root}, limits)
	must(t, err)
	if len(got) != 1 || got[0].ID != "demo/app" {
		t.Fatal("unexpected root")
	}
	return got[0]
}

func checkLimit(t *testing.T, got Inventory, code, rel string) {
	t.Helper()
	if got.Limit == nil || *got.Limit != (Diagnostic{code, rel}) || got.Files != nil {
		t.Fatalf("got limit %+v and %d files, want %s at %s and no files", got.Limit, len(got.Files), code, rel)
	}
}

func TestPassiveInventory(t *testing.T) {
	// A02, A03 and A08. Record only selected inputs and never run local tools.
	parent := t.TempDir()
	root := filepath.Join(parent, "work=tree")
	trap := []byte("#!/bin/sh\n: > \"$SF05_MARKER\"\n")
	marker := filepath.Join(parent, "invoked")
	t.Setenv("SF05_MARKER", marker)
	t.Setenv("PATH", parent)
	for _, command := range []string{"git", "node", "dotnet", "mise", "npm", "pnpm"} {
		must(t, os.WriteFile(filepath.Join(parent, command), trap, 0700))
	}
	for _, dir := range []string{root, filepath.Join(parent, "sibling")} {
		hook := ".git/hooks/post-checkout"
		put(t, dir, hook, trap)
		must(t, os.Chmod(filepath.Join(dir, hook), 0700))
	}
	put(t, parent, "sibling/yarn.lock", []byte("hidden"))
	for _, dir := range []string{".git", "node_modules", "bin", "obj", "dist", "coverage", ".venv", "vendor"} {
		put(t, root, dir+"/skip/package.json", []byte("{"))
		must(t, os.Symlink(parent, filepath.Join(root, dir, "link")))
	}
	put(t, root, "web/package.json", []byte("{}"))
	put(t, root, "web/package-lock.json", []byte("unread"))
	put(t, root, ".env", []byte("hidden"))
	put(t, root, "mise.toml", trap)
	put(t, root, "api/Test.csproj", []byte("<Project/>"))
	put(t, root, "api/Lib.fsproj", []byte("<Project/>"))
	limits := DefaultLimits()
	limits.TotalBytes = 22
	want := []File{
		{"api/Lib.fsproj", []byte("<Project/>")}, {"api/Test.csproj", []byte("<Project/>")},
		{"mise.toml", nil}, {"web/package-lock.json", nil}, {"web/package.json", []byte("{}")},
	}
	for range 2 {
		got := one(t, root, limits)
		if got.Limit != nil || !reflect.DeepEqual(got.Files, want) {
			t.Fatalf("unexpected inventory %+v", got)
		}
	}
	if _, err := os.Lstat(marker); !os.IsNotExist(err) {
		t.Fatal("hook or task ran")
	}
}

func TestDepthA04(t *testing.T) {
	root := t.TempDir()
	exact := strings.Repeat("a/", 11) + "package.json"
	put(t, root, exact, []byte("{}"))
	if got := one(t, root, DefaultLimits()); got.Limit != nil || len(got.Files) != 1 {
		t.Fatal("rejected depth 12")
	}
	over := strings.Repeat("a/", 12) + "package.json"
	put(t, root, over, nil)
	checkLimit(t, one(t, root, DefaultLimits()), "depth-limit", over)
}

func TestEntriesA05(t *testing.T) {
	root := t.TempDir()
	for i := 25000; i > 0; i-- {
		must(t, os.WriteFile(filepath.Join(root, fmt.Sprint(i)), nil, 0600))
	}
	if one(t, root, DefaultLimits()).Limit != nil {
		t.Fatal("rejected 25000 entries")
	}
	put(t, root, "0", nil)
	checkLimit(t, one(t, root, DefaultLimits()), "entry-limit", ".")
	// SF-21-11 shares the exact enumeration ceiling.
	got, err := bindReaderRoots(t, root).ScanInputs(DefaultLimits())
	must(t, err)
	checkLimit(t, got[0], "entry-limit", ".")
}

func TestDirectoryBudget(t *testing.T) {
	root := t.TempDir()
	put(t, root, ".git/ignored", nil)
	put(t, root, "a/package.json", nil)
	put(t, root, "b/package.json", nil)
	limits := DefaultLimits()
	limits.Entries = 4 // Three root entries, including .git, and one child.
	checkLimit(t, one(t, root, limits), "entry-limit", "b")
	limits.Entries++
	got := one(t, root, limits)
	if got.Limit != nil || len(got.Files) != 2 || got.Files[0].Data == nil {
		t.Fatal("empty manifest or count lost")
	}
}

func TestFileBudgetA06(t *testing.T) {
	root := t.TempDir()
	data := append([]byte("{}"), bytes.Repeat([]byte(" "), (1<<20)-2)...)
	put(t, root, "package.json", data)
	got := one(t, root, DefaultLimits())
	if got.Limit != nil || len(got.Files) != 1 || !bytes.Equal(got.Files[0].Data, data) {
		t.Fatal("rejected 1 MiB")
	}
	put(t, root, "package.json", append(data, ' '))
	checkLimit(t, one(t, root, DefaultLimits()), "file-limit", "package.json")
}

func TestTotalBudgetA07(t *testing.T) {
	root, good := t.TempDir(), t.TempDir()
	data := append([]byte("{}"), bytes.Repeat([]byte(" "), (1<<20)-2)...)
	for i := range 16 {
		put(t, root, fmt.Sprintf("%02d/package.json", i), data)
	}
	if got := one(t, root, DefaultLimits()); got.Limit != nil || len(got.Files) != 16 {
		t.Fatal("rejected 16 MiB")
	}
	put(t, good, "package.json", data)
	for _, over := range [][]byte{{' '}, data} {
		put(t, root, "16/package.json", over)
		got, err := Scan([]string{"z=" + good, "a=" + root}, DefaultLimits())
		must(t, err)
		if len(got) != 2 || got[0].ID != "a" || got[1].ID != "z" || got[1].Limit != nil || len(got[1].Files) != 1 {
			t.Fatal("roots did not resolve independently")
		}
		checkLimit(t, got[0], "byte-limit", "16/package.json")
	}
}

func TestUnsafeInputsA10(t *testing.T) {
	root := t.TempDir()
	must(t, syscall.Mkfifo(filepath.Join(root, "package.json"), 0600))
	for _, binding := range []string{"demo=" + root, "demo=" + filepath.Join(root, "missing")} {
		got, err := Scan([]string{binding}, DefaultLimits())
		if err != errUnsafe || got != nil {
			t.Fatal("expected sanitized error")
		}
	}
}

func TestReplaceBeforeOpen(t *testing.T) {
	for _, target := range []string{"web", "web/package.json", "parent-during-file-open", "file-to-fifo", "same-root-link"} {
		t.Run(target, func(t *testing.T) {
			root, outside := t.TempDir(), t.TempDir()
			put(t, root, "web/package.json", []byte("{}"))
			put(t, outside, "package.json", []byte("canary"))
			swapped := false
			hook := func(id, rel string) {
				if (target == "web") != (rel == "web") {
					return
				}
				swapped = true
				name := filepath.Join(root, rel)
				dest := filepath.Join(outside, "package.json")
				if target == "parent-during-file-open" || target == "web" {
					name = filepath.Join(root, "web")
					dest = outside
				}
				must(t, os.Rename(name, name+".old"))
				if target == "file-to-fifo" {
					must(t, syscall.Mkfifo(name, 0600))
					return
				}
				if target == "same-root-link" {
					dest = "package.json.old"
				}
				must(t, os.Symlink(dest, name))
			}
			got, err := scan([]string{"repo=" + root}, DefaultLimits(), hook)
			if !swapped || err != errUnsafe || got != nil {
				t.Fatal("path replacement was not rejected")
			}
		})
	}
}

func TestGrowthAfterStat(t *testing.T) {
	for _, code := range []string{"file-limit", "byte-limit"} {
		root := t.TempDir()
		put(t, root, "package.json", []byte("{}"))
		limits := DefaultLimits()
		if code == "file-limit" {
			limits.FileBytes = 2
		} else {
			limits.TotalBytes = 2
		}
		got, err := scan([]string{"demo=" + root}, limits, func(id, rel string) {
			put(t, root, rel, []byte("{} "))
		})
		must(t, err)
		checkLimit(t, got[0], code, "package.json")
	}
}

func TestBindingsAndLimits(t *testing.T) {
	a, b := t.TempDir(), t.TempDir()
	for _, bindings := range [][]string{nil, {"a=" + a, "a=" + b}, {"a/b/c=" + a}, {"../demo=" + a}, {"=dir"}, {"app="}, {"app"}} {
		if _, err := Scan(bindings, DefaultLimits()); err != ErrInvalidBinding {
			t.Errorf("accepted %v", bindings)
		}
	}
	alias := filepath.Join(b, "alias")
	must(t, os.Symlink(a, alias))
	for _, bindings := range [][]string{{"a=" + a, "b=" + a}, {"app=" + alias}} {
		if _, err := Scan(bindings, DefaultLimits()); err != errUnsafe {
			t.Fatal("accepted aliased root")
		}
	}
	for _, limits := range []Limits{{Depth: 13}, {Entries: 25001}, {FileBytes: 1<<20 + 1}, {TotalBytes: 16<<20 + 1}, {Depth: -1}} {
		if _, err := Scan([]string{"a=" + a}, limits); err == nil {
			t.Fatal("accepted unsafe limit")
		}
	}
}
