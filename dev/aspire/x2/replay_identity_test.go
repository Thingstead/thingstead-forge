package main

import (
	"bytes"
	"encoding/json"
	"net"
	"os"
	"testing"
)

func TestIdentityReplay(t *testing.T) {
	for id, variants := range map[string][]string{
		"I01": nil, "I02": nil, "I03": {"worker", "verifier", "publisher"}, "I04": nil, "I05": nil,
		"I06": {"missing", "cyclic", "expired"}, "I07": nil, "I08": {"missing", "duplicate", "foreign"},
		"E01": nil, "E02": nil, "E03": {"manifest", "checksums", "recipe", "build", "qualification", "binary", "source", "offline"},
		"E04": nil, "E05": {"simulated", "cleanup", "gate"}, "E06": {"tag", "sha", "targets", "notes", "policy", "publisher"},
		"E07": nil, "E08": {"partial", "unavailable"},
	} {
		if variants == nil {
			variants = []string{"default"}
		}
		for _, v := range variants {
			for _, mode := range []string{"individual", "organization"} {
				if (id >= "I01" && id <= "I03" && mode != "individual") || (id >= "I04" && id <= "I07" && mode != "organization") {
					continue
				}
				t.Run(id+"/"+v+"/"+mode, func(t *testing.T) {
					s := newLabMode(t, mode)
					s.Case, s.Variant = id, v
					s.Keys["V"], s.Keys["Alias"], s.Keys["X"] = "verifier", "alternate", "fresh-owner"
					d := driver{config: s.config}
					expect := func(q command, want string) (reply, error) {
						client, server := net.Pipe()
						defer client.Close()
						go s.handle(server)
						if e := json.NewEncoder(client).Encode(q); e != nil {
							return reply{}, e
						}
						var r reply
						if e := json.NewDecoder(client).Decode(&r); e != nil {
							return reply{}, e
						}
						if r.Status != want {
							t.Fatalf("expected %s, got %s", want, r.Status)
						}
						return r, nil
					}
					if err := d.reviewCommands(expect); err != nil {
						t.Fatal(err, d.output.Trace)
					}
					checkReviewEvidence(t, s, d.output)
					wantReceipts := 2
					switch id {
					case "E07":
						wantReceipts = 3
					case "I06", "I08", "E01", "E02", "E03", "E04", "E05", "E08":
						wantReceipts = 1
					}
					var receipts int
					if e := s.db.QueryRow("SELECT COUNT(*) FROM receipts").Scan(&receipts); e != nil || receipts != wantReceipts {
						t.Fatal("receipt count", receipts, e)
					}
					var p, n, m, objects int
					if err := s.db.QueryRow(`SELECT (SELECT COUNT(*) FROM proposals),
                     (SELECT COUNT(*) FROM decisions),
                     (SELECT COUNT(*) FROM reservations)+(SELECT COUNT(*) FROM effects)+(SELECT COUNT(*) FROM consumptions),
                     (SELECT COUNT(*) FROM objects)`).Scan(&p, &n, &m, &objects); err != nil {
						t.Fatal(err)
					}
					if p > 1 || n > 1 || objects != 11*p || (p == 1) != (d.output.Digest != "") || (n == 1) != (id == "I01" || id == "I04" || id == "E07") || m != 0 {
						t.Fatal(p, n, m, objects)
					}
				})
			}
		}
	}
}

func TestIdentityReplayAuthentication(t *testing.T) {
	s := newLab(t)
	s.Case, s.Variant = "I02", "default"
	s.Keys["X"] = "fresh-owner"
	original := s.identityRequest("approve", "D", ":")
	for _, mutate := range []func(*command){
		func(q *command) { q.Token = s.Keys["Ari"] },
		func(q *command) { q.Actor = "W" },
		func(q *command) { q.Scope = "foreign" },
		func(q *command) { q.Witness = "changed" },
		func(q *command) { q.Run = "foreign" },
		func(q *command) { q.Revision++ },
	} {
		q := original
		mutate(&q)
		if _, e := s.execute(q); e == nil {
			t.Fatal("accepted a changed binding or stale credential")
		}
	}
}

func checkReviewEvidence(t *testing.T, s *service, report report) {
	t.Helper()
	expected := "reject"
	status := ""
	switch s.Case {
	case "I01", "I04":
		expected, status = "approved", "approved"
	case "I03", "I05", "E02", "E06":
		status = "pending"
	case "E01":
		expected, status = "pending", "pending"
	case "E07":
		expected, status = "denied", "denied"
	case "I07", "E08":
		expected = "hold"
	}
	if report.Result != expected || report.Proof == "" {
		t.Fatal("unexpected outcome", report.Result)
	}
	dir := s.Dir + "/objects"
	stored, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for name, data := range s.f.objects() {
		if status == "" && !(s.Case == "E08" && (name == "Freeze" || s.Variant == "partial" && name != "Notes")) {
			continue
		}
		count++
		got, err := os.ReadFile(dir + "/" + digest(data))
		if err != nil || !bytes.Equal(got, data) {
			t.Fatal("staged bytes", name, err)
		}
	}
	if len(stored) != count {
		t.Fatal("unexpected staging", len(stored), count)
	}
	if status == "" {
		return
	}
	var display, state, h string
	if e := s.db.QueryRow("SELECT presentation,status,digest FROM proposals").Scan(&display, &state, &h); e != nil || state != status || h != report.Digest || digest([]byte(display)) != h {
		t.Fatal("stored presentation", state, e)
	}
	var record struct{ SubmitterID, InitiatorID string }
	submitter := "fixture:W"
	if s.Case == "I04" {
		submitter = "fixture:Ari"
	}
	if json.Unmarshal([]byte(display), &record) != nil || record.InitiatorID != "fixture:Ari" || record.SubmitterID != submitter {
		t.Fatal("missing attribution")
	}
	if state != "pending" {
		var reviewer string
		if e := s.db.QueryRow("SELECT reviewer FROM decisions WHERE digest=$1", h).Scan(&reviewer); e != nil || reviewer != report.Reviewer || reviewer != s.request("approve", "", "").Actor {
			t.Fatal("review identity", reviewer, e)
		}
	}
}
