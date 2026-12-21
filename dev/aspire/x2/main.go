package main

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"strings"
	"time"
)

func (c config) valid() bool {
	return c.Dir == "/tmp/x2" && regexp.MustCompile("^[0-9a-f]{16}$").MatchString(c.Run) &&
		(validTrial(c.Case, c.Variant) || c.replayScope() || c.recoveryScope()) && (c.Mode == "individual" || c.Mode == "organization") &&
		((c.Backend == "local" && c.Case != "X2-08") || (c.Backend == "shared" && c.Case != "X2-07"))
}

type report struct {
	Variant  string   `json:"variant,omitempty"`
	ID       string   `json:"id"`
	Run      string   `json:"run"`
	Backend  string   `json:"backend"`
	Mode     string   `json:"mode"`
	Result   string   `json:"result"`
	Proof    string   `json:"proof"`
	Digest   string   `json:"digest"`
	Reviewer string   `json:"reviewer"`
	Epoch    int      `json:"epoch"`
	Retries  int      `json:"retries"`
	Services []int    `json:"services,omitempty"`
	Trace    []string `json:"trace"`
}

type driver struct {
	config
	output report
	child  *exec.Cmd
}

// Refuse to start the next generation until the prior child is reaped.
// A new Unix connection is established for each independent client.
func (d *driver) start() error {
	d.Epoch++
	if d.Epoch > 1 {
		if err := os.Remove(d.Dir + "/rpc"); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	data, _ := json.Marshal(d.config)
	cmd := exec.Command("/x2", "service")
	cmd.Env = []string{"HOME=/tmp"}
	cmd.Stdin = bytes.NewReader(data)
	ready, w, err := os.Pipe()
	if err != nil {
		return err
	}
	defer ready.Close()
	defer w.Close()
	sink, send, err := os.Pipe()
	if err != nil {
		return err
	}
	defer send.Close()
	receive, ack, err := os.Pipe()
	if err != nil {
		return err
	}
	defer receive.Close()
	cmd.ExtraFiles = []*os.File{w, send, receive}
	go func() {
		defer sink.Close()
		defer ack.Close()
		var b [1]byte
		if _, err := io.ReadFull(sink, b[:]); err == nil && install(d.Dir, "audit", []byte(string(b[:])+"\n")) == nil {
			_, _ = ack.Write(b[:])
		}
	}()
	if err = cmd.Start(); err != nil {
		return err
	}
	w.Close()
	d.child = cmd
	if d.recoveryScope() {
		d.output.Services = append(d.output.Services, cmd.Process.Pid)
	}
	deadline := time.Now().Add(12 * time.Second)
	_ = ready.SetReadDeadline(deadline)
	message, err := io.ReadAll(ready)
	if err != nil || string(message) != "ready\n" {
		return invalid
	}
	return nil
}

func (d *driver) reap(code int) error {
	if code == 0 {
		if err := d.child.Process.Signal(os.Interrupt); err != nil {
			return err
		}
	}
	_ = d.child.Wait()
	status := d.child.ProcessState.ExitCode()
	d.child = nil
	if status != code {
		return invalid
	}
	return nil
}

func (d *driver) record(action, status string) {
	d.output.Trace = append(d.output.Trace, action+":"+status)
}

func (d *driver) expect(q command, status string) (reply, error) {
	r, err := d.call(q)
	if err != nil || r.Status != status {
		return reply{}, invalid
	}
	action := q.Action
	if q.Lookup {
		action = "lookup"
	}
	d.record(action, status)
	return r, nil
}

func (d *driver) trial() error {
	if err := d.start(); err != nil {
		return err
	}
	defer func() {
		if d.child != nil {
			_ = d.child.Process.Kill()
			_ = d.child.Wait()
		}
	}()
	if d.replayScope() || d.recoveryScope() {
		return d.replay()
	}
	submit := d.request("submit", "submit", "")
	if d.Case == "X2-02" {
		if _, err := d.call(submit); err == nil || d.reap(42) != nil {
			return invalid
		}
		d.record("submit", "interrupted")
		if err := d.start(); err != nil {
			return err
		}
	}
	pending, err := d.expect(submit, "pending")
	if err != nil {
		return err
	}
	d.output.Digest = pending.Digest
	switch d.Case {
	case "X2-01":
		if d.reap(0) != nil || d.start() != nil {
			return invalid
		}
		submit.Lookup = true
		if r, e := d.expect(submit, "pending"); e != nil || r != pending {
			return invalid
		}
		d.output.Result, d.output.Proof = "pending", "reopened"
	case "X2-02":
		d.output.Result, d.output.Proof = "pending", "staged-retry"
	case "X2-07":
		data, _ := json.Marshal(d.config)
		cmd := exec.Command("/x2", "service")
		cmd.Env = []string{"HOME=/tmp"}
		cmd.Stdin = bytes.NewReader(data)
		if cmd.Run() == nil || cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != 47 {
			return invalid
		}
		d.record("owner", "blocked")
		submit.Lookup = true
		if r, e := d.expect(submit, "pending"); e != nil || r != pending {
			return invalid
		}
		d.output.Result, d.output.Proof = "blocked", "exclusive-owner"
	default:
		approve := d.request("approve", "approve", pending.Token+":"+pending.Digest)
		grant, err := d.expect(approve, "approved")
		if err != nil {
			return err
		}
		if strings.HasPrefix(d.Case, "X3-") {
			err = d.publication(grant)
		} else {
			err = d.claim(grant)
		}
		if err != nil {
			return err
		}
	}
	d.output.Epoch = d.Epoch
	return d.reap(0)
}

func (d *driver) claim(grant reply) error {
	q := d.request("claim", "A", grant.Token)
	switch d.Case {
	case "X2-03":
		if err := install(d.Dir, "changed", []byte(digest([]byte("different version"))+"\n")); err != nil {
			return err
		}
		d.output.Proof = "version-mismatch"
	case "X2-04":
		start := make(chan struct{})
		results := make(chan reply, 2)
		for _, key := range []string{"A", "B"} {
			go func() { <-start; r, _ := d.call(d.request("claim", key, grant.Token)); results <- r }()
		}
		close(start)
		a, b := <-results, <-results
		d.record("claim", a.Status)
		d.record("claim", b.Status)
		if a.Status == "denied" {
			a, b = b, a
		}
		if a.Status != "claimed" || b.Status != "denied" {
			return invalid
		}
		d.output.Result, d.output.Proof = "claimed", "one-winner"
		return nil
	case "X2-05":
		if _, err := d.call(q); err == nil || d.reap(45) != nil {
			return invalid
		}
		d.record("claim", "lost")
		if err := d.start(); err != nil {
			return err
		}
		q.Lookup = true
		saved, err := d.expect(q, "claimed")
		if err != nil {
			return err
		}
		q.Lookup = false
		if r, err := d.expect(q, "claimed"); err != nil || r != saved {
			return invalid
		}
		d.output.Result, d.output.Proof = "claimed", "recovered-receipt"
		return nil
	case "X2-06":
		if _, err := d.expect(d.request("revoke", "revoke", grant.Token), "revoked"); err != nil {
			return err
		}
		d.output.Proof = "revoked"
	case "X2-08":
		d.output.Proof = "serialization-retry"
	}
	r, err := d.expect(q, "denied")
	if err != nil {
		return err
	}
	if d.Case == "X2-08" {
		if r.Token != "40001" {
			return invalid
		}
		d.output.Retries = 1
	}
	d.output.Result = "denied"
	return nil
}

func run() error {
	interfaces, err := net.Interfaces()
	if err != nil || runtime.GOOS != "linux" || len(interfaces) != 1 || interfaces[0].Flags&net.FlagLoopback == 0 {
		return invalid
	}
	if len(os.Args) == 2 && os.Args[1] == "service" {
		return serve()
	}
	if len(os.Args) == 2 {
		return roleMain(os.Args[1])
	}
	if len(os.Args) != 4 && len(os.Args) != 5 {
		return invalid
	}
	c := config{Case: os.Args[1], Backend: os.Args[2], Mode: os.Args[3], Dir: "/tmp/x2", Run: os.Getenv("X2_RUN"),
		Keys: map[string]string{"Ari": rand.Text(), "Bo": rand.Text(), "W": rand.Text(), "P": rand.Text()}}
	if len(os.Args) == 5 {
		c.Variant = os.Args[4]
	}
	if c.replayScope() {
		for _, k := range []string{"V", "Alias", "X"} {
			c.Keys[k] = rand.Text()
		}
	}
	if strings.HasPrefix(c.Case, "X3-") || publicationReplay(c.Case) {
		c.Keys["B"] = rand.Text()
	}
	if !c.valid() {
		return invalid
	}
	d := driver{config: c, output: report{Variant: c.Variant, ID: c.Case, Run: c.Run, Mode: c.Mode, Backend: c.Backend, Reviewer: c.request("approve", "", "").Actor}}
	if err = d.trial(); err != nil {
		return err
	}
	b, err := json.Marshal(d.output)
	if err != nil {
		return err
	}
	if err = install(c.Dir, "result.json", b); err != nil {
		return err
	}
	for {
		time.Sleep(time.Minute)
	}
}

func main() {
	if err := run(); err != nil {
		if errors.Is(err, busy) {
			os.Exit(47)
		}
		fmt.Fprintln(os.Stderr, "X2 trial failed")
		os.Exit(1)
	}
}
