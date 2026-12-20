package approval

import (
	"fmt"
	"slices"
	"testing"
)

func journalTrial(t *testing.T, mode Mode) (*ReviewStore, JournalInput, ClaimInput) {
	t.Helper()
	x := claimTrial(mode)
	x.s.Delegations[0].ExpiresAt = 300
	c := x.grant(t, "decision")
	claim := x.claim(c, "claim", "")
	if claim.Status != "claimed" {
		t.Fatal(claim)
	}
	return &x.store, JournalInput{Snapshot: x.s, Request: x.r, Evidence: x.e, Verification: x.p, Publisher: c.Publisher, OperationID: claim.OperationID, Generation: claim.Generation, LeaseUntil: 300, Main: x.p.Commit, ObservedAt: x.s.Now, Verified: true}, c
}

func requireStatus(t *testing.T, got JournalReceipt, want string) {
	t.Helper()
	if got.Status != want {
		t.Fatalf("want %s, got %+v", want, got)
	}
}

func advance(t *testing.T, store *ReviewStore, j JournalInput, key string) {
	t.Helper()
	requireStatus(t, store.Begin(j, key), "intent")
	requireStatus(t, store.Send(j, key, ""), "sent")
	requireStatus(t, store.Reconcile(j, key), "staged")
}

func inspect(t *testing.T, store *ReviewStore, j JournalInput, effects int) JournalAudit {
	t.Helper()
	a := store.InspectJournal(j.Snapshot.Scope, j.OperationID)
	c := store.InspectClaims(j.Snapshot.Scope)
	if c.Claims != 1 || c.Consumptions != 1 || c.Operations != 1 || len(a.Effects) != effects {
		t.Fatalf("claims %+v journal %+v", c, a)
	}
	for i, e := range a.Entries {
		if e.Sequence != i+1 || e.OperationID != j.OperationID || e.Generation == 0 || e.At <= 0 || e.Digest == "" || e.Key == "" {
			t.Fatal("incomplete event", e)
		}
		if e.Kind == "confirmed" && (e.ReleaseID == "" || len(e.Proof) != 64) {
			t.Fatal("missing proof", e)
		}
	}
	return a
}

func TestJ01RecoverIntent(t *testing.T) {
	modes(t, func(t *testing.T, mode Mode) {
		store, j, _ := journalTrial(t, mode)
		requireStatus(t, store.Begin(j, "draft"), "intent")
		for _, proof := range [][2]bool{{false, false}, {true, false}, {false, true}} {
			j.Stopped, j.NoFlight = proof[0], proof[1]
			requireStatus(t, store.Takeover(j, "handoff"), "hold")
		}
		inspect(t, store, j, 0)
		j.Stopped, j.NoFlight = true, true
		take := store.Takeover(j, "handoff")
		requireStatus(t, take, "owned")
		j.Generation = take.Generation
		j.Stopped, j.NoFlight = false, false
		requireStatus(t, store.Send(j, "draft", ""), "sent")
		requireStatus(t, store.Reconcile(j, "draft"), "staged")
		a := inspect(t, store, j, 1)
		if len(a.Entries) != 4 || a.Entries[0].Kind != "intent" || a.Entries[1].Kind != "takeover" || a.Entries[2].Kind != "attempt" || a.Entries[3].Kind != "confirmed" || a.Generation != 2 {
			t.Fatal(a)
		}
	})
}

func TestJ02LostDraft(t *testing.T)      { lostResponse(t, 0) }
func TestJ03LostUpload(t *testing.T)     { lostResponse(t, 1) }
func TestJ08LostVisibility(t *testing.T) { lostResponse(t, 7) }

func lostResponse(t *testing.T, n int) {
	t.Helper()
	modes(t, func(t *testing.T, mode Mode) {
		store, j, _ := journalTrial(t, mode)
		for i := range n {
			advance(t, store, j, fmt.Sprint(i))
		}
		requireStatus(t, store.Begin(j, "lost"), "intent")
		requireStatus(t, store.Send(j, "lost", "lost_response"), "hold")
		inspect(t, store, j, n+1)
		if got := store.Send(j, "lost", ""); got.Status == "sent" {
			t.Fatal("blind replay")
		}
		got := store.Reconcile(j, "lost")
		want := "staged"
		if n == 7 {
			want = "published"
		}
		requireStatus(t, got, want)
		if got != store.Reconcile(j, "lost") {
			t.Fatal("receipt changed")
		}
		a := inspect(t, store, j, n+1)
		if len(a.Entries) != 3*(n+1) || a.ReleaseID == "" || a.Observations != 0 {
			t.Fatal(a)
		}
		if n == 7 {
			expected := append([]string{"draft"}, j.Verification.paths()[:5]...)
			expected = append(expected, "tag", "publish")
			if !slices.Equal(a.Effects, expected) || a.Publications != 1 || len(a.AssetIDs) != 5 {
				t.Fatal(a)
			}
			requireStatus(t, store.Begin(j, "again"), "reject")
		} else if a.Publications != 0 {
			t.Fatal("premature receipt")
		}
	})
}

