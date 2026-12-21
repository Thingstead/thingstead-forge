package main

import "testing"

func TestReplayJournalFencing(t *testing.T) {
	s := newLab(t)
	s.Case = "J06"
	s.Epoch = 1
	s.Keys["B"] = "broker"
	grant := approve(t, s)
	s.acknowledge = func(k string) error { return install(s.Dir, "audit", []byte(k+"\n")) }
	claim, err := s.execute(s.request("claim", "A", grant.Token))
	if err != nil {
		t.Fatal(err)
	}
	old := s.intentRequest("begin", s.f.plan()[0], claim.Token)
	if r, e := s.execute(old); e != nil || r.Status != "intent" {
		t.Fatal(r.Status, e)
	}
	s.Epoch++
	if r, e := s.execute(old); e != nil || r.Status != "denied" {
		t.Fatal(r.Status, e)
	}
}

func TestReplayCredentialProof(t *testing.T) {
	f, err := load("../x2-fixture.json", "individual")
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range []string{"default", "excess", "wrong_repository", "expired", "wrong_installation", "missing_proof"} {
		c := config{Case: "P03", Variant: v, Keys: map[string]string{"signer": "S"}}
		p := provider{config: c, plan: f.plan()}
		r := p.respond(c.envelope("grant", "S", p.plan[0]))
		if r.Status != "issued" || r.usable(100) != (v == "default") {
			t.Fatal(v)
		}
	}
}

func TestReplayRefreshAndExpiry(t *testing.T) {
	f, err := load("../x2-fixture.json", "organization")
	if err != nil {
		t.Fatal(err)
	}
	c := config{Case: "P04", Dir: t.TempDir(), Keys: map[string]string{"signer": "S"}}
	p := provider{config: c, plan: f.plan()}
	first := p.respond(c.envelope("grant", "S", p.plan[0]))
	draft := c.envelope("write", first.Key, p.plan[0])
	draft.Body = f.body(draft.Item.Action)
	if !first.usable(100) || first.usable(110) || p.respond(draft).Status != "applied" {
		t.Fatal("expiry boundary")
	}
	upload := c.envelope("write", first.Key, p.plan[1])
	upload.Body = f.body(upload.Item.Action)
	if p.respond(upload).Status != "denied" {
		t.Fatal("stale token")
	}
	second := p.respond(c.envelope("grant", "S", p.plan[1]))
	upload.Key = second.Key
	if first.Key == second.Key || !second.usable(110) || p.respond(upload).Status != "applied" || len(p.records) != 2 {
		t.Fatal("refresh failed")
	}
}
