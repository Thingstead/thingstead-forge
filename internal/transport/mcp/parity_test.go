//go:build darwin || linux

package mcp_test

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/google/jsonschema-go/jsonschema"
)

type fixture struct {
	ID, Formula, Observation string
	Exit, Repeat             int
}

// Build the complete expectation independently of either adapter.
func expected(t *testing.T, f fixture) any {
	t.Helper()
	v := parse(t, read(t, "sf-04/matched.json")).(map[string]any)
	v["observation"] = f.Observation
	if f.Observation != "matched" {
		v["relationships"] = []any{}
		v["verification"].(map[string]any)["reference"] = "unknown"
		return v
	}
	edge := v["relationships"].([]any)[0].(map[string]any)
	evidence := edge["evidence"].([]any)[0].(map[string]any)
	prefix, _, found := strings.Cut(f.Formula, `url "`)
	if !found {
		t.Fatal("missing literal in fixture")
	}
	evidence["line"] = float64(1 + strings.Count(prefix, "\n"))
	evidence["sha256"] = fmt.Sprintf("%x", sha256.Sum256([]byte(f.Formula)))
	return v
}

type matrix struct {
	bin, version string
	reverse      bool
	fixtures     map[string]fixture
	schema       *jsonschema.Resolved
}

func TestParity(t *testing.T) {
	var fixtures []fixture
	var cases []struct{ ID, Base string }
	check(t, json.Unmarshal(read(t, "sf-04/cases.json"), &fixtures))
	check(t, json.Unmarshal(read(t, "sf-06/cases.json"), &cases))
	m := matrix{bin: buildForge(t), fixtures: map[string]fixture{}, schema: resultSchema(t)}
	for _, f := range fixtures {
		m.fixtures[f.ID] = f
	}
	equal(t, len(m.fixtures), 19)
	equal(t, len(cases), 24)
	for i, tc := range cases {
		equal(t, tc.ID, fmt.Sprintf("%c%02d", 'A'+i/6, 1+i%6))
	}
	equal(t, expected(t, m.fixtures["matching"]), parse(t, read(t, "sf-04/matched.json")))
	for _, version := range []string{"2026-07-28", "2025-11-25"} {
		for _, order := range []string{"original", "relocated-reversed"} {
			m.version, m.reverse = version, order != "original"
			t.Run(version+"/"+order, func(t *testing.T) {
				for _, tc := range cases {
					t.Run(tc.ID, func(t *testing.T) { m.exercise(t, tc.ID, tc.Base) })
				}
				for _, f := range fixtures {
					t.Run("SF04/"+f.ID, func(t *testing.T) { m.exercise(t, "SF04", f.ID) })
				}
			})
		}
	}
}

func (m matrix) parity(t *testing.T, w *workspace, c *pipeClient, current fixture) {
	t.Helper()
	snapshot := w.snapshot(t)
	cli := w.run(t, w.cli, current.Exit)
	if current.Exit != 0 {
		c.reject(validSubject, "Explanation unavailable.")
	} else {
		r := c.call(validSubject)
		if flag, ok := r["isError"]; ok {
			equal(t, flag, false)
			delete(r, "isError")
		}
		// Compare every field, including order and unknowns, to fixture expectations.
		equal(t, len(r), 2)
		blocks := r["content"].([]any)
		equal(t, len(blocks), 1)
		block := blocks[0].(object)
		equal(t, len(block), 2)
		equal(t, block["type"], "text")
		decoded := strict(t, []byte(block["text"].(string)))
		check(t, m.schema.Validate(cli))
		equal(t, cli, expected(t, current))
		equal(t, r["structuredContent"], cli)
		equal(t, decoded, cli)
	}
	equal(t, w.snapshot(t), snapshot)
}

