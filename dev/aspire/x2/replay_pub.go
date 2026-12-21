package main

import (
	"encoding/json"
	"io"
	"os"
	"strings"
)

var publicationProof = map[string]string{
	"J01": "resume", "J02": "lost-draft", "J03": "lost-upload", "J04": "starter", "J05": "lease", "J06": "generation", "J07": "authority", "J08": "lost-visibility",
	"P01": "scoped", "P02": "substitution", "P03": "discard", "P04": "refresh", "P05": "revoked", "P06": "unsupported", "P07": "mismatch", "P08": "observed",
	"R06": "unfenced", "R07": "published",
}

func publicationReplay(id string) bool {
	switch id {
	case "X5-03", "X5-04", "X5-05", "X5-07", "X5-08":
		return true
	}
	return publicationProof[id] != ""
}

func (d *driver) replayPublication(grant reply) error {
	if !publicationReplay(d.Case) {
		return invalid
	}
	if err := d.publication(grant); err != nil {
		return err
	}
	d.output.Proof = publicationProof[d.Case]
	return nil
}

// Both clients and the service are restarted only after the old writer and
// broker have exited. Replay the stale request against the new SQL owner.
func (d *driver) replaceGeneration() error {
	f, err := load("/x2-fixture.json", d.Mode)
	if err != nil {
		return err
	}
	stale := d.intentRequest("begin", f.plan()[0], d.Keys["claim"])
	if d.restartOwner() != nil {
		return invalid
	}
	_, err = d.expect(stale, "denied")
	return err
}

// Keep the broker, provider and writer credentials out of the replacement service.
func (d *driver) restartOwner() error {
	if err := d.reap(0); err != nil {
		return err
	}
	saved := d.Keys
	d.Keys = d.subset("Ari", "Bo", "W", "P", "B").Keys
	defer func() { d.Keys = saved }()
	return d.start()
}

func logicalTime(c config, e effect) int {
	if e.Seq > 1 {
		if c.Case == "J07" && c.Variant == "expired" {
			return 200
		}
		if c.Case == "P04" {
			return 110
		}
	}
	return 100
}

// Only the writer constructs these requests. The broker independently checks
// caller, scope, metadata and the exact operation before consulting the signer.
func (c config) replayDispatch(plan []effect, phase int) (response, error) {
	if phase < 0 || phase > 1 || len(plan) != 8 {
		return response{}, invalid
	}
	start, end := 0, len(plan)
	switch c.Case {
	case "X5-03", "X5-04", "J01", "J02", "J05", "J06", "R06", "P01", "P02", "P03":
		end = 1
	case "J03", "J04", "J07", "P04", "P06":
		end = 2
	case "P05":
		start, end = phase, phase+1
	}
	for _, e := range plan[start:end] {
		m := c.envelope("dispatch", c.Keys["writer"], e)
		switch c.Case {
		case "X5-03", "X5-04":
			if phase == 1 {
				m.Kind = "reconcile"
			}
		case "J01", "J06":
			if phase == 0 {
				m.Kind = "reserve"
			} else if c.Case == "J01" {
				m.Kind = "resume"
			} else {
				m.Epoch--
			}
		case "P01":
			m.Kind = "issue"
		case "P02":
			switch c.Variant {
			case "app":
				m.App = "43"
			case "installation":
				m.Scope = "forge.invalid/M/T/17/A"
			case "repository":
				m.Scope = "forge.invalid/L/T/18/A"
			case "revision":
				m.Revision = strings.Repeat("d", 40)
			case "caller":
				m.Key = "untrusted"
			}
		case "P06":
			if e.Seq == 2 {
				switch c.Variant {
				case "host":
					m.Host += ".example.invalid"
				case "release":
					m.Release = "foreign"
				case "redirect":
					m.Item.Action += "?redirect"
				default:
					m.Item.Action = c.Variant
				}
			}
		}
		r, err := c.exchange("broker", m)
		if err == io.EOF && phase == 0 && (c.Case == "X5-03" || c.Case == "X5-04") {
			return response{Status: "interrupted"}, nil
		}
		if err != nil || r.Key != "" {
			return response{}, invalid
		}
		switch r.Status {
		case "confirmed":
			continue
		case "denied":
			return response{Status: "reject"}, nil
		case "hold", "intent", "claimed":
			return r, nil
		default:
			return response{}, invalid
		}
	}
	if end == len(plan) {
		return response{Status: "published"}, nil
	}
	return response{Status: "staged"}, nil
}

// An immutable receipt contains no bearer data. Replaying the same observation
// is create-or-compare; submitting its export as a claim must fail.
func (d *driver) recordObservation() error {
	status := d.output.Result
	if status != "observed" && status != "warning" {
		return invalid
	}
	data, err := json.Marshal(map[string]any{"run": d.Run, "status": status, "digest": d.output.Digest, "recommended": status == "observed", "newVersion": status == "warning"})
	if err != nil {
		return err
	}
	if err = install(d.Dir, "observation.json", data); err != nil {
		return err
	}
	d.record("observation", "saved")
	if d.Case == "P08" {
		if err = install(d.Dir, "observation.json", data); err != nil {
			return err
		}
		d.record("observation", "duplicate")
		if _, err = d.expect(d.request("claim", "import", string(data)), "denied"); err != nil {
			return err
		}
	}
	return nil
}

func (c config) checkPrivate(f fixture) error {
	count := 0
	for name, b := range f.Evidence.Files {
		if strings.HasPrefix(name, "assets/") {
			continue
		}
		data, err := os.ReadFile(c.Dir + "/objects/" + digest(b))
		if err != nil || digest(data) != digest(b) {
			return invalid
		}
		count++
	}
	if count != 3 {
		return invalid
	}
	return nil
}

func (c config) allowedKind(kind string) bool {
	switch kind {
	case "dispatch":
		return true
	case "reconcile":
		return c.Case == "X5-03" || c.Case == "X5-04"
	case "takeover":
		return c.Case == "R06" || c.Case == "J05"
	case "reserve":
		return c.Case == "J01" || c.Case == "J06"
	case "issue":
		return c.Case == "P01"
	case "resume":
		return c.Case == "J01"
	}
	return false
}

func (c config) lost(e effect) bool {
	switch c.Case {
	case "J02", "R06", "J05":
		return e.Seq == 1
	case "X3-04", "J03", "J04":
		return e.Seq == 2
	case "J08":
		return e.Seq == 8
	}
	return false
}

func (p *provider) issue(e effect) response {
	r := response{Status: "issued", Key: p.grant, Scope: "forge.invalid/L/T/17/A", Permission: "contents:write", Expires: logicalTime(p.config, e) + 10, Proof: true}
	if p.Case == "P03" {
		switch p.Variant {
		case "excess":
			r.Permission += ",workflow:write"
		case "wrong_repository":
			r.Scope = "forge.invalid/L/T/18/A"
		case "wrong_installation":
			r.Scope = "forge.invalid/M/T/17/A"
		case "expired":
			r.Expires = 100
		case "missing_proof":
			r.Proof = false
		}
	}
	return r
}

func (r response) usable(now int) bool {
	return r.Status == "issued" && r.Key != "" && r.Proof && r.Scope == "forge.invalid/L/T/17/A" && r.Permission == "contents:write" && r.Expires > now
}
