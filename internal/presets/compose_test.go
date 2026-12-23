package presets_test

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"slices"
	"testing"

	"github.com/Thingstead/thingstead-forge/internal/presets"
)

func TestComposition(t *testing.T) {
	personal := []string{"Personal"}
	open := []string{"contributor-checks", "disclosure-review", "release-review"}
	team := []string{"shared-practices", "review-owners"}
	org := []string{"policy-binding", "worker-proof", "approval-gates"}
	for _, tc := range []struct {
		name                     string
		newUnconfigured          bool
		ids, selected, checklist []string
		err                      error
	}{
		{"SF-25-01", true, nil, personal, []string{}, nil},
		{"SF-25-02", false, personal, personal, []string{}, nil},
		{"SF-25-03", false, []string{"Open Source"}, []string{"Open Source"}, open, nil},
		{"SF-25-04", false, []string{"Team"}, []string{"Team"}, team, nil},
		{"SF-25-05", false, []string{"Organization"}, []string{"Organization"}, org, nil},
		{"SF-25-06", false, []string{"Team", "Open Source"}, []string{"Open Source", "Team"}, slices.Concat(open, team), nil},
		{"SF-25-07", false, []string{"Team", "Team"}, []string{"Team"}, team, nil},
		{"SF-25-08", true, []string{"Team", "unknown"}, nil, nil, presets.ErrSelection},
		{"all reversed", true, []string{"Organization", "Team", "Open Source", "Personal"}, []string{"Personal", "Open Source", "Team", "Organization"}, slices.Concat(open, team, org), nil},
		{"no default", false, nil, nil, nil, presets.ErrReview},
		{"empty id", true, []string{""}, nil, nil, presets.ErrSelection},
		{"case sensitive", false, []string{"team"}, nil, nil, presets.ErrSelection},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ids := slices.Clone(tc.ids)
			got, err := presets.Compose(presets.BuiltinPin(), presets.Selection{NewUnconfigured: tc.newUnconfigured, IDs: ids})
			if !slices.Equal(ids, tc.ids) {
				t.Fatal("changed input")
			}
			var want presets.Preview
			if tc.err == nil {
				want = presets.Preview{
					Pin:      presets.BuiltinPin(),
					Base:     presets.Base{Mode: "local", Method: "STEAD", Engineering: "adaptive", Remote: false, Metered: false, Publication: "unconfigured", Retrospective: "advisory"},
					Selected: tc.selected, Checklist: tc.checklist,
				}
			}
			if err != tc.err || !reflect.DeepEqual(got, want) {
				t.Fatalf("got %+v, %v; want %+v, %v", got, err, want, tc.err)
			}
		})
	}
}

func TestFixturePin(t *testing.T) {
	data, err := os.ReadFile("../../docs/bootstrap/m15-shared/onboarding.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Bundle map[string]any
		Pin    presets.Pin
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	digest := func() string {
		canonical, err := json.Marshal(fixture.Bundle)
		if err != nil {
			t.Fatal(err)
		}
		return fmt.Sprintf("%x", sha256.Sum256(canonical))
	}
	if fixture.Pin != presets.BuiltinPin() || fixture.Pin.Digest != digest() || fixture.Pin.Version != fixture.Bundle["version"] {
		t.Fatal("fixture pin mismatch")
	}
	reject := func(pin presets.Pin) {
		t.Helper()
		got, err := presets.Compose(pin, presets.Selection{NewUnconfigured: true})
		if err != presets.ErrPin || !reflect.DeepEqual(got, presets.Preview{}) {
			t.Fatalf("unexpected expansion: %+v, %v", got, err)
		}
	}
	reject(presets.Pin{})
	reject(presets.Pin{Version: "0.2.0", Digest: fixture.Pin.Digest})
	base := fixture.Bundle["base"].(map[string]any)
	for _, key := range []string{"remote", "metered"} {
		if base[key] != false {
			t.Fatalf("%s must be boolean false", key)
		}
		for _, bad := range []any{0, "false", nil, true} {
			base[key] = bad
			reject(presets.Pin{Version: fixture.Pin.Version, Digest: digest()})
		}
		base[key] = false
	}
}

func TestPreviewOwnership(t *testing.T) {
	ids := []string{"Team"}
	first, err := presets.Compose(presets.BuiltinPin(), presets.Selection{IDs: ids})
	if err != nil {
		t.Fatal(err)
	}
	first.Selected[0] = "changed"
	first.Checklist[0] = "changed"
	again, err := presets.Compose(presets.BuiltinPin(), presets.Selection{IDs: ids})
	if err != nil || again.Selected[0] != "Team" || again.Checklist[0] != "shared-practices" {
		t.Fatalf("shared state: %+v, %v", again, err)
	}
}
