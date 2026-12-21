package main

import "testing"

// Even without a competing intent, promoting a caught-up replica alone must
// never enable the next writer. Replay a once-valid request across epochs.
func TestFailoverRequiresFence(t *testing.T) {
	s := newLab(t)
	s.Case, s.Epoch, s.Keys["B"] = "X5-08", 1, "broker"
	grant := approve(t, s)
	s.acknowledge = func(key string) error { return install(s.Dir, "audit", []byte(key+"\n")) }
	claim, err := s.execute(s.request("claim", "A", grant.Token))
	if err != nil || claim.Status != "claimed" {
		t.Fatal("missing claim", err)
	}
	draft := s.f.plan()[0]
	stale := s.intentRequest("begin", draft, claim.Token)
	s.Epoch++
	check := func(q command, want string) {
		t.Helper()
		if r, err := s.execute(q); err != nil || r.Status != want {
			t.Fatalf("wanted %s, got %s, %v", want, r.Status, err)
		}
	}
	fresh := s.intentRequest("begin", draft, claim.Token)
	check(stale, "denied")
	check(fresh, "hold")
	s.Fenced = true
	check(stale, "denied")
	check(fresh, "intent")
	check(s.intentRequest("authorize", draft, claim.Token), "authorized")
}

func TestFailoverRouting(t *testing.T) {
	for _, id := range []string{"X5-07", "X5-08", "X5-02", "X2-05", "R06"} {
		c := config{Case: id, Backend: "shared", Epoch: 1}
		if failoverDSN(c) != primaryDSN {
			t.Fatal("trial bypassed primary", id)
		}
		c.Epoch++
		if (failoverDSN(c) == replicaDSN) != (id == "X5-07" || id == "X5-08") {
			t.Fatal("misrouted service restart", id)
		}
	}
}
