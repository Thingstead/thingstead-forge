//go:build darwin || linux

package recovery

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/Thingstead/thingstead-forge/internal/explain"
	"github.com/Thingstead/thingstead-forge/internal/knowledge"
)

const id = "D-001"
const source = "Thingstead/git-shelf"

type fixture struct {
	root, app, tap, file string
	formulas             map[string]string
}

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(name)
	check(t, err)
	return data
}

func setup(t *testing.T) fixture {
	t.Helper()
	dir := t.TempDir() + "/moved roots"
	f := fixture{root: dir + "/knowledge", app: dir + "/app", tap: dir + "/tap", formulas: map[string]string{}}
	f.file = filepath.Join(f.tap, "Formula/git-shelf.rb")
	check(t, os.MkdirAll(f.app, 0700))
	check(t, os.MkdirAll(filepath.Dir(f.file), 0700))
	check(t, os.CopyFS(f.root, os.DirFS("../../docs/bootstrap/sf-07/knowledge")))
	var fixtures []struct{ ID, Formula string }
	check(t, json.Unmarshal(read(t, "../../docs/bootstrap/sf-04/cases.json"), &fixtures))
	for _, c := range fixtures {
		f.formulas[c.ID] = c.Formula
	}
	check(t, os.WriteFile(f.file, []byte(f.formulas["matching"]), 0600))
	return f
}
func (f fixture) bindings() []string { return []string{"git-shelf=" + f.app, "homebrew-tap=" + f.tap} }

func TestB02(t *testing.T) {
	f := setup(t)
	check(t, os.WriteFile(f.file, []byte("# review\n"+f.formulas["matching"]), 0600))
	result, err := Query(f.root, id, source, f.bindings())
	check(t, err)
	expect(t, result, "retained")
	if result.Current.Relationships[0].Evidence[0].Line != 3 || result.Decision.Spec.Evidence[0].Location.Line != 2 {
		t.Fatal("lost line change")
	}
}

func TestC04(t *testing.T) {
	f := setup(t)
	check(t, os.Chmod(f.tap, 0))
	t.Cleanup(func() { check(t, os.Chmod(f.tap, 0700)) })
	if _, err := os.ReadFile(f.file); !errors.Is(err, fs.ErrPermission) {
		t.Fatalf("expected denial, got %v", err)
	}
	result, err := Query(f.root, id, source, f.bindings())
	check(t, err)
	expect(t, result, "unreadable")
	check(t, os.Chmod(f.tap, 0700))
	check(t, os.Rename(f.tap, f.tap+".old"))
	if !reflect.DeepEqual(result, f.run(t, "unreadable")) {
		t.Fatal("denied and absent differ")
	}
	check(t, os.Rename(f.tap+".old", f.tap))
}

func expect(t *testing.T, got Result, key string) {
	t.Helper()
	var rules struct {
		Defs map[string]struct{ Const Verification } `json:"$defs"`
	}
	check(t, json.Unmarshal(read(t, "../../docs/bootstrap/sf-07/verification.schema.json"), &rules))
	rule, ok := rules.Defs[key]
	if !ok || got.Verification != rule.Const || got.Authority.GrantsRestored || got.SchemaVersion != "v1alpha1" {
		t.Fatalf("expected %s, got %+v", key, got)
	}
	if (got.Current == nil) != (got.Verification.Status == "unavailable") {
		t.Fatal("wrong current observation presence")
	}
}

func golden(t *testing.T, got Result, name string) {
	t.Helper()
	data, err := json.Marshal(got)
	check(t, err)
	var actual, want any
	check(t, json.Unmarshal(data, &actual))
	check(t, json.Unmarshal(read(t, "../../docs/bootstrap/sf-07/"+name+".json"), &want))
	if !reflect.DeepEqual(actual, want) {
		t.Fatalf("result differs from %s", name)
	}
}

func (f fixture) run(t *testing.T, key string) Result {
	t.Helper()
	r, err := Query(f.root, id, source, f.bindings())
	check(t, err)
	expect(t, r, key)
	return r
}

