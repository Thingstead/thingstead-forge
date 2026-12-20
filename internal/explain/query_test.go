//go:build darwin || linux

package explain

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const (
	producer = "git-shelf"
	tap      = "homebrew-tap"
	source   = "Thingstead/git-shelf"
)

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func pair(t *testing.T) map[string]string {
	t.Helper()
	base := t.TempDir()
	roots := map[string]string{producer: filepath.Join(base, producer), tap: filepath.Join(base, tap)}
	for _, path := range roots {
		must(t, os.Mkdir(path, 0700))
	}
	return roots
}

func bind(t *testing.T, roots map[string]string) *Scope {
	t.Helper()
	scope, err := Bind(producer, source, roots)
	must(t, err)
	t.Cleanup(func() { must(t, scope.Close()) })
	return scope
}

type counter struct {
	formulaReader
	reads int
}

func (c *counter) ReadFormula(subject string) ([]byte, error) {
	c.reads++
	return c.formulaReader.ReadFormula(subject)
}

func TestC05Authorization(t *testing.T) {
	roots := pair(t)
	must(t, os.Mkdir(filepath.Join(filepath.Dir(roots[tap]), "private-service"), 0700))
	scope := bind(t, roots)
	calls := &counter{formulaReader: scope.reader}
	scope.reader = calls
	for _, subject := range []string{tap, "private-service", "ghost"} {
		if got, err := scope.Query(subject); err != ErrUnavailable || !reflect.DeepEqual(got, Result{}) {
			t.Fatalf("%s: %+v %v", subject, got, err)
		}
	}
	for _, subject := range []string{"", "../private-service", "Upper", strings.Repeat("a", 64), producer + "\n"} {
		if _, err := scope.Query(subject); err != ErrInvalidQuery {
			t.Fatalf("invalid subject %q: %v", subject, err)
		}
	}
	if calls.reads != 0 {
		t.Fatal("unauthorized query reached filesystem")
	}
	_, err := scope.Query(producer)
	must(t, err)
	if calls.reads != 1 {
		t.Fatal("authorized query did not read once")
	}
}

func TestC06LostRoot(t *testing.T) {
	for _, name := range []string{producer, tap} {
		t.Run(name, func(t *testing.T) {
			roots := pair(t)
			scope := bind(t, roots)
			must(t, os.Remove(roots[name]))
			if _, err := scope.Query(producer); err != ErrUnavailable {
				t.Fatal("missing root", err)
			}
			must(t, os.Mkdir(roots[name], 0700))
			if _, err := scope.Query(producer); err != ErrUnavailable {
				t.Fatal("recreated root", err)
			}
		})
	}
}

func inputs(t *testing.T) (map[string]string, Result) {
	t.Helper()
	data, err := os.ReadFile("../../docs/bootstrap/sf-04/cases.json")
	must(t, err)
	var cases []struct{ ID, Formula string }
	must(t, json.Unmarshal(data, &cases))
	formulas := map[string]string{}
	for _, c := range cases {
		formulas[c.ID] = c.Formula
	}
	data, err = os.ReadFile("../../docs/bootstrap/sf-04/matched.json")
	must(t, err)
	var golden Result
	must(t, json.Unmarshal(data, &golden))
	return formulas, golden
}

func put(t *testing.T, root, data string) string {
	t.Helper()
	dir := filepath.Join(root, "Formula")
	must(t, os.MkdirAll(dir, 0700))
	file := filepath.Join(dir, producer+".rb")
	must(t, os.WriteFile(file, []byte(data), 0600))
	return file
}

