package presets_test

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"reflect"
	"testing"

	"github.com/Thingstead/thingstead-forge/internal/presets"
)

func proposal(t *testing.T, raw []byte, version string, edits map[string]any) presets.Proposal {
	t.Helper()
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	doc["version"] = version
	for key, value := range edits {
		doc["base"].(map[string]any)[key] = value
	}
	data, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return presets.Proposal{Pin: presets.Pin{Version: version, Digest: fmt.Sprintf("%x", sha256.Sum256(data))}, Document: data, Decision: "preview"}
}

func TestReplayUpgrade(t *testing.T) {
	base := reviewFixture(t)
	base.Offline = presets.OfflineInput{Accepted: &presets.Binding{Pin: presets.BuiltinPin(), IDs: []string{"Personal"}}}
	next := proposal(t, base.Document, "0.2.0", map[string]any{"retrospective": "disabled"})
	replay := func(t *testing.T, in presets.ReviewInput, p *presets.Proposal, state string) presets.Replay {
		t.Helper()
		out, err := presets.ReplayUpgrade(in, p)
		if err != nil || out.State != state {
			t.Fatalf("%+v %v", out, err)
		}
		return out
	}
	t.Run("SF-25-25", func(t *testing.T) {
		in := base
		in.Document = proposal(t, in.Document, "0.1.0", map[string]any{"remote": true}).Document
		if _, err := presets.ReplayUpgrade(in, nil); err != presets.ErrPin {
			t.Fatal(err)
		}
	})
	t.Run("SF-25-26", func(t *testing.T) {
		p := next
		p.Pin.Version = "0.2.1"
		if _, err := presets.ReplayUpgrade(base, &p); err != presets.ErrPin {
			t.Fatal(err)
		}
	})
	t.Run("SF-25-27", func(t *testing.T) {
		in := base
		in.Document = nil
		out := replay(t, in, &next, "blocked")
		if out.Missing != "accepted-bundle" || out.Edited.Settings != nil || out.Pending != nil {
			t.Fatal(out)
		}
	})
	t.Run("SF-25-28", func(t *testing.T) {
		out := replay(t, base, nil, "resolved")
		if out.Retained.Pin != presets.BuiltinPin() || out.Edited.Settings[6].Effective != "advisory" || out.Candidate.Settings != nil {
			t.Fatal(out)
		}
	})
	t.Run("SF-25-29", func(t *testing.T) {
		out := replay(t, base, &next, "review")
		if len(out.Changes) != 1 || !out.Changes[0].Inherited || out.Changes[0].Old.Effective != "advisory" || out.Changes[0].Candidate.Effective != "disabled" || out.Retained.Pin != presets.BuiltinPin() || out.Pending != nil {
			t.Fatal(out)
		}
	})
	t.Run("SF-25-30", func(t *testing.T) {
		p := next
		p.Decision = "decline"
		before := explain(t, base, "resolved")
		out := replay(t, base, &p, "resolved")
		if !reflect.DeepEqual(before, out.Edited) || out.Retained.Pin != presets.BuiltinPin() || out.Pending != nil {
			t.Fatal(out)
		}
	})
	t.Run("SF-25-31", func(t *testing.T) {
		p := next
		p.Decision = "accept"
		out := replay(t, base, &p, "review")
		if out.Pending == nil || out.Pending.Pin != next.Pin || out.Retained.Pin != presets.BuiltinPin() {
			t.Fatal(out)
		}
		out.Pending.IDs[0] = "Team"
		if base.Offline.Accepted.IDs[0] != "Personal" || base.Offline.Accepted.Pin != presets.BuiltinPin() {
			t.Fatal("mutated input")
		}
	})
	t.Run("SF-25-32", func(t *testing.T) {
		in := base
		in.Offline.Accepted = &presets.Binding{Pin: next.Pin, IDs: []string{"Personal"}}
		in.Document = next.Document
		in.Restrictions = []presets.Denial{{Pin: in.Preferences, Remote: true}}
		rollback := proposal(t, base.Document, "0.0.9", map[string]any{"remote": true})
		rollback.Decision = "accept"
		out := replay(t, in, &rollback, "blocked")
		d := out.Candidate.Settings[3]
		if d.Effective != false || d.Denied == nil || d.Denied.Source.Pin != rollback.Pin || d.Source.Pin != in.Preferences || out.Pending != nil || out.Retained.Pin != next.Pin {
			t.Fatal(out)
		}
	})
	t.Run("masked change and added environment", func(t *testing.T) {
		in := base
		in.Offline.DisableRetrospective = true
		in.Offline.NativeEnvironment = true
		out := replay(t, in, &next, "review")
		if len(out.Changes) != 2 || !out.Changes[0].Inherited || out.Changes[0].Edited.Effective != "disabled" || out.Changes[1].Old != nil {
			t.Fatal(out)
		}
	})
	t.Run("closed vocabulary", func(t *testing.T) {
		for _, edit := range []map[string]any{{"remote": "false"}, {"unknown": true}, {"mode": "publish"}} {
			p := proposal(t, base.Document, "0.2.0", edit)
			if _, err := presets.ReplayUpgrade(base, &p); err == nil {
				t.Fatal(edit)
			}
		}
	})
	t.Run("missing policy", func(t *testing.T) {
		in := base
		in.Offline.PolicyRequired = true
		p := proposal(t, base.Document, "0.2.0", map[string]any{"metered": true})
		out := replay(t, in, &p, "blocked")
		if d := out.Candidate.Settings[4]; d.Effective != false || d.Denied == nil || d.Mutable {
			t.Fatal(d)
		}
	})
}

func TestMissingPolicyAttribution(t *testing.T) {
	for _, tc := range []struct {
		name, key string
		index     int
		explicit  bool
	}{
		{"remote default", "remote", 3, false},
		{"metered default", "metered", 4, false},
		{"explicit remote over default", "remote", 3, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := reviewFixture(t)
			in.Offline = presets.OfflineInput{PolicyRequired: true, Accepted: &presets.Binding{Pin: presets.BuiltinPin(), IDs: []string{"Personal"}}}
			in.RequestRemote = tc.explicit
			p := proposal(t, in.Document, "0.2.0", map[string]any{tc.key: true})
			p.Decision = "accept"
			out, err := presets.ReplayUpgrade(in, &p)
			if err != nil || out.State != "blocked" || out.Candidate.State != "blocked" || out.Pending != nil {
				t.Fatalf("unexpected replay %+v, %v", out, err)
			}
			d := out.Candidate.Settings[tc.index]
			want := presets.Value{Key: tc.key, Effective: false}
			if d.Value != want || out.Candidate.Compact()[tc.index] != want || d.Mutable || d.Reason != "missing-policy" || d.Scope != "organization" {
				t.Errorf("incorrect fallback attribution %+v", d)
			}
			source := presets.Reference{Pin: p.Pin, Pointer: "/base/" + tc.key}
			if tc.explicit {
				source = presets.Reference{Pin: in.Preferences, Pointer: "/request/remote"}
			}
			if d.Denied == nil || *d.Denied != (presets.Value{Key: tc.key, Effective: true, Source: source}) {
				t.Errorf("incorrect denied request %+v", d.Denied)
			}
		})
	}
}
