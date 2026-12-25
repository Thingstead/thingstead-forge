package reconciliation

import (
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
)

func hasReason(a assessment, why reason) bool {
	return slices.ContainsFunc(a.Findings, func(f finding) bool { return f.Reason == why })
}

func TestAdoptionDenials(t *testing.T) {
	for _, why := range []reason{readinessDenied, policyUnavailable, practiceDenied, forbiddenChoice, incomplete, adoptionRequired} {
		t.Run(string(why), func(t *testing.T) {
			b, f, s, v, _ := policyFixture(t)
			b.Revision = ""
			switch why {
			case readinessDenied:
				v.Deployment = &deploymentView{Policy: s.Policy, Eligible: true, Revoked: true}
			case policyUnavailable:
				v.Policy.OrganizationBound = false
			case practiceDenied:
				v.Policy.PracticesEligible = false
			case forbiddenChoice:
				v.Policy.Allowed = nil
			case incomplete:
				s.Roots[0].Authorized = false
			}
			want := blocked
			if why == adoptionRequired {
				want = review
			}
			for _, prior := range []*baseline{nil, &b} {
				got := assess(prior, f, s, v)
				if got.Outcome != want || !hasReason(got, why) || !hasReason(got, adoptionRequired) || !got.InvalidatesApproval || got.Changes.Preview != "" {
					t.Errorf("expected adoption and %s, got %s", why, got.Outcome)
				}
			}
		})
	}
}

func TestWithdrawPartialPreview(t *testing.T) {
	b, f, s, v, upgrade := policyFixture(t)
	f.Current[profileFile].Raw = strings.Replace(f.Current[profileFile].Raw, `"tests": []`, `"tests": ["jest"]`, 1)
	s.Facts = append(s.Facts, fact{"demo/app", "go", "lib/go.mod", "minimum", observed, []string{"1.26.12"}, []source{{"lib/go.mod", hash("module example.test/lib\n")}}})
	if got := assess(&b, f, s, v); got.Outcome != propose || got.Changes.Preview != resources[catalogFile].path {
		t.Fatal("lost isolated proposal")
	}
	both := v
	both.Trusted = append(slices.Clone(v.Trusted), upgrade)
	both.Requested = &upgrade.Pin
	both.Policy.Digest = hash("changed")
	scanBoth := s
	scanBoth.Policy, scanBoth.Bundle = both.Policy.Digest, upgrade.Pin.Digest
	combined := assess(&b, f, scanBoth, both)
	if combined.Outcome != review || combined.Changes.Outcome != review || combined.Changes.Preview != "" || !hasReason(combined, policyChanged) || !hasReason(combined, bundleChanged) {
		t.Fatal("combined pin changes lost held review")
	}
	for _, why := range []reason{policyChanged, bundleChanged, forbiddenChoice} {
		view, fresh := v, s
		want := review
		switch why {
		case policyChanged:
			fresh.Policy = hash("updated policy")
			view.Policy.Digest = fresh.Policy
		case bundleChanged:
			view.Trusted = append(view.Trusted, upgrade)
			view.Requested = &upgrade.Pin
			fresh.Bundle = upgrade.Pin.Digest
		case forbiddenChoice:
			view.Policy.Allowed = nil
			want = blocked
		}
		got := assess(&b, f, fresh, view)
		if got.Outcome != want || got.Changes.Outcome != review || got.Changes.Preview != "" || !hasReason(got, why) || len(got.Changes.Files) != 1 || got.Changes.Files[0].After != hash(f.Current[profileFile].Raw) {
			t.Errorf("lost held edit for %s", why)
		}
	}
}

func TestHistoricalOccupancy(t *testing.T) {
	b, f, s, v, _ := policyFixture(t)
	from, to := s.Facts[2].id(), s.Facts[1].id()
	b.Scan.Facts = slices.Delete(b.Scan.Facts, 1, 2)
	s.Facts = slices.Delete(s.Facts, 2, 3)
	v.Mappings = []mapping{{from, to}}
	for _, deleted := range []bool{false, true} {
		if deleted {
			f.Current[catalogFile] = image{Absent: true}
		}
		if got := assess(&b, f, s, v); got.Outcome != blocked || !hasReason(got, invalidMapping) {
			t.Errorf("occupied catalog destination allowed, deleted=%t", deleted)
		}
	}
}

