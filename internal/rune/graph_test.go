package rune

import (
	"crypto/sha256"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
)

const base = `{"apiVersion":"factory/v1alpha1","kind":"Profile","metadata":{"name":"base"},"spec":{"practices":[]}}`
const derived = `{"apiVersion":"factory/v1alpha1","kind":"Profile","metadata":{"name":"app"},"spec":{"extends":"builtin/base","practices":[{"stack":"node","path":"**","allowedManagers":["npm"],"defaultManager":"npm","testFrameworks":[]}],"overrides":[{"repository":"demo/app","path":"web","manager":"npm","tests":[]}]}}`

func pin(id, raw string) Input {
	return Input{ID: id, Digest: fmt.Sprintf("%x", sha256.Sum256([]byte(raw))), Data: []byte(raw)}
}

func TestParentFirst(t *testing.T) {
	root, child := pin("builtin/base", base), pin("app", derived)
	extra := pin("other", strings.Replace(derived, `"app"`, `"other"`, 1))
	inputs := []Input{child, extra, root}
	got, err := Expand(inputs)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 || got[0].ID != root.ID || got[0].Digest != root.Digest || got[1].ID != child.ID || got[1].Digest != child.Digest || got[1].Parent != root.ID || got[2].ID != extra.ID {
		t.Fatalf("bad expansion: %+v", got)
	}
	if !slices.Equal(got[1].Sources, []string{child.Digest + "#/spec/practices/0", child.Digest + "#/spec/overrides/0"}) {
		t.Fatal(got[1].Sources)
	}
	slices.Reverse(inputs)
	again, err := Expand(inputs)
	if err != nil || !reflect.DeepEqual(again, got) {
		t.Fatal("input order changed graph")
	}
	child.Data[0] = ' '
	if got[1].JSON != derived {
		t.Fatal("caller mutated output")
	}
}

func TestInvalidGraph(t *testing.T) {
	root, child := pin("builtin/base", base), pin("app", derived)
	modified := root
	modified.Data = []byte(base + " ")
	cycle := func(id, parent string) Input { return pin(id, strings.Replace(derived, "builtin/base", parent, 1)) }
	for _, tc := range []struct {
		name   string
		inputs []Input
		want   error
	}{
		{"02 missing", []Input{child}, ErrMissing},
		{"03 changed bytes", []Input{modified, child}, ErrPin},
		{"04 self", []Input{cycle("app", "app")}, ErrCycle},
		{"05 transitive", []Input{cycle("a", "b"), cycle("b", "c"), cycle("c", "a"), root}, ErrCycle},
		{"duplicate id", []Input{root, root}, ErrProfile},
		{"missing pin", []Input{{ID: "base", Data: root.Data}}, ErrPin},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for range 2 {
				if got, err := Expand(tc.inputs); err != tc.want || got != nil {
					t.Fatalf("got %v, %v", got, err)
				}
				slices.Reverse(tc.inputs)
			}
		})
	}
}

// SF-24-09 belongs to the workspace loader, before any bytes reach Rune.
func TestInvalidDocument(t *testing.T) {
	for _, tc := range []struct{ name, from, to string }{
		{"06 duplicate key", `"extends":`, `"extends":"other","extends":`},
		{"duplicate spec", `"spec":`, `"spec":{},"spec":`},
		{"nested duplicate", `"stack":`, `"stack":"go","stack":`},
		{"07 version", "v1alpha1", "v2"},
		{"08 unknown practice field", `"stack":`, `"more":true,"stack":`},
		{"10 traversal", `"web"`, `"web/../bad"`},
		{"bad selector", `"**"`, `"web/*"`},
		{"null parent", `"builtin/base"`, `null`},
		{"trailing object", derived, derived + "{}"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw := strings.Replace(derived, tc.from, tc.to, 1)
			if got, err := Expand([]Input{pin("app", raw), pin("builtin/base", base)}); err != ErrProfile || got != nil {
				t.Fatalf("got %v, %v", got, err)
			}
		})
	}
}

func TestProfileSize(t *testing.T) {
	padded := base + strings.Repeat(" ", 1<<20-len(base))
	if _, err := Expand([]Input{pin("base", padded)}); err != nil {
		t.Fatal(err)
	}
	if _, err := Expand([]Input{pin("base", padded+" ")}); err != ErrProfile {
		t.Fatal(err)
	}
}
