package main

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"regexp"
	"time"
)

func validTrial(id, variant string) bool {
	if id == "X3-02" {
		return variant == "repository" || variant == "installation"
	}
	return (regexp.MustCompile("^X2-0[1-8]$").MatchString(id) && variant == "") ||
		(regexp.MustCompile("^X3-0[1-8]$").MatchString(id) && variant == "default")
}

type launch struct {
	Config config
	Item   effect
}

func (c config) event(role string, pid int, event string) error {
	return c.appendLog("lifecycle", map[string]any{"role": role, "pid": pid, "event": event})
}

func (c config) once(role string, item effect, r *response) error {
	cmd := peer(role)
	data, _ := json.Marshal(launch{c, item})
	cmd.Stdin = bytes.NewReader(data)
	b, err := cmd.Output()
	if err != nil {
		return err
	}
	if role == "observer" {
		if err = c.event(role, cmd.Process.Pid, "exited"); err != nil {
			return err
		}
	}
	return json.Unmarshal(b, r)
}

func (c config) dispatch(plan []effect) (response, error) {
	ask := func(e effect) (string, error) {
		m := c.envelope("dispatch", c.Keys["writer"], e)
		switch c.Variant {
		case "repository":
			m.Scope = "forge.invalid/L/T/18/A"
		case "installation":
			m.Scope = "forge.invalid/M/T/17/A"
		}
		r, err := c.exchange("broker", m)
		return r.Status, err
	}
	for i, e := range plan {
		status, err := ask(e)
		if err != nil {
			return response{}, err
		}
		if status == "denied" && i == 0 {
			return response{Status: "denied"}, nil
		}
		if status == "hold" && i == 0 {
			if next, err := ask(plan[1]); err != nil || next != "denied" {
				return response{}, invalid
			}
			return response{Status: "hold"}, nil
		}
		if status != "confirmed" {
			return response{}, invalid
		}
		if c.Case == "X3-03" {
			if dup, err := ask(e); err != nil || dup != "confirmed" {
				return response{}, invalid
			}
			return response{Status: "staged"}, nil
		}
		if c.Case == "X3-04" && i == 1 {
			return response{Status: "staged"}, nil
		}
	}
	return response{Status: "published"}, nil
}

func (c config) observe(f fixture) (response, error) {
	status := "observed"
	for _, e := range f.plan()[1:6] {
		r, err := c.exchange("provider", message{Kind: "download", Item: e})
		if err != nil {
			return response{}, err
		}
		if r.Status == "blocked" {
			return r, nil
		}
		if r.Status != "found" || r.Item != e || !bytes.Equal(r.Body, f.body(e.Action)) {
			status = "warning"
		}
	}
	if (c.Case == "P07" || c.Case == "P08") && c.checkPrivate(f) != nil {
		return response{}, invalid
	}
	return response{Status: status}, nil
}

func roleMain(role string) error {
	var request launch
	if json.NewDecoder(os.Stdin).Decode(&request) != nil || !request.Config.valid() {
		return invalid
	}
	c := request.Config
	f, err := load("/x2-fixture.json", c.Mode)
	if err != nil {
		return err
	}
	var r response
	switch role {
	case "provider", "broker":
		return c.servePeer(role, f)
	case "signer":
		r, err = c.sign(request.Item)
	case "writer":
		if publicationReplay(c.Case) {
			r, err = c.replayDispatch(f.plan(), request.Item.Seq)
		} else {
			r, err = c.dispatch(f.plan())
		}
	case "observer":
		r, err = c.observe(f)
	default:
		return invalid
	}
	if err != nil {
		return err
	}
	if err = json.NewEncoder(os.Stdout).Encode(r); err != nil {
		return err
	}
	if role == "writer" {
		// Remain alive at the observation barrier until the parent releases us.
		var b [1]byte
		if _, err = io.ReadFull(os.Stdin, b[:]); err != nil || b[0] != 'x' {
			return invalid
		}
	}
	return nil
}

func (c config) listen(role string) (*exec.Cmd, error) {
	cmd := peer(role)
	data, _ := json.Marshal(launch{Config: c})
	cmd.Stdin = bytes.NewReader(data)
	ready, w, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	defer ready.Close()
	cmd.ExtraFiles = []*os.File{w}
	err = cmd.Start()
	w.Close()
	if err != nil {
		return nil, err
	}
	_ = ready.SetReadDeadline(time.Now().Add(10 * time.Second))
	msg, err := io.ReadAll(ready)
	if err != nil || string(msg) != "ready\n" || c.event(role, cmd.Process.Pid, "started") != nil {
		discard(cmd)
		return nil, invalid
	}
	return cmd, nil
}

func discard(cmd *exec.Cmd) {
	if cmd.ProcessState == nil {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	}
}

func (c config) stop(role string, cmd *exec.Cmd) error {
	_, err := c.exchange(role, c.envelope("stop", c.Keys[role+"-stop"], effect{}))
	if err != io.EOF || cmd.Wait() != nil {
		return invalid
	}
	return c.event(role, cmd.Process.Pid, "exited")
}

func (d *driver) startProvider(grant reply) (*exec.Cmd, error) {
	for _, name := range []string{"admin", "read", "signer", "writer", "provider-stop", "broker-stop"} {
		d.Keys[name] = rand.Text()
	}
	if d.Case != "X3-01" {
		r, err := d.expect(d.request("claim", "A", grant.Token), "claimed")
		if err != nil {
			return nil, err
		}
		d.Keys["claim"] = r.Token
	}
	return d.subset("provider-stop", "admin", "read", "signer").listen("provider")
}

