//go:build darwin || linux

package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func snapshot(t *testing.T, root string) map[string]string {
	t.Helper()
	result := map[string]string{}
	check(t, filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		var data []byte
		switch {
		case info.Mode().IsRegular():
			data, err = os.ReadFile(path)
		case info.Mode()&os.ModeSymlink != 0:
			var target string
			target, err = os.Readlink(path)
			data = []byte(target)
		}
		result[path] = fmt.Sprintf("%v %s", info.Mode(), data)
		return err
	}))
	return result
}

type fixture struct {
	ID, Formula, Observation string
	Exit, Repeat             int
}

func invoke(t *testing.T, c fixture, match string, reverse bool) string {
	t.Helper()
	root := t.TempDir()
	prod := filepath.Join(root, "git-shelf")
	tap := filepath.Join(root, "tap=example")
	check(t, os.Mkdir(prod, 0700))
	check(t, os.Mkdir(tap, 0700))
	formula := filepath.Join(tap, "Formula")
	hooks := filepath.Join(tap, ".git", "hooks")
	check(t, os.MkdirAll(hooks, 0700))
	marker := filepath.Join(root, "invoked")
	t.Setenv("SF04_MARKER", marker)
	check(t, os.WriteFile(filepath.Join(hooks, "post-checkout"), []byte("#!/bin/sh\n: > \"$SF04_MARKER\"\n"), 0700))
	args := []string{"explain", "git-shelf", "--repo", "git-shelf=" + prod, "--repo", "homebrew-tap=" + tap, "--source", "Thingstead/git-shelf"}
	if reverse {
		args[3], args[5] = args[5], args[3]
	}
	format := "json"
	switch c.ID {
	case "escape":
		outside := filepath.Join(root, "outside")
		check(t, os.Symlink(outside, formula))
		formula = outside
		c.Formula = match
	case "missing-root":
		check(t, os.Remove(prod))
	case "duplicate-id":
		args[5] = "git-shelf=" + tap
	case "missing-source":
		args = args[:6]
	case "invalid-format":
		format = "xml"
		args = append(args, "--format", "xml")
	case "overlap":
		args[3] = "git-shelf=" + root
	}
	if c.Repeat != 0 {
		c.Formula = strings.Repeat("x", c.Repeat)
	}
	if c.Formula != "" {
		check(t, os.Mkdir(formula, 0700))
		check(t, os.WriteFile(filepath.Join(formula, "git-shelf.rb"), []byte(c.Formula), 0600))
	}
	before := snapshot(t, root)
	var result string
	for _, asJSON := range []bool{false, true} {
		var out, diag bytes.Buffer
		params := args
		if asJSON && format == "json" {
			params = append(args, "--format", "json")
		}
		code := Run(params, &out, &diag)
		if code != c.Exit || strings.Contains(out.String()+diag.String(), root) {
			t.Fatalf("code %d stdout=%q stderr=%q", code, out.String(), diag.String())
		}
		if _, err := os.Lstat(marker); !os.IsNotExist(err) {
			t.Fatal("hook marker present or inaccessible")
		}
		if !reflect.DeepEqual(before, snapshot(t, root)) {
			t.Fatal("input tree changed")
		}
		if code != 0 {
			if out.Len() != 0 || diag.Len() == 0 {
				t.Fatal("incorrect error streams")
			}
			continue
		}
		if diag.Len() != 0 || !strings.HasSuffix(out.String(), "\n") {
			t.Fatal("incorrect success streams")
		}
		if asJSON {
			result = out.String()
			if c.Observation != "matched" {
				expected := fmt.Sprintf(`{"schemaVersion":"v1alpha1","subject":"git-shelf","tap":"homebrew-tap","observation":"%s","relationships":[],"verification":{"reference":"unknown","installation":"unknown","publication":"unknown"}}`, c.Observation)
				assertJSON(t, result, expected)
			}
		} else {
			text := out.String()
			for _, want := range []string{"git-shelf", "homebrew-tap", "Installation unknown", "Publication unknown"} {
				if !strings.Contains(text, want) {
					t.Fatalf("missing %q in %s", want, text)
				}
			}
			if c.Observation == "matched" {
				if !strings.Contains(text, "homebrew-tap distributes git-shelf") || !strings.Contains(text, "SHA256 ") {
					t.Fatal(text)
				}
			} else if !strings.Contains(text, c.Observation) || strings.Contains(text, "distributes") {
				t.Fatal(text)
			}
		}
	}
	return result
}

func assertJSON(t *testing.T, actual, expected string) {
	t.Helper()
	var got, want any
	check(t, json.Unmarshal([]byte(actual), &got))
	check(t, json.Unmarshal([]byte(expected), &want))
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %s, want %s", actual, expected)
	}
}

func TestManifest(t *testing.T) {
	data, err := os.ReadFile("../../docs/bootstrap/sf-04/cases.json")
	check(t, err)
	var cases []fixture
	check(t, json.Unmarshal(data, &cases))
	golden, err := os.ReadFile("../../docs/bootstrap/sf-04/matched.json")
	check(t, err)
	var matching string
	for _, c := range cases {
		if c.ID == "matching" {
			matching = c.Formula
		}
	}
	if matching == "" {
		t.Fatal("missing matching input")
	}
	for _, c := range cases {
		t.Run(c.ID, func(t *testing.T) {
			result := invoke(t, c, matching, false)
			if c.ID == "matching" {
				assertJSON(t, result, string(golden))
				if invoke(t, c, matching, true) != result {
					t.Fatal("unstable JSON")
				}
				c.Formula += "\n"
				var old, newResult struct {
					Relationships []struct{ Evidence []struct{ SHA256 string } }
				}
				check(t, json.Unmarshal([]byte(result), &old))
				check(t, json.Unmarshal([]byte(invoke(t, c, matching, false)), &newResult))
				if old.Relationships[0].Evidence[0].SHA256 == newResult.Relationships[0].Evidence[0].SHA256 {
					t.Fatal("digest did not change")
				}
			}
		})
	}
}

func TestUsage(t *testing.T) {
	for _, extra := range [][]string{{"--source", "x/y"}, {"--format", "json", "--format", "json"}, {"--format", ""}, {"--extra"}, {"trailing"}, {"--repo", "other=sibling"}} {
		args := []string{"explain", "app", "--repo", "app=missing", "--repo", "tap=missing", "--source", "x/y"}
		var out, diag bytes.Buffer
		if Run(append(args, extra...), &out, &diag) != 2 || out.Len() != 0 || diag.Len() == 0 {
			t.Errorf("accepted %q", extra)
		}
	}
	var out, diag bytes.Buffer
	if Run([]string{"explain", "app", "--help"}, &out, &diag) != 0 || diag.Len() != 0 || !strings.Contains(out.String(), "--source") {
		t.Fatal("help")
	}
}
