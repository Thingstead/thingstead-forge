package main

import (
	"os"
	"os/exec"
	"slices"
	"testing"
)

func TestCrashReadbackUnavailableEvenWithoutDraft(t *testing.T) {
	s := newLab(t)
	s.Case = "X5-03"
	s.Keys["read"] = "reader"
	p := provider{config: s.config, plan: s.f.plan()}
	if got := p.respond(s.envelope("read", "reader", p.plan[0])); got.Status != "unavailable" || len(p.records) != 0 {
		t.Fatal("uncertainty mistaken for absence", got.Status)
	}
}

func TestCrashDraftJournal(t *testing.T) {
	for _, id := range []string{"X5-03", "X5-04", "X5-05", "X5-07", "X5-08"} {
		t.Run(id, func(t *testing.T) {
			s := newLab(t)
			s.Case, s.Epoch = id, 1
			s.Keys["B"] = "broker"
			grant := approve(t, s)
			s.acknowledge = func(k string) error { return install(s.Dir, "audit", []byte(k+"\n")) }
			claim, err := s.execute(s.request("claim", "A", grant.Token))
			if err != nil || claim.Status != "claimed" {
				t.Fatal(claim.Status, err)
			}
			ask := func(action string, seq int, want string) {
				t.Helper()
				r, err := s.execute(s.intentRequest(action, s.f.plan()[seq-1], claim.Token))
				if err != nil || r.Status != want {
					t.Fatal(action, seq, r.Status, err)
				}
			}
			ask("begin", 1, "intent")
			ask("begin", 1, "hold")
			ask("begin", 2, "denied")
			if id == "X5-04" {
				ask("confirm", 1, "confirmed")
				ask("confirm", 1, "denied")
				ask("begin", 1, "confirmed")
			}
		})
	}
}

// Use only a child of this test binary. A stale packet must never let the
// supervisor kill another process or announce readiness for assessment.
func TestCrashPublisherAcknowledgement(t *testing.T) {
	const run = "0123456789abcdef"
	if os.Getenv("X5_BARRIER_CHILD") == "1" {
		_, _ = publisherBarrier(config{Run: run, Dir: "."}, "before-send")
		t.Fatal("publisher escaped barrier")
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	d := driver{config: config{Run: run, Dir: t.TempDir()}}
	child := exec.Command(exe, "-test.run=^TestCrashPublisherAcknowledgement$")
	child.Dir = d.Dir
	child.Env = []string{"X5_BARRIER_CHILD=1"}
	if err = child.Start(); err != nil {
		t.Fatal(err)
	}
	defer discard(child)
	if _, err = d.awaitFile("publisher.json"); err != nil {
		t.Fatal(err)
	}
	d.Run = "foreign"
	if d.killPublisher(child, "before-send") == nil {
		t.Fatal("foreign run accepted")
	}
	d.Run = run
	if d.killPublisher(child, "after-effect") == nil {
		t.Fatal("wrong barrier accepted")
	}
	other := exec.Command(exe, "-test.run=^TestCrashPublisherAcknowledgement$")
	other.Dir = t.TempDir()
	other.Env = child.Env
	if err = other.Start(); err != nil {
		t.Fatal(err)
	}
	defer discard(other)
	if d.killPublisher(other, "before-send") == nil {
		t.Fatal("unrelated child killed")
	}
	if _, err = os.Stat(d.Dir + "/paused"); !os.IsNotExist(err) {
		t.Fatal("unexpected assessment")
	}
	if err = install(d.Dir, "assessed", []byte(run)); err != nil {
		t.Fatal(err)
	}
	if err = d.killPublisher(child, "before-send"); err != nil || !slices.Equal(d.output.Trace, []string{"barrier:before-send", "broker:killed"}) {
		t.Fatal(err, d.output.Trace)
	}
}
