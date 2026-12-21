package main

import (
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

func address(role string) string {
	if role == "storage" {
		return "127.0.0.1:18081"
	}
	return "127.0.0.1:18082"
}

func (c trial) path(role string) string {
	return "/ready/" + c.backend + "/" + c.id + "/" + role + "/" + c.run
}

// Distinct, simultaneously live synthetic namespaces. The X1 caller label is
// only a fixture input. Authentication belongs to the subsequent service work.
func (c trial) other() string {
	if c.run[0] == '0' {
		return "1" + c.run[1:]
	}
	return "0" + c.run[1:]
}

func record(run string) string { return "record-" + run + " object-" + run }

func (c trial) lookup(caller, target string) *http.Request {
	payload := "fixture"
	if c.id == "X1-07" {
		payload = "X1_REQUEST_CANARY"
	}
	req, _ := http.NewRequest("POST", "http://"+address("peer")+"/lookup/"+target, strings.NewReader(payload))
	req.Header.Set("X-Run", caller)
	return req
}

func (c trial) handler(role string) http.Handler {
	records := map[string]string{c.run: record(c.run)}
	if c.id == "X1-06" {
		records[c.other()] = record(c.other())
	}
	var mark sync.Once
	var markErr error
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "GET" && r.URL.Path == c.path(role):
			if role == "storage" {
				schema, err := os.ReadFile(filepath.Join(c.dir, "x1-schema"))
				if err != nil || (string(schema) != "v0" && string(schema) != "v1") {
					w.WriteHeader(500)
					return
				}
				if string(schema) == "v1" {
					w.WriteHeader(204)
					return
				}
				mark.Do(func() { markErr = c.receipt("stale", "stale") })
				if markErr != nil {
					w.WriteHeader(500)
					return
				}
				w.WriteHeader(503)
				return
			}
			w.WriteHeader(204)
		case role == "peer" && r.Method == "POST" && strings.HasPrefix(r.URL.Path, "/lookup/"):
			target := strings.TrimPrefix(r.URL.Path, "/lookup/")
			value, ok := records[target]
			if !ok || target != r.Header.Get("X-Run") {
				w.WriteHeader(403)
				return
			}
			body, err := io.ReadAll(io.LimitReader(r.Body, 64))
			if err != nil || (c.id == "X1-07" && string(body) != "X1_REQUEST_CANARY") {
				w.WriteHeader(400)
				return
			}
			_, _ = io.WriteString(w, value)
		default:
			w.WriteHeader(404)
		}
	})
}

func (c trial) serve(role string) error {
	listener, err := net.Listen("tcp4", address(role))
	if err != nil {
		return err
	}
	defer listener.Close()
	status := "ready"
	if role == "storage" {
		schema := "v1"
		if c.id == "X1-05" {
			schema, status = "v0", "stale"
		}
		if err := c.receipt("schema", schema); err != nil {
			return err
		}
	}
	if err := c.receipt(role, status); err != nil {
		return err
	}
	server := http.Server{Handler: c.handler(role), ReadTimeout: time.Second, WriteTimeout: time.Second,
		MaxHeaderBytes: 4096, ErrorLog: log.New(io.Discard, "", 0)}
	return server.Serve(listener)
}

var client = &http.Client{
	Timeout:       time.Second,
	Transport:     &http.Transport{DisableKeepAlives: true},
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

func matches(req *http.Request, status int, body string) bool {
	resp, err := client.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	got, err := io.ReadAll(io.LimitReader(resp.Body, 128))
	return err == nil && resp.StatusCode == status && string(got) == body
}

func (c trial) health(role string, status int) bool {
	req, _ := http.NewRequest("GET", "http://"+address(role)+c.path(role), nil)
	return matches(req, status, "")
}

func (c trial) ready(role string) bool { return c.health(role, 204) }
func (c trial) stale() bool            { return c.health("storage", 503) }

func (c trial) drive() error {
	if !matches(c.lookup(c.run, c.run), 200, record(c.run)) {
		return fmt.Errorf("local read")
	}
	status := "ready"
	switch c.id {
	case "X1-06":
		other := c.other()
		if !matches(c.lookup(other, other), 200, record(other)) ||
			!matches(c.lookup(c.run, other), 403, "") ||
			!matches(c.lookup(other, c.run), 403, "") {
			return fmt.Errorf("namespace control failed")
		}
		status = "denied"
	case "X1-07":
		status = "clean"
	case "X1-08":
		status = "armed"
	}
	if err := c.receipt("driver", status); err != nil {
		return err
	}
	for {
		time.Sleep(time.Minute)
	}
}
