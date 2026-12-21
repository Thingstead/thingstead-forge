package main

import (
	"net"
	"os"
	"strconv"
	"testing"
)

func claimLab(t *testing.T, id, variant string) *service {
	t.Helper()
	s := newLab(t)
	s.Case, s.Variant = id, variant
	s.acknowledge = func(key string) error { return install(s.Dir, "audit", []byte(key+"\n")) }
	return s
}

func TestClaimBoundary(t *testing.T) {
	for _, at := range []int{199, 200, 201} {
		t.Run(strconv.Itoa(at), func(t *testing.T) {
			s := claimLab(t, "C04", strconv.Itoa(at))
			want := "denied"
			if at == 199 {
				s.Case, s.Variant = "C01", "default"
				want = "claimed"
			}
			grant := approve(t, s)
			q := s.request("claim", "A", grant.Token)
			r, err := s.execute(q)
			if err != nil || r.Status != want {
				t.Fatalf("got %s, %v", r.Status, err)
			}
			if again, err := s.execute(q); err != nil || again != r {
				t.Fatal("receipt mismatch")
			}
		})
	}
}

func TestClaimFaults(t *testing.T) {
	for _, stage := range []string{"binding", "lock", "lookup", "decision", "objects", "conflict", "reservation", "consumption", "journal", "outbox", "receipt"} {
		t.Run(stage, func(t *testing.T) {
			s := claimLab(t, "C07", stage)
			grant := approve(t, s)
			r, err := s.execute(s.request("claim", "A", grant.Token))
			if err != nil || r.Status != "rollback" {
				t.Fatal("fault did not fire", err)
			}
			var n int
			if err := s.db.QueryRow("SELECT (SELECT COUNT(*) FROM receipts)+(SELECT COUNT(*) FROM reservations)+(SELECT COUNT(*) FROM consumptions)+(SELECT COUNT(*) FROM journal)+(SELECT COUNT(*) FROM outbox)").Scan(&n); err != nil || n != 2 {
				t.Fatal("partial commit", err)
			}
			reopenClaim(t, s)
		})
	}
}

func reopenClaim(t *testing.T, s *service) {
	t.Helper()
	c := s.config
	c.Epoch = 2
	s.close()
	next, err := openService(c, s.f)
	if err != nil {
		t.Fatal(err)
	}
	defer next.close()
	if r, err := next.execute(c.probe("reopen")); err != nil || r.Status != "verified" {
		t.Fatal("restart verification", err)
	}
}

func TestClaimDiskAndOwnership(t *testing.T) {
	for _, v := range []string{"object-sync", "db-commit"} {
		t.Run(v, func(t *testing.T) {
			s := claimLab(t, "R02", v)
			if r, e := s.execute(s.request("submit", "submit", "")); e != nil || r.Status != "rollback" {
				t.Fatal(r, e)
			}
			reopenClaim(t, s)
		})
	}
	s := claimLab(t, "R03", "shared-storage")
	s.close()
	c := s.config
	c.Epoch = 2
	if other, err := openService(c, s.f); err != busy {
		if other != nil {
			other.close()
		}
		t.Fatal("shared storage admitted without contention")
	}
}

func TestClaimBusyRetry(t *testing.T) {
	s := claimLab(t, "R01", "default")
	grant := approve(t, s)
	q := s.request("claim", "A", grant.Token)
	r, err := s.execute(q)
	if err != nil || r.Status != "claimed" {
		t.Fatal(r, err)
	}
	if loser, e := s.execute(s.request("claim", "B", grant.Token)); e != nil || loser.Status != "denied" {
		t.Fatal(loser, e)
	}
	s.close()
	next, e := openService(s.config, s.f)
	if e != nil {
		t.Fatal(e)
	}
	defer next.close()
	q.Lookup = true
	if again, e := next.execute(q); e != nil || again != r {
		t.Fatal("reopened receipt mismatch", e)
	}
}

func TestClaimRPC(t *testing.T) {
	for id, variants := range map[string][]string{
		"C02": {"default"}, "C03": {"default"}, "C05": {"revoked", "removed"}, "C06": {"tag", "draft", "release", "reservation"},
		"R05": {"object-read", "object-claim", "object-append", "operation-read", "operation-claim", "operation-append"},
		"R08": {"transfer", "policy"},
	} {
		for _, v := range variants {
			t.Run(id+"/"+v, func(t *testing.T) {
				s := claimLab(t, id, v)
				s.Keys["X"] = "tenant-X"
				grant := approve(t, s)
				dir, err := os.MkdirTemp("/tmp", "claim-")
				if err != nil {
					t.Fatal(err)
				}
				defer os.RemoveAll(dir)
				listener, err := net.Listen("unix", dir+"/rpc")
				if err != nil {
					t.Fatal(err)
				}
				defer listener.Close()
				go func() {
					for {
						conn, e := listener.Accept()
						if e != nil {
							return
						}
						go s.handle(conn)
					}
				}()
				d := driver{config: s.config}
				d.Dir = dir
				if err := d.replayClaim(grant); err != nil {
					t.Fatal(err, d.output.Trace)
				}
				var claims, spent, effects, decisions int
				if err := s.db.QueryRow("SELECT (SELECT COUNT(*) FROM reservations),(SELECT COUNT(*) FROM consumptions),(SELECT COUNT(*) FROM effects),(SELECT COUNT(*) FROM decisions)").Scan(&claims, &spent, &effects, &decisions); err != nil {
					t.Fatal(err)
				}
				want := 1
				if id == "C05" || id == "C06" {
					want = 0
				}
				if claims != want || spent != want || effects != 0 || (decisions == 2) != (id == "C03") {
					t.Fatal(claims, spent, effects, decisions)
				}
			})
		}
	}
}