func (f fixture) edit(t *testing.T, old, new string) {
	t.Helper()
	path := filepath.Join(f.root, "decisions", id, "decision.yaml")
	text := string(read(t, path))
	if !strings.Contains(text, old) {
		t.Fatal("missing fixture value")
	}
	check(t, os.WriteFile(path, []byte(strings.Replace(text, old, new, 1)), 0600))
}

func TestB01D01ToD05(t *testing.T) {
	for range 2 {
		f := setup(t)
		t.Setenv("HOME", t.TempDir())
		t.Setenv("PATH", "")
		sibling := filepath.Join(filepath.Dir(f.app), "private-service")
		for i := range 3 {
			if i == 1 {
				check(t, os.Mkdir(sibling, 0700))
			}
			if i == 2 {
				check(t, os.Chmod(sibling, 0))
				t.Cleanup(func() { check(t, os.Chmod(sibling, 0700)) })
				if _, err := os.ReadDir(sibling); !errors.Is(err, fs.ErrPermission) {
					t.Fatalf("expected inaccessible sibling: %v", err)
				}
			}
			b := f.bindings()
			if i%2 == 1 {
				b[0], b[1] = b[1], b[0]
			}
			got, err := Query(f.root, id, strings.ToUpper(source), b)
			check(t, err)
			golden(t, got, "confirmed")
		}
	}
}

func TestB03ToB06(t *testing.T) {
	f := setup(t)
	match := f.formulas["matching"]
	for _, tc := range []struct{ input, key, observation string }{
		{strings.NewReplacer("v1.0.0", "v2.0.0", "git-shelf.tar.gz", "git-shelf.zip").Replace(match), "changed", "matched"},
		{strings.Replace(match, "v1.0.0", "v2.0.0", 1), "changed", "matched"},
		{strings.Replace(match, "git-shelf.tar.gz", "git-shelf.zip", 1), "changed", "matched"},
		{f.formulas["other-owner"], "unrelated", "unrelated"},
		{f.formulas["dynamic"], "unsupported", "unsupported"},
		{"", "unsupported", "unsupported"},
	} {
		check(t, os.WriteFile(f.file, []byte(tc.input), 0600))
		got := f.run(t, tc.key)
		if got.Current.Observation != tc.observation || got.Decision.Spec.Evidence[0].Observation.Tag != "v1.0.0" {
			t.Fatal("current or recorded observation changed unexpectedly")
		}
	}
	check(t, os.Remove(f.file))
	f.run(t, "missing")
	check(t, os.Remove(filepath.Dir(f.file)))
	f.run(t, "missing")
}

func TestB07B08(t *testing.T) {
	for _, mutation := range [][2]string{{"line: 2", "line: 3"}, {"tag: v1.0.0", "tag: v9.0.0"}, {"archive: git-shelf.tar.gz", "archive: git-shelf.zip"}} {
		f := setup(t)
		f.edit(t, mutation[0], mutation[1])
		f.run(t, "inconsistent")
	}
	for _, name := range []string{"other-owner", "dynamic"} {
		f := setup(t)
		bytes := []byte(f.formulas[name])
		check(t, os.WriteFile(f.file, bytes, 0600))
		f.edit(t, recordedDigest(t), fmt.Sprintf("'%x'", sha256.Sum256(bytes)))
		got := f.run(t, "inconsistent")
		if len(got.Current.Relationships) != 0 {
			t.Fatal("unexpected claim")
		}
	}
	f := setup(t)
	f.edit(t, recordedDigest(t), "'"+strings.Repeat("0", 64)+"'")
	f.run(t, "retained")
}
func recordedDigest(t *testing.T) string {
	t.Helper()
	var gold Result
	check(t, json.Unmarshal(read(t, "../../docs/bootstrap/sf-07/confirmed.json"), &gold))
	return gold.Decision.Spec.Evidence[0].Digest.Value
}

