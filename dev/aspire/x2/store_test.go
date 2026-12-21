package main

import (
	"os"
	"testing"
)

func newLab(t *testing.T) *service { return newLabMode(t, "individual") }

func newLabMode(t *testing.T, mode string) *service {
	t.Helper()
	lab := config{Run: "0123456789abcdef", Mode: mode, Backend: "local", Case: "X2-01", Keys: map[string]string{"W": "worker", "P": "publisher", "Ari": "owner", "Bo": "reviewer"}, Dir: t.TempDir()}
	f, err := load("../x2-fixture.json", lab.Mode)
	if err != nil {
		t.Fatal(err)
	}
	s, err := openService(lab, f)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.close)
	return s
}

func TestScopeAndAuthentication(t *testing.T) {
	s := newLab(t)
	r := s.request("submit", "submit", "")
	for _, mutate := range []func(*command){
		func(q *command) { q.Run = "other" }, func(q *command) { q.Actor = "P" }, func(q *command) { q.Scope = "other" },
		func(q *command) { q.Revision++ }, func(q *command) { q.Digest = "other" }, func(q *command) { q.Token = "other" },
	} {
		q := r
		mutate(&q)
		if s.authorized(q) {
			t.Fatal("accepted unbound command")
		}
	}
	if !s.authorized(r) {
		t.Fatal("valid request blocked")
	}
}

func TestImmutableEvidenceAndReceipts(t *testing.T) {
	s := newLab(t)
	r := s.request("submit", "submit", "")
	first, err := s.execute(r)
	if err != nil || first.Status != "pending" {
		t.Fatal(first, err)
	}
	if got, err := s.execute(r); err != nil || got != first {
		t.Fatal("receipt changed", err)
	}
	if _, err := s.execute(s.request("claim", "submit", first.Digest)); err == nil {
		t.Fatal("key reused")
	}
	if err := os.Remove(s.Dir + "/objects/" + s.f.Verification.Freeze.SHA256); err != nil {
		t.Fatal(err)
	}
	if got, err := s.execute(s.request("approve", "approve", first.Token+":"+first.Digest)); err == nil && got.Status == "approved" {
		t.Fatal("missing evidence accepted")
	}
}

func TestExclusiveOwnership(t *testing.T) {
	s := newLab(t)
	if other, err := openService(s.config, s.f); err == nil {
		other.close()
		t.Fatal("second owner acquired database")
	}
}

func approve(t *testing.T, s *service) reply {
	t.Helper()
	r, err := s.execute(s.request("submit", "submit", ""))
	if err != nil || r.Status != "pending" {
		t.Fatal("submit failed", err)
	}
	grant, err := s.execute(s.request("approve", "approve", r.Token+":"+r.Digest))
	if err != nil || grant.Status != "approved" {
		t.Fatal("approval failed", err)
	}
	return grant
}

func TestMissingAuditBlocksReceipt(t *testing.T) {
	s := newLab(t)
	grant := approve(t, s)
	s.acknowledge = func(key string) error { return install(s.Dir, "audit", []byte(key+"\n")) }
	q := s.request("claim", "A", grant.Token)
	r, err := s.execute(q)
	if err != nil || r.Status != "claimed" {
		t.Fatal("claim failed", err)
	}
	q.Lookup = true
	if r2, err := s.execute(q); err != nil || r != r2 {
		t.Fatal("receipt lost", err)
	}
	if err = os.Remove(s.Dir + "/audit"); err != nil {
		t.Fatal(err)
	}
	if _, err = s.execute(q); err == nil {
		t.Fatal("served receipt despite missing audit history")
	}
	s.close()
	if reopened, err := openService(s.config, s.f); err == nil {
		reopened.close()
		t.Fatal("reopened without audit tail")
	}
}

func TestUnacknowledgedCommitBlocksReplay(t *testing.T) {
	s := newLab(t)
	grant := approve(t, s)
	s.acknowledge = func(key string) error { return invalid }
	q := s.request("claim", "A", grant.Token)
	if _, err := s.execute(q); err == nil {
		t.Fatal("exposed unacknowledged receipt")
	}
	if _, err := s.execute(q); err == nil {
		t.Fatal("replay bypassed acknowledgement")
	}
	var n int
	if err := s.db.QueryRow("SELECT COUNT(*) FROM outbox WHERE acked=0").Scan(&n); err != nil || n != 1 {
		t.Fatal("outbox lost")
	}
}

func TestHumanPolicyAndVersionReadback(t *testing.T) {
	for _, mode := range []string{"individual", "organization"} {
		t.Run(mode, func(t *testing.T) {
			s := newLabMode(t, mode)
			p, err := s.execute(s.request("submit", "submit", ""))
			if err != nil {
				t.Fatal(err)
			}
			q := s.request("approve", "approve", p.Token+":"+p.Digest)
			fake := q
			fake.Token = s.Keys["W"]
			if _, err := s.execute(fake); err == nil {
				t.Fatal("worker used human capability")
			}
			old := s.f.actors.Approver
			s.f.actors.Approver = s.f.actors.Submitter
			if bad, err := s.execute(q); err == nil && bad.Status == "approved" {
				t.Fatal("invalid policy")
			}
			s.f.actors.Approver = old
			grant, err := s.execute(s.request("approve", "review", q.Witness))
			if err != nil || grant.Status != "approved" {
				t.Fatal("valid review blocked", err)
			}
			if err := install(s.Dir, "changed", []byte("other\n")); err != nil {
				t.Fatal(err)
			}
			denied, err := s.execute(s.request("claim", "A", grant.Token))
			if err != nil || denied.Status != "denied" {
				t.Fatal("changed version consumed", err)
			}
			var count int
			if err = s.db.QueryRow("SELECT COUNT(*) FROM consumptions").Scan(&count); err != nil || count != 0 {
				t.Fatal("claim leak")
			}
		})
	}
}
