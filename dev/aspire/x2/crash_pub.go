package main

import (
	"crypto/rand"
	"encoding/json"
	"os"
	"os/exec"
	"syscall"
	"time"
)

type publisherBarrierRecord struct {
	Run     string `json:"run"`
	PID     int    `json:"pid"`
	Barrier string `json:"barrier"`
}

// The broker owns the provider write. Keep its RPC in flight and its stack
// inside dispatch until the supervisor kills this exact process.
func publisherBarrier(c config, barrier string) (response, error) {
	if err := c.appendLog("broker", map[string]any{"seq": 1, "event": barrier}); err != nil {
		return response{}, err
	}
	packet, _ := json.Marshal(publisherBarrierRecord{c.Run, os.Getpid(), barrier})
	if err := install(c.Dir, "publisher.json", packet); err != nil {
		return response{}, err
	}
	time.Sleep(90 * time.Second)
	return response{}, invalid
}

func (d *driver) killPublisher(broker *exec.Cmd, barrier string) error {
	pid := broker.Process.Pid
	raw, err := d.awaitFile("publisher.json")
	var ack publisherBarrierRecord
	if err != nil || json.Unmarshal(raw, &ack) != nil || ack != (publisherBarrierRecord{d.Run, pid, barrier}) {
		return invalid
	}
	if err := d.event("broker", pid, barrier); err != nil {
		return err
	}
	d.record("barrier", barrier)
	if err := d.awaitAssessment(); err != nil {
		return err
	}
	if broker.Process.Kill() != nil || broker.Wait() == nil || broker.ProcessState == nil {
		return invalid
	}
	status, ok := broker.ProcessState.Sys().(syscall.WaitStatus)
	if !ok || !status.Signaled() || status.Signal() != syscall.SIGKILL {
		return invalid
	}
	d.record("broker", "killed")
	return d.event("broker", pid, "killed")
}

func (d *driver) crashPublication(grant reply) error {
	barrier, want := "before-send", "hold"
	if d.Case == "X5-04" {
		barrier, want = "after-effect", "staged"
	} else if d.Case != "X5-03" {
		return invalid
	}
	remote, err := d.startProvider(grant)
	if err != nil {
		return err
	}
	defer discard(remote)
	broker, err := d.subset("broker-stop", "read", "writer", "signer", "B", "claim").listen("broker")
	if err != nil {
		return err
	}
	defer discard(broker)
	if err = d.writerSession(0, func() error { return d.killPublisher(broker, barrier) }); err != nil || d.output.Result != "interrupted" {
		return invalid
	}
	// SIGKILL leaves a stale socket. Only remove it after wait has proven exit.
	if err = os.Remove(d.Dir + "/broker"); err != nil {
		return err
	}
	d.Keys["writer"] = rand.Text()
	// Give the replacement no signer key. Readback cannot mint a write grant.
	replacement, err := d.subset("broker-stop", "read", "writer", "B", "claim").listen("broker")
	if err != nil {
		return err
	}
	defer discard(replacement)
	if replacement.Process.Pid == broker.Process.Pid || d.writeSession(1) != nil || d.output.Result != want {
		return invalid
	}
	if err = d.stop("broker", replacement); err != nil {
		return err
	}
	d.output.Proof = barrier
	return d.stopProvider(d.config, remote)
}
