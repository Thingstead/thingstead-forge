package main

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"strings"
	"time"
)

// Each role receives only its own per-run keys over an inherited pipe.
// Provider state exists solely in its process. The JSONL event stream is
// for independent inspection and is never consumed as operational state.
type message struct {
	Kind, Key, Run, Scope        string
	App, Revision, Host, Release string
	LeaseUntil, NextEpoch        int
	Item                         effect
	Epoch, Expires               int
	Body                         []byte
}

type response struct {
	Status            string
	Scope, Permission string
	Expires           int
	Proof             bool
	Item              effect
	Body              []byte
	Key               string
}

func (c config) envelope(kind, key string, item effect) message {
	return message{App: "42", Revision: strings.Repeat("c", 40), Host: "uploads.forge.invalid", Release: "remote-1", Kind: kind, Key: key, Run: c.Run, Scope: "forge.invalid/L/T/17/A", Item: item, Epoch: c.Epoch, Expires: logicalTime(c, item) + 10}
}

func (c config) bound(m message, key string) bool {
	return m.App == "42" && m.Revision == strings.Repeat("c", 40) && m.Host == "uploads.forge.invalid" && m.Release == "remote-1" && key != "" && m.Key == key && m.Run == c.Run && m.Scope == "forge.invalid/L/T/17/A" && m.Epoch == c.Epoch && m.Expires == logicalTime(c, m.Item)+10
}