func TestC06(t *testing.T) {
	f := setup(t)
	check(t, os.WriteFile(f.file, make([]byte, 65537), 0600))
	f.run(t, "unreadable")
	outside := t.TempDir() + "/git-shelf.rb"
	check(t, os.WriteFile(outside, []byte(f.formulas["matching"]), 0600))
	check(t, os.Remove(f.file))
	check(t, os.Symlink(outside, f.file))
	f.run(t, "unreadable")
	for _, role := range []string{"tap", "producer", "knowledge"} {
		f := setup(t)
		name := map[string]string{"tap": f.tap, "producer": f.app, "knowledge": f.root}[role]
		got, err := query(f.root, id, source, f.bindings(), func(scope *explain.Scope, subject string) (explain.Result, string, error) {
			check(t, os.Rename(name, name+".old"))
			check(t, os.CopyFS(name, os.DirFS(name+".old")))
			return scope.Observe(subject)
		})
		if role == "knowledge" {
			if err != knowledge.ErrUnsafe || !reflect.DeepEqual(got, Result{}) {
				t.Fatal("accepted replaced knowledge")
			}
		} else {
			check(t, err)
			expect(t, got, "unreadable")
		}
	}
}

func TestC07C08D07(t *testing.T) {
	f := setup(t)
	b := f.bindings()
	alias := t.TempDir() + "/alias"
	check(t, os.Symlink(f.root, alias))
	never := func(*explain.Scope, string) (explain.Result, string, error) {
		t.Fatal("unexpected observation")
		return explain.Result{}, "", nil
	}
	for _, tc := range []struct {
		id, source string
		bindings   []string
		want       error
	}{
		{"../D-001", source, b, knowledge.ErrUsage},
		{id, "", b, knowledge.ErrUsage},
		{id, source, b[:1], knowledge.ErrUsage},
		{id, source, []string{b[0], b[0]}, knowledge.ErrUsage},
		{id, "Other/git-shelf", b, knowledge.ErrUsage},
		{id, "Thingstead/git-ſhelf", b, knowledge.ErrUsage},
		{id, source, []string{b[0], "other=" + f.tap}, knowledge.ErrUsage},
		{id, source, []string{b[0], "homebrew-tap=" + f.root}, knowledge.ErrUnsafe},
		{id, source, []string{b[0], "homebrew-tap=" + alias}, knowledge.ErrUnsafe},
		{id, source, []string{b[0], "homebrew-tap=" + f.root + "/decisions"}, knowledge.ErrUnsafe},
		{id, source, []string{b[0], "homebrew-tap=" + filepath.Dir(f.root)}, knowledge.ErrUnsafe},
		{id, source, []string{b[0], "homebrew-tap=" + f.app}, knowledge.ErrUnsafe},
		{id, source, []string{"git-shelf=" + f.tap + "/Formula", b[1]}, knowledge.ErrUnsafe},
		{id, source, []string{"git-shelf=" + f.root, "homebrew-tap=" + f.tap + "/absent"}, knowledge.ErrUnsafe},
	} {
		got, err := query(f.root, tc.id, tc.source, tc.bindings, never)
		if err != tc.want || !reflect.DeepEqual(got, Result{}) {
			t.Fatalf("got %v for %+v", err, tc)
		}
	}
	f.edit(t, "spec:", "spec:\n  grants: [read]")
	if _, err := query(f.root, id, source, b, never); err != knowledge.ErrInvalid {
		t.Fatal(err)
	}
}

func TestD06(t *testing.T) {
	f := setup(t)
	t.Setenv("HOME", t.TempDir())
	check(t, os.WriteFile(os.Getenv("HOME")+"/grants", []byte("deploy"), 0600))
	got, err := query(f.root, id, "", nil, nil)
	check(t, err)
	golden(t, got, "unbound")
}

func TestD08(t *testing.T) {
	f := setup(t)
	f.run(t, "identical")
	check(t, os.WriteFile(f.file+".new", []byte(f.formulas["other-owner"]), 0600))
	check(t, os.Rename(f.file+".new", f.file))
	f.run(t, "unrelated")
	check(t, os.Remove(f.file))
	f.run(t, "missing")
	check(t, os.WriteFile(f.file, []byte(f.formulas["matching"]), 0600))
	f.run(t, "identical")
}
