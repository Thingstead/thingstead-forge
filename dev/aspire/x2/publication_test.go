package main

import (
	"os"
	"testing"
)

func TestPublicationBinding(t *testing.T) {
	s := newLab(t)
	s.Case = "X3-03"
	s.Epoch = 1
	s.Keys["B"] = "broker"
	grant := approve(t, s)
	s.acknowledge = func(key string) error { return install(s.Dir, "audit", []byte(key+"\n")) }
	claim, err := s.execute(s.request("claim", "A", grant.Token))
	if err != nil {
		t.Fatal(err)
	}
	p := s.f.plan()[0]
	call := func(action string, item effect, token string) string {
		q := s.intentRequest(action, item, token)
		r, e := s.execute(q)
		if e != nil {
			return "failed"
		}
		return r.Status
	}
	if call("begin", p, "other") != "denied" || call("begin", s.f.plan()[1], claim.Token) != "denied" {
		t.Fatal("bad scope or order")
	}
	if call("begin", p, claim.Token) != "intent" || call("begin", p, claim.Token) != "hold" {
		t.Fatal("duplicate write")
	}
	foreign := p
	foreign.Remote = "foreign"
	if call("confirm", foreign, claim.Token) != "denied" {
		t.Fatal("foreign confirmation")
	}
	if _, err = s.execute(s.request("revoke", "revoke", grant.Token)); err != nil {
		t.Fatal(err)
	}
	if call("authorize", p, claim.Token) != "denied" {
		t.Fatal("revoked writer")
	}
	var open int
	if err = s.db.QueryRow("SELECT count(*) FROM effects WHERE status='intent' AND remote=''").Scan(&open); err != nil || open != 1 {
		t.Fatal("revocation lost unresolved intent", err)
	}
}

func TestProviderPermissions(t *testing.T) {
	f, err := load("../x2-fixture.json", "individual")
	if err != nil {
		t.Fatal(err)
	}
	c := config{Run: "0123456789abcdef", Dir: t.TempDir(), Case: "X3-03", Keys: map[string]string{"admin": "control", "signer": "sign"}}
	p := provider{config: c, plan: f.plan()}
	e := p.plan[0]
	if p.respond(message{Kind: "write", Item: e}).Status != "denied" {
		t.Fatal("worker wrote")
	}
	if p.respond(message{Kind: "retire", Key: "worker"}).Status != "denied" {
		t.Fatal("invalid retirement")
	}
	if p.respond(message{Kind: "download", Item: p.plan[1]}).Status != "blocked" {
		t.Fatal("early read")
	}
}

func TestSingleUseAndRetirement(t *testing.T) {
	f, err := load("../x2-fixture.json", "individual")
	if err != nil {
		t.Fatal(err)
	}
	c := config{Run: "0123456789abcdef", Dir: t.TempDir(), Case: "X3-08", Epoch: 1,
		Keys: map[string]string{"admin": "control", "signer": "sign", "writer": "write", "read": "read", "B": "broker", "claim": "receipt"}}
	p := provider{config: c, plan: f.plan()}
	draft := p.plan[0]
	issued := p.respond(c.envelope("grant", "sign", draft))
	if issued.Status != "issued" || issued.Key == "" {
		t.Fatal("grant unavailable")
	}
	write := c.envelope("write", issued.Key, draft)
	write.Body = f.body("draft")
	for _, mutate := range []func(*message){
		func(m *message) { m.Epoch++ }, func(m *message) { m.Expires = 100 },
		func(m *message) { m.Scope = "forge.invalid/M/T/17/A" }, func(m *message) { m.Run = "other" },
		func(m *message) { m.Body = []byte("different") }, func(m *message) { m.Item = p.plan[1] },
		func(m *message) { m.Key = "read" }, func(m *message) { m.Key = "write" },
	} {
		bad := write
		mutate(&bad)
		if p.respond(bad).Status != "denied" || len(p.records) != 0 {
			t.Fatal("bad capability advanced provider")
		}
	}
	if p.respond(write).Status != "applied" || p.respond(write).Status != "denied" || len(p.records) != 1 {
		t.Fatal("grant reused")
	}
	upload := p.plan[1]
	other := p.respond(c.envelope("grant", "sign", upload))
	if other.Status != "issued" || p.respond(c.envelope("retire", "control", effect{})).Status != "retired" {
		t.Fatal("retire failed")
	}
	stale := c.envelope("write", other.Key, upload)
	stale.Body = f.body(upload.Action)
	if p.respond(stale).Status != "denied" || p.respond(c.envelope("grant", "sign", upload)).Status != "denied" || len(p.records) != 1 {
		t.Fatal("retirement bypassed")
	}
}

func TestNoSignerForForeignDispatch(t *testing.T) {
	f, err := load("../x2-fixture.json", "organization")
	if err != nil {
		t.Fatal(err)
	}
	c := config{Run: "0123456789abcdef", Dir: t.TempDir(), Case: "X3-02", Epoch: 1, Keys: map[string]string{"writer": "writer", "signer": "sign"}}
	for _, scope := range []string{"forge.invalid/M/T/17/A", "forge.invalid/L/T/18/A"} {
		m := c.envelope("dispatch", "writer", f.plan()[0])
		m.Scope = scope
		if r, err := c.publish(f, m); err != nil || r.Status != "denied" || r.Key != "" {
			t.Fatal("issued on foreign scope")
		}
	}
	if _, err := os.Stat(c.Dir + "/signer.jsonl"); !os.IsNotExist(err) {
		t.Fatal("signer called")
	}
	if len(c.subset().Keys) != 0 || len(c.subset("writer").Keys) != 1 || c.subset("writer").Keys["signer"] != "" {
		t.Fatal("keys crossed roles")
	}
}

func TestPublicationArguments(t *testing.T) {
	for _, args := range [][2]string{{"X3-02", ""}, {"X3-02", "default"}, {"X3-01", "installation"}, {"X2-01", "default"}, {"X3-09", "default"}} {
		if validTrial(args[0], args[1]) {
			t.Fatal("invalid trial accepted", args)
		}
	}
}
