package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"syscall"

	"modernc.org/sqlite"
)

// Synthetic topology and authority facts come from the service configuration.
func (c config) probe(action string) command {
	q := c.request(action, "probe", c.Variant)
	if c.Case == "R05" {
		q.Actor = "X"
		q.Scope = "forge.invalid/L/X/17/" + c.Mode
		q.Token, q.Digest = "", ""
		b, _ := json.Marshal(q)
		q.Token, q.Digest = c.Keys["X"], digest(b)
	}
	return q
}

func (s *service) claimProbe(q command) (reply, error) {
	version := "forge.invalid/17/" + s.f.Verification.Tag
	switch s.Case + "/" + q.Action {
	case "C05/remove":
		_, err := s.db.Exec("INSERT INTO replay_changes VALUES('removed',$1)", s.f.actors.Approver.Subject)
		return reply{Status: "removed"}, err
	case "C06/conflict":
		_, err := s.db.Exec("INSERT INTO replay_changes VALUES($1,$2)", s.Variant, version)
		return reply{Status: "installed"}, err
	case "R08/change":
		_, err := s.db.Exec("INSERT INTO replay_changes VALUES($1,$2)", s.Variant, version)
		return reply{Status: "changed"}, err
	case "R08/migrate":
		var n int
		if err := s.db.QueryRow(`SELECT COUNT(*) FROM reservations r JOIN replay_changes c ON c.target=r.version
 JOIN consumptions u ON r.operation=u.operation WHERE c.kind IN ('transfer','policy')`).Scan(&n); err != nil || n != 1 {
			return reply{}, invalid
		}
		return reply{Status: "held"}, nil
	case "R03/owner":
		if s.Variant != "shared-storage" {
			return reply{}, invalid
		}
		c := s.config
		c.Epoch = 2
		if other, err := openService(c, s.f); !errors.Is(err, busy) {
			if other != nil {
				other.close()
			}
			return reply{}, invalid
		}
		return reply{Status: "blocked"}, nil
	case "C07/reopen", "R02/reopen":
		var n, proposals, decisions, objects, receipts int
		err := s.db.QueryRow(`SELECT (SELECT COUNT(*) FROM reservations)+(SELECT COUNT(*) FROM consumptions)+
 (SELECT COUNT(*) FROM outbox)+(SELECT COUNT(*) FROM journal)+(SELECT COUNT(*) FROM effects),
 (SELECT COUNT(*) FROM proposals),(SELECT COUNT(*) FROM decisions),(SELECT COUNT(*) FROM objects),(SELECT COUNT(*) FROM receipts)`).Scan(&n, &proposals, &decisions, &objects, &receipts)
		expected := 0
		if s.Case == "C07" {
			expected = 1
		}
		if err != nil || s.Epoch != 2 || n != 0 || proposals != expected || decisions != expected || objects != expected*len(s.f.objects()) || receipts != expected*2 {
			return reply{}, invalid
		}
		return reply{Status: "verified"}, nil
	case "R05/read", "R05/claim", "R05/append":
		return s.foreignProbe(q)
	}
	return reply{}, invalid
}

func (s *service) foreignProbe(q command) (reply, error) {
	ref, action, ok := strings.Cut(s.Variant, "-")
	if !ok || action != q.Action {
		return reply{}, invalid
	}
	target, predicate := "A", "r.operation=$1"
	if ref == "object" {
		target, predicate = digest(s.f.objects()["recipe.json"]), "o.version=$1"
	} else if ref != "operation" {
		return reply{}, invalid
	}
	from := ` FROM objects o JOIN decisions d ON o.proposal=d.proposal
 JOIN consumptions u ON u.decision=d.decision JOIN reservations r ON u.operation=r.operation
 CROSS JOIN state s WHERE ` + predicate
	tx, err := s.db.Begin()
	if err != nil {
		return reply{}, err
	}
	defer tx.Rollback()
	var n int
	if tx.QueryRow("SELECT COUNT(*)"+from, target).Scan(&n) != nil || n < 1 {
		return reply{}, invalid
	}
	from += " AND s.tenant=$2"
	statement := map[string]string{
		"read":   "SELECT o.digest" + from,
		"claim":  "INSERT INTO reservations SELECT DISTINCT 'other','other','other'" + from + " RETURNING operation",
		"append": "INSERT INTO effects SELECT DISTINCT 1,r.operation,'foreign',d.digest,'intent','',1" + from + " RETURNING operation",
	}[action]
	var returned string
	if err = tx.QueryRow(statement, target, q.Actor).Scan(&returned); !errors.Is(err, sql.ErrNoRows) {
		return reply{}, invalid
	}
	return reply{Status: "denied"}, tx.Commit()
}

func (s *service) fullDisk() (reply, error) {
	switch s.Variant {
	case "object-sync":
		data := s.f.Evidence.Notes
		err := installWithSync(s.Dir+"/objects", digest(data), data, func(*os.File) error { return syscall.ENOSPC })
		if !errors.Is(err, syscall.ENOSPC) {
			return reply{}, invalid
		}
	case "db-commit":
		var pages int
		if err := s.db.QueryRow("PRAGMA page_count").Scan(&pages); err != nil {
			return reply{}, err
		}
		if _, err := s.db.Exec(fmt.Sprintf("PRAGMA max_page_count=%d", pages+64)); err != nil {
			return reply{}, err
		}
		tx, err := s.db.Begin()
		if err != nil {
			return reply{}, err
		}
		defer tx.Rollback()
		if _, err = s.submit(tx); err != nil {
			return reply{}, err
		}
		_, err = tx.Exec("CREATE TABLE pressure (data BLOB); INSERT INTO pressure VALUES (zeroblob(4194304))")
		var se *sqlite.Error
		if !errors.As(err, &se) || se.Code() != 13 {
			return reply{}, invalid
		}
	default:
		return reply{}, invalid
	}
	return reply{Status: "rollback"}, nil
}
