//go:build darwin || linux

package mcp_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type workspace struct {
	root, bin, version, formula string
	cli, serve                  []string
}

func prepare(t *testing.T, bin, version string, reverse bool, f fixture, matching string) *workspace {
	t.Helper()
	root := filepath.Join(t.TempDir(), "CANARY parent")
	app, tap := root+"/app", root+"/tap"
	formula := tap + "/Formula/git-shelf.rb"
	for _, dir := range []string{root + "/bin", app, tap} {
		check(t, os.MkdirAll(dir, 0700))
	}
	if f.ID == "escape" {
		check(t, os.Mkdir(root+"/outside", 0700))
		check(t, os.WriteFile(root+"/outside/git-shelf.rb", []byte(matching), 0600))
		check(t, os.Symlink("../outside", tap+"/Formula"))
	} else if f.Formula != "" || f.Repeat > 0 {
		check(t, os.Mkdir(tap+"/Formula", 0700))
		check(t, os.WriteFile(formula, []byte(f.Formula+strings.Repeat("x", f.Repeat)), 0600))
	}
	tapID := "homebrew-tap"
	switch f.ID {
	case "missing-root":
		check(t, os.Remove(app))
	case "overlap":
		app = root
	case "duplicate-id":
		tapID = "git-shelf"
	}
	args := []string{"git-shelf", "--repo", "git-shelf=" + app, "--repo", tapID + "=" + tap}
	if reverse {
		args[2], args[4] = args[4], args[2]
	}
	if f.ID != "missing-source" {
		args = append(args, "--source", "Thingstead/git-shelf")
	}
	cli := append([]string{"explain"}, args...)
	serve := append([]string{"mcp", "serve"}, args...)
	if f.ID == "invalid-format" {
		cli = append(cli, "--format", "xml")
		serve = append(serve, "--format", "xml")
	} else {
		cli = append(cli, "--format", "json")
	}
	return &workspace{root, bin, version, formula, cli, serve}
}

func (w *workspace) traps(t *testing.T) {
	for _, repo := range []string{"app", "tap"} {
		check(t, os.MkdirAll(w.root+"/"+repo+"/.git/hooks", 0700))
	}
	for _, name := range []string{"bin/git", "bin/ruby", "bin/brew", "app/.git/hooks/post-checkout", "tap/.git/hooks/post-checkout"} {
		check(t, os.WriteFile(w.root+"/"+name, []byte("#!/bin/sh\n: > \"$HOME/TRIGGERED\"\nexit 1\n"), 0700))
	}
}

func (w *workspace) sibling(t *testing.T, deny bool) {
	dir := w.root + "/private-service"
	check(t, os.MkdirAll(dir+"/Formula", 0700))
	path := dir + "/Formula/git-shelf.rb"
	check(t, os.WriteFile(path, []byte("raise 'CANARY'\n"), 0600))
	if deny {
		before := w.snapshot(t)
		t.Cleanup(func() { equal(t, w.snapshot(t), before) })
		check(t, os.Chmod(dir, 0))
		t.Cleanup(func() { check(t, os.Chmod(dir, 0700)) })
		if _, err := os.ReadFile(path); !os.IsPermission(err) {
			t.Fatal("C02 needs a nonprivileged user denied access to the sibling")
		}
	}
}

type entry struct {
	mode fs.FileMode
	data string
}

func (w *workspace) snapshot(t *testing.T) map[string]entry {
	t.Helper()
	result := map[string]entry{}
	check(t, filepath.WalkDir(w.root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		e := entry{mode: info.Mode()}
		switch {
		case e.mode.IsRegular():
			b, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			e.data = string(b)
		case e.mode&fs.ModeSymlink != 0:
			e.data, err = os.Readlink(path)
			if err != nil {
				return err
			}
		}
		result[path] = e
		if path == w.root+"/private-service" && e.mode.Perm() == 0 {
			return filepath.SkipDir
		}
		return nil
	}))
	return result
}
