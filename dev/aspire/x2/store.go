package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	_ "embed"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"sync/atomic"
	"syscall"

	a "github.com/Thingstead/thingstead-forge/internal/approval"
	"github.com/lib/pq"
	_ "modernc.org/sqlite"
)

//go:embed schema.sql
var migration string

type config struct {
	Run, Backend, Mode, Case, Dir, Variant string
	Epoch                                  int
	Fenced                                 bool
	Keys                                   map[string]string
}

type service struct {
	config
	f            fixture
	db           *sql.DB
	claimBarrier replayBarrier
	owner        *os.File
	retried      atomic.Bool
	acknowledge  func(string) error
}

func (s *service) close() {
	if s.db != nil {
		s.db.Close()
	}
	if s.owner != nil {
		s.owner.Close()
	}
}

var busy = errors.New("writer active")

func openService(c config, f fixture) (*service, error) {
	if c.Backend == "local" && c.Case == "R03" && c.Variant == "shared-storage" && c.Epoch == 2 {
		return nil, busy
	}
	s := &service{config: c, f: f, acknowledge: sendAudit}
	if err := s.open(); err != nil {
		s.close()
		return nil, err
	}
	return s, nil
}

func (s *service) open() error {
	var err error
	if s.Backend == "local" {
		s.owner, err = os.OpenFile(s.Dir+"/owner", os.O_CREATE|os.O_RDWR, 0600)
		if err != nil {
			return err
		}
		if err = syscall.Flock(int(s.owner.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
			if errors.Is(err, syscall.EWOULDBLOCK) {
				return busy
			}
			return err
		}
		s.db, err = sql.Open("sqlite", s.Dir+"/store.db?_pragma=foreign_keys(1)&_pragma=synchronous(FULL)&_pragma=journal_mode(WAL)&_txlock=immediate")
		if err != nil {
			return err
		}
		s.db.SetMaxOpenConns(1)
		var wal string
		if s.db.QueryRow("PRAGMA journal_mode").Scan(&wal) != nil || wal != "wal" {
			return invalid
		}
	} else {
		s.db, err = sql.Open("postgres", failoverDSN(s.config))
		if err != nil {
			return err
		}
	}
	if err = os.MkdirAll(s.Dir+"/objects", 0700); err != nil {
		return err
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.Exec(migration); err != nil {
		return err
	}
	if _, err = tx.Exec("INSERT INTO state VALUES(1,1,$1,'T',$2,1) ON CONFLICT(id) DO NOTHING", s.Run, s.Mode); err != nil {
		return err
	}
	var policy int
	if err = s.binding(tx, &policy); err != nil {
		return err
	}
	if err = s.auditTail(tx, ""); err != nil {
		return err
	}
	if s.Case == "X2-02" && s.Epoch == 2 {
		var linked int
		if err = tx.QueryRow("SELECT (SELECT COUNT(*) FROM proposals)+(SELECT COUNT(*) FROM objects)+(SELECT COUNT(*) FROM receipts)").Scan(&linked); err != nil || linked != 0 {
			return invalid
		}
		for _, data := range s.f.objects() {
			b, e := os.ReadFile(s.Dir + "/objects/" + digest(data))
			if e != nil || digest(b) != digest(data) {
				return invalid
			}
		}
	}
	return tx.Commit()
}

// The lab admits a single release per fresh database. Both missing links
// and stale audit history leave it ineligible for recovery or receipt replay.
func (s *service) auditTail(tx *sql.Tx, expected string) error {
	var op string
	var ack int
	err := tx.QueryRow("SELECT r.operation,o.acked FROM reservations r LEFT JOIN outbox o ON r.operation=o.operation").Scan(&op, &ack)
	history, e := os.ReadFile(s.Dir + "/audit")
	if errors.Is(err, sql.ErrNoRows) && expected == "" && errors.Is(e, os.ErrNotExist) {
		return nil
	}
	if err != nil || e != nil || ack != 1 || string(history) != op+"\n" || (expected != "" && op != expected) {
		return invalid
	}
	return nil
}

func (s *service) binding(tx *sql.Tx, p *int) error {
	return tx.QueryRow("SELECT policy FROM state WHERE id=1 AND run_id=$1 AND tenant='T' AND mode=$2 AND schema_version=1", s.Run, s.Mode).Scan(p)
}

type reply struct {
	Status string `json:"status"`
	Token  string `json:"token"`
	Digest string `json:"digest"`
}

// Every retry takes a fresh serializable snapshot. Never retry unknown commit outcomes.
func (s *service) execute(q command) (reply, error) {
	if s.identityCase() {
		return s.executeIdentity(q)
	}
	if s.claimReplay() {
		return s.executeClaimReplay(q)
	}
	identity := a.Evaluate(s.f.snapshot, s.f.actors)
	if !s.authorized(q) || identity.Status != "approved" || string(identity.Mode) != s.Mode ||
		((q.Action == "approve" || q.Action == "revoke") && identity.ApproverID != q.Actor) {
		return reply{}, invalid
	}
	for i := 0; i < 3; i++ {
		r, err := s.transaction(q)
		var pg *pq.Error
		if !errors.As(err, &pg) || pg.Code != "40001" {
			return r, err
		}
		if s.Case == "X2-08" {
			s.retried.Store(true)
		}
	}
	return reply{}, invalid
}

func (s *service) transaction(q command) (reply, error) {
	tx, err := s.db.BeginTx(context.Background(), &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		return reply{}, err
	}
	defer tx.Rollback()
	var policy int
	if err = s.binding(tx, &policy); err != nil {
		return reply{}, err
	}
	if policy != q.Revision {
		if s.retried.Load() {
			return reply{Status: "denied", Token: "40001"}, nil
		}
		return reply{Status: "denied"}, nil
	}
	if q.Action == "claim" && s.Case == "X2-08" && !s.retried.Load() {
		// A second connection commits a policy change after this snapshot read.
		if _, err = s.db.Exec("UPDATE state SET policy=2 WHERE id=1"); err != nil {
			return reply{}, err
		}
	}
	// Lock the binding before the decision. PostgreSQL rejects concurrent
	// snapshots here, while SQLite has already acquired an immediate writer.
	if _, err = tx.Exec("UPDATE state SET policy=policy WHERE id=1"); err != nil {
		return reply{}, err
	}
	if s.Case == "X5-05" && (q.Action == "claim" || q.Actor == "B") {
		if _, e := os.Stat(s.Dir + "/restore.lock"); !errors.Is(e, os.ErrNotExist) {
			return reply{Status: "hold"}, nil
		}
	}
	if (s.Case == "R07" || s.Case == "X5-05") && q.Actor == "P" {
		if r, handled, e := s.restoreTrial(tx, q); handled {
			return r, e
		}
	}
	if q.Actor == "B" {
		r, err := s.effectTransaction(tx, q)
		if err != nil {
			return reply{}, err
		}
		return r, tx.Commit()
	}
	var payload, result string
	err = tx.QueryRow("SELECT payload,result FROM receipts WHERE operation=$1", q.Key).Scan(&payload, &result)
	if err == nil {
		var r reply
		if payload != q.Digest || json.Unmarshal([]byte(result), &r) != nil {
			if s.identityCase() && payload != q.Digest {
				return reply{Status: "reject"}, nil
			}
			return reply{}, invalid
		}
		if r.Status == "claimed" {
			if err = s.auditTail(tx, q.Key); err != nil {
				return reply{}, err
			}
		}
		if r.Status == "pending" {
			var id, display, h string
			if err = tx.QueryRow("SELECT id,presentation,digest FROM proposals").Scan(&id, &display, &h); err != nil || h != r.Digest {
				return reply{}, invalid
			}
			if err = s.check(tx, id, display, h); err != nil {
				return reply{}, err
			}
		}
		return r, nil
	}
	if errors.Is(err, sql.ErrNoRows) && q.Lookup && s.Case == "X5-01" && s.Epoch == 2 {
		return reply{Status: "absent"}, nil
	}
	if !errors.Is(err, sql.ErrNoRows) || q.Lookup {
		return reply{}, invalid
	}
	r, err := s.apply(tx, q)
	if err != nil {
		return reply{}, err
	}
	data, err := json.Marshal(r)
	if err != nil {
		return reply{}, err
	}
	if _, err = tx.Exec("INSERT INTO receipts VALUES($1,$2,$3)", q.Key, q.Digest, string(data)); err != nil {
		return reply{}, err
	}
	if s.Case == "X5-01" && s.Epoch == 1 && r.Status == "claimed" {
		return reply{}, s.pauseClaim("before-commit", r)
	}
	if err = tx.Commit(); err != nil {
		return reply{}, err
	}
	if r.Status == "claimed" {
		if err = s.acknowledge(q.Key); err != nil {
			return reply{}, err
		}
		if _, err = s.db.Exec("UPDATE outbox SET acked=1 WHERE operation=$1", q.Key); err != nil {
			return reply{}, err
		}
		if s.Epoch == 1 && (s.Case == "X5-02" || s.Case == "X5-06") {
			return reply{}, s.pauseClaim("after-commit", r)
		}
		if s.Case == "X2-05" && s.Epoch == 1 {
			os.Exit(45)
		}
	}
	return r, nil
}

func (s *service) submit(tx *sql.Tx) (reply, error) {
	for _, data := range s.f.objects() {
		if err := install(s.Dir+"/objects", digest(data), data); err != nil {
			return reply{}, err
		}
	}
	if s.Case == "X2-02" && s.Epoch == 1 {
		os.Exit(42)
	}
	var model a.ReviewStore
	r := model.Submit(s.f.snapshot, s.f.actors, "request", s.f.Evidence, s.f.Verification)
	if r.Status != "pending" {
		return reply{}, invalid
	}
	if _, err := tx.Exec("INSERT INTO proposals VALUES($1,$2,$3,'pending',$4)", r.RequestID, r.Presentation, r.Digest, r.Challenge); err != nil {
		return reply{}, err
	}
	for name, data := range s.f.objects() {
		h := digest(data)
		if _, err := tx.Exec("INSERT INTO objects VALUES($1,$2,$2,$3)", name, h, r.RequestID); err != nil {
			return reply{}, err
		}
	}
	return reply{"pending", r.Challenge, r.Digest}, nil
}

// Recompute the canonical presentation from the protected fixture and the
// persisted request ID. Compare every linked version against independent pins.
func (s *service) check(tx *sql.Tx, id, display, h string) error {
	var model a.ReviewStore
	r := model.Submit(s.f.snapshot, s.f.actors, "request", s.f.Evidence, s.f.Verification)
	if r.Status != "pending" || strings.Replace(r.Presentation, r.RequestID, id, 1) != display || digest([]byte(display)) != h {
		return invalid
	}
	for name, data := range s.f.objects() {
		var version, pin string
		if err := tx.QueryRow("SELECT version,digest FROM objects WHERE name=$1 AND proposal=$2", name, id).Scan(&version, &pin); err != nil {
			return err
		}
		if name == "recipe.json" {
			if changed, err := os.ReadFile(s.Dir + "/changed"); err == nil {
				version = strings.TrimSpace(string(changed))
			} else if !errors.Is(err, os.ErrNotExist) {
				return err
			}
		}
		if version != pin || pin != digest(data) {
			return invalid
		}
		b, err := os.ReadFile(s.Dir + "/objects/" + version)
		if err != nil || digest(b) != pin {
			return invalid
		}
	}
	return nil
}

func (s *service) apply(tx *sql.Tx, q command) (reply, error) {
	if s.identityCase() {
		return s.applyIdentity(tx, q)
	}
	if q.Action == "submit" {
		return s.submit(tx)
	}
	var id, display, h, state, challenge string
	if err := tx.QueryRow("SELECT id,presentation,digest,status,challenge FROM proposals").Scan(&id, &display, &h, &state, &challenge); err != nil {
		return reply{}, err
	}
	denied := reply{Status: "denied", Digest: h}
	if err := s.check(tx, id, display, h); err != nil {
		if errors.Is(err, invalid) {
			return denied, nil
		}
		return reply{}, err
	}
	if q.Action == "approve" {
		if state != "pending" || q.Witness != challenge+":"+h {
			return denied, nil
		}
		d := rand.Text()
		if _, err := tx.Exec("INSERT INTO decisions VALUES($1,$2,$3,100,200,$4)", d, id, q.Actor, h); err != nil {
			return reply{}, err
		}
		if _, err := tx.Exec("UPDATE proposals SET status='approved',challenge='' WHERE id=$1", id); err != nil {
			return reply{}, err
		}
		return reply{"approved", d, h}, nil
	}
	var decision string
	err := tx.QueryRow("SELECT decision FROM decisions WHERE proposal=$1 AND digest=$2 AND reviewer=$3 AND issued<=100 AND expires>100", id, h, s.f.actors.Approver.Subject).Scan(&decision)
	if err != nil {
		return reply{}, err
	}
	if state != "approved" || q.Witness != decision {
		return denied, nil
	}
	if q.Action == "revoke" {
		_, err = tx.Exec("INSERT INTO revocations VALUES($1,'withdrawn')", decision)
		return reply{"revoked", decision, h}, err
	}
	var count int
	if err = tx.QueryRow("SELECT (SELECT COUNT(*) FROM revocations)+(SELECT COUNT(*) FROM consumptions)").Scan(&count); err != nil {
		return reply{}, err
	}
	if count != 0 || q.Action != "claim" {
		return denied, nil
	}
	receipt := rand.Text()
	if _, err = tx.Exec("INSERT INTO reservations VALUES($1,$2,$3)", "forge.invalid/17/"+s.f.Verification.Tag, q.Key, receipt); err != nil {
		return reply{}, err
	}
	if _, err = tx.Exec("INSERT INTO consumptions VALUES($1,$2)", decision, q.Key); err != nil {
		return reply{}, err
	}
	if _, err = tx.Exec("INSERT INTO journal VALUES($1,'claimed')", q.Key); err != nil {
		return reply{}, err
	}
	if _, err = tx.Exec("INSERT INTO outbox VALUES($1,0)", q.Key); err != nil {
		return reply{}, err
	}
	return reply{"claimed", receipt, h}, nil
}