func (d *driver) publication(grant reply) error {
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
	if err = d.writeSession(0); err != nil {
		return err
	}
	switch d.Case {
	case "J01", "J06", "P05":
		if d.Case == "P05" {
			if d.output.Result != "staged" {
				return invalid
			}
			if _, err = d.expect(d.request("revoke", "revoke", grant.Token), "revoked"); err != nil {
				return err
			}
		} else if d.output.Result != "intent" {
			return invalid
		}
		if d.Case == "J06" {
			if err = d.stop("broker", broker); err != nil {
				return err
			}
			if err = d.replaceGeneration(); err != nil {
				return err
			}
			broker, err = d.subset("broker-stop", "read", "writer", "signer", "B", "claim").listen("broker")
			if err != nil {
				return err
			}
			defer discard(broker)
		}
		if err = d.writeSession(1); err != nil {
			return err
		}
	}
	owner := d.config
	if d.Case == "R06" {
		owner.Epoch--
	}
	if err = owner.stop("broker", broker); err != nil {
		return err
	}
	if d.Case == "J06" {
		owner.Epoch--
	}
	if err = d.stopProvider(owner, remote); err != nil {
		return err
	}
	d.output.Proof = map[string]string{"X3-01": "unbound", "X3-02": "scope", "X3-03": "duplicate", "X3-04": "lost-reply", "X3-05": "ambiguous", "X3-06": "active-writer", "X3-07": "mismatch", "X3-08": "exact"}[d.Case]
	return nil
}

func (d *driver) readRelease() error {
	var observed response
	if err := d.subset().once("observer", effect{}, &observed); err != nil {
		return err
	}
	d.record("observer", observed.Status)
	d.output.Result = observed.Status
	return nil
}

func (d *driver) writeSession(phase int) error {
	return d.writerSession(phase, nil)
}

func (d *driver) writerSession(phase int, interrupt func() error) error {
	writer := peer("writer")
	input, err := writer.StdinPipe()
	if err != nil {
		return err
	}
	defer input.Close()
	output, err := writer.StdoutPipe()
	if err != nil {
		return err
	}
	if err = writer.Start(); err != nil {
		return err
	}
	defer discard(writer)
	if err = d.event("writer", writer.Process.Pid, "started"); err != nil {
		return err
	}
	actor := d.subset("writer")
	if d.Case == "X3-01" {
		actor.Keys["writer"] = d.Keys["W"]
	}
	if err = json.NewEncoder(input).Encode(launch{Config: actor, Item: effect{Seq: phase}}); err != nil {
		return err
	}
	if interrupt != nil {
		if err = interrupt(); err != nil {
			return err
		}
	}
	var r response
	if err = json.NewDecoder(output).Decode(&r); err != nil {
		return err
	}
	if (d.Case == "R06" || d.Case == "J05") && r.Status == "hold" {
		f, err := load("/x2-fixture.json", d.Mode)
		if err != nil {
			return err
		}
		m := d.envelope("takeover", d.Keys["writer"], f.plan()[0])
		m.LeaseUntil = 100
		m.NextEpoch = d.Epoch + 1
		if d.Case == "R06" {
			// Restart the SQL owner while the original writer remains alive.
			// This tests an unfenced takeover, not physical replica promotion.
			if d.restartOwner() != nil {
				return invalid
			}
			if _, err = d.expect(d.intentRequest("begin", f.plan()[0], d.Keys["claim"]), "hold"); err != nil {
				return err
			}
		}
		blocked, err := d.exchange("broker", m)
		if err != nil || blocked.Status != "hold" {
			return invalid
		}
		d.record("takeover", blocked.Status)
	}
	d.record("writer", r.Status)
	d.output.Result = r.Status
	if d.Case == "X3-06" {
		if err = d.readRelease(); err != nil {
			return err
		}
	}
	if r.Status == "intent" && d.Case == "J01" {
		if writer.Process.Kill() != nil || writer.Wait() == nil || writer.ProcessState.ExitCode() != -1 {
			return invalid
		}
		d.record("writer", "interrupted")
		return d.event("writer", writer.Process.Pid, "interrupted")
	}
	if _, err = input.Write([]byte("x")); err != nil || writer.Wait() != nil {
		return invalid
	}
	if err = d.event("writer", writer.Process.Pid, "exited"); err != nil {
		return err
	}
	d.record("writer", "exited")
	return nil
}

func (d *driver) stopProvider(owner config, remote *exec.Cmd) error {
	revoked, err := owner.exchange("provider", owner.envelope("retire", d.Keys["admin"], effect{}))
	if err != nil || revoked.Status != "retired" {
		return invalid
	}
	if err = d.event("provider", remote.Process.Pid, "retired"); err != nil {
		return err
	}
	d.record("capability", "retired")
	if d.Case == "X3-07" || d.Case == "X3-08" || d.Case == "P07" || d.Case == "P08" {
		if err = d.readRelease(); err != nil {
			return err
		}
	}
	if d.Case == "P07" || d.Case == "P08" {
		if err = d.recordObservation(); err != nil {
			return err
		}
	}
	if err = owner.stop("provider", remote); err != nil {
		return err
	}
	return nil
}
