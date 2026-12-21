package main

import (
	"bytes"
	"crypto/rand"
	"crypto/subtle"
	"database/sql"
	"encoding/json"
	"errors"
	"maps"
	"strings"
	"syscall"

	a "github.com/Thingstead/thingstead-forge/internal/approval"
)

func (c config) identityCase() bool {
	return len(c.Case) == 3 && (c.Case[0] == 'I' || c.Case[0] == 'E') && c.Case[1] == '0' && c.Case[2] >= '1' && c.Case[2] <= '8'
}

// The caller changes across RPC connections. Recompute the entire envelope,
// including the actor, before selecting the corresponding session capability.
func (c config) identityRequest(action, key, witness string) command {
	q := c.request(action, key, witness)
	if action == "submit" {
		if c.Case == "I02" || c.Case == "I04" {
			q.Actor = "Ari"
		}
		if c.Case == "I08" && c.Variant == "foreign" {
			q.Scope = strings.Replace(q.Scope, "/T/", "/foreign/", 1)
		}
	} else {
		q.Actor = c.request("approve", "", "").Actor
		switch c.Case {
		case "I03":
			q.Actor = map[string]string{"worker": "W", "verifier": "V", "publisher": "P"}[c.Variant]
		case "I05":
			q.Actor = "Alias"
		}
	}
	q.Token, q.Digest = "", ""
	data, _ := json.Marshal(q)
	q.Digest, q.Token = digest(data), c.Keys[q.Actor]
	if c.Case == "I02" && action == "approve" {
		// Separate session credential for the same protected Ari principal.
		q.Token = c.Keys["X"]
	}
	return q
}

func (s *service) executeIdentity(q command) (reply, error) {
	if q.Key == "" || len(q.Key) > 32 || (q.Action != "submit" && q.Action != "approve" && q.Action != "deny") {
		return reply{}, invalid
	}
	want := s.identityRequest(q.Action, q.Key, q.Witness)
	want.Lookup = q.Lookup
	if want.Token == "" || subtle.ConstantTimeCompare([]byte(q.Token), []byte(want.Token)) != 1 || q != want {
		return reply{}, invalid
	}
	// Each command starts from fresh trusted facts, never from the last
	// request's mutated slices, pins or actor.
	trial := service{config: s.config, db: s.db, f: s.f}
	f := &trial.f
	f.snapshot.Bindings = append([]a.Binding(nil), f.snapshot.Bindings...)
	b := &f.snapshot.Bindings[0]
	ari := a.Principal{Issuer: "fixture", Subject: "Ari"}
	switch s.Case {
	case "I02", "I04":
		f.actors.Submitter = ari
		f.snapshot.Delegations = nil
	case "I05", "I06":
		middle := a.Principal{Issuer: "fixture", Subject: "M"}
		alias := a.Principal{Issuer: "alternate", Subject: "Ari"}
		b.Identities = append(b.Identities[:len(b.Identities):len(b.Identities)], a.Identity{Principal: middle, Role: a.Worker}, a.Identity{Principal: alias, Role: a.Human, HumanID: "Ari"})
		first, last := f.snapshot.Delegations[0], f.snapshot.Delegations[0]
		first.To, last.From = middle, middle
		switch s.Variant {
		case "cyclic":
			first.From = last.To
		case "expired":
			first.ExpiresAt = f.snapshot.Now
		}
		f.snapshot.Delegations = []a.Delegation{first, last}
		if s.Variant == "missing" {
			f.snapshot.Delegations = f.snapshot.Delegations[1:]
		}
		if q.Actor == "Alias" {
			f.actors.Approver = alias
		}
	case "I07":
		b.Reviewers = []string{"Ari"}
		b.RequireOrganization = true
		if q.Witness == "individual" {
			b.Mode = a.Individual
		}
	case "I08":
		switch s.Variant {
		case "missing":
			f.snapshot.Bindings = nil
		case "duplicate":
			f.snapshot.Bindings = append(f.snapshot.Bindings, *b)
		case "foreign":
			f.actors.Scope.Tenant = strings.Split(q.Scope, "/")[2]
		}
	case "E02":
		if q.Witness != "" {
			f.Evidence.Notes = []byte(q.Witness)
		}
	case "E03", "E04":
		files := maps.Clone(f.Evidence.Files)
		f.Evidence.Files = files
		base := "assets/thingstead-forge_" + strings.TrimPrefix(f.Verification.Tag, "v") + "_"
		path := map[string]string{
			"manifest": "assets/release-manifest.json", "checksums": "assets/SHA256SUMS",
			"binary": base + "linux_amd64.tar.gz", "source": base + "source.tar.gz",
			"offline": base + "source-offline.tar.gz", "build": "linux_amd64-build.json",
			"qualification": "linux_amd64-qualification.json", "recipe": "recipe.json",
		}[s.Variant]
		if s.Case == "E04" {
			path = "assets/release-manifest.json"
		}
		if len(files[path]) == 0 {
			return reply{}, invalid
		}
		changed := bytes.Clone(files[path])
		changed[0] ^= 1
		if s.Case == "E04" {
			const sums = "assets/SHA256SUMS"
			before := files[sums]
			files[sums] = bytes.Replace(before, []byte(digest(files[path])), []byte(digest(changed)), 1)
			if bytes.Equal(files[sums], before) {
				return reply{}, invalid
			}
		}
		files[path] = changed
	case "E05":
		switch s.Variant {
		case "simulated":
			f.Verification.Simulated = true
		case "cleanup":
			f.Verification.Cleanup = false
		case "gate":
			f.Verification.GatesPassed = false
		}
	case "E06":
		if q.Action == "approve" {
			switch s.Variant {
			case "tag":
				f.Verification.Tag = "v0.2.0-alpha.1"
			case "sha":
				f.Verification.Commit = strings.Repeat("d", 40)
			case "targets":
				f.Verification.Targets = []string{"linux/arm64"}
			case "notes":
				f.Evidence.Notes = bytes.Clone(f.Evidence.Notes)
				f.Evidence.Notes[0] ^= 1
				f.Verification.Notes.SHA256 = digest(f.Evidence.Notes)
			case "policy":
				b.PolicyRevision = "policy2"
			case "publisher":
				b.PublisherRevision = strings.Repeat("f", 40)
			}
		}
	}
	if s.Case == "I03" && q.Action != "submit" {
		f.actors.Approver = a.Principal{Issuer: "fixture", Subject: q.Actor}
	}
	return trial.transaction(q)
}

