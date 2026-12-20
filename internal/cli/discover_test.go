//go:build darwin || linux

package cli

import (
	"bytes"
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"

	"github.com/Thingstead/thingstead-forge/internal/discovery"
)

const reviewed = "../../docs/bootstrap/sf-05/reviewed.json"

func checkout(t *testing.T, reverse bool, manifest string, locks ...string) string {
	t.Helper()
	root := filepath.Join(t.TempDir(), "app=example")
	check(t, os.MkdirAll(filepath.Join(root, "web"), 0700))
	names := append([]string{"package.json"}, locks...)
	if reverse {
		slices.Reverse(names)
	}
	for _, name := range names {
		var data string
		if name == "package.json" {
			data = manifest
		}
		check(t, os.WriteFile(filepath.Join(root, "web", name), []byte(data), 0600))
	}
	return root
}

func discoverRun(t *testing.T, want int, args ...string) string {
	t.Helper()
	var out, diag bytes.Buffer
	code := Run(append([]string{"discover"}, args...), &out, &diag)
	failed := want == 2 || want == 3
	if code != want || (out.Len() == 0) != failed || (diag.Len() > 0) != failed || strings.Contains(out.String()+diag.String(), "SF05_CANARY") {
		t.Fatalf("exit %d, want %d, stdout %q stderr %q", code, want, out.String(), diag.String())
	}
	return out.String()
}

func TestDiscoverD01(t *testing.T) {
	var previous string
	for _, reverse := range []bool{false, true} {
		a := checkout(t, reverse, "{}", "package-lock.json", "pnpm-lock.yaml")
		b := checkout(t, reverse, "{}", "package-lock.json", "pnpm-lock.yaml")
		first, second := "demo/app="+a, "demo/lib="+b
		if reverse {
			first, second = second, first
		}
		args := []string{"--repo", first, "--repo", second, "--profile", reviewed}
		output := discoverRun(t, 0, append(args, "--format", "json")...)
		if strings.Count(output, "\n") != 1 || !strings.HasSuffix(output, "\n") || !json.Valid([]byte(output)) || reverse && output != previous {
			t.Fatal(output)
		}
		previous = output
		text := discoverRun(t, 0, args...)
		for _, part := range []string{"demo/app", "demo/lib", "web/package.json", "web/package-lock.json", "web/pnpm-lock.yaml", "ambiguous", "conflict=true", "effective=[pnpm]", "/spec/overrides/0/manager", "354bc8cf690994b5"} {
			if !strings.Contains(text, part) {
				t.Fatalf("missing %q in %s", part, text)
			}
		}
	}
}

func TestDiscoverD03(t *testing.T) {
	a := checkout(t, false, `{"token":"SF05_CANARY"`)
	b := checkout(t, false, "{}", "package-lock.json")
	args := []string{"--repo", "demo/lib=" + b, "--repo", "demo/app=" + a}
	var result discovery.Result
	check(t, json.Unmarshal([]byte(discoverRun(t, 4, append(args, "--format", "json")...)), &result))
	r := result.Repositories
	if result.Complete || len(r) != 2 || r[0].Complete || len(r[0].Components) != 0 || !r[1].Complete || len(r[1].Components) != 1 || r[1].Components[0].Manager.Resolution != "observed" {
		t.Fatal(result)
	}
	text := discoverRun(t, 4, args...)
	for _, part := range []string{"incomplete", "invalid-manifest", "demo/app", "demo/lib", "effective=[npm]"} {
		if !strings.Contains(text, part) {
			t.Fatal(text)
		}
	}
}

func TestDiscoverD02(t *testing.T) {
	root := checkout(t, false, "{}", "package-lock.json", "pnpm-lock.yaml")
	check(t, os.WriteFile(filepath.Join(root, "mise.toml"), []byte("SF05_CANARY"), 0600))
	before := snapshot(t, root)
	args := []string{"--repo", "demo/app=" + root}
	text := discoverRun(t, 0, args...)
	if !strings.Contains(text, "effective=[] resolution=ambiguous conflict=true") || !strings.Contains(text, "mise.toml") {
		t.Fatal(text)
	}
	var result discovery.Result
	check(t, json.Unmarshal([]byte(discoverRun(t, 0, append(args, "--format", "json")...)), &result))
	manager := result.Repositories[0].Components[0].Manager
	if !result.Complete || !manager.Conflict || manager.Resolution != "ambiguous" || len(manager.Effective) != 0 || !slices.Equal(manager.Observed, []string{"npm", "pnpm"}) {
		t.Fatal(manager)
	}
	if !maps.Equal(snapshot(t, root), before) {
		t.Fatal("checkout changed")
	}
}

func TestTopLevelHelp(t *testing.T) {
	for _, arg := range []string{"--help", "-h"} {
		var out, diag bytes.Buffer
		if Run([]string{arg}, &out, &diag) != 0 || diag.Len() != 0 || !strings.Contains(out.String(), discoverUsage) || !strings.Contains(out.String(), usage) {
			t.Fatalf("unexpected help %q %q", out.String(), diag.String())
		}
	}
}

func TestDiscoverD04(t *testing.T) {
	if help := discoverRun(t, 0, "--help"); !strings.Contains(help, "discover --repo") {
		t.Fatal(help)
	}
	for _, args := range [][]string{
		nil, {"--repo", "invalid"},
		{"--repo", "demo/app=SF05_CANARY", "--repo", "demo/app=duplicate"},
		{"--repo", "demo/app=SF05_CANARY", "--repo", "malformed"},
		{"--repo", "demo/app=SF05_CANARY", "--format", "json", "--format", "json"},
		{"--profile", "a", "--profile", "b"}, {"--format", "xml"}, {"--profile="}, {"--unknown"}, {"extra"},
	} {
		discoverRun(t, 2, args...)
	}
}

func TestDiscoverProfileBoundary(t *testing.T) {
	root := checkout(t, false, "{}")
	args := []string{"--repo", "demo/app=" + root, "--profile"}
	file := filepath.Join(t.TempDir(), "SF05_CANARY")
	valid, err := os.ReadFile(reviewed)
	check(t, err)
	exact := append(valid, bytes.Repeat([]byte(" "), (1<<20)-len(valid))...)
	check(t, os.WriteFile(file, exact, 0600))
	discoverRun(t, 0, append(args, file)...)
	// The unsafe entry would produce exit 3 if traversal preceded validation.
	check(t, os.Symlink(file, filepath.Join(root, "link")))
	for _, data := range [][]byte{nil, []byte(`{"secret":"SF05_CANARY"}`), append(exact, ' ')} {
		check(t, os.WriteFile(file, data, 0600))
		discoverRun(t, 2, append(args, file)...)
	}
}

func TestDiscoverUnsafeProfile(t *testing.T) {
	root := checkout(t, false, "{}")
	outside := t.TempDir()
	inside := filepath.Join(root, "web", "SF05_CANARY")
	check(t, os.WriteFile(inside, []byte("{}"), 0600))
	link := filepath.Join(outside, "link")
	target, err := filepath.Abs(reviewed)
	check(t, err)
	check(t, os.Symlink(target, link))
	fifo := filepath.Join(outside, "fifo")
	check(t, syscall.Mkfifo(fifo, 0600))
	alias := filepath.Join(outside, "alias")
	check(t, os.Symlink(root, alias))
	for _, path := range []string{inside, filepath.Join(alias, "web", "SF05_CANARY"), link, fifo, outside, filepath.Join(outside, "missing")} {
		discoverRun(t, 3, "--repo", "demo/app="+root, "--profile", path)
	}
}
