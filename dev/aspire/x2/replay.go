package main

import (
	"database/sql"
	_ "embed"
	"encoding/json"
	"os"
	"slices"
)

//go:embed variants.json
var alternatives []byte

func (c config) replayScope() bool {
	var variants map[string][]string
	if json.Unmarshal(alternatives, &variants) != nil || !slices.Contains(variants[c.Case], c.Variant) {
		return false
	}
	switch c.Case {
	case "I01", "I02", "I03":
		return c.Mode == "individual"
	case "I04", "I05", "I06", "I07":
		return c.Mode == "organization"
	case "R01", "R02", "R03":
		return c.Backend == "local"
	case "R04", "R05", "R06":
		return c.Backend == "shared"
	}
	return true
}

func (d *driver) replay() error {
	var err error
	switch {
	case d.Case[0] == 'I' || d.Case[0] == 'E':
		err = d.replayIdentity()
	case d.Case == "R02" || d.Case == "R03":
		err = d.replayClaim(reply{})
	default:
		pending, e := d.expect(d.request("submit", "submit", ""), "pending")
		if e != nil {
			return e
		}
		d.output.Digest = pending.Digest
		grant, e := d.expect(d.request("approve", "approve", pending.Token+":"+pending.Digest), "approved")
		if e != nil {
			return e
		}
		switch {
		case d.recoveryScope():
			err = d.recoverTrial(grant)
		case d.Case == "R07":
			err = d.restorePublication(grant)
		case publicationReplay(d.Case):
			err = d.replayPublication(grant)
		default:
			err = d.replayClaim(grant)
		}
	}
	if err != nil {
		return err
	}
	d.output.Epoch = d.Epoch
	return d.reap(0)
}

func (d *driver) restorePublication(grant reply) error {
	if _, err := d.expect(d.request("checkpoint", "checkpoint", grant.Token), "saved"); err != nil {
		return err
	}
	if err := d.replayPublication(grant); err != nil || d.output.Result != "published" {
		return invalid
	}
	if _, err := d.expect(d.request("restore", "restore", grant.Token), "restored"); err != nil {
		return err
	}
	if _, err := d.expect(d.request("claim", "B", grant.Token), "hold"); err != nil {
		return err
	}
	d.output.Result, d.output.Proof = "hold", "stale-restore"
	return nil
}

// R07 snapshots mutable claim and journal tables at the approved checkpoint.
// Immutable inputs and decision stay in place. Neither the provider nor
// the independent audit sink participates in this logical restore.
func (s *service) restoreTrial(tx *sql.Tx, q command) (reply, bool, error) {
	var decision string
	if err := tx.QueryRow("SELECT decision FROM decisions").Scan(&decision); err != nil || decision != q.Witness {
		return reply{}, true, invalid
	}
	tables := []string{"reservations", "consumptions", "journal", "outbox", "effects", "receipts"}
	switch q.Action {
	case "checkpoint":
		for _, table := range tables {
			if _, err := tx.Exec("CREATE TABLE saved_" + table + " AS SELECT * FROM " + table); err != nil {
				return reply{}, true, err
			}
		}
		return reply{Status: "saved"}, true, tx.Commit()
	case "restore":
		if s.Case == "X5-05" {
			lock, e := os.ReadFile(s.Dir + "/restore.lock")
			if e != nil || string(lock) != s.Run {
				return reply{}, true, invalid
			}
		}
		var confirmed int
		if (s.Case != "X5-05" && s.auditTail(tx, "A") != nil) || tx.QueryRow("SELECT COUNT(*) FROM effects WHERE status='confirmed'").Scan(&confirmed) != nil || confirmed != 8 {
			return reply{}, true, invalid
		}
		for _, table := range slices.Backward(tables) {
			if _, err := tx.Exec("DELETE FROM " + table); err != nil {
				return reply{}, true, err
			}
		}
		for _, table := range tables {
			if _, err := tx.Exec("INSERT INTO " + table + " SELECT * FROM saved_" + table); err != nil {
				return reply{}, true, err
			}
		}
		return reply{Status: "restored"}, true, tx.Commit()
	}
	if err := s.auditTail(tx, ""); err != nil {
		return reply{Status: "hold"}, true, nil
	}
	return reply{}, false, nil
}
