package readiness

import "testing"

var fixturePins = Pins{Platform: "linux/arm64", Image: "image-1", Observer: "observer/1", Policy: "policy-1"}

func proofFor(s Snapshot, control Control) Proof {
	return Proof{Workload: s.Name, Workspace: s.Workspace, Route: s.Route, Adapter: InternalV1, Pins: fixturePins,
		Control: control, Verifier: "observer", Issued: 50, Expires: 150}
}

func observed(p Proof, now int64) ProofContext {
	return ProofContext{TimeKnown: true, Now: now, TrustedVerifier: "observer",
		Observations: map[Proof]Observation{p: {Authentic: true, Status: Current, CheckedAt: now}}}
}

func TestProofFreshness(t *testing.T) {
	inv, deploy, preview := fixture(t)
	s := Check(deploy, inv).Snapshot
	for _, tc := range []struct {
		name        string
		now, expiry int64
		want        Reason
	}{
		{"SF-26-09", 100, 100, Expired}, {"SF-26-10", 99, 100, Verified}, {"SF-26-11", 49, 150, Future},
		{"issuance inclusive", 50, 150, Verified}, {"past expiry", 151, 150, Expired}, {"empty interval", 50, 50, InvalidProof},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := proofFor(s, Isolation)
			p.Expires = tc.expiry
			if got := CheckProof(s, fixturePins, Isolation, p, observed(p, tc.now)); got != tc.want {
				t.Fatal(got)
			}
		})
	}
	local := Check(preview, inv).Snapshot
	p := proofFor(local, Read)
	if got := CheckProof(local, fixturePins, Read, p, observed(p, 100)); got != Verified {
		t.Fatal(got)
	}
}

func TestProofTrust(t *testing.T) {
	inv, deploy, _ := fixture(t)
	s := Check(deploy, inv).Snapshot
	p := proofFor(s, Isolation)
	for _, tc := range []struct {
		name   string
		change func(*ProofContext)
		want   Reason
	}{
		{"SF-26-12", func(c *ProofContext) {
			c.Observations[p] = Observation{Authentic: true, Status: Revoked, CheckedAt: 100}
		}, RevokedProof},
		{"SF-26-13", func(c *ProofContext) { c.TrustedVerifier = "other" }, Untrusted},
		{"unknown time", func(c *ProofContext) { c.TimeKnown = false }, UnknownTime},
		{"no observation", func(c *ProofContext) { c.Observations = nil }, Unauthenticated},
		{"failed authenticity", func(c *ProofContext) { c.Observations[p] = Observation{Status: Current, CheckedAt: 100} }, Unauthenticated},
		{"unknown revocation", func(c *ProofContext) { c.Observations[p] = Observation{Authentic: true, CheckedAt: 100} }, UnknownRevocation},
		{"stale revocation", func(c *ProofContext) {
			c.Observations[p] = Observation{Authentic: true, Status: Current, CheckedAt: 99}
		}, UnknownRevocation},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := observed(p, 100)
			tc.change(&c)
			if got := CheckProof(s, fixturePins, Isolation, p, c); got != tc.want {
				t.Fatal(got)
			}
		})
	}
	t.Run("SF-26-14", func(t *testing.T) {
		p.Verifier = s.Route.Worker
		c := observed(p, 100)
		c.TrustedVerifier = p.Verifier
		if got := CheckProof(s, fixturePins, Isolation, p, c); got != SelfAttested {
			t.Fatal(got)
		}
	})
}

func TestProofScope(t *testing.T) {
	inv, deploy, _ := fixture(t)
	s := Check(deploy, inv).Snapshot
	for name, change := range map[string]func(*Proof){
		"SF-26-15":          func(p *Proof) { p.Pins.Image = "image-2" },
		"SF-26-16 observer": func(p *Proof) { p.Pins.Observer = "observer/2" },
		"SF-26-16 adapter":  func(p *Proof) { p.Adapter = "internal/2" },
		"platform":          func(p *Proof) { p.Pins.Platform = "other" },
		"policy":            func(p *Proof) { p.Pins.Policy = "other" },
		"workload":          func(p *Proof) { p.Workload = Preview },
		"worker":            func(p *Proof) { p.Route.Worker = "other" },
		"workspace":         func(p *Proof) { p.Workspace = "other" },
		"provider":          func(p *Proof) { p.Route.Provider = "other" },
		"placement":         func(p *Proof) { p.Route.Placement = Local },
		"scope":             func(p *Proof) { p.Route.Scope = "other" },
		"control":           func(p *Proof) { p.Control = Read },
	} {
		t.Run(name, func(t *testing.T) {
			p := proofFor(s, Isolation)
			change(&p)
			if got := CheckProof(s, fixturePins, Isolation, p, observed(p, 100)); got != ScopeMismatch {
				t.Fatal(got)
			}
		})
	}
	p := proofFor(s, Isolation)
	c := observed(p, 100)
	p.Expires++
	if got := CheckProof(s, fixturePins, Isolation, p, c); got != Unauthenticated {
		t.Fatal(got)
	}
	p.Pins.Image = ""
	if got := CheckProof(s, p.Pins, Isolation, p, observed(p, 100)); got != InvalidProof {
		t.Fatal(got)
	}
}

func TestProofRequiresCompatibleInputs(t *testing.T) {
	inv, deploy, _ := fixture(t)
	for name, change := range map[string]func(*Snapshot){
		"no advertisement":            func(s *Snapshot) { s.Advertised = nil },
		"not required":                func(s *Snapshot) { s.Required = nil },
		"unknown placement":           func(s *Snapshot) { s.Route.Placement = "" },
		"missing deployment provider": func(s *Snapshot) { s.Route.Provider = "" },
		"blank scope":                 func(s *Snapshot) { s.Route.Scope = " " },
		"invalid preview":             func(s *Snapshot) { s.Name = Preview },
	} {
		t.Run(name, func(t *testing.T) {
			s := Check(deploy, inv).Snapshot
			change(&s)
			p := proofFor(s, Isolation)
			if got := CheckProof(s, fixturePins, Isolation, p, observed(p, 100)); got != InvalidProof {
				t.Fatal(got)
			}
		})
	}
}