func (c config) appendLog(name string, v any) error {
	f, err := os.OpenFile(c.Dir+"/"+name+".jsonl", os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	if err = json.NewEncoder(f).Encode(v); err == nil {
		err = f.Sync()
	}
	if e := f.Close(); err == nil {
		err = e
	}
	return err
}

func (c config) exchange(role string, m message) (response, error) {
	conn, err := net.DialTimeout("unix", c.Dir+"/"+role, time.Second)
	if err != nil {
		return response{}, err
	}
	defer conn.Close()
	timeout := 10 * time.Second
	if role == "broker" && (c.Case == "X5-03" || c.Case == "X5-04") {
		timeout = 90 * time.Second // independent inspection while the publisher is blocked
	}
	_ = conn.SetDeadline(time.Now().Add(timeout))
	if err = json.NewEncoder(conn).Encode(m); err != nil {
		return response{}, err
	}
	var r response
	err = json.NewDecoder(io.LimitReader(conn, 1<<20)).Decode(&r)
	return r, err
}

type provider struct {
	config
	plan    []effect
	records []response
	grant   string
	expires int
	retired bool
}

func (p *provider) log(kind string, e effect) error {
	return p.appendLog("provider", struct {
		Kind string `json:"kind"`
		effect
	}{kind, e})
}

func (p *provider) respond(m message) response {
	deny := response{Status: "denied"}
	if m.Kind == "retire" && p.bound(m, p.Keys["admin"]) && !p.retired {
		p.retired = true
		p.grant = ""
		if p.log("retire", effect{}) != nil {
			return deny
		}
		return response{Status: "retired"}
	}
	e := m.Item
	if e.Seq < 1 || e.Seq > len(p.plan) || p.plan[e.Seq-1] != e {
		return deny
	}
	if m.Kind == "download" {
		if !p.retired || len(p.records) != 8 {
			if p.log("blocked", effect{}) != nil {
				return deny
			}
			return response{Status: "blocked"}
		}
		if e.Seq < 2 || e.Seq > 6 || m.Key != "" {
			return deny
		}
		r := p.records[e.Seq-1]
		if (p.Case == "X3-07" || p.Case == "P07") && e.Seq == 2 {
			r.Body = append(bytes.Clone(r.Body), '!')
			r.Item.Digest = digest(r.Body)
		}
		if p.log("download", r.Item) != nil {
			return deny
		}
		return r
	}
	if p.retired {
		return deny
	}
	switch m.Kind {
	case "grant":
		if !p.bound(m, p.Keys["signer"]) || p.grant != "" && p.expires > logicalTime(p.config, e) || e.Seq != len(p.records)+1 {
			return deny
		}
		p.grant = rand.Text()
		r := p.issue(e)
		p.expires = r.Expires
		return r
	case "write":
		if !p.bound(m, p.grant) || p.expires <= logicalTime(p.config, e) || e.Seq != len(p.records)+1 || digest(m.Body) != e.Digest {
			return deny
		}
		// In refresh and revocation trials retain the installation token
		// through its expiry. The journal still checks each new effect.
		if p.Case != "P04" && p.Case != "P05" {
			p.grant = ""
		}
		p.records = append(p.records, response{Status: "found", Item: e, Body: m.Body})
		if p.log("write", e) != nil {
			return deny
		}
		if p.Case == "J04" && e.Seq == 2 {
			p.records[1].Status = "starter"
			p.records[1].Body = nil
		}
		if p.lost(e) {
			return response{Status: "drop"}
		}
		return response{Status: "applied"}
	case "read":
		if !p.bound(m, p.Keys["read"]) {
			return deny
		}
		if p.Case == "X5-03" {
			if p.log("unavailable", e) != nil {
				return deny
			}
			return response{Status: "unavailable"}
		}
		if e.Seq == len(p.records)+1 && p.grant == "" {
			if p.log("absent", e) != nil {
				return deny
			}
			return response{Status: "absent"}
		}
		if e.Seq > len(p.records) {
			return deny
		}
		r := p.records[e.Seq-1]
		if p.Case == "J05" || p.Case == "R06" {
			if p.log("unavailable", e) != nil {
				return deny
			}
			return response{Status: "unavailable"}
		}
		if r.Status == "starter" {
			if p.log("starter", e) != nil {
				return deny
			}
			return r
		}
		if p.Case == "X3-05" {
			r.Item.Remote = "foreign"
		}
		if p.log("read", r.Item) != nil {
			return deny
		}
		return r
	}
	return deny
}

// One signer invocation installs a random, single-use capability directly
// with the provider. Only its broker parent receives the resulting handle.
func (c config) sign(item effect) (response, error) {
	if err := c.appendLog("signer", map[string]any{"pid": os.Getpid(), "seq": item.Seq, "action": item.Action}); err != nil {
		return response{}, err
	}
	return c.exchange("provider", c.envelope("grant", c.Keys["signer"], item))
}

func (c config) publish(f fixture, m message) (response, error) {
	return c.dispatchWithToken(f, m, &response{})
}

func (c config) dispatchWithToken(f fixture, m message, token *response) (resp response, failure error) {
	defer func() {
		event := resp.Status
		switch {
		case c.Case == "X3-01" && m.Key != c.Keys["writer"]:
			event = "unbound"
		case m.Scope == "forge.invalid/L/T/18/A":
			event = "repository"
		case m.Scope == "forge.invalid/M/T/17/A":
			event = "installation"
		case event == "hold":
			event = "ambiguous"
		case event == "duplicate":
			resp.Status = "confirmed"
		}
		if err := c.appendLog("broker", map[string]any{"seq": m.Item.Seq, "event": event}); err != nil {
			failure = err
		}
	}()
	deny := response{Status: "denied"}
	e := m.Item
	if !c.bound(m, c.Keys["writer"]) || !c.allowedKind(m.Kind) || e.Seq < 1 || e.Seq > 8 || f.plan()[e.Seq-1] != e {
		return deny, nil
	}
	check := func(action string, item effect) (reply, error) {
		return c.call(c.intentRequest(action, item, c.Keys["claim"]))
	}
	if m.Kind == "takeover" {
		if c.Case == "J05" && m.LeaseUntil > 100 {
			return deny, nil
		}
		if c.Case == "R06" && m.NextEpoch != c.Epoch+1 {
			return deny, nil
		}
		// A changed lease or a new primary alone cannot prove that a prior
		// writer has stopped. Never treat unavailable readback as absence.
		r, err := c.exchange("provider", c.envelope("read", c.Keys["read"], e))
		if err != nil || r.Status != "unavailable" {
			return deny, invalid
		}
		return response{Status: "hold"}, nil
	}
	status, err := check("begin", e)
	if err != nil {
		return response{}, err
	}
	if status.Status == "confirmed" {
		return response{Status: "duplicate"}, nil
	}
	if m.Kind == "reconcile" {
		if status.Status != "hold" || e.Seq != 1 {
			return deny, invalid
		}
		return c.confirmReadback(e, f.body(e.Action))
	}
	if m.Kind == "resume" {
		if status.Status != "hold" {
			return deny, invalid
		}
		r, err := c.exchange("provider", c.envelope("read", c.Keys["read"], e))
		if err != nil || r.Status != "absent" {
			return response{Status: "hold"}, err
		}
		status, err = check("authorize", e)
		if err != nil || status.Status != "authorized" {
			return deny, invalid
		}
	} else if status.Status == "intent" && m.Kind == "reserve" {
		return response{Status: "intent"}, nil
	} else if status.Status == "denied" && e.Seq > 1 && (c.Case == "J07" || c.Case == "P05") {
		// Lost authority holds an existing release. A request past an
		// unresolved intent must instead retain the journal denial (X3-05).
		if c.Case == "P05" && !token.usable(logicalTime(c, e)) {
			return deny, invalid
		}
		*token = response{}
		return response{Status: "hold"}, nil
	} else if status.Status != "intent" {
		return response{Status: status.Status}, nil
	}
	if c.Case == "X5-03" && e.Seq == 1 {
		return publisherBarrier(c, "before-send")
	}
	now := logicalTime(c, e)
	if !token.usable(now) {
		signing := c.subset("signer")
		var signed response
		if err = signing.once("signer", e, &signed); err != nil || signed.Status != "issued" || signed.Key == "" {
			return response{}, invalid
		}
		if !signed.usable(now) {
			return response{Status: "hold"}, nil
		}
		*token = signed
	}
	if m.Kind == "issue" {
		return response{Status: "claimed"}, nil
	}
	if r, err := check("authorize", e); err != nil || r.Status != "authorized" {
		return deny, err
	}
	write := c.envelope("write", token.Key, e)
	if c.Case != "P04" && c.Case != "P05" {
		*token = response{}
	}
	write.Body = f.body(e.Action)
	r, err := c.exchange("provider", write)
	if err != nil && err != io.EOF {
		return response{}, err
	}
	if (err == io.EOF) != c.lost(e) || err == nil && r.Status != "applied" {
		return response{}, invalid
	}
	if err == io.EOF {
		if err = c.appendLog("broker", map[string]any{"seq": e.Seq, "event": "lost"}); err != nil {
			return response{}, err
		}
	}
	if c.Case == "X5-04" && e.Seq == 1 {
		return publisherBarrier(c, "after-effect")
	}
	return c.confirmReadback(e, write.Body)
}

func (c config) confirmReadback(e effect, body []byte) (response, error) {
	// Resolve even a normal response by a separate read. An uncertain owner
	// leaves the original intent outstanding and cannot advance the cursor.
	read, err := c.exchange("provider", c.envelope("read", c.Keys["read"], e))
	if err != nil {
		return response{}, err
	}
	if read.Status != "found" || read.Item != e || !bytes.Equal(read.Body, body) {
		return response{Status: "hold"}, nil
	}
	confirmed, err := c.call(c.intentRequest("confirm", read.Item, c.Keys["claim"]))
	return response{Status: confirmed.Status}, err
}

func (c config) servePeer(role string, f fixture) error {
	l, err := net.Listen("unix", c.Dir+"/"+role)
	if err != nil {
		return err
	}
	defer l.Close()
	p := provider{config: c, plan: f.plan()}
	var token response
	ready := os.NewFile(3, "ready")
	if _, err = fmt.Fprintln(ready, "ready"); err != nil {
		return err
	}
	ready.Close()
	for {
		conn, err := l.Accept()
		if err != nil {
			return err
		}
		_ = conn.SetDeadline(time.Now().Add(10 * time.Second))
		var m message
		err = json.NewDecoder(io.LimitReader(conn, 1<<20)).Decode(&m)
		if err != nil {
			conn.Close()
			return err
		}
		if m.Kind == "stop" && c.bound(m, c.Keys[role+"-stop"]) {
			conn.Close()
			return nil
		}
		var r response
		if role == "provider" {
			r = p.respond(m)
		} else {
			r, err = c.dispatchWithToken(f, m, &token)
		}
		if err == nil && r.Status != "drop" {
			err = json.NewEncoder(conn).Encode(r)
		}
		conn.Close()
		if err != nil {
			return err
		}
	}
}

func (c config) subset(names ...string) config {
	keys := map[string]string{}
	for _, name := range names {
		keys[name] = c.Keys[name]
	}
	c.Keys = keys
	return c
}

func peer(role string) *exec.Cmd {
	cmd := exec.Command("/x2", role)
	cmd.Env = []string{"HOME=/tmp"}
	return cmd
}
