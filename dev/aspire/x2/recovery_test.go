package main

import (
	"os"
	"testing"
)

func TestRecoveryScope(t *testing.T) {
	c := config{Case: "X5-06", Backend: "local", Dir: "/tmp/x2", Mode: "individual", Run: "123456789abcdef0"}
	if !c.valid() {
		t.Fatal("missing WAL trial")
	}
	c.Backend = "shared"
	if c.valid() {
		t.Fatal("WAL trial on PostgreSQL")
	}
	c.Case = "X5-08"
	if !c.valid() {
		t.Fatal("missing promotion")
	}
	c.Backend = "local"
	if c.valid() {
		t.Fatal("promotion on SQLite")
	}
}

func TestQuarantinedRestore(t *testing.T) {
	s := newLab(t)
	s.Case = "X5-05"
	grant := approve(t, s)
	if err := os.WriteFile(s.Dir+"/restore.lock", []byte(s.Run), 0600); err != nil {
		t.Fatal(err)
	}
	r, err := s.execute(s.request("claim", "B", grant.Token))
	if err != nil || r.Status != "hold" {
		t.Fatal("stale snapshot admitted", r.Status, err)
	}
}
