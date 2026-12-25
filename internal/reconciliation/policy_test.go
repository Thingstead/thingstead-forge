package reconciliation

import (
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func encoded(t *testing.T, v any) string {
	t.Helper()
	buf, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(buf)
}

func policyFixture(t *testing.T) (baseline, snapshots, scan, contextView, localBundle) {
	t.Helper()
	b, f, s := editFixture(t)
	var w struct {
		Policy   struct{ Allowed []string }
		Bindings map[string]string
	}
	var o struct {
		Bundle object
		Pin    bundlePin
	}
	if json.Unmarshal([]byte(raw(t, "workspace")), &w) != nil || json.Unmarshal([]byte(raw(t, "onboarding")), &o) != nil {
		t.Fatal("shared input")
	}
	if hash(encoded(t, o.Bundle)) != o.Pin.Digest || hash(encoded(t, object{"allowed": w.Policy.Allowed})) != s.Policy {
		t.Fatal("fixture pin")
	}
	defaults := o.Bundle["base"].(object)
	base := localBundle{o.Pin, defaults["retrospective"].(string)}
	defaults["retrospective"] = "disabled"
	o.Bundle["version"] = "0.2.0"
	upgraded := localBundle{bundlePin{"0.2.0", hash(encoded(t, o.Bundle))}, "disabled"}
	web := key{s.Facts[3].id(), "manager"}
	v := contextView{Policy: policyView{Digest: s.Policy, OrganizationRequired: true, OrganizationBound: true, PracticesEligible: true, Allowed: map[key][]string{web: w.Policy.Allowed}}, Accepted: o.Pin, Trusted: []localBundle{base}, Before: w.Bindings, Now: maps.Clone(w.Bindings)}
	return b, f, s, v, upgraded
}

func declared(t *testing.T, b *baseline, f *snapshots) {
	var fixture struct{ Declaration object }
	var catalog object
	if json.Unmarshal([]byte(raw(t, "onboarding")), &fixture) != nil || json.Unmarshal([]byte(f.Accepted[catalogFile].Raw), &catalog) != nil {
		t.Fatal("declaration")
	}
	catalog["spec"].(object)["relationships"] = []object{fixture.Declaration}
	text := encoded(t, catalog) + "\n"
	f.Accepted[catalogFile] = image{Raw: text}
	f.Current = f.Accepted
	b.Config.Digests[catalogFile] = hash(text)
}

func moveModule(f *fact, dir string) mapping {
	id := f.id()
	f.Path = dir + "/go.mod"
	f.Sources = []source{{f.Path, f.Sources[0].Digest}}
	return mapping{id, f.id()}
}

func TestPolicyIdentity(t *testing.T) {
	for n := 21; n <= 30; n++ {
		t.Run(fmt.Sprintf("SF-29-%02d", n), func(t *testing.T) {
			b, files, s, v, upgrade := policyFixture(t)
			web := key{s.Facts[3].id(), "manager"}
			want, why := blocked, policyUnavailable
			switch n {
			case 21:
				v.Policy.Allowed[web] = []string{"npm"}
				s.Policy = hash(encoded(t, object{"allowed": v.Policy.Allowed[web]}))
				v.Policy.Digest = s.Policy
				why = forbiddenChoice
			case 22:
				v.Policy.OrganizationBound = false
			case 23:
				s.Policy = hash("new mandatory policy revision with the same choices")
				v.Policy.Digest = s.Policy
				want, why = propose, policyChanged
			case 24, 25:
				v.Trusted = append(v.Trusted, upgrade)
				want, why = unchanged, ""
				if n == 25 {
					v.Requested = &upgrade.Pin
					s.Bundle = upgrade.Pin.Digest
					want, why = propose, bundleChanged
				}
			case 26:
				v.Trusted = []localBundle{upgrade}
				why = bundleUnavailable
			case 27:
				for repo, id := range v.Now {
					v.Now[repo] = "relocated-" + id
				}
				want, why = review, rebindRequired
			case 28:
				first := moveModule(&s.Facts[1], "lib")
				second := moveModule(&s.Facts[2], "tools-new")
				second.To = first.To
				v.Mappings = []mapping{first, second}
				why = invalidMapping
			case 29:
				declared(t, &b, &files)
				s.Facts = slices.Delete(s.Facts, 0, 1)
				want, why = review, unresolved
			case 30:
				// An old selection cannot make a revoked deployment eligible.
				s.Policy = hash("current stricter deployment requirements")
				v.Policy.Digest = s.Policy
				v.Deployment = &deploymentView{Policy: b.Scan.Policy, Eligible: false, Revoked: true}
				why = readinessDenied
			}
			prior := encoded(t, b.Scan)
			before := files
			got := assess(&b, files, s, v)
			if got.Outcome != want || got.InvalidatesApproval != (want != unchanged) || got.Changes.Preview != "" || prior != encoded(t, b.Scan) || before != files {
				t.Fatal("unexpected outcome or mutation", got.Outcome)
			}
			if why != "" && !slices.ContainsFunc(got.Findings, func(d finding) bool { return d.Reason == why }) {
				t.Fatal("missing explanation", why)
			}
			switch n {
			case 21:
				if b.Overrides[web] != "pnpm" || len(got.Changes.Choices) != 0 {
					t.Fatal("choice replaced")
				}
			case 23:
				if got.PreviousPolicy != b.Scan.Policy || got.CurrentPolicy != s.Policy || got.Changes.Outcome != unchanged {
					t.Fatal("policy-only change")
				}
			case 24:
				if got.CurrentBundle.Pin != v.Accepted || len(got.Findings) != 0 {
					t.Fatal("automatic upgrade")
				}
			case 25:
				if got.PreviousBundle != v.Trusted[0] || got.PreviousBundle.Retrospective != "advisory" || got.CurrentBundle != upgrade || got.Changes.Outcome != unchanged {
					t.Fatal("bundle explanation")
				}
			case 26:
				if got.PreviousBundle.Pin != v.Accepted {
					t.Fatal("lost missing pin")
				}
			case 27:
				if len(got.Findings) != 2 || got.Findings[0].Repository != "demo/api" || got.Changes.Outcome != unchanged {
					t.Fatal("lost root identity")
				}
			case 29:
				if len(got.Findings) != 1 || got.Findings[0].Target != b.Scan.Facts[0].id() || got.Findings[0].Component != web.Component {
					t.Fatal("edge identity")
				}
			}
			slices.Reverse(s.Roots)
			slices.Reverse(s.Facts)
			slices.Reverse(v.Mappings)
			slices.Reverse(v.Trusted)
			if !reflect.DeepEqual(got, assess(&b, files, s, v)) {
				t.Fatal("ordering changed assessment")
			}
			t.Logf("actor=demo-actor revision=%s outcome=%s findings=%d", b.Revision, got.Outcome, len(got.Findings))
		})
	}
}

func TestPolicyBoundaries(t *testing.T) {
	for _, variant := range []string{"stale policy", "implicit upgrade", "missing accepted", "wrong digest", "duplicate version", "revoked consent", "missing root", "alias", "revoked proof", "stale proof", "changed preference", "mapping", "collision", "unresolved catalog", "valid edge", "current deployment", "edited policy"} {
		t.Run(variant, func(t *testing.T) {
			b, f, s, v, up := policyFixture(t)
			want := blocked
			switch variant {
			case "stale policy":
				v.Policy.Digest = hash("different")
			case "implicit upgrade":
				v.Trusted = append(v.Trusted, up)
				s.Bundle = up.Pin.Digest
			case "missing accepted":
				v.Trusted = []localBundle{up}
				v.Requested = &up.Pin
				s.Bundle = up.Pin.Digest
			case "wrong digest":
				v.Trusted[0].Pin.Digest = hash("wrong")
			case "duplicate version":
				v.Trusted = append(v.Trusted, v.Trusted[0])
			case "revoked consent":
				s.Roots[0].Authorized = false
			case "missing root":
				delete(v.Now, "demo/api")
			case "alias":
				v.Now["demo/api"] = v.Now["demo/app"]
			case "revoked proof":
				v.Deployment = &deploymentView{Policy: s.Policy, Eligible: true, Revoked: true}
			case "stale proof":
				v.Deployment = &deploymentView{Policy: hash("old"), Eligible: true}
			case "current deployment":
				v.Deployment = &deploymentView{Policy: s.Policy, Eligible: true}
				want = unchanged
			case "changed preference":
				f.Current[profileFile].Raw = strings.ReplaceAll(f.Current[profileFile].Raw, "pnpm", "npm")
				v.Policy.Allowed[key{s.Facts[3].id(), "manager"}] = []string{"pnpm"}
			case "mapping", "collision":
				pair := moveModule(&s.Facts[2], "new")
				v.Mappings = []mapping{pair}
				if variant == "collision" {
					v.Mappings[0].To = s.Facts[1].id()
				} else {
					want = review
				}
			case "unresolved catalog", "valid edge":
				declared(t, &b, &f)
				want = unchanged
				if variant == "unresolved catalog" {
					id := s.Facts[0].id()
					f.Current[catalogFile].Raw = strings.Replace(f.Current[catalogFile].Raw, id, hash("other"), 1)
					want = review
				}
			case "edited policy":
				s.Policy = hash("new")
				v.Policy.Digest = s.Policy
				f.Current[profileFile].Raw += "# keep\n"
				want = review
			}
			got := assess(&b, f, s, v)
			if got.Outcome != want || got.Changes.Preview != "" {
				t.Fatal("unexpected assessment", got.Outcome)
			}
			if variant == "unresolved catalog" && (len(got.Findings) != 1 || got.Findings[0].Reason != unresolved) {
				t.Fatal("lost endpoint")
			}
		})
	}
}
