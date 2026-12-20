package approval

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
)

type publishing struct {
	store *ReviewStore
	j     JournalInput
	c     ClaimInput
	p     PublisherRequest
}

func pilot(t *testing.T, mode Mode) *publishing {
	t.Helper()
	x := claimTrial(mode)
	x.s.Bindings[0].AppID = "42"
	c := x.grant(t, "decision")
	grant := x.claim(c, "claim", "")
	if grant.Status != "claimed" {
		t.Fatal(grant)
	}
	j := JournalInput{Snapshot: x.s, Request: x.r, Evidence: x.e, Verification: x.p, Publisher: publisher, OperationID: grant.OperationID, Generation: grant.Generation, LeaseUntil: 300, Main: x.p.Commit, ObservedAt: x.s.Now, Verified: true}
	p := PublisherRequest{AppID: "42", Scope: x.s.Scope, Caller: publisher, PublisherRevision: x.s.Bindings[0].PublisherRevision}
	return &publishing{&x.store, j, c, p}
}

func (x *publishing) begin(t *testing.T, key string) {
	t.Helper()
	intent := x.store.Begin(x.j, key)
	requireStatus(t, intent, "intent")
	x.p.Effect = intent.Effect
	x.p.UploadHost, x.p.ReleaseID = "", ""
	if strings.HasPrefix(intent.Effect, "assets/") {
		x.p.UploadHost = "uploads.github.com"
		x.p.ReleaseID = x.store.InspectJournal(x.j.Snapshot.Scope, x.j.OperationID).ReleaseID
	}
}

func (x *publishing) write(t *testing.T, key, want string) {
	t.Helper()
	x.begin(t, key)
	requireStatus(t, x.store.Dispatch(x.j, key, x.p, ""), "sent")
	requireStatus(t, x.store.Reconcile(x.j, key), want)
}

func (x *publishing) audit(t *testing.T, effects int) PublisherAudit {
	t.Helper()
	inspect(t, x.store, x.j, effects)
	return x.store.InspectPublisher(x.j.Snapshot.Scope, x.j.OperationID)
}

func TestP01ScopedIssuance(t *testing.T) {
	modes(t, func(t *testing.T, m Mode) {
		x := pilot(t, m)
		requireStatus(t, x.store.Issue(x.j, "draft", x.p, ""), "reject")
		x.begin(t, "draft")
		for range 2 {
			requireStatus(t, x.store.Issue(x.j, "draft", x.p, ""), "claimed")
		}
		a := x.audit(t, 0)
		if a.Signatures != 1 || a.Tokens != 1 || !a.HasToken || a.Repository != "17" || a.Permissions != "contents:write,metadata:read" {
			t.Fatal(a)
		}
		requireStatus(t, x.store.Send(x.j, "draft", ""), "reject")
		x.audit(t, 0)
	})
}

func TestP02Substitution(t *testing.T) {
	modes(t, func(t *testing.T, m Mode) {
		for _, change := range []func(*PublisherRequest){
			func(p *PublisherRequest) { p.AppID = "43" }, func(p *PublisherRequest) { p.Scope.Installation = "other" }, func(p *PublisherRequest) { p.Scope.Repository = "other" }, func(p *PublisherRequest) { p.PublisherRevision = strings.Repeat("d", 40) }, func(p *PublisherRequest) { p.Caller = worker },
		} {
			x := pilot(t, m)
			x.begin(t, "draft")
			change(&x.p)
			requireStatus(t, x.store.Issue(x.j, "draft", x.p, ""), "reject")
			if a := x.audit(t, 0); a.Signatures != 0 || a.HasToken {
				t.Fatal(a)
			}
		}
	})
}

func TestP03InvalidResponse(t *testing.T) {
	modes(t, func(t *testing.T, m Mode) {
		for _, fault := range []string{"excess", "wrong_repository", "expired", "wrong_installation", "missing_proof"} {
			x := pilot(t, m)
			x.begin(t, "draft")
			requireStatus(t, x.store.Dispatch(x.j, "draft", x.p, fault), "hold")
			if a := x.audit(t, 0); a.HasToken || a.Signatures != 1 || a.Tokens != 0 {
				t.Fatal(a)
			}
		}
	})
}

func TestP04Refresh(t *testing.T) {
	modes(t, func(t *testing.T, m Mode) {
		x := pilot(t, m)
		x.write(t, "one", "staged")
		x.j.Snapshot.Now = 110
		x.j.ObservedAt = 110
		x.write(t, "two", "staged")
		if a := x.audit(t, 2); a.Tokens != 2 || a.Signatures != 2 || !a.HasToken {
			t.Fatal(a)
		}
	})
}

