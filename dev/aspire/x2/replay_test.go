package main

import "testing"

func TestReplayScope(t *testing.T) {
	c := config{Case: "I01", Mode: "individual", Backend: "shared", Variant: "default", Dir: "/tmp/x2", Run: "aaaaaaaaaaaaaaaa"}
	if !c.valid() {
		t.Fatal("missing I01")
	}
	c.Mode = "organization"
	if c.valid() {
		t.Fatal("wrong mode")
	}
	c.Case = "R01"
	if c.valid() {
		t.Fatal("wrong backend")
	}
	c.Case = "J07"
	if c.valid() {
		t.Fatal("unknown variant")
	}
	c.Variant = "main"
	if !c.valid() {
		t.Fatal("missing variant")
	}
}
