package presets_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/Thingstead/thingstead-forge/internal/presets"
	"github.com/Thingstead/thingstead-forge/internal/rune"
)

func reviewFixture(t *testing.T) presets.ReviewInput {
	t.Helper()
	data, err := os.ReadFile("../../docs/bootstrap/m15-shared/onboarding.json")
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Bundle               json.RawMessage
		Request, Restriction map[string]bool
		Version              string
	}
	if err := json.Unmarshal(data, &f); err != nil || !f.Request["remote"] || f.Restriction["remote"] || f.Version != "internal/1" {
		t.Fatal(err)
	}
	return presets.ReviewInput{Offline: presets.OfflineInput{NewUnconfigured: true}, Document: f.Bundle, Preferences: presets.Pin{Version: f.Version, Digest: fmt.Sprintf("%x", sha256.Sum256(data))}}
}

func explain(t *testing.T, in presets.ReviewInput, state string) presets.Explanation {
	t.Helper()
	out, err := presets.Explain(in)
	if err != nil || out.State != state {
		t.Fatalf("got %+v err %v", out, err)
	}
	return out
}

func TestExplanation(t *testing.T) {
	t.Run("SF-25-17", func(t *testing.T) {
		in := reviewFixture(t)
		got := explain(t, in, "resolved")
		var f struct{ Base map[string]any }
		if err := json.Unmarshal(in.Document, &f); err != nil {
			t.Fatal(err)
		}
		if len(got.Settings) != 7 {
			t.Fatal(got)
		}
		for _, d := range got.Settings {
			if d.Scope != "factory" || d.Reason != "built-in" || !d.Mutable || d.Source.Pin != presets.BuiltinPin() || d.Source.Pointer != "/base/"+d.Key || d.Effective != f.Base[d.Key] {
				t.Fatal(d)
			}
			delete(f.Base, d.Key)
		}
		if len(f.Base) != 0 {
			t.Fatal(f.Base)
		}
	})
	t.Run("SF-25-18", func(t *testing.T) {
		in := reviewFixture(t)
		in.Offline.DisableRetrospective = true
		in.Offline.NativeEnvironment = true
		out := explain(t, in, "resolved")
		compact := out.Compact()
		if len(compact) != 8 || len(out.Settings) != 8 {
			t.Fatal(out)
		}
		for i, v := range compact {
			if v != out.Settings[i].Value {
				t.Fatal(v)
			}
		}
		if compact[6].Effective != "disabled" || compact[7].Effective != "native" || out.Settings[6].Shadowed.Effective != "advisory" {
			t.Fatal(out)
		}
		compact[0].Effective = "changed"
		if out.Settings[0].Effective != "local" {
			t.Fatal("shared view")
		}
	})
	for _, id := range []string{"SF-25-19", "SF-25-20", "SF-25-21"} {
		t.Run(id, func(t *testing.T) {
			in := reviewFixture(t)
			remote := id != "SF-25-21"
			if !remote {
				data := []byte(`{"version":"internal/1","request":{"metered":true},"restriction":{"metered":false}}`)
				in.Preferences.Digest = fmt.Sprintf("%x", sha256.Sum256(data))
			}
			in.RequestRemote, in.RequestMetered = remote, !remote
			in.Restrictions = []presets.Denial{{Pin: in.Preferences, Remote: remote, Metered: !remote}}
			ids := []string{"Personal"}
			if id == "SF-25-20" {
				ids = []string{"Organization", "Personal"}
				in.Offline.PolicyVerified = true
			}
			for _, choice := range ids {
				in.Offline.InitialIDs = []string{choice}
				out := explain(t, in, "blocked")
				index := 3
				if !remote {
					index = 4
				}
				d := out.Settings[index]
				if d.Effective != false || d.Mutable || d.Scope != "organization" || d.Reason != "mandatory" || d.Source.Pin != in.Preferences || d.Source.Pointer != "/restriction/"+d.Key || d.Denied == nil || d.Denied.Effective != true || d.Denied.Source.Pointer != "/request/"+d.Key || !slices.Equal(out.Selected, []string{choice}) {
					t.Fatal(out)
				}
			}
		})
	}
	t.Run("SF-25-22", func(t *testing.T) {
		in := reviewFixture(t)
		data, err := os.ReadFile("../../docs/bootstrap/m15-shared/readiness.json")
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(data, &in.Availability); err != nil {
			t.Fatal(err)
		}
		in.ForDeployment = true
		out := explain(t, in, "blocked")
		if out.Availability.Local != "ready" || out.Availability.Deployment != "blocked" {
			t.Fatal(out)
		}
		in.ForDeployment = false
		explain(t, in, "resolved")
	})
	t.Run("SF-25-23", func(t *testing.T) {
		in := reviewFixture(t)
		in.Offline.InitialIDs = []string{"Organization"}
		in.Offline.PolicyVerified = true
		// A proposed relaxation is review data only. No field can apply it.
		out := explain(t, in, "resolved")
		if out.Settings[6].Effective != "advisory" || !slices.Equal(out.Checklist, []string{"policy-binding", "worker-proof", "approval-gates"}) {
			t.Fatal(out)
		}
	})
	t.Run("SF-25-24", func(t *testing.T) {
		in := reviewFixture(t)
		in.Offline.InitialIDs = []string{"unknown"}
		in.Document = bytes.Replace(in.Document, []byte(`"remote": false`), []byte(`"rem\u006fte":"PRIVATE","remote":false`), 1)
		out, err := presets.Explain(in)
		if err != presets.ErrDocument || !reflect.DeepEqual(out, presets.Explanation{}) {
			t.Fatal("duplicate not rejected before expansion")
		}
	})
}

