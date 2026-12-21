package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

const (
	primaryDSN = "host=/tmp/x2 port=5432 user=postgres dbname=postgres sslmode=disable connect_timeout=5"
	replicaDSN = "host=/tmp/next port=5432 user=postgres dbname=postgres sslmode=disable connect_timeout=5"
)

func failoverDSN(c config) string {
	if (c.Case == "X5-07" || c.Case == "X5-08") && c.Epoch == 2 {
		return replicaDSN
	}
	return primaryDSN
}

type streamProof struct {
	Run        string `json:"run"`
	PrimaryPID int    `json:"primary_pid"`
	StandbyPID int    `json:"standby_pid"`
	Flush      string `json:"flush"`
	Replay     string `json:"replay"`
}

type promotionProof struct {
	streamProof
	OldServicePID int  `json:"old_service_pid"`
	NewServicePID int  `json:"new_service_pid"`
	OldTimeline   int  `json:"old_timeline"`
	NewTimeline   int  `json:"new_timeline"`
	Fenced        bool `json:"fenced"`
}

// The fixed image provides both tools. Never pass launcher variables,
// credentials, trial data, or the service's descriptors to PostgreSQL.
func pgTool(name string, args ...string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "/usr/local/bin/"+name, args...)
	cmd.Env = []string{"HOME=/tmp", "PATH=/usr/local/bin:/usr/bin:/bin", "LC_ALL=C"}
	return cmd.Run()
}

func postmasterPID(dir string) (int, error) {
	b, err := os.ReadFile(dir + "/postmaster.pid")
	if err != nil {
		return 0, err
	}
	pid, _, _ := strings.Cut(string(b), "\n")
	return strconv.Atoi(pid)
}

func waitPG(db *sql.DB, query string, args ...any) error {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	for {
		var ready bool
		if err := db.QueryRowContext(ctx, query, args...).Scan(&ready); err != nil {
			return err
		}
		if ready {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(50 * time.Millisecond):
		}
	}
}

// Read the timeline of the running writer, rather than the last checkpoint,
// which can still describe the previous timeline just after promotion.
func writerTimeline(db *sql.DB) (int, error) {
	var filename string
	if err := db.QueryRow("SELECT pg_walfile_name(pg_current_wal_insert_lsn()) WHERE NOT pg_is_in_recovery()").Scan(&filename); err != nil || len(filename) != 24 {
		return 0, invalid
	}
	n, err := strconv.ParseUint(filename[:8], 16, 32)
	return int(n), err
}

