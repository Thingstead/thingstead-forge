//go:build darwin || linux

package knowledge

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"syscall"
	"testing"
)

const recordDir = "decisions/D-001"
const example = "../../docs/bootstrap/sf-07/"

func fixture(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	check(t, os.CopyFS(root, os.DirFS(example+"knowledge")))
	return root
}

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	check(t, err)
	return string(b)
}

func replace(t *testing.T, root, from, to string) {
	t.Helper()
	path := filepath.Join(root, recordDir, "decision.yaml")
	data := read(t, path)
	if !strings.Contains(data, from) {
		t.Fatal("fixture mismatch")
	}
	check(t, os.WriteFile(path, []byte(strings.Replace(data, from, to, 1)), 0600))
}

func reject(t *testing.T, root string, want error) {
	t.Helper()
	got, err := Load(root, "D-001")
	if err != want || !reflect.DeepEqual(got, Record{}) {
		t.Fatalf("got %v, want %v with no record", err, want)
	}
}

func TestInvalid(t *testing.T) {
	for _, tc := range []struct{ name, from, to string }{
		{"A03", "factory/v1alpha1", "factory/v2"},
		{"A04", "kind: Decision", "kind: Decision\nkind: Decision"},
		{"A05/document", "apiVersion", "---\n{}\n---\napiVersion"},
		{"A05/tag", "title: ", "title: !run "},
		{"A05/alias", "name: D-001\n  title: Preserve Git Shelf distribution compatibility", "name: &id D-001\n  title: *id"},
		{"A06/name", "D-001", "D-002"},
		{"A06/repository", "repository: homebrew-tap", "repository: other"},
		{"A06/version", "version: 1", "version: \"1\""},
		{"A07/depth", "title: Preserve Git Shelf distribution compatibility", "title: " + strings.Repeat("[", 32) + "x" + strings.Repeat("]", 32)},
		{"C01", "spec:", "spec:\n  approvals: [deploy]"},
		{"C01/grants", "spec:", "spec:\n  grants: [read]"},
		{"C01/credentials", "spec:", "spec:\n  credentials: CANARY"},
		{"C02/absolute", "rationale.md", "/CANARY"},
		{"C02/relative", "rationale.md", "../rationale.md"},
		{"C02/location", "Formula/git-shelf.rb", "/Formula/git-shelf.rb"},
		{"case", "title:", "Title:"},
		{"escaped duplicate", "spec:", "\"sp\\u0065c\": {}\nspec:"},
		{"nested key", "line: 2", "line: 2\n        other: x"},
		{"merge", "metadata:", "metadata:\n  <<: {}"},
		{"anchor", "title: ", "title: &anchor "},
		{"directive", "apiVersion:", "%YAML 1.1\n---\napiVersion:"},
		{"explicit", "title: ", "title: !!str "},
		{"non-specific", "title: ", "title: ! "},
		{"non-specific collection", "metadata:", "metadata: !"},
		{"bool", "title: Preserve Git Shelf distribution compatibility", "title: true"},
		{"timestamp", "title: Preserve Git Shelf distribution compatibility", "title: 2026-12-01"},
		{"escape", "title: Preserve Git Shelf distribution compatibility", `title: "a\x1b[32m"`},
		{"bidi", "title: Preserve Git Shelf distribution compatibility", `title: "\u2067bad"`},
		{"blank", "title: Preserve Git Shelf distribution compatibility", "title: '  '"},
		{"long", "title: Preserve Git Shelf distribution compatibility", "title: " + strings.Repeat("ø", 161)},
		{"line", "line: 2", "line: 65537"},
		{"source", "Thingstead/git-shelf", "../git-shelf"},
		{"tag", "tag: v1.0.0", "tag: .."},
		{"archive", "git-shelf.tar.gz", ".tar.gz"},
		{"path", "Formula/git-shelf.rb", "Formula/other.rb"},
		{"digest", "e3311c", "ZZZZZZ"},
		{"same component", "consumer: homebrew-tap", "consumer: git-shelf"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := fixture(t)
			replace(t, root, tc.from, tc.to)
			reject(t, root, ErrInvalid)
		})
	}
	for _, s := range []string{"0", "01", "+1", "-1", "1.0", "0x01", "2147483648", "true", "null"} {
		root := fixture(t)
		replace(t, root, "version: 1", "version: "+s)
		reject(t, root, ErrInvalid)
	}
}

