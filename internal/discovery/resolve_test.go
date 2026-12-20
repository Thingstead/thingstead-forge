package discovery

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/Thingstead/thingstead-forge/internal/conventions"
)

func sample(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile("../../docs/bootstrap/sf-05/" + name + ".json")
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestPairedResolution(t *testing.T) {
	input := []Repository{one(t, fixtures(t)["C01"])}
	for _, tc := range []struct {
		id      string
		profile []byte
	}{{"C01", nil}, {"C02", sample(t, "reviewed")}} {
		t.Run(tc.id, func(t *testing.T) {
			result, err := Resolve(input, tc.profile)
			if err != nil {
				t.Fatal(err)
			}
			b, err := json.Marshal(result)
			if err != nil {
				t.Fatal(err)
			}
			var got, want map[string]any
			if err := json.Unmarshal(b, &got); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(sample(t, "resolved"), &want); err != nil {
				t.Fatal(err)
			}
			if tc.id == "C01" {
				c := want["repositories"].([]any)[0].(map[string]any)["components"].([]any)[0].(map[string]any)
				m := c["manager"].(map[string]any)
				m["resolution"] = "ambiguous"
				m["configured"] = []any{}
				m["effective"] = []any{}
				c["tests"].(map[string]any)["configured"] = []any{}
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("unexpected result %s", b)
			}
		})
	}
}

func TestScopedResolution(t *testing.T) {
	cases := fixtures(t)
	original := sample(t, "reviewed")
	for _, tc := range []struct{ id, reason, selected string }{
		{"C03", "override", "pnpm"}, {"C04", "blocked", ""}, {"C05", "ambiguous", ""},
		{"C06", "default", "pnpm"}, {"C07", "ambiguous", ""}, {"C08", "invalid", ""}, {"C09", "ambiguous", ""},
	} {
		t.Run(tc.id, func(t *testing.T) {
			input := cases[tc.id]
			if input.Files == nil {
				input = cases["C01"]
			}
			var doc map[string]any
			if err := json.Unmarshal(original, &doc); err != nil {
				t.Fatal(err)
			}
			spec := doc["spec"].(map[string]any)
			override := spec["overrides"].([]any)[0].(map[string]any)
			switch tc.id {
			case "C04":
				rule := spec["practices"].([]any)[0].(map[string]any)
				rule["defaultManager"] = "npm"
				rule["allowedManagers"] = []string{"npm"}
			case "C07":
				input.ID = "demo/other"
			case "C08":
				override["path"] = "../web"
			case "C09":
				other := maps.Clone(override)
				other["manager"] = "npm"
				spec["overrides"] = []any{override, other}
			}
			profile, err := json.Marshal(doc)
			if err != nil {
				t.Fatal(err)
			}
			if tc.id == "C05" {
				profile = nil
			}
			result, err := Resolve([]Repository{one(t, input)}, profile)
			if tc.id == "C08" {
				if !errors.Is(err, conventions.ErrProfile) {
					t.Fatalf("unsafe override returned %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			components := result.Repositories[0].Components
			c := components[0]
			if c.Manager.Resolution != tc.reason || strings.Join(c.Manager.Effective, ",") != tc.selected || len(c.Tests.Effective) != 0 {
				t.Fatalf("incorrect resolution %+v", c)
			}
			if tc.id == "C03" && (len(components) != 2 || components[1].Manager.Resolution != "ambiguous") {
				t.Fatalf("sibling affected %+v", components)
			}
			if tc.id == "C04" && (len(c.Evidence) != 3 || !c.Manager.Conflict || c.Manager.Configured[0].ProfileSHA256 != fmt.Sprintf("%x", sha256.Sum256(profile))) {
				t.Fatalf("lost blocked evidence %+v", c)
			}
			if tc.id == "C05" && !slices.Equal(c.Manager.Observed, []string{"npm", "yarn"}) {
				t.Fatalf("lost declaration %+v", c)
			}
		})
	}
}

func TestWithdrawalAndIncompleteRoots(t *testing.T) {
	cases := fixtures(t)
	roots := []Repository{one(t, cases["C01"]), one(t, cases["B07"])}
	roots[1].ID = "demo/broken"
	before, err := json.Marshal(roots)
	if err != nil {
		t.Fatal(err)
	}
	raw := sample(t, "reviewed")
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	delete(doc["spec"].(map[string]any), "overrides")
	noOverride, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	for i, p := range [][]byte{raw, noOverride, nil} {
		result, err := Resolve(roots, p)
		if err != nil {
			t.Fatal(err)
		}
		broken := result.Repositories[1]
		if result.Complete || broken.Complete || len(broken.Components) != 0 || broken.Diagnostics[0].Code != "invalid-manifest" {
			t.Fatalf("unsafe partial %+v", result)
		}
		c := result.Repositories[0].Components[0]
		if i > 0 && (c.Manager.Resolution != "ambiguous" || len(c.Manager.Effective) > 0) {
			t.Fatal(c)
		}
		c.Manager.Observed[0] = "mutated"
		c.Evidence[0].Path = "mutated"
	}
	after, err := json.Marshal(roots)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("input observations changed")
	}
}