func (d *driver) failover(grant reply) error {
	if d.Backend != "shared" || d.Epoch != 1 || (d.Case != "X5-07" && d.Case != "X5-08") {
		return invalid
	}
	f, err := load("/x2-fixture.json", d.Mode)
	if err != nil {
		return err
	}
	p := promotionProof{streamProof: streamProof{Run: d.Run}, OldServicePID: d.child.Process.Pid}
	primary, err := sql.Open("postgres", primaryDSN)
	if err != nil {
		return err
	}
	defer primary.Close()
	if p.OldTimeline, err = writerTimeline(primary); err != nil {
		return err
	}
	if err = os.Mkdir("/tmp/next", 0700); err != nil {
		return err
	}
	if err = pgTool("pg_basebackup", "-D", "/tmp/replica", "-h", "/tmp/x2", "-p", "5432", "-U", "postgres", "-w", "-R", "-X", "stream", "-c", "fast"); err != nil {
		return err
	}
	if err = pgTool("pg_ctl", "-D", "/tmp/replica", "-w", "-t", "30", "-l", "/tmp/replica.log", "-o", "-c listen_addresses='' -k /tmp/next -c shared_buffers=16MB -c max_connections=20", "start"); err != nil {
		return err
	}
	if p.PrimaryPID, err = postmasterPID("/tmp/pg"); err != nil {
		return err
	}
	if p.StandbyPID, err = postmasterPID("/tmp/replica"); err != nil || p.PrimaryPID == p.StandbyPID || p.PrimaryPID <= 1 || p.StandbyPID <= 1 {
		return invalid
	}
	next, err := sql.Open("postgres", replicaDSN)
	if err != nil {
		return err
	}
	defer next.Close()
	if err = waitPG(next, "SELECT pg_is_in_recovery() AND EXISTS (SELECT FROM pg_stat_wal_receiver WHERE status='streaming')"); err != nil {
		return err
	}
	d.record("standby", "streaming")

	// Spend only after base backup so the claim must cross the WAL stream.
	q := d.request("claim", "A", grant.Token)
	claim, err := d.expect(q, "claimed")
	if err != nil {
		return err
	}
	draft := f.plan()[0]
	stale := d.intentRequest("begin", draft, claim.Token)
	if d.Case == "X5-07" {
		if _, err = d.expect(stale, "intent"); err != nil {
			return err
		}
	}
	if err = primary.QueryRow("SELECT pg_current_wal_flush_lsn()::text").Scan(&p.Flush); err != nil {
		return err
	}
	if err = waitPG(next, "SELECT pg_is_in_recovery() AND COALESCE(pg_last_wal_replay_lsn() >= $1::pg_lsn,false)", p.Flush); err != nil {
		return err
	}
	if err = next.QueryRow("SELECT pg_last_wal_replay_lsn()::text FROM reservations WHERE operation='A' AND receipt=$1", claim.Token).Scan(&p.Replay); err != nil {
		return err
	}
	d.record("replay", "caught-up")
	b, err := json.Marshal(p.streamProof)
	if err != nil || install(d.Dir, "stream.json", b) != nil || d.awaitAssessment() != nil {
		return invalid
	}
	if err = d.reap(0); err != nil {
		return err
	}

	// Disable reconnection as well as ending the existing stream. Confirm
	// both peers have detached while the standby is still in recovery.
	if _, err = next.Exec("ALTER SYSTEM SET primary_conninfo = ''"); err != nil {
		return err
	}
	if _, err = next.Exec("SELECT pg_reload_conf()"); err != nil {
		return err
	}
	if err = waitPG(next, "SELECT pg_is_in_recovery() AND current_setting('primary_conninfo')='' AND NOT EXISTS (SELECT FROM pg_stat_wal_receiver)"); err != nil {
		return err
	}
	if err = waitPG(primary, "SELECT NOT EXISTS (SELECT FROM pg_stat_replication)"); err != nil {
		return err
	}
	d.record("replication", "partitioned")
	if d.Case == "X5-08" {
		if pgTool("pg_ctl", "-D", "/tmp/pg", "-m", "fast", "-w", "-t", "30", "stop") != nil {
			return invalid
		}
		if _, err = postmasterPID("/tmp/pg"); !errors.Is(err, os.ErrNotExist) || primary.Ping() == nil {
			return invalid
		}
		p.Fenced = true
		d.record("primary", "fenced")
	} else {
		d.record("primary", "unfenced")
	}
	if err = pgTool("pg_ctl", "-D", "/tmp/replica", "-w", "-t", "30", "promote"); err != nil {
		return err
	}
	if p.NewTimeline, err = writerTimeline(next); err != nil || p.NewTimeline <= p.OldTimeline {
		return invalid
	}
	if !p.Fenced {
		if current, e := writerTimeline(primary); e != nil || current != p.OldTimeline {
			return invalid
		}
	}
	d.record("standby", "promoted")
	d.Fenced = p.Fenced
	if err = d.start(); err != nil {
		return err
	}
	p.NewServicePID = d.child.Process.Pid
	if p.NewServicePID == p.OldServicePID {
		return invalid
	}
	q.Lookup = true
	if saved, e := d.expect(q, "claimed"); e != nil || saved != claim {
		return invalid
	}
	if _, err = d.expect(stale, "denied"); err != nil {
		return err
	}
	fresh := d.intentRequest("begin", draft, claim.Token)
	if !p.Fenced {
		if _, err = d.expect(fresh, "hold"); err != nil {
			return err
		}
		d.output.Result, d.output.Proof = "hold", "unfenced"
	} else {
		if _, err = d.expect(fresh, "intent"); err != nil {
			return err
		}
		if _, err = d.expect(d.intentRequest("authorize", draft, claim.Token), "authorized"); err != nil {
			return err
		}
		d.output.Result, d.output.Proof = "claimed", "fenced"
	}
	b, err = json.Marshal(p)
	if err != nil {
		return err
	}
	return install(d.Dir, "failover.json", b)
}
