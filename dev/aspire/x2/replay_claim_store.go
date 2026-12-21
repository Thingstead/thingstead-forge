package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"sync"
	"time"

	a "github.com/Thingstead/thingstead-forge/internal/approval"
	"github.com/lib/pq"
	"modernc.org/sqlite"
)

func (c config) claimReplay() bool {
	switch c.Case {
	case "C01", "C02", "C03", "C04", "C05", "C06", "C07", "C08", "R01", "R02", "R03", "R04", "R05", "R08":
		return true
	}
	return false
}

type replayBarrier struct {
	sync.Mutex
	clients map[string]bool
	ready   chan struct{}
}

func (b *replayBarrier) arrive(key string, n int) error {
	b.Lock()
	if b.ready == nil {
		b.ready = make(chan struct{})
		b.clients = make(map[string]bool)
	}
	if b.clients[key] || len(b.clients) >= n {
		b.Unlock()
		return invalid
	}
	b.clients[key] = true
	if len(b.clients) == n {
		close(b.ready)
	}
	b.Unlock()
	select {
	case <-b.ready:
		return nil
	case <-time.After(5 * time.Second):
		return invalid
	}
}

func (s *service) executeClaimReplay(q command) (reply, error) {
	if q.Key == "probe" {
		if q.Token == "" || q != s.probe(q.Action) {
			return reply{}, invalid
		}
		return s.claimProbe(q)
	}
	identity := a.Evaluate(s.f.snapshot, s.f.actors)
	if !s.authorized(q) || identity.Status != "approved" || string(identity.Mode) != s.Mode {
		return reply{}, invalid
	}
	switch q.Action {
	case "submit":
		if s.Case == "R02" {
			return s.fullDisk()
		}
		return s.transaction(q)
	case "approve", "revoke":
		if identity.ApproverID != q.Actor {
			return reply{}, invalid
		}
		if s.Case == "C03" && q.Key == "approve2" {
			return s.secondApproval(q)
		}
		return s.transaction(q)
	case "claim":
	default:
		return reply{}, invalid
	}
	if s.Case == "C02" || s.Case == "C03" {
		n := 8
		if s.Case == "C03" {
			n = 2
		}
		if err := s.claimBarrier.arrive(q.Key, n); err != nil {
			return reply{}, err
		}
	}
	// Each retry reopens a serializable transaction. A full eight-client race
	// can invalidate seven successive snapshots before the final admission.
	for attempt := 0; attempt < 10; attempt++ {
		r, err := s.claimAttempt(q, attempt)
		var pg *pq.Error
		if errors.Is(err, claimFault) {
			return reply{Status: "rollback"}, nil
		}
		if errors.Is(err, commitConflict) && attempt == 0 {
			continue
		}
		if (s.Case == "C02" || s.Case == "C03") && errors.As(err, &pg) && pg.Code == "40001" {
			continue
		}
		return r, err
	}
	return reply{}, invalid
}

func (s *service) secondApproval(q command) (reply, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return reply{}, err
	}
	defer tx.Rollback()
	var id, display, h string
	err = tx.QueryRow("SELECT id,presentation,digest FROM proposals WHERE status='pending' AND challenge || ':' || digest=$1", q.Witness).Scan(&id, &display, &h)
	if err != nil || s.check(tx, id, display, h) != nil {
		return reply{}, invalid
	}
	r := reply{"approved", rand.Text(), h}
	if _, err = tx.Exec("INSERT INTO decisions VALUES($1,$2,$3,100,200,$4)", r.Token, id, q.Actor, h); err != nil {
		return reply{}, err
	}
	if _, err = tx.Exec("UPDATE proposals SET status='approved',challenge='' WHERE id=$1", id); err != nil {
		return reply{}, err
	}
	if err = saveClaimReply(tx, q, r); err != nil {
		return reply{}, err
	}
	return r, tx.Commit()
}

func saveClaimReply(tx *sql.Tx, q command, r reply) error {
	data, _ := json.Marshal(r)
	_, err := tx.Exec("INSERT INTO receipts VALUES($1,$2,$3)", q.Key, q.Digest, string(data))
	return err
}

var commitConflict = errors.New("observed serialization failure at commit")

var claimFault = errors.New("injected precommit fault")

func (s *service) checkpoint(name string, err error) error {
	if err == nil && s.Case == "C07" && s.Variant == name {
		return claimFault
	}
	return err
}

