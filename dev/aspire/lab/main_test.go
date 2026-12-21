package main

import (
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const sample = "abc0123456789def"

func TestFixedInputs(t *testing.T) {
	for _, args := range [][]string{
		{"headless", "X1-02", "local"}, {"probe", "shell", "X1-01", "shared"},
		{"probe", "driver", "X1-04", "local"}, {"headless", "X1-01", "elsewhere"},
		{"headless", "X1-01", "local", "extra"}, {},
	} {
		if _, _, ok := parse(args, sample); ok {
			t.Fatal("unlisted launch")
		}
	}
	for _, run := range []string{"", sample + "0", "../../../../test", "FFFFFFFFFFFFFFFF"} {
		if _, _, ok := parse([]string{"probe", "peer", "X1-01", "local"}, run); ok {
			t.Fatal("invalid run ID")
		}
	}
}

func TestReadiness(t *testing.T) {
	for _, backend := range []string{"local", "shared"} {
		c := trial{"X1-01", backend, sample, t.TempDir()}
		if err := c.receipt("schema", "v1"); err != nil {
			t.Fatal(err)
		}
		for _, role := range []string{"storage", "peer"} {
			h := c.handler(role)
			for path, want := range map[string]int{
				c.path(role):       204,
				c.path(role) + "f": 404,
				strings.Replace(c.path(role), role, "other", 1):    404,
				strings.Replace(c.path(role), "X1-01", "X1-06", 1): 404,
				strings.Replace(c.path(role), backend, "other", 1): 404,
			} {
				w := httptest.NewRecorder()
				h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
				if w.Code != want || w.Body.Len() != 0 {
					t.Fatal(path, w.Code)
				}
			}
		}
	}
}

func TestStaleEvidence(t *testing.T) {
	c := trial{"X1-05", "shared", sample, t.TempDir()}
	if err := c.receipt("schema", "v0"); err != nil {
		t.Fatal(err)
	}
	h := c.handler("storage")
	for range 2 {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, c.path("storage"), nil))
		if w.Code != 503 {
			t.Fatal("stale storage ready")
		}
	}
	b, err := os.ReadFile(filepath.Join(c.dir, "x1-stale"))
	if err != nil || string(b) != "stale" {
		t.Fatal("missing stale receipt")
	}
}

func TestForeignRun(t *testing.T) {
	c := trial{"X1-06", "local", sample, t.TempDir()}
	h := c.handler("peer")
	other := c.other()
	for _, caller := range []string{sample, other} {
		for _, target := range []string{sample, other} {
			w := httptest.NewRecorder()
			h.ServeHTTP(w, c.lookup(caller, target))
			if caller == target {
				if w.Code != 200 || w.Body.String() != record(target) {
					t.Fatal("missing local record or object")
				}
			} else if w.Code != 403 || w.Body.Len() != 0 {
				t.Fatal("foreign access")
			}
		}
	}
}

func TestCanaries(t *testing.T) {
	for _, k := range []string{"X1_PARENT_CANARY", "X1_REQUEST_CANARY"} {
		t.Setenv("OTHER", k)
		if cleanEnv() {
			t.Fatal("inherited synthetic canary")
		}
	}
	c := trial{"X1-07", "local", sample, t.TempDir()}
	w := httptest.NewRecorder()
	c.handler("peer").ServeHTTP(w, c.lookup(sample, sample))
	if w.Code != 200 || strings.Contains(w.Body.String(), "X1_REQUEST_CANARY") {
		t.Fatal("request echoed")
	}
}

func TestNoUnscopedNetwork(t *testing.T) {
	lo := net.Interface{Flags: net.FlagLoopback | net.FlagUp}
	if !loopbackOnly([]net.Interface{lo}) || loopbackOnly(nil) || loopbackOnly([]net.Interface{lo, {Flags: net.FlagUp}}) {
		t.Fatal("interface control")
	}
}

func TestSchemaReadback(t *testing.T) {
	c := trial{"X1-01", "local", sample, t.TempDir()}
	h := c.handler("storage")
	for _, s := range []struct {
		v      string
		status int
	}{{"v1", 204}, {"v0", 503}, {"unexpected", 500}} {
		if err := c.receipt("schema", s.v); err != nil {
			t.Fatal(err)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", c.path("storage"), nil))
		if w.Code != s.status {
			t.Fatal("schema ignored", w.Code)
		}
	}
}

func TestMissingRequestCanary(t *testing.T) {
	c := trial{"X1-07", "shared", sample, t.TempDir()}
	req := c.lookup(sample, sample)
	req.Body = http.NoBody
	w := httptest.NewRecorder()
	c.handler("peer").ServeHTTP(w, req)
	if w.Code != 400 || w.Body.Len() != 0 {
		t.Fatal("canary was optional")
	}
}