func (m matrix) exercise(t *testing.T, id, base string) {
	f, ok := m.fixtures[base]
	if !ok {
		t.Fatal(base)
	}
	if id == "B05" {
		f.Formula = "\n" + f.Formula
	}
	w := prepare(t, m.bin, m.version, m.reverse, f, m.fixtures["matching"].Formula)
	if id == "D01" {
		w.traps(t)
	}
	if id == "C05" {
		w.sibling(t, false)
	}
	before := w.snapshot(t)
	if id != "C01" && id != "C02" {
		t.Cleanup(func() { equal(t, w.snapshot(t), before) })
	}
	if f.Exit != 0 && base != "escape" && base != "oversize" {
		w.run(t, w.cli, f.Exit)
		w.run(t, w.serve, f.Exit)
		return
	}
	var absent []any
	session := func(t *testing.T) {
		c := w.connect(t)
		parity := func(current fixture) { t.Helper(); m.parity(t, w, c, current) }
		switch id {
		case "C01", "C02":
			c.reject(`{"subject":"private-service"}`, "Explanation unavailable.")
			parity(f)
			if absent == nil {
				absent = c.frames
			} else {
				equal(t, c.frames, absent)
			}
		case "A03":
			for _, args := range invalidArguments() {
				c.reject(args, "Invalid arguments.")
			}
			parity(f)
		case "A04", "A05":
			equal(t, c.rpc("tools/call", `,"name":"forge_write","arguments":{"path":"CANARY"}`), object(nil))
			parity(f)
		case "C03":
			c.reject(`{"subject":"git-shelf","path":"../private-service"}`, "Invalid arguments.")
			parity(f)
		case "C04":
			for _, key := range []string{"repo", "roots", "source"} {
				c.reject(fmt.Sprintf(`{"subject":"git-shelf",%q:"CANARY"}`, key), "Invalid arguments.")
			}
			c.meta["roots"] = []string{"file:///CANARY"}
			parity(f)
		case "C05":
			for _, name := range []string{"homebrew-tap", "private-service", "ghost"} {
				c.reject(fmt.Sprintf(`{"subject":%q}`, name), "Explanation unavailable.")
			}
			parity(f)
		case "D02":
			parity(f)
			parity(f)
		case "D03":
			for range 3 {
				parity(f)
			}
		case "D05":
			parity(f)
			for _, name := range []string{"other-owner", "missing", "matching"} {
				next := m.fixtures[name]
				if name == "missing" {
					check(t, os.Remove(w.formula))
				} else {
					check(t, os.WriteFile(w.formula+".new", []byte(next.Formula), 0600))
					check(t, os.Rename(w.formula+".new", w.formula))
				}
				parity(next)
			}
		case "D06":
			t.Log("Offline functionality only. Verify host network denial independently.")
			parity(f)
		case "SF04", "A01", "A02", "A06", "B01", "B02", "B03", "B04", "B05", "B06", "C06", "D01", "D04":
			// Launch, negotiation, listing, snapshots and clean EOF are common to every session.
			parity(f)
		default:
			t.Fatalf("unmapped case %q", id)
		}
	}
	if id == "C01" || id == "C02" {
		t.Run("absent", session)
		equal(t, w.snapshot(t), before)
		w.sibling(t, id == "C02")
		before = w.snapshot(t)
		t.Run("present", session)
		equal(t, w.snapshot(t), before)
		return
	}
	switch id {
	case "D03":
		t.Run("first", session)
		t.Run("restart", session)
	case "D04":
		t.Run("oversize", session)
		for _, name := range []string{"missing-root", "missing-source"} {
			t.Run(name, func(t *testing.T) { m.exercise(t, "SF04", name) })
		}
	case "C06":
		t.Run("escape", session)
		t.Run("replace", func(t *testing.T) {
			match := m.fixtures["matching"]
			fresh := prepare(t, m.bin, m.version, m.reverse, match, match.Formula)
			var snapshot map[string]entry
			t.Cleanup(func() {
				if snapshot != nil {
					equal(t, fresh.snapshot(t), snapshot)
				}
			})
			c := fresh.connect(t)
			check(t, os.Rename(fresh.root+"/tap", fresh.root+"/old"))
			check(t, os.MkdirAll(fresh.root+"/tap/Formula", 0700))
			check(t, os.WriteFile(fresh.formula, []byte(match.Formula), 0600))
			snapshot = fresh.snapshot(t)
			c.reject(validSubject, "Explanation unavailable.")
			equal(t, fresh.run(t, fresh.cli, 0), expected(t, match))
		})
	default:
		session(t)
	}
}