func (s *service) applyIdentity(tx *sql.Tx, q command) (reply, error) {
	f := s.f
	if q.Action == "submit" {
		if s.Case == "E08" {
			// Preserve a previously staged version even when the next PUT fails.
			dir := s.Dir + "/objects"
			for name, data := range f.objects() {
				if name == "Notes" || s.Variant == "unavailable" && name != "Freeze" {
					continue
				}
				if err := install(dir, digest(data), data); err != nil {
					return reply{}, err
				}
			}
			if s.Variant == "partial" {
				f.Evidence.Notes = nil
			} else {
				// A regular file in place of the store directory forces ENOTDIR.
				if err := install(dir+"/"+digest(f.Evidence.Freeze), digest(f.Evidence.Notes), f.Evidence.Notes); !errors.Is(err, syscall.ENOTDIR) {
					return reply{}, invalid
				}
				f.Evidence.Readback = false
			}
		}
		var model a.ReviewStore
		receipt := model.Submit(f.snapshot, f.actors, q.Key, f.Evidence, f.Verification)
		if receipt.Status != "pending" {
			return reply{Status: receipt.Status}, nil
		}
		return s.submit(tx)
	}
	identity := a.Evaluate(f.snapshot, f.actors)
	if identity.Status != "approved" {
		return reply{Status: identity.Status}, nil
	}
	if identity.ApproverID != q.Actor || string(identity.Mode) != s.Mode {
		return reply{}, invalid
	}
	var id, display, h, state, challenge string
	if err := tx.QueryRow("SELECT id,presentation,digest,status,challenge FROM proposals").Scan(&id, &display, &h, &state, &challenge); err != nil {
		return reply{}, err
	}
	if err := s.check(tx, id, display, h); err != nil {
		if err == invalid {
			return reply{Status: "reject"}, nil
		}
		return reply{}, err
	}
	if state == "denied" {
		var decision string
		if err := tx.QueryRow("SELECT decision FROM decisions WHERE proposal=$1 AND digest=$2 AND reviewer=$3", id, h, q.Actor).Scan(&decision); err != nil {
			return reply{}, err
		}
		return reply{"denied", decision, h}, nil
	}
	if state != "pending" || q.Witness != challenge+":"+h {
		return reply{Status: "reject"}, nil
	}
	if q.Action == "deny" {
		decision := rand.Text()
		if _, err := tx.Exec("INSERT INTO decisions VALUES($1,$2,$3,100,200,$4)", decision, id, q.Actor, h); err != nil {
			return reply{}, err
		}
		_, err := tx.Exec("UPDATE proposals SET status='denied',challenge='' WHERE id=$1", id)
		return reply{"denied", decision, h}, err
	}
	// Confirmation uses the same grant path as X2.
	ordinary := service{config: s.config, f: f, db: s.db}
	ordinary.Case = ""
	return ordinary.apply(tx, q)
}