func TestExplanationBoundaries(t *testing.T) {
	in := reviewFixture(t)
	in.Offline.NativeEnvironment = true
	in.Offline.EnvironmentRules = []rune.Restriction{{Source: "policy", Allowed: []string{"managed"}}}
	if _, err := presets.Explain(in); err != presets.ErrPin {
		t.Fatal(err)
	}
	in.RulePins = map[string]presets.Pin{"policy": in.Preferences}
	out := explain(t, in, "blocked")
	d := out.Settings[7]
	if d.Effective != nil || d.Denied == nil || d.Denied.Effective != "native" || d.Source.Pin != in.Preferences || d.Mutable {
		t.Fatal(d)
	}
	in = reviewFixture(t)
	in.RequestRemote = true
	if got := explain(t, in, "resolved").Settings[3]; got.Effective != true || got.Shadowed.Effective != false {
		t.Fatal(got)
	}
	in.Restrictions = []presets.Denial{{Pin: in.Preferences, Remote: true}, {Pin: presets.BuiltinPin(), Remote: true}}
	first := explain(t, in, "blocked")
	slices.Reverse(in.Restrictions)
	if !reflect.DeepEqual(first, explain(t, in, "blocked")) {
		t.Fatal("rule order changed explanation")
	}
	in = reviewFixture(t)
	in.ForDeployment = true
	explain(t, in, "blocked")
	for _, raw := range [][]byte{{}, []byte("null"), append(slices.Clone(in.Document), '0'), bytes.Replace(in.Document, []byte(`"remote": false`), []byte(`"remote":"false"`), 1)} {
		in.Document = raw
		if out, err := presets.Explain(in); err == nil || !reflect.DeepEqual(out, presets.Explanation{}) {
			t.Fatal("accepted malformed bundle")
		}
	}
}