func TestP05Revoke(t *testing.T) {
	modes(t, func(t *testing.T, m Mode) {
		x := pilot(t, m)
		x.write(t, "one", "staged")
		x.begin(t, "two")
		if x.store.Claims("").Revoke(x.j.Snapshot, x.j.Request, "R", x.c.RequestID, x.c.DecisionID, "withdrawn").Status != "revoked" {
			t.Fatal("failed to revoke")
		}
		requireStatus(t, x.store.Dispatch(x.j, "two", x.p, ""), "hold")
		if a := x.audit(t, 1); a.HasToken || a.Revocations != 1 || a.Signatures != 1 {
			t.Fatal(a)
		}
	})
}

func TestP06UnsupportedWrite(t *testing.T) {
	modes(t, func(t *testing.T, m Mode) {
		for _, change := range []func(*PublisherRequest){
			func(p *PublisherRequest) { p.UploadHost = "uploads.github.com.example.invalid" }, func(p *PublisherRequest) { p.ReleaseID = "other" }, func(p *PublisherRequest) { p.Effect = "branch" }, func(p *PublisherRequest) { p.Effect = "delete" }, func(p *PublisherRequest) { p.Effect = "workflow" }, func(p *PublisherRequest) { p.Effect += "?redirect" },
		} {
			x := pilot(t, m)
			x.write(t, "one", "staged")
			x.begin(t, "two")
			change(&x.p)
			requireStatus(t, x.store.Dispatch(x.j, "two", x.p, ""), "reject")
			if a := x.audit(t, 1); a.Signatures != 1 {
				t.Fatal(a)
			}
		}
	})
}

func (x *publishing) publish(t *testing.T) ObservationInput {
	t.Helper()
	for i := range 7 {
		x.write(t, fmt.Sprint(i), "staged")
	}
	x.write(t, "public", "published")
	if a := x.audit(t, 8); a.HasToken || a.Revocations != 1 || a.Observations != 0 {
		t.Fatal(a)
	}
	in := ObservationInput{Snapshot: x.j.Snapshot, OperationID: x.j.OperationID, Observer: verifier, Main: x.j.Main, Downloads: map[string][]byte{}, Private: map[string][]byte{}, ControlsPassed: true, Cleanup: true}
	for k, data := range x.j.Evidence.Files {
		if strings.HasPrefix(k, "assets/") {
			in.Downloads[k] = bytes.Clone(data)
		} else {
			in.Private[k] = bytes.Clone(data)
		}
	}
	return in
}

func TestP07DamagedDownload(t *testing.T) {
	modes(t, func(t *testing.T, m Mode) {
		for _, path := range setupReview(m).p.paths()[:5] {
			x := pilot(t, m)
			in := x.publish(t)
			in.Downloads[path][0] ^= 1
			got := x.store.Observe(in, "check")
			if got.Status != "warning" || got.Recommended || !got.NewVersion {
				t.Fatal(got)
			}
			in.Downloads[path][0] ^= 1
			if x.store.Observe(in, "check").Status != "reject" {
				t.Fatal("rebound observation")
			}
			if x.store.Observe(in, "fresh").Recommended {
				t.Fatal("erased incident")
			}
			if a := x.audit(t, 8); a.Recommended || !a.NewVersion {
				t.Fatal(a)
			}
		}
	})
}

func TestP08ReadOnlyObservation(t *testing.T) {
	modes(t, func(t *testing.T, m Mode) {
		x := pilot(t, m)
		in := x.publish(t)
		got := x.store.Observe(in, "check")
		if got.Status != "observed" || !got.Recommended || got.NewVersion || got.ObservationID == "" || got != x.store.Observe(in, "check") {
			t.Fatal(got)
		}
		if a := x.audit(t, 8); a.Downloads != 5 || a.Observations != 1 || a.HasToken || !a.Recommended {
			t.Fatal(a)
		}
		var exported map[string]any
		if err := json.Unmarshal(got.Export(), &exported); err != nil {
			t.Fatal(err)
		}
		for field := range exported {
			if !slices.Contains([]string{"status", "observationId", "digest", "recommended", "newVersion", "reason"}, field) {
				t.Fatal("unsafe export", field)
			}
		}
		if exported["status"] != "observed" || exported["digest"] != got.Digest {
			t.Fatal(exported)
		}
		var fresh ReviewStore
		in.OperationID = got.ObservationID
		if fresh.Observe(in, "import").Status != "reject" {
			t.Fatal("import created authority")
		}
	})
}

func TestBrokerRechecksAuthorityBeforeRefresh(t *testing.T) {
	for _, mutate := range []func(*publishing){
		func(x *publishing) { x.j.Snapshot.Stale = true },
		func(x *publishing) { x.j.Main = strings.Repeat("d", 40) },
		func(x *publishing) { x.j.Verification.Cleanup = false },
		func(x *publishing) { x.j.Snapshot.Bindings[0].Reviewers = nil },
		func(x *publishing) { x.j.Snapshot.Now = 200; x.j.ObservedAt = 200 },
		func(x *publishing) { x.j.Evidence.Notes[0] ^= 1 },
		func(x *publishing) { x.j.Generation++ },
	} {
		x := pilot(t, Organization)
		x.write(t, "draft", "staged")
		x.begin(t, "asset")
		x.j.Snapshot.Now = 110
		x.j.ObservedAt = 110
		mutate(x)
		got := x.store.Dispatch(x.j, "asset", x.p, "")
		if got.Status != "hold" && got.Status != "reject" {
			t.Fatal(got)
		}
		if a := x.audit(t, 1); a.Signatures != 1 {
			t.Fatal("refreshed without authority", a)
		}
	}
}