func TestJ04Starter(t *testing.T) {
	modes(t, func(t *testing.T, mode Mode) {
		store, j, _ := journalTrial(t, mode)
		advance(t, store, j, "draft")
		requireStatus(t, store.Begin(j, "upload"), "intent")
		requireStatus(t, store.Send(j, "upload", "starter"), "hold")
		before := inspect(t, store, j, 2)
		for range 2 {
			requireStatus(t, store.Reconcile(j, "upload"), "hold")
		}
		requireStatus(t, store.Send(j, "upload", ""), "hold")
		after := inspect(t, store, j, 2)
		if len(after.AssetIDs) != 1 || len(after.Entries) != 5 || !slices.Equal(before.Entries, after.Entries) {
			t.Fatal(after)
		}
	})
}

func TestJ05ExpiredLease(t *testing.T) {
	modes(t, func(t *testing.T, mode Mode) {
		store, j, _ := journalTrial(t, mode)
		advance(t, store, j, "draft")
		j.LeaseUntil = j.Snapshot.Now
		j.Verified = false
		requireStatus(t, store.Begin(j, "upload"), "hold")
		requireStatus(t, store.Takeover(j, "take"), "hold")
		if inspect(t, store, j, 1).Generation != 1 {
			t.Fatal("changed writer")
		}
	})
}

func TestJ06StaleWriter(t *testing.T) {
	modes(t, func(t *testing.T, mode Mode) {
		store, j, _ := journalTrial(t, mode)
		requireStatus(t, store.Begin(j, "draft"), "intent")
		j.Stopped, j.NoFlight = true, true
		requireStatus(t, store.Takeover(j, "take"), "owned")
		requireStatus(t, store.Begin(j, "later"), "reject")
		requireStatus(t, store.Send(j, "draft", ""), "reject")
		if inspect(t, store, j, 0).Generation != 2 {
			t.Fatal("generation")
		}
	})
}

func TestJ07LostAuthority(t *testing.T) {
	modes(t, func(t *testing.T, mode Mode) {
		for _, expired := range []bool{false, true} {
			store, j, _ := journalTrial(t, mode)
			advance(t, store, j, "draft")
			if expired {
				j.Snapshot.Now = 200
				j.ObservedAt = 200
			} else {
				j.Main = "moved"
			}
			requireStatus(t, store.Begin(j, "upload"), "hold")
			inspect(t, store, j, 1)
		}
	})
}

func TestJournalReadbackRejectsReplacement(t *testing.T) {
	for name, mutate := range map[string]func(*fakeRelease){
		"release":          func(r *fakeRelease) { r.ReleaseID += "x" },
		"ownership":        func(r *fakeRelease) { r.Owner += "x" },
		"revision":         func(r *fakeRelease) { r.Target += "x" },
		"notes":            func(r *fakeRelease) { r.Notes[0] ^= 1 },
		"tag name":         func(r *fakeRelease) { r.TagName += "x" },
		"tag target":       func(r *fakeRelease) { r.TagTarget += "x" },
		"visibility":       func(r *fakeRelease) { r.Visible = false },
		"unexpected asset": func(r *fakeRelease) { r.Assets["extra"] = fakeAsset{} },
	} {
		t.Run(name, func(t *testing.T) { rejectChangedRelease(t, mutate) })
	}
	for _, path := range setupReview(Organization).p.paths()[:5] {
		t.Run(path, func(t *testing.T) {
			rejectChangedRelease(t, func(r *fakeRelease) { a := r.Assets[path]; a.ID += "x"; r.Assets[path] = a })
			rejectChangedRelease(t, func(r *fakeRelease) { r.Assets[path].Data[0] ^= 1 })
			rejectChangedRelease(t, func(r *fakeRelease) { delete(r.Assets, path) })
		})
	}
}