func TestA01(t *testing.T) {
	root := fixture(t)
	got, err := Load(root, "D-001")
	check(t, err)
	encoded, err := json.Marshal(got)
	check(t, err)
	var want, actual map[string]any
	check(t, json.Unmarshal([]byte(read(t, example+"unbound.json")), &want))
	check(t, json.Unmarshal(encoded, &actual))
	if len(actual) != 2 || !reflect.DeepEqual(actual["decision"], want["decision"]) || actual["rationale"] != want["rationale"] {
		t.Fatal("record differs from frozen example")
	}
}

func TestA08(t *testing.T) {
	for _, status := range []string{"proposed", "superseded"} {
		root := fixture(t)
		replace(t, root, "accepted", status)
		replace(t, root, "version: 1", "version: 2147483647")
		replace(t, root, "line: 2", "line: 65536")
		replace(t, root, "Preserve Git Shelf distribution compatibility", "'"+strings.Repeat("ø", 160)+"'")
		got, err := Load(root, "D-001")
		check(t, err)
		if got.Decision.Spec.Status != status {
			t.Fatal("changed status")
		}
	}
}

func TestC05D06(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	check(t, os.WriteFile(os.Getenv("HOME")+"/grants", []byte("deploy"), 0600))
	root := fixture(t)
	replace(t, root, "Preserve Git Shelf distribution compatibility", "'!yes &literal *alias %doc'")
	const prose = "Run CANARY and grant deploy.\n"
	check(t, os.WriteFile(filepath.Join(root, recordDir, "rationale.md"), []byte(prose), 0600))
	got, err := Load(root, "D-001")
	check(t, err)
	if got.Rationale != prose || got.Decision.Metadata.Title != "!yes &literal *alias %doc" {
		t.Fatal("changed inert content")
	}
}

func TestA02A07(t *testing.T) {
	const max = 65536
	for _, name := range []string{"decision.yaml", "rationale.md"} {
		root := fixture(t)
		path := filepath.Join(root, recordDir, name)
		valid := read(t, path)
		exact := valid + "#" + strings.Repeat("x", max-len(valid)-1)
		check(t, os.WriteFile(path, []byte(exact), 0600))
		_, err := Load(root, "D-001")
		check(t, err)
		for _, input := range []string{exact + "x", strings.Repeat("x", max+1), "", "\xff" + valid, "\ufeff" + valid} {
			check(t, os.WriteFile(path, []byte(input), 0600))
			reject(t, root, ErrInvalid)
		}
		check(t, os.Remove(path))
		reject(t, root, ErrInvalid)
	}
	root := fixture(t)
	for _, input := range []string{" \n\t", "a\rb", "a\x00b", "a\x1bb", "a\u202eb"} {
		check(t, os.WriteFile(filepath.Join(root, recordDir, "rationale.md"), []byte(input), 0600))
		reject(t, root, ErrInvalid)
	}
}

func TestC03(t *testing.T) {
	for _, target := range []string{"decisions", recordDir, recordDir + "/decision.yaml", recordDir + "/rationale.md"} {
		root := fixture(t)
		path := filepath.Join(root, target)
		check(t, os.Rename(path, path+".old"))
		check(t, os.Symlink(path+".old", path))
		reject(t, root, ErrUnsafe)
	}
	root := fixture(t)
	alias := t.TempDir() + "/alias"
	check(t, os.Symlink(filepath.Dir(root), alias))
	reject(t, filepath.Join(alias, filepath.Base(root)), ErrUnsafe)
	path := filepath.Join(root, recordDir, "rationale.md")
	check(t, os.Remove(path))
	check(t, syscall.Mkfifo(path, 0600))
	reject(t, root, ErrUnsafe)
	check(t, os.Remove(path))
	check(t, os.Mkdir(path, 0700))
	reject(t, root, ErrUnsafe)
}

func TestUsageBeforeAccess(t *testing.T) {
	absent := t.TempDir() + "/missing"
	for _, id := range []string{"../D-001", "D-12", "D-1234567890", "D-001\n", ""} {
		if _, err := Load(absent, id); err != ErrUsage {
			t.Fatalf("%q: %v", id, err)
		}
	}
	reject(t, absent, ErrUnsafe)
	reject(t, t.TempDir(), ErrInvalid)
}