func (s *service) claimAttempt(q command, attempt int) (reply, error) {
	tx, err := s.db.BeginTx(context.Background(), &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		return reply{}, err
	}
	defer tx.Rollback()
	var policy int
	if err = s.checkpoint("binding", s.binding(tx, &policy)); err != nil {
		return reply{}, err
	}
	if policy != q.Revision {
		return reply{}, invalid
	}
	// The SSI probe must leave the binding writable by the second transaction.
	if s.Case != "R04" {
		_, err = tx.Exec("UPDATE state SET policy=policy WHERE id=1")
		if err = s.checkpoint("lock", err); err != nil {
			return reply{}, err
		}
	}
	var payload, data string
	err = tx.QueryRow("SELECT payload,result FROM receipts WHERE operation=$1", q.Key).Scan(&payload, &data)
	if err == nil {
		var r reply
		if payload != q.Digest || json.Unmarshal([]byte(data), &r) != nil || r.Status == "claimed" && s.auditTail(tx, q.Key) != nil {
			return reply{}, invalid
		}
		return r, nil
	}
	if !errors.Is(err, sql.ErrNoRows) || q.Lookup {
		return reply{}, invalid
	}
	if err = s.checkpoint("lookup", nil); err != nil {
		return reply{}, err
	}
	var id, display, h string
	var issued, expires int
	err = tx.QueryRow(`SELECT p.id,p.presentation,p.digest,d.issued,d.expires FROM decisions d
 JOIN proposals p ON p.id=d.proposal AND p.digest=d.digest
 WHERE d.decision=$1 AND d.reviewer=$2 AND p.status='approved'`, q.Witness, s.f.actors.Approver.Subject).Scan(&id, &display, &h, &issued, &expires)
	if err = s.checkpoint("decision", err); err != nil {
		return reply{}, err
	}
	if err = s.checkpoint("objects", s.claimObjects(tx, id, display, h)); err != nil {
		return reply{}, err
	}
	version := "forge.invalid/17/" + s.f.Verification.Tag
	var conflicts int
	err = tx.QueryRow(`SELECT (SELECT COUNT(*) FROM revocations WHERE decision=$1)+
 (SELECT COUNT(*) FROM consumptions WHERE decision=$1)+
 (SELECT COUNT(*) FROM reservations WHERE version=$2)+
 (SELECT COUNT(*) FROM replay_changes WHERE (kind='removed' AND target=$3) OR target=$2)`, q.Witness, version, s.f.actors.Approver.Subject).Scan(&conflicts)
	if err = s.checkpoint("conflict", err); err != nil {
		return reply{}, err
	}
	now := 100
	switch s.Case {
	case "C01":
		now = 199
	case "C04":
		now = 200
		if s.Variant == "201" {
			now++
		}
	}
	r := reply{Status: "denied", Digest: h}
	if conflicts == 0 && issued <= now && now < expires {
		r = reply{"claimed", rand.Text(), h}
		for _, write := range []struct {
			name, sql string
			args      []any
		}{
			{"reservation", "INSERT INTO reservations VALUES($1,$2,$3)", []any{version, q.Key, r.Token}},
			{"consumption", "INSERT INTO consumptions VALUES($1,$2)", []any{q.Witness, q.Key}},
			{"journal", "INSERT INTO journal VALUES($1,'claimed')", []any{q.Key}},
			{"outbox", "INSERT INTO outbox VALUES($1,0)", []any{q.Key}},
		} {
			_, err = tx.Exec(write.sql, write.args...)
			if err = s.checkpoint(write.name, err); err != nil {
				return reply{}, err
			}
		}
	}
	if err = s.checkpoint("receipt", saveClaimReply(tx, q, r)); err != nil {
		return reply{}, err
	}
	if s.Case == "R01" && q.Key == "A" {
		if err = s.contend(); err != nil {
			return reply{}, err
		}
	}
	if s.Case == "R04" && attempt == 0 {
		if err = s.serializationPeer(); err != nil {
			return reply{}, invalid
		}
		err = tx.Commit()
		var pg *pq.Error
		if !errors.As(err, &pg) || pg.Code != "40001" {
			return reply{}, invalid
		}
		return reply{}, commitConflict
	}
	if err = tx.Commit(); err != nil {
		return reply{}, err
	}
	if r.Status == "claimed" {
		if err = s.acknowledge(q.Key); err != nil {
			return reply{}, invalid
		}
		if _, err = s.db.Exec("UPDATE outbox SET acked=1 WHERE operation=$1", q.Key); err != nil {
			return reply{}, invalid
		}
		if s.Case == "C08" && s.Epoch == 1 {
			os.Exit(45)
		}
	}
	return r, nil
}

// Read the entire version set in a single SQL statement so every C07 trial
// crosses exactly the same checkpoints, independent of map iteration order.
func (s *service) claimObjects(tx *sql.Tx, id, display, h string) error {
	var model a.ReviewStore
	r := model.Submit(s.f.snapshot, s.f.actors, "request", s.f.Evidence, s.f.Verification)
	if r.Status != "pending" || strings.Replace(r.Presentation, r.RequestID, id, 1) != display || digest([]byte(display)) != h {
		return invalid
	}
	rows, err := tx.Query("SELECT name,version,digest FROM objects WHERE proposal=$1", id)
	if err != nil {
		return err
	}
	defer rows.Close()
	want := s.f.objects()
	for rows.Next() {
		var name, v, pin string
		if err = rows.Scan(&name, &v, &pin); err != nil {
			return err
		}
		data, ok := want[name]
		if !ok || v != pin || digest(data) != pin {
			return invalid
		}
		actual, e := os.ReadFile(s.Dir + "/objects/" + v)
		if e != nil || digest(actual) != pin {
			return invalid
		}
		delete(want, name)
	}
	if len(want) != 0 {
		return invalid
	}
	return rows.Err()
}

func (s *service) contend() error {
	db, err := sql.Open("sqlite", s.Dir+"/store.db?_txlock=immediate&_pragma=busy_timeout(25)")
	if err != nil {
		return err
	}
	defer db.Close()
	tx, err := db.Begin()
	if err == nil {
		tx.Rollback()
		return invalid
	}
	var se *sqlite.Error
	if !errors.As(err, &se) || se.Code() != 5 {
		return invalid
	}
	return nil
}

// A read the binding and wrote the consumption. B reads the pre-spend
// snapshot and writes the binding. B commits before A attempts COMMIT.
func (s *service) serializationPeer() error {
	tx, err := s.db.BeginTx(context.Background(), &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var n int
	if tx.QueryRow("SELECT COUNT(*) FROM consumptions").Scan(&n) != nil || n != 0 {
		return invalid
	}
	if _, err = tx.Exec("UPDATE state SET policy=policy WHERE id=1"); err != nil {
		return err
	}
	return tx.Commit()
}