func TestMissingPolicyWithholdsRequests(t *testing.T) {
	in := reviewFixture(t)
	in.Offline.PolicyRequired = true
	in.RequestRemote = true
	in.RequestMetered = true
	out := explain(t, in, "blocked")
	for _, d := range out.Settings[3:5] {
		if d.Effective != false || d.Mutable || d.Reason != "missing-policy" || d.Denied == nil || d.Denied.Effective != true {
			t.Fatalf("%s should stay disabled", d.Key)
		}
	}
}

func TestPolicyAttribution(t *testing.T) {
	pin := func(n string) presets.Pin { return presets.Pin{Version: "internal/1", Digest: strings.Repeat(n, 64)} }
	for _, tc := range []struct {
		name            string
		values          [][]string
		retro, explicit bool
		source          string
	}{
		{"environment", [][]string{{"native", "managed"}, {"managed"}}, false, true, "2"},
		{"multiple vetoes", [][]string{{"native", "managed"}, {"managed"}, {"managed", "other"}}, false, true, "2"},
		{"factory retrospective", [][]string{{"advisory", "disabled"}, {"disabled"}}, true, false, "2"},
		{"requested retrospective", [][]string{{"disabled", "advisory"}, {"advisory"}}, true, true, "2"},
		{"disjoint with request", [][]string{{"native"}, {"managed"}}, false, true, "2"},
		{"disjoint without candidate", [][]string{{"native"}, {"managed"}}, false, false, ""},
	} {
		for _, reverse := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/reverse=%t", tc.name, reverse), func(t *testing.T) {
				in := reviewFixture(t)
				in.RulePins = map[string]presets.Pin{}
				var rules []rune.Restriction
				for i, values := range tc.values {
					id := fmt.Sprint(i + 1)
					in.RulePins[id] = pin(id)
					rules = append(rules, rune.Restriction{Source: id, Allowed: values})
				}
				if reverse {
					slices.Reverse(rules)
				}
				key := "environment"
				if tc.retro {
					key = "retrospective"
					in.Offline.RetrospectiveRules = rules
					in.Offline.DisableRetrospective = tc.explicit
				} else {
					in.Offline.EnvironmentRules = rules
					in.Offline.NativeEnvironment = tc.explicit
				}
				out := explain(t, in, "blocked")
				i := len(out.Settings) - 1
				d := out.Settings[i]
				if d.Key != key || d.Effective != nil || d.Mutable || len(d.Mandatory) != len(rules) || (d.Denied != nil) != tc.explicit || out.Compact()[i] != d.Value {
					t.Fatal(d)
				}
				if tc.source == "" {
					if d.Source != (presets.Reference{}) || d.Reason != "empty-intersection" {
						t.Fatal("collective conflict assigned to a single document", d)
					}
				} else if d.Source.Pin != pin(tc.source) || d.Source.Pointer != "/restriction/"+key {
					t.Errorf("wrong veto source %v", d.Source)
				}
			})
		}
	}
}

func TestEffectiveMutability(t *testing.T) {
	for _, tc := range []struct {
		name    string
		allowed [][]string
		want    bool
	}{
		{"unrestricted", nil, true},
		{"singleton", [][]string{{"native"}}, false},
		{"singleton intersection", [][]string{{"native", "managed"}, {"native", "other"}}, false},
		{"duplicates", [][]string{{"native", "native"}}, false},
		{"alternatives", [][]string{{"native", "managed"}}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := reviewFixture(t)
			in.Offline.NativeEnvironment = true
			in.RulePins = map[string]presets.Pin{}
			for i, allowed := range tc.allowed {
				key := fmt.Sprint(i)
				in.RulePins[key] = presets.Pin{Version: "internal/1", Digest: fmt.Sprintf("%064x", i+1)}
				in.Offline.EnvironmentRules = append(in.Offline.EnvironmentRules, rune.Restriction{Source: key, Allowed: allowed})
			}
			d := explain(t, in, "resolved").Settings[7]
			if d.Mutable != tc.want || d.Effective != "native" || d.Source.Pin != in.Preferences {
				t.Fatal(d)
			}
		})
	}
}
