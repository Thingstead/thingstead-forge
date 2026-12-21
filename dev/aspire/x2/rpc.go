package main

import (
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os"
	"os/signal"
	"sync"
	"time"
)

// Distinct synthetic principals have separate per-run capabilities. Commands
// bind the operation and its inputs. Lookup may only fetch that same command.
type command struct {
	Run, Scope, Actor, Action, Key, Witness string
	Revision                                int
	Digest, Token                           string
	Lookup                                  bool
}

func (c config) request(action, key, witness string) command {
	actor := "P"
	switch action {
	case "begin", "authorize", "confirm":
		actor = "B"
	case "submit":
		actor = "W"
	case "approve", "revoke":
		actor = "Ari"
		if c.Mode == "organization" {
			actor = "Bo"
		}
	}
	q := command{Run: c.Run, Scope: "forge.invalid/L/T/17/" + c.Mode, Actor: actor, Action: action, Key: key, Witness: witness, Revision: 1}
	b, _ := json.Marshal(q)
	q.Digest = digest(b)
	q.Token = c.Keys[actor]
	return q
}

func (c config) authorized(q command) bool {
	switch q.Action {
	case "checkpoint", "restore":
		if c.Case != "R07" && c.Case != "X5-05" {
			return false
		}
	case "begin", "authorize", "confirm", "submit", "approve", "claim", "revoke":
	default:
		return false
	}
	if q.Key == "" || len(q.Key) > 32 {
		return false
	}
	want := c.request(q.Action, q.Key, q.Witness)
	if want.Token == "" || subtle.ConstantTimeCompare([]byte(q.Token), []byte(want.Token)) != 1 {
		return false
	}
	q.Lookup = false
	return q == want
}

// The coordinator owns the independent audit file and acknowledges fsync
// over an inherited pipe. A missing acknowledgement leaves the outbox held.
func sendAudit(key string) error {
	if len(key) != 1 || key[0] < 'A' || key[0] > 'H' {
		return invalid
	}
	sink, ack := os.NewFile(4, "sink"), os.NewFile(5, "ack")
	defer sink.Close()
	defer ack.Close()
	if _, err := sink.WriteString(key); err != nil {
		return err
	}
	var b [1]byte
	if _, err := io.ReadFull(ack, b[:]); err != nil || string(b[:]) != key {
		return invalid
	}
	return nil
}

func (s *service) handle(conn net.Conn) {
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(10 * time.Second))
	var q command
	decoder := json.NewDecoder(io.LimitReader(conn, 4096))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&q) != nil {
		return
	}
	r, err := s.execute(q)
	if err != nil {
		return
	}
	_ = json.NewEncoder(conn).Encode(r)
}

func serve() error {
	var c config
	if json.NewDecoder(os.Stdin).Decode(&c) != nil || !c.valid() {
		return invalid
	}
	f, err := load("/x2-fixture.json", c.Mode)
	if err != nil {
		return err
	}
	s, err := openService(c, f)
	if err != nil {
		return err
	}
	defer s.close()
	listen, err := net.Listen("unix", c.Dir+"/rpc")
	if err != nil {
		return err
	}
	defer listen.Close()
	done := make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt)
	defer signal.Stop(done)
	go func() { <-done; listen.Close() }()
	ready := os.NewFile(3, "ready")
	if _, err = fmt.Fprintln(ready, "ready"); err != nil {
		return err
	}
	ready.Close()
	var active sync.WaitGroup
	for {
		conn, e := listen.Accept()
		if e != nil {
			break
		}
		active.Go(func() { s.handle(conn) })
	}
	active.Wait()
	if c.Backend == "local" {
		var blocked, frames, written int
		err = s.db.QueryRow("PRAGMA wal_checkpoint(TRUNCATE)").Scan(&blocked, &frames, &written)
		if err != nil || blocked != 0 {
			return invalid
		}
	}
	return nil
}

func (c config) call(q command) (reply, error) {
	conn, err := net.DialTimeout("unix", c.Dir+"/rpc", time.Second)
	if err != nil {
		return reply{}, err
	}
	defer conn.Close()
	timeout := 12 * time.Second
	if c.recoveryScope() {
		timeout = 60 * time.Second
	}
	_ = conn.SetDeadline(time.Now().Add(timeout))
	if err = json.NewEncoder(conn).Encode(q); err != nil {
		return reply{}, err
	}
	var r reply
	err = json.NewDecoder(io.LimitReader(conn, 4096)).Decode(&r)
	return r, err
}
