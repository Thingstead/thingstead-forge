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
	"time"
)

// Each role receives only its own per-run keys over an inherited pipe.
// Provider state exists solely in its process. The JSONL event stream is
// for independent inspection and is never consumed as operational state.
type message struct {
	Kind, Key, Run, Scope string
	Item                  effect
	Epoch, Expires        int
	Body                  []byte
}

type response struct {
	Status string
	Item   effect
	Body   []byte
	Key    string
}

func (c config) envelope(kind, key string, item effect) message {
	return message{Kind: kind, Key: key, Run: c.Run, Scope: "forge.invalid/L/T/17/A", Item: item, Epoch: c.Epoch, Expires: 110}
}

func (c config) bound(m message, key string) bool {
	return key != "" && m.Key == key && m.Run == c.Run && m.Scope == "forge.invalid/L/T/17/A" && m.Epoch == c.Epoch && m.Expires == 110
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
	_ = conn.SetDeadline(time.Now().Add(10 * time.Second))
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
		if p.Case == "X3-07" && e.Seq == 2 {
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
		if !p.bound(m, p.Keys["signer"]) || p.grant != "" || e.Seq != len(p.records)+1 {
			return deny
		}
		p.grant = rand.Text()
		return response{Status: "issued", Key: p.grant}
	case "write":
		if !p.bound(m, p.grant) || e.Seq != len(p.records)+1 || digest(m.Body) != e.Digest {
			return deny
		}
		p.grant = ""
		p.records = append(p.records, response{Status: "found", Item: e, Body: m.Body})
		if p.log("write", e) != nil {
			return deny
		}
		if p.Case == "X3-04" && e.Seq == 2 {
			return response{Status: "drop"}
		}
		return response{Status: "applied"}
	case "read":
		if !p.bound(m, p.Keys["read"]) || e.Seq > len(p.records) {
			return deny
		}
		r := p.records[e.Seq-1]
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

func (c config) publish(f fixture, m message) (resp response, failure error) {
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
	if !c.bound(m, c.Keys["writer"]) || m.Kind != "dispatch" || e.Seq < 1 || e.Seq > 8 || f.plan()[e.Seq-1] != e {
		return deny, nil
	}
	check := func(action string, item effect) (reply, error) {
		return c.call(c.intentRequest(action, item, c.Keys["claim"]))
	}
	status, err := check("begin", e)
	if err != nil {
		return response{}, err
	}
	if status.Status == "confirmed" {
		return response{Status: "duplicate"}, nil
	}
	if status.Status != "intent" {
		return response{Status: status.Status}, nil
	}
	signing := c.subset("signer")
	var signed response
	if err = signing.once("signer", e, &signed); err != nil || signed.Status != "issued" || signed.Key == "" {
		return response{}, invalid
	}
	if r, err := check("authorize", e); err != nil || r.Status != "authorized" {
		return deny, err
	}
	write := c.envelope("write", signed.Key, e)
	write.Body = f.body(e.Action)
	r, err := c.exchange("provider", write)
	if err != nil && err != io.EOF {
		return response{}, err
	}
	if (err == io.EOF) != (c.Case == "X3-04" && e.Seq == 2) || err == nil && r.Status != "applied" {
		return response{}, invalid
	}
	if err == io.EOF {
		if err = c.appendLog("broker", map[string]any{"seq": e.Seq, "event": "lost"}); err != nil {
			return response{}, err
		}
	}
	// Resolve even a normal response by a separate read. An uncertain owner
	// leaves the original intent outstanding and cannot advance the cursor.
	read, err := c.exchange("provider", c.envelope("read", c.Keys["read"], e))
	if err != nil {
		return response{}, err
	}
	if read.Status != "found" || read.Item != e || !bytes.Equal(read.Body, write.Body) {
		return response{Status: "hold"}, nil
	}
	confirmed, err := check("confirm", read.Item)
	return response{Status: confirmed.Status}, err
}

func (c config) servePeer(role string, f fixture) error {
	l, err := net.Listen("unix", c.Dir+"/"+role)
	if err != nil {
		return err
	}
	defer l.Close()
	p := provider{config: c, plan: f.plan()}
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
			r, err = c.publish(f, m)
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
