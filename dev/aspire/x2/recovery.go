package main

import (
	"encoding/json"
	"errors"
	"os"
	"syscall"
	"time"
)

func (c config) recoveryScope() bool {
	if c.Variant != "" {
		return false
	}
	switch c.Case {
	case "X5-01", "X5-02", "X5-03", "X5-04", "X5-05":
		return true
	case "X5-06":
		return c.Backend == "local"
	case "X5-07", "X5-08":
		return c.Backend == "shared"
	}
	return false
}

func (d *driver) recoverTrial(grant reply) error {
	switch d.Case {
	case "X5-01", "X5-02", "X5-06":
		return d.crashClaim(grant)
	case "X5-03", "X5-04":
		return d.crashPublication(grant)
	case "X5-05":
		return d.missingTail(grant)
	case "X5-07", "X5-08":
		return d.failover(grant)
	}
	return invalid
}

// A run-specific, bounded handshake lets the outside assessor inspect the
// live barrier. Only the coordinator can signal a child it started.
func (d *driver) awaitAssessment() error {
	if err := install(d.Dir, "paused", []byte(d.Run)); err != nil {
		return err
	}
	b, err := d.awaitFile("assessed")
	if err != nil || string(b) != d.Run {
		return invalid
	}
	return nil
}

func (d *driver) awaitFile(name string) ([]byte, error) {
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		b, err := os.ReadFile(d.Dir + "/" + name)
		if err == nil {
			return b, nil
		}
		if !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
		time.Sleep(20 * time.Millisecond)
	}
	return nil, invalid
}

type claimBarrierRecord struct {
	Run     string `json:"run"`
	PID     int    `json:"pid"`
	Barrier string `json:"barrier"`
	Receipt string `json:"receipt"`
}

func (s *service) pauseClaim(stage string, r reply) error {
	b, _ := json.Marshal(claimBarrierRecord{s.Run, os.Getpid(), stage, digest([]byte(r.Token))})
	if err := install(s.Dir, "claim.json", b); err != nil {
		return err
	}
	// Never continue the transaction on timeout or report success to the client.
	time.Sleep(45 * time.Second)
	return invalid
}

func (d *driver) crashClaim(grant reply) error {
	q := d.request("claim", "A", grant.Token)
	lost := make(chan error, 1)
	go func() { _, err := d.call(q); lost <- err }()
	raw, err := d.awaitFile("claim.json")
	var b claimBarrierRecord
	stage := "after-commit"
	if d.Case == "X5-01" {
		stage = "before-commit"
	}
	child := d.child
	if err != nil || json.Unmarshal(raw, &b) != nil || b.PID != child.Process.Pid || b.Barrier != stage || b.Run != d.Run {
		return invalid
	}
	d.record("barrier", stage)
	if err = d.awaitAssessment(); err != nil {
		return err
	}
	if err = child.Process.Kill(); err != nil {
		return err
	}
	_ = child.Wait()
	d.child = nil
	status, ok := child.ProcessState.Sys().(syscall.WaitStatus)
	if !ok || !status.Signaled() || status.Signal() != syscall.SIGKILL || <-lost == nil {
		return invalid
	}
	d.record("service", "killed")
	if d.start() != nil || d.child.Process.Pid == b.PID {
		return invalid
	}
	d.record("service", "reopened")
	q.Lookup = true
	d.output.Proof = stage
	if d.Case == "X5-01" {
		_, err = d.expect(q, "absent")
		d.output.Result = "rollback"
		return err
	}
	r, err := d.expect(q, "claimed")
	if err != nil || r.Digest != grant.Digest || r.Token == "" || digest([]byte(r.Token)) != b.Receipt {
		return invalid
	}
	d.output.Result = "claimed"
	if d.Case == "X5-06" {
		d.output.Proof = "wal-reopened"
	}
	return nil
}

// Keep the restore interlock outside the snapshot. An apparently empty
// outbox cannot prove that a previously approved version was never spent.
func (d *driver) missingTail(grant reply) error {
	if _, err := d.expect(d.request("checkpoint", "checkpoint", grant.Token), "saved"); err != nil {
		return err
	}
	if d.publication(grant) != nil || d.output.Result != "published" {
		return invalid
	}
	if err := d.awaitAssessment(); err != nil {
		return err
	}
	if install(d.Dir, "restore.lock", []byte(d.Run)) != nil || os.Rename(d.Dir+"/audit", d.Dir+"/withheld") != nil {
		return invalid
	}
	d.record("audit", "unavailable")
	if _, err := d.expect(d.request("restore", "restore", grant.Token), "restored"); err != nil {
		return err
	}
	if d.restartOwner() != nil {
		return invalid
	}
	d.record("service", "reopened")
	if _, err := d.expect(d.request("claim", "B", grant.Token), "hold"); err != nil {
		return err
	}
	f, err := load("/x2-fixture.json", d.Mode)
	if err != nil {
		return err
	}
	if _, err = d.expect(d.intentRequest("begin", f.plan()[0], d.Keys["claim"]), "hold"); err != nil {
		return err
	}
	d.output.Result, d.output.Proof = "hold", "missing-audit"
	return nil
}