func rejectChangedRelease(t *testing.T, mutate func(*fakeRelease)) {
	t.Helper()
	store, j, _ := journalTrial(t, Organization)
	for i := range 7 {
		advance(t, store, j, fmt.Sprint(i))
	}
	requireStatus(t, store.Begin(j, "publish"), "intent")
	requireStatus(t, store.Send(j, "publish", "lost_response"), "hold")
	mutate(&store.claims.operations[j.OperationID].journal.remote)
	requireStatus(t, store.Reconcile(j, "publish"), "hold")
	j.Stopped, j.NoFlight = true, true
	requireStatus(t, store.Takeover(j, "take"), "hold")
	if a := inspect(t, store, j, 8); a.Publications != 0 || len(a.Entries) != 23 {
		t.Fatal(a)
	}
}

func TestJournalReconcileAfterRevocation(t *testing.T) {
	store, j, c := journalTrial(t, Organization)
	requireStatus(t, store.Begin(j, "draft"), "intent")
	requireStatus(t, store.Send(j, "draft", "lost_response"), "hold")
	if got := store.Claims("").Revoke(j.Snapshot, j.Request, "R", c.RequestID, c.DecisionID, "withdrawn"); got.Status != "revoked" {
		t.Fatal(got)
	}
	requireStatus(t, store.Reconcile(j, "draft"), "staged")
	requireStatus(t, store.Begin(j, "upload"), "hold")
	inspect(t, store, j, 1)
}

func TestJournalBrokerRefresh(t *testing.T) {
	for _, change := range []func(*JournalInput){
		func(j *JournalInput) { j.LeaseUntil = j.Snapshot.Now },
		func(j *JournalInput) { j.Main = "moved" },
		func(j *JournalInput) { j.Snapshot.Now = 200; j.ObservedAt = 200 },
		func(j *JournalInput) { j.Snapshot.Bindings[0].Generation++ },
		func(j *JournalInput) { j.Snapshot.Bindings[0].Reviewers = nil },
		func(j *JournalInput) { j.Snapshot.Stale = true },
		func(j *JournalInput) { j.ObservedAt-- },
		func(j *JournalInput) { j.Evidence.Notes[0] ^= 1 },
		func(j *JournalInput) { j.Verified = false },
	} {
		store, j, _ := journalTrial(t, Organization)
		requireStatus(t, store.Begin(j, "draft"), "intent")
		change(&j)
		requireStatus(t, store.Send(j, "draft", ""), "hold")
		j.Stopped, j.NoFlight = true, true
		requireStatus(t, store.Takeover(j, "take"), "hold")
		inspect(t, store, j, 0)
	}
}

func TestJournalScopedRetry(t *testing.T) {
	store, j, _ := journalTrial(t, Organization)
	first := store.Begin(j, "draft")
	requireStatus(t, first, "intent")
	if store.Begin(j, "draft") != first {
		t.Fatal("intent changed")
	}
	requireStatus(t, store.Send(j, "other", ""), "reject")
	requireStatus(t, store.Send(j, "draft", ""), "sent")
	requireStatus(t, store.Reconcile(j, "draft"), "staged")
	for _, change := range []func(*JournalInput){
		func(j *JournalInput) { j.Generation++ },
		func(j *JournalInput) { j.Request.Scope.Tenant = "elsewhere" },
		func(j *JournalInput) { j.OperationID = "missing" },
		func(j *JournalInput) { j.Publisher = worker },
	} {
		other := j
		change(&other)
		requireStatus(t, store.Begin(other, "draft"), "reject")
		requireStatus(t, store.Reconcile(other, "draft"), "reject")
	}
	inspect(t, store, j, 1)
}

func TestJournalRacingSends(t *testing.T) {
	store, j, _ := journalTrial(t, Organization)
	requireStatus(t, store.Begin(j, "draft"), "intent")
	results := make(chan JournalReceipt, 8)
	for range cap(results) {
		go func() { results <- store.Send(j, "draft", "") }()
	}
	sent := 0
	for range cap(results) {
		if (<-results).Status == "sent" {
			sent++
		}
	}
	if sent != 1 {
		t.Fatalf("sent %d", sent)
	}
	requireStatus(t, store.Reconcile(j, "draft"), "staged")
	inspect(t, store, j, 1)
}