func expect(t *testing.T, scope *Scope, want Result) {
	t.Helper()
	got, err := scope.Query(producer)
	must(t, err)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestB01ToB06FreshEvidence(t *testing.T) {
	formulas, golden := inputs(t)
	for range 2 {
		roots := pair(t)
		path := roots[tap]
		file := put(t, path, formulas["matching"])
		scope := bind(t, roots)
		// Subsequent edits to launcher inputs cannot redirect an existing scope.
		roots[tap] = roots[producer]
		for range 3 {
			expect(t, scope, golden)
		}
		for _, c := range []struct{ id, observation string }{
			{"other-owner", "unrelated"}, {"missing", "missing"}, {"matching", "matched"}, {"dynamic", "unsupported"},
		} {
			if c.id == "missing" {
				must(t, os.Remove(file))
			} else {
				put(t, path, formulas[c.id])
			}
			want := golden
			if c.observation != "matched" {
				want.Observation = c.observation
				want.Relationships = []Relationship{}
				want.Verification = Verification{"unknown", "unknown", "unknown"}
			}
			expect(t, scope, want)
		}
		shifted := "\n" + formulas["matching"]
		put(t, path, shifted)
		_, want := inputs(t)
		evidence := &want.Relationships[0].Evidence[0]
		evidence.Line = 3
		evidence.SHA256 = fmt.Sprintf("%x", sha256.Sum256([]byte(shifted)))
		expect(t, scope, want)
	}
}

func TestC01C02HiddenSibling(t *testing.T) {
	formulas, golden := inputs(t)
	for _, variant := range []string{"absent", "readable", "denied"} {
		t.Run(variant, func(t *testing.T) {
			roots := pair(t)
			put(t, roots[tap], formulas["matching"])
			sibling := filepath.Join(filepath.Dir(roots[tap]), "private-service")
			if variant != "absent" {
				put(t, sibling, "CANARY")
			}
			if variant == "denied" {
				must(t, os.Chmod(sibling, 0))
				defer func() { must(t, os.Chmod(sibling, 0700)) }()
				if _, err := os.ReadFile(filepath.Join(sibling, "Formula", producer+".rb")); !os.IsPermission(err) {
					t.Fatalf("permission denial not demonstrated: %v", err)
				}
			}
			scope := bind(t, roots)
			expect(t, scope, golden)
			if _, err := scope.Query("private-service"); err != ErrUnavailable {
				t.Fatal(err)
			}
			expect(t, scope, golden)
		})
	}
}

func TestC06D04UnsafeReads(t *testing.T) {
	formulas, golden := inputs(t)
	roots := pair(t)
	outside := t.TempDir()
	put(t, outside, formulas["matching"])
	dir := filepath.Join(roots[tap], "Formula")
	must(t, os.Symlink(filepath.Join(outside, "Formula"), dir))
	scope := bind(t, roots)
	if _, err := scope.Query(producer); err != ErrUnavailable {
		t.Fatal("escape", err)
	}
	must(t, os.Remove(dir))
	put(t, roots[tap], strings.Repeat("x", 65537))
	if _, err := scope.Query(producer); err != ErrUnavailable {
		t.Fatal("oversize", err)
	}
	put(t, roots[tap], formulas["matching"])
	expect(t, scope, golden)
	must(t, os.Rename(roots[tap], roots[tap]+".old"))
	put(t, roots[tap], formulas["matching"])
	if _, err := scope.Query(producer); err != ErrUnavailable {
		t.Fatal("replacement", err)
	}
	expect(t, bind(t, roots), golden)
}

func TestObservationUsesOneRead(t *testing.T) {
	formulas, _ := inputs(t)
	roots := pair(t)
	scope := bind(t, roots)
	calls := &counter{formulaReader: scope.reader}
	scope.reader = calls
	for _, name := range []string{"matching", "other-owner", "dynamic"} {
		data := formulas[name]
		put(t, roots[tap], data)
		calls.reads = 0
		got, digest, err := scope.Observe(producer)
		must(t, err)
		if calls.reads != 1 || digest != fmt.Sprintf("%x", sha256.Sum256([]byte(data))) {
			t.Fatalf("%s: %d reads, digest %q", name, calls.reads, digest)
		}
		if name == "matching" {
			if got.Relationships[0].Evidence[0].SHA256 != digest {
				t.Fatal("inconsistent digest")
			}
		} else {
			rendered, err := json.Marshal(got)
			must(t, err)
			if strings.Contains(string(rendered), digest) {
				t.Fatal("unmatched digest leaked into public result")
			}
		}
	}
}
