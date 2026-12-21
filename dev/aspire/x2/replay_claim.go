package main

import (
	"bytes"
	"encoding/json"
	"os/exec"
	"strings"
)

func (d *driver) replayClaim(grant reply) error {
	q := d.request("claim", "A", grant.Token)
	probe := func(action, status string) error { _, e := d.expect(d.probe(action), status); return e }
	restart := func() error {
		if d.reap(0) != nil {
			return invalid
		}
		return d.start()
	}
	var result, proof string
	switch d.Case {
	case "C01":
		r, e := d.expect(q, "claimed")
		if e != nil || r.Token == "" {
			return invalid
		}
		if again, e := d.expect(q, "claimed"); e != nil || again != r {
			return invalid
		}
		result, proof = "claimed", "same-receipt"
	case "C02", "C03":
		keys := []string{"A", "B", "C", "D", "E", "F", "G", "H"}
		other := grant
		result, proof = "claimed", "one-winner"
		if d.Case == "C03" {
			keys = keys[:2]
			p, e := d.expect(d.request("submit", "submit2", ""), "pending")
			if e != nil || p.Digest == grant.Digest {
				return invalid
			}
			other, e = d.expect(d.request("approve", "approve2", p.Token+":"+p.Digest), "approved")
			if e != nil || other.Token == grant.Token {
				return invalid
			}
			proof = "one-reservation"
		}
		results := make(chan string, len(keys))
		for _, key := range keys {
			token := grant.Token
			if key == "B" {
				token = other.Token
			}
			go func() {
				r, e := d.call(d.request("claim", key, token))
				if e != nil {
					results <- ""
					return
				}
				results <- r.Status
			}()
		}
		tally := map[string]int{}
		for range keys {
			tally[<-results]++
		}
		if tally["claimed"] != 1 || tally["denied"] != len(keys)-1 {
			return invalid
		}
		// Normalize only after checking every independent reply.
		d.record("claim", "claimed")
		for range tally["denied"] {
			d.record("claim", "denied")
		}
	case "C04", "C05", "C06":
		result, proof = "reject", "expired"
		if d.Case == "C05" {
			proof = "stale-authority"
			if d.Variant == "revoked" {
				if _, e := d.expect(d.request("revoke", "revoke", grant.Token), "revoked"); e != nil {
					return e
				}
			} else if probe("remove", "removed") != nil {
				return invalid
			}
		}
		if d.Case == "C06" {
			proof = "foreign-conflict"
			if probe("conflict", "installed") != nil {
				return invalid
			}
		}
		if _, e := d.expect(q, "denied"); e != nil {
			return e
		}
	case "C07", "R02":
		result, proof = "rollback", "atomic-rollback"
		if d.Case == "R02" {
			q = d.request("submit", "submit", "")
			proof = "disk-full"
		}
		if _, e := d.expect(q, "rollback"); e != nil || restart() != nil || probe("reopen", "verified") != nil {
			return invalid
		}
	case "C08":
		if _, e := d.call(q); e == nil || d.reap(45) != nil {
			return invalid
		}
		d.record("claim", "lost")
		if d.start() != nil {
			return invalid
		}
		q.Lookup = true
		saved, e := d.expect(q, "claimed")
		if e != nil {
			return e
		}
		q.Lookup = false
		if again, e := d.expect(q, "claimed"); e != nil || again != saved {
			return invalid
		}
		result, proof = "claimed", "recovered-receipt"
	case "R01", "R04":
		r, e := d.expect(q, "claimed")
		if e != nil {
			return e
		}
		d.output.Retries = 1
		result, proof = "claimed", "commit-retry"
		if d.Case == "R04" {
			d.record("retry", "40001")
		} else {
			proof = "busy-retry"
			d.record("retry", "busy")
			if _, e := d.expect(d.request("claim", "B", grant.Token), "denied"); e != nil || restart() != nil {
				return invalid
			}
			q.Lookup = true
			if again, e := d.expect(q, "claimed"); e != nil || again != r {
				return invalid
			}
		}
	case "R03":
		if d.Variant == "second-owner" {
			b, _ := json.Marshal(d.config)
			cmd := exec.Command("/x2", "service")
			cmd.Env = []string{"HOME=/tmp"}
			cmd.Stdin = bytes.NewReader(b)
			if cmd.Run() == nil || cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != 47 {
				return invalid
			}
			d.record("owner", "blocked")
		} else if probe("owner", "blocked") != nil {
			return invalid
		}
		result, proof = "hold", "exclusive-owner"
	case "R05", "R08":
		if _, e := d.expect(q, "claimed"); e != nil {
			return e
		}
		if d.Case == "R05" {
			_, action, ok := strings.Cut(d.Variant, "-")
			r, e := d.expect(d.probe(action), "denied")
			if !ok || e != nil || r != (reply{Status: "denied"}) {
				return invalid
			}
			result, proof = "reject", "tenant-isolation"
		} else {
			if probe("change", "changed") != nil || probe("migrate", "held") != nil {
				return invalid
			}
			result, proof = "hold", "migration-held"
		}
	default:
		return invalid
	}
	d.output.Result, d.output.Proof = result, proof
	return nil
}