func TestHistoricalRelations(t *testing.T) {
	b, f, s, v, _ := policyFixture(t)
	declared(t, &b, &f)
	catalog := document(f.Accepted[catalogFile].Raw, "Catalog")
	spec := catalog["spec"].(object)
	edge := spec["relationships"].([]any)[0].(object)
	legacy := object{"source": edge["source"], "target": edge["target"], "relation": "legacyLink", "evidence": "observed"}
	spec["relationships"] = []object{legacy, edge}
	f.Accepted[catalogFile].Raw = encoded(t, catalog)
	b.Config.Digests[catalogFile] = hash(f.Accepted[catalogFile].Raw)
	s.Facts = slices.Delete(s.Facts, 0, 1)
	got := assess(&b, f, s, v)
	if got.Outcome != review || len(got.Findings) != 2 {
		t.Fatalf("lost historical relation, got %d findings", len(got.Findings))
	}
	first, other := got.Findings[0], got.Findings[1]
	if first.Relation != "consumesApi" || other.Relation != "legacyLink" || first.Component != edge["source"] || first.Target != edge["target"] || other.Component != first.Component || other.Target != first.Target {
		t.Fatal("incorrect relation identity")
	}
	if !slices.Equal(first.Support, []edgeSupport{
		{true, b.Config.Digests[catalogFile], "/spec/relationships/1", "declared"},
		{false, hash(f.Current[catalogFile].Raw), "/spec/relationships/0", "declared"},
	}) || !slices.Equal(other.Support, []edgeSupport{{true, b.Config.Digests[catalogFile], "/spec/relationships/0", "observed"}}) {
		t.Fatal("lost evidence across snapshots")
	}
}

func TestPolicyCompatibility(t *testing.T) {
	b, f, s, v, upgrade := policyFixture(t)
	v.Trusted = append(v.Trusted, upgrade)
	v.Requested = &upgrade.Pin
	s.Bundle = upgrade.Pin.Digest
	if got := assess(&b, f, s, v); got.Outcome != propose || !hasReason(got, bundleChanged) {
		t.Fatal("lost standalone upgrade")
	}
	v.Requested = nil
	if got := assess(&b, f, s, v); got.Outcome != blocked || !hasReason(got, bundleUnavailable) {
		t.Fatal("implicit upgrade")
	}
	s.Bundle = b.Scan.Bundle
	v.Policy.OrganizationBound = false
	v.Deployment = &deploymentView{Policy: hash("earlier policy"), Eligible: true}
	if got := assess(nil, f, s, v); got.Outcome != blocked || !hasReason(got, readinessDenied) || !hasReason(got, policyUnavailable) || !hasReason(got, adoptionRequired) {
		t.Fatal("lost simultaneous denials")
	}
	v.Policy.OrganizationBound = true
	v.Deployment = &deploymentView{Policy: s.Policy, Eligible: true}
	if got := assess(nil, f, s, v); got.Outcome != review || len(got.Findings) != 1 || !hasReason(got, adoptionRequired) {
		t.Fatal("eligible adoption")
	}
}

func TestMappingCompatibility(t *testing.T) {
	b, f, s, v, _ := policyFixture(t)
	pair := moveModule(&s.Facts[2], "new")
	v.Mappings = []mapping{pair}
	if got := assess(&b, f, s, v); got.Outcome != review || !hasReason(got, mappingRequired) {
		t.Fatal("new destination must reach mapping review")
	}
	second := moveModule(&s.Facts[1], "other")
	v.Mappings = append(v.Mappings, mapping{pair.From, second.To})
	for range 2 {
		if got := assess(&b, f, s, v); got.Outcome != blocked || !hasReason(got, invalidMapping) {
			t.Fatal("split source accepted")
		}
		slices.Reverse(v.Mappings)
	}
}

func TestAdoptionObservations(t *testing.T) {
	for _, state := range []observation{denied, unsupported, missing, unset} {
		b, f, s, v, _ := policyFixture(t)
		b.Revision = ""
		original := s.Facts[0]
		s.Facts[0].State = state
		s.Facts[0].Values = nil
		s.Facts[0].Sources = nil
		for _, prior := range []*baseline{nil, &b} {
			got := assess(prior, f, s, v)
			reject := state == denied || state == unsupported
			if (!reject && got.Outcome != review) || (got.Outcome == blocked) != reject || hasReason(got, incomplete) != reject || !hasReason(got, adoptionRequired) {
				t.Errorf("adoption with %s returned %s", state, got.Outcome)
			}
		}
		s.Facts[0] = original
		if got := assess(nil, f, s, v); got.Outcome != review || len(got.Findings) != 1 || !hasReason(got, adoptionRequired) {
			t.Fatal("restored observation must still require adoption")
		}
	}
}

func TestDetachedRelationSupport(t *testing.T) {
	b, f, s, v, _ := policyFixture(t)
	declared(t, &b, &f)
	f.Current[catalogFile].Raw = strings.Replace(f.Current[catalogFile].Raw, `"declared"`, `"observed"`, 1)
	s.Facts = slices.Delete(s.Facts, 0, 1)
	want := assess(&b, f, s, v)
	if len(want.Findings) != 1 || len(want.Findings[0].Support) != 2 || want.Findings[0].Support[0].Evidence != "declared" || want.Findings[0].Support[1].Evidence != "observed" {
		t.Fatal("lost distinct evidence")
	}
	var group sync.WaitGroup
	for range 4 {
		group.Go(func() {
			got := assess(&b, f, s, v)
			if !reflect.DeepEqual(got, want) {
				t.Error("unstable assessment")
				return
			}
			got.Findings[0].Support[0].Pointer = "changed"
		})
	}
	group.Wait()
	if !reflect.DeepEqual(assess(&b, f, s, v), want) {
		t.Fatal("shared support")
	}
}
