package presets_test

import (
	"reflect"
	"slices"
	"testing"

	"github.com/Thingstead/thingstead-forge/internal/presets"
	"github.com/Thingstead/thingstead-forge/internal/rune"
)

func TestOffline(t *testing.T) {
	pin := presets.BuiltinPin()
	initial := presets.OfflineInput{NewUnconfigured: true}
	team := presets.OfflineInput{Accepted: &presets.Binding{Pin: pin, IDs: []string{"Team"}}, ReviewersAssigned: true}
	want := presets.Base{Mode: "local", Method: "STEAD", Engineering: "adaptive", Publication: "unconfigured", Retrospective: "advisory"}
	for _, tc := range []struct {
		name                     string
		in                       presets.OfflineInput
		state, selected, missing string
	}{
		{"SF-25-09", initial, "resolved", "Personal", ""},
		{"SF-25-11", team, "resolved", "Team", ""},
		{"SF-25-12", presets.OfflineInput{}, "review", "", "baseline"},
		{"SF-25-13", presets.OfflineInput{NewUnconfigured: true, NativeEnvironment: true, EnvironmentRules: []rune.Restriction{{Source: "policy", Allowed: []string{"native"}}}}, "resolved", "Personal", ""},
		{"SF-25-14", presets.OfflineInput{NewUnconfigured: true, DisableRetrospective: true}, "resolved", "Personal", ""},
		{"SF-25-15", presets.OfflineInput{NewUnconfigured: true, InitialIDs: []string{"Organization"}}, "blocked", "Organization", "policy-binding"},
		{"SF-25-16", presets.OfflineInput{NewUnconfigured: true, InitialIDs: []string{"Team"}}, "review", "Team", "review-owners"},
		{"mandatory even on Personal", presets.OfflineInput{NewUnconfigured: true, PolicyRequired: true}, "blocked", "Personal", "policy-binding"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := presets.ResolveOffline(tc.in)
			if err != nil || got.State != tc.state {
				t.Fatalf("%+v %v", got, err)
			}
			var missing []string
			if tc.missing != "" {
				missing = []string{tc.missing}
			}
			if !slices.Equal(got.Missing, missing) {
				t.Fatal(got.Missing)
			}
			if tc.selected == "" {
				if !reflect.DeepEqual(got.Preview, presets.Preview{}) {
					t.Fatal(got)
				}
				return
			}
			if !slices.Equal(got.Preview.Selected, []string{tc.selected}) || got.Preview.Pin != pin || got.Preview.Base != want {
				t.Fatal(got)
			}
			if tc.in.NativeEnvironment {
				if got.Environment.Effective != "native" || !slices.Equal(got.Environment.Top[0].Sources, []string{"user/environment"}) {
					t.Fatal(got)
				}
			} else if got.Environment.State != rune.Unknown {
				t.Fatal(got)
			}
			retro := "advisory"
			if tc.in.DisableRetrospective {
				retro = "disabled"
			}
			if got.Retrospective.Effective != retro {
				t.Fatal(got)
			}
			if tc.in.Accepted != nil {
				replay, err := presets.ResolveOffline(presets.OfflineInput{Accepted: &presets.Binding{Pin: got.Preview.Pin, IDs: got.Preview.Selected}, ReviewersAssigned: true})
				if err != nil || !reflect.DeepEqual(got, replay) {
					t.Fatal(replay, err)
				}
			}
		})
	}
}

func TestOfflineBindingControls(t *testing.T) {
	for _, in := range []presets.OfflineInput{
		{Accepted: &presets.Binding{IDs: []string{"Team"}}},
		{Accepted: &presets.Binding{Pin: presets.BuiltinPin()}},
		{NewUnconfigured: true, Accepted: &presets.Binding{}},
		{InitialIDs: []string{"Personal"}},
		{NewUnconfigured: true, EnvironmentRules: []rune.Restriction{{}}},
	} {
		if got, err := presets.ResolveOffline(in); err == nil || !reflect.DeepEqual(got, presets.Resolution{}) {
			t.Fatal(got, err)
		}
	}
	in := presets.OfflineInput{NewUnconfigured: true, InitialIDs: []string{"Team", "Organization"}, DisableRetrospective: true, RetrospectiveRules: []rune.Restriction{{Source: "required", Allowed: []string{"advisory"}}}}
	got, err := presets.ResolveOffline(in)
	if err != nil || got.State != "blocked" || !slices.Equal(got.Missing, []string{"review-owners", "policy-binding"}) || got.Retrospective.State != rune.Blocked || got.Retrospective.Effective != "" {
		t.Fatal(got, err)
	}
	in.PolicyVerified = true
	in.ReviewersAssigned = true
	if got, err = presets.ResolveOffline(in); err != nil || got.State != "blocked" || len(got.Missing) != 0 {
		t.Fatal(got, err)
	}
}

// Keep repository context at the caller. Only the explicit lifecycle flag
// crosses the Workspace boundary, irrespective of names or count.
func TestOfflineRepositoryContext(t *testing.T) {
	t.Run("SF-25-10", func(t *testing.T) {
		for _, repos := range [][]string{nil, {"Organization/api", "Team/web"}} {
			workspace := struct {
				Repositories    []string
				NewUnconfigured bool
			}{repos, true}
			got, err := presets.ResolveOffline(presets.OfflineInput{NewUnconfigured: workspace.NewUnconfigured})
			if err != nil || got.State != "resolved" || !slices.Equal(got.Preview.Selected, []string{"Personal"}) {
				t.Fatal(got, err)
			}
		}
	})
}