func (d *driver) replayIdentity() error {
	return d.reviewCommands(d.expect)
}

func (d *driver) reviewCommands(expect func(command, string) (reply, error)) error {
	d.output.Reviewer = ""
	d.output.Proof = map[string]string{
		"I01": "owner-worker", "I02": "direct-owner", "I03": "machine-review", "I04": "distinct-humans", "I05": "alias-review", "I06": "broken-chain", "I07": "organization-minimum", "I08": "opaque-binding",
		"E01": "same-request", "E02": "original-preserved", "E03": "file-pin", "E04": "independent-pins", "E05": "incomplete-verification", "E06": "changed-presentation", "E07": "terminal-denial", "E08": "incomplete-readback",
	}[d.Case]
	submit := d.identityRequest("submit", "K", "")
	want := "pending"
	switch d.Case {
	case "I02", "I06", "I08", "E03", "E04", "E05":
		want = "reject"
	case "I07", "E08":
		want = "hold"
	}
	first, err := expect(submit, want)
	if err != nil {
		return err
	}
	if want == "pending" {
		if first.Token == "" || len(first.Digest) != 64 {
			return invalid
		}
		d.output.Digest = first.Digest
	} else if first != (reply{Status: want}) {
		return invalid
	}
	d.output.Result = first.Status
	witness := first.Token + ":" + first.Digest
	switch d.Case {
	case "I01", "I02", "I03", "I04", "I05", "E06":
		status := "reject"
		if d.Case == "I01" || d.Case == "I04" {
			status = "approved"
		}
		q := d.identityRequest("approve", "D", witness)
		r, e := expect(q, status)
		if e != nil {
			return e
		}
		if status == "approved" {
			if r.Digest != first.Digest || r.Token == "" {
				return invalid
			}
			d.output.Reviewer = q.Actor
		} else if r != (reply{Status: "reject"}) {
			return invalid
		}
		d.output.Result = r.Status
	case "I07":
		if r, e := expect(d.identityRequest("submit", "retry", "individual"), "hold"); e != nil || r != first {
			return invalid
		}
	case "E01", "E02":
		if d.Case == "E02" {
			r, e := expect(d.identityRequest("submit", "K", "different notes\n"), "reject")
			if e != nil || r != (reply{Status: "reject"}) {
				return invalid
			}
			d.output.Result = r.Status
			submit.Lookup = true
		}
		if r, e := expect(submit, "pending"); e != nil || r != first {
			return invalid
		}
	case "E07":
		q := d.identityRequest("deny", "D", witness)
		denied, e := expect(q, "denied")
		if e != nil || denied.Digest != first.Digest || denied.Token == "" {
			return invalid
		}
		r, e := expect(d.identityRequest("approve", "retry", witness), "denied")
		if e != nil || r != denied {
			return invalid
		}
		d.output.Reviewer, d.output.Result = q.Actor, r.Status
	}
	return nil
}