func TestBrokerOwnershipChange(t *testing.T) {
	x := pilot(t, Organization)
	x.begin(t, "draft")
	requireStatus(t, x.store.Issue(x.j, "draft", x.p, ""), "claimed")
	x.j.Stopped, x.j.NoFlight = true, true
	next := x.store.Takeover(x.j, "transfer")
	requireStatus(t, next, "owned")
	if a := x.audit(t, 0); a.HasToken || a.Revocations != 1 {
		t.Fatal(a)
	}
	requireStatus(t, x.store.Dispatch(x.j, "draft", x.p, ""), "reject")
	x.j.Generation = next.Generation
	x.j.Stopped, x.j.NoFlight = false, false
	requireStatus(t, x.store.Dispatch(x.j, "draft", x.p, ""), "sent")
	if a := x.audit(t, 1); a.Tokens != 2 {
		t.Fatal(a)
	}
}

func TestObservationRequiresFreshIndependentChecks(t *testing.T) {
	for _, tc := range []struct {
		change func(*ObservationInput)
		want   string
	}{
		{func(in *ObservationInput) { in.Observer = publisher }, "reject"},
		{func(in *ObservationInput) { in.Snapshot.Scope.Tenant = "foreign" }, "reject"},
		{func(in *ObservationInput) { in.Snapshot.Stale = true }, "hold"},
		{func(in *ObservationInput) { in.Main = strings.Repeat("d", 40) }, "hold"},
		{func(in *ObservationInput) { in.Cleanup = false }, "warning"},
		{func(in *ObservationInput) { in.ControlsPassed = false }, "warning"},
		{func(in *ObservationInput) { delete(in.Private, "recipe.json") }, "warning"},
		{func(in *ObservationInput) { in.Private["recipe.json"][0] ^= 1 }, "warning"},
		{func(in *ObservationInput) { delete(in.Downloads, "assets/SHA256SUMS") }, "warning"},
		{func(in *ObservationInput) { in.Downloads["extra"] = []byte("file") }, "warning"},
	} {
		x := pilot(t, Organization)
		in := x.publish(t)
		tc.change(&in)
		if got := x.store.Observe(in, "check"); got.Status != tc.want || got.Recommended {
			t.Fatal(got)
		}
		if a := x.audit(t, 8); a.Recommended || a.HasToken {
			t.Fatal(a)
		}
	}
}

func TestFailedObservationWithdrawsRecommendation(t *testing.T) {
	x := pilot(t, Organization)
	in := x.publish(t)
	original := x.store.Observe(in, "first")
	if !original.Recommended {
		t.Fatal(original)
	}
	in.Downloads["assets/SHA256SUMS"][0] ^= 1
	if got := x.store.Observe(in, "incident"); got.Status != "warning" || !got.NewVersion {
		t.Fatal(got)
	}
	in.Downloads["assets/SHA256SUMS"][0] ^= 1
	if prior := x.store.Observe(in, "first"); prior != original {
		t.Fatal("receipt rewritten")
	}
	if a := x.audit(t, 8); a.Observations != 2 || a.Recommended || !a.NewVersion {
		t.Fatal(a)
	}
}

func TestObserverDoesNotAcceptJournalOnlyTrial(t *testing.T) {
	store, j, _ := journalTrial(t, Organization)
	for i := range 8 {
		key := fmt.Sprint(i)
		requireStatus(t, store.Begin(j, key), "intent")
		requireStatus(t, store.Send(j, key, ""), "sent")
		store.Reconcile(j, key)
	}
	in := ObservationInput{Snapshot: j.Snapshot, Observer: verifier, OperationID: j.OperationID}
	if got := store.Observe(in, "unbound"); got.Status != "reject" {
		t.Fatal(got)
	}
}

func TestStaleObservationCannotSupersedeWarning(t *testing.T) {
	x := pilot(t, Organization)
	in := x.publish(t)
	in.Snapshot.Now = 120
	in.ControlsPassed = false
	if got := x.store.Observe(in, "incident"); got.Status != "warning" {
		t.Fatal(got)
	}
	in.Snapshot.Now = 119
	in.ControlsPassed = true
	if got := x.store.Observe(in, "stale"); got.Status != "hold" {
		t.Fatal(got)
	}
	if a := x.audit(t, 8); a.Observations != 1 || a.Recommended {
		t.Fatal(a)
	}
}
