"""Independent live and recovered snapshots of the disposable X5 processes."""
import csv
import json
from pathlib import Path
import re
import secrets
import signal
import sys

from verify import CANARIES, COMMANDS, docker, require
from verify_x2 import CATALOG, MODES, TABLES, check_store, database, sha, snapshot, verify_matrix
from verify_x3 import check_ledger, check_processes, ledgers, publication_plan

PIN = "e6271c58207a5f8aea862ffa53605ae718847fd280ece657c995d1c3e5dcfaf0"
BACKENDS = {n: ("local", "shared") for n in range(1, 6)}
BACKENDS.update({6: ("local",), 7: ("shared",), 8: ("shared",)})
PROOFS = ("before-commit", "after-commit", "before-send", "after-effect",
          "missing-audit", "wal-reopened", "unfenced", "fenced")
TABLE_SET = TABLES + ("effects",)


def matrix():
    require(sha(CATALOG.read_bytes().replace(b"\r\n", b"\n")) == PIN, "catalog changed")
    cases = [c for c in csv.DictReader(CATALOG.read_text().splitlines()) if c["id"].startswith("X5-")]
    require([c["id"] for c in cases] == [f"X5-0{i}" for i in BACKENDS], "fixture coverage")
    return [dict(id=c["id"], expected=c["expected"], mode=m, backend=b, launcher=l,
                 run=secrets.token_hex(8))
            for i, c in enumerate(cases, 1) for b in BACKENDS[i] for m in MODES for l in COMMANDS]


def lsn(value):
    require(re.fullmatch("[0-9A-F]{1,8}/[0-9A-F]{1,8}", value), "invalid WAL position")
    high, low = value.split("/")
    return (int(high, 16) << 32) + int(low, 16)


def pg(cid, query, standby=False):
    socket = "/tmp/next" if standby else "/tmp/x2"
    return docker("exec", cid, "psql", "-XqAt", "-v", "ON_ERROR_STOP=1", "-h", socket,
                  "-U", "postgres", "-c", "BEGIN READ ONLY;" + query + ";COMMIT")


def timeline(cid, standby):
    return int(pg(cid, "SELECT left(pg_walfile_name(pg_current_wal_insert_lsn()),8) "
                       "WHERE NOT pg_is_in_recovery()", standby), 16)


def normalized(db):
    return {k: sorted(json.dumps(r, sort_keys=True) for r in rows) for k, rows in db.items()}


def caught_up(stream, flush, replay):
    require(lsn(flush) >= lsn(stream["flush"]) > 0 and
            lsn(replay) >= lsn(stream["replay"]) >= lsn(stream["flush"]), "standby behind")


def verify_stream(cid, t, db):
    stream = json.loads(docker("exec", cid, "cat", "/tmp/x2/stream.json"))
    require(stream["run"] == t["run"] and set(stream) ==
            {"run", "primary_pid", "standby_pid", "flush", "replay"}, "foreign stream")
    primary = int(docker("exec", cid, "head", "-1", "/tmp/pg/postmaster.pid"))
    standby = int(docker("exec", cid, "head", "-1", "/tmp/replica/postmaster.pid"))
    require(primary != standby and (primary, standby) == (stream["primary_pid"], stream["standby_pid"]),
            "wrong database processes")
    flush = pg(cid, "SELECT pg_current_wal_flush_lsn() FROM pg_stat_replication WHERE state='streaming'")
    replay = pg(cid, "SELECT pg_last_wal_replay_lsn() FROM pg_stat_wal_receiver "
                     "WHERE pg_is_in_recovery() AND status='streaming'", True)
    caught_up(stream, flush, replay)
    require(normalized(db) == normalized(database(cid, "shared", TABLE_SET, promoted=True)), "replica mismatch")
    return stream | dict(old_timeline=timeline(cid, False))


def promotion(cid, n, stream, services, db):
    final = json.loads(docker("exec", cid, "cat", "/tmp/x2/failover.json"))
    new = timeline(cid, True)
    require(new > stream["old_timeline"] and final == stream | dict(
        old_service_pid=services[0], new_service_pid=services[1], new_timeline=new, fenced=n == 8),
        "promotion evidence")
    require(int(docker("exec", cid, "head", "-1", "/tmp/replica/postmaster.pid")) == stream["standby_pid"]
            and pg(cid, "SELECT count(*) FROM pg_stat_wal_receiver", True) == "0", "unexpected receiver")
    if n == 7:
        require(timeline(cid, False) == stream["old_timeline"]
                and pg(cid, "SELECT count(*) FROM pg_stat_replication") == "0"
                and normalized(database(cid, "shared", TABLE_SET)) == normalized(db), "old owner changed")
    else:
        docker("exec", cid, "sh", "-ec",
               "test ! -e /tmp/pg/postmaster.pid && test ! -S /tmp/x2/.s.PGSQL.5432")
    return final


def trace(n):
    prefix = ["submit:pending", "approve:approved"]
    if n in (1, 2, 6):
        return prefix + ["barrier:" + ("before-commit" if n == 1 else "after-commit"),
                         "service:killed", "service:reopened", "lookup:absent" if n == 1 else "lookup:claimed"]
    if n in (3, 4):
        return prefix + ["claim:claimed", "barrier:" + PROOFS[n-1], "broker:killed", "writer:interrupted",
                         "writer:exited", "writer:hold" if n == 3 else "writer:staged", "writer:exited",
                         "capability:retired"]
    if n == 5:
        return prefix + ["checkpoint:saved", "claim:claimed", "writer:published", "writer:exited",
                         "capability:retired", "audit:unavailable", "restore:restored", "service:reopened",
                         "claim:hold", "begin:hold"]
    return (prefix + ["standby:streaming", "claim:claimed"] + ["begin:intent"] * (n == 7)
            + ["replay:caught-up", "replication:partitioned", "primary:" + PROOFS[n-1],
               "standby:promoted", "lookup:claimed", "begin:denied"]
            + (["begin:hold"] if n == 7 else ["begin:intent", "authorize:authorized"]))


def barrier(cid, t, n):
    # The startup and fault handshakes are distinct. Never release a foreign run.
    paused = docker("exec", cid, "sh", "-ec", """
        until test -f /tmp/x2/ready; do sleep .05; done
        cd /tmp/x2
        test ! -e audit && test ! -e store.db && test ! -e provider.jsonl
        touch proceed
        until test -f paused; do sleep .05; done
        cat paused
    """, timeout=120)
    require(paused == t["run"], "foreign barrier")
    db = database(cid, t["backend"], TABLE_SET, live=True)
    service = int(docker("exec", cid, "sh", "-ec", """ps -eo pid,args | awk '$2=="/x2" && $3=="service"{print $1}'"""))
    evidence = dict(service=service, barrier={5: "before-restore", 7: "before-partition",
                                             8: "before-partition"}.get(n))
    if n in (1, 2, 3, 4, 6):
        publisher = n in (3, 4)
        path = "/tmp/x2/publisher.json" if publisher else "/tmp/x2/claim.json"
        event = json.loads(docker("exec", cid, "cat", path))
        pid = event["pid"]
        require(type(pid) is int and pid > 0 and event["run"] == paused
                and event["barrier"] == ("after-commit" if n == 6 else PROOFS[n-1]), "bad barrier")
        role = docker("exec", cid, "ps", "-p", str(pid), "-o", "args=")
        require(role == ("/x2 broker" if publisher else "/x2 service"), "wrong live process")
        if not publisher:
            require(service == pid and re.fullmatch("[a-f0-9]{64}", event["receipt"]), "wrong service")
            if n != 1:
                require(event["receipt"] == sha(db["reservations"][0]["receipt"].encode()), "lost receipt")
        evidence.update(pid=pid, barrier=event["barrier"])
    if n == 6:
        evidence["walBytes"] = int(docker("exec", cid, "stat", "-c", "%s", "/tmp/x2/store.db-wal"))
        require(evidence["walBytes"] > 32, "empty WAL")
    if n >= 7:
        evidence["stream"] = verify_stream(cid, t, db)
    if n in (3, 4, 5):
        raw = docker("exec", cid, "sh", "-ec", "cd /tmp/x2; if test -e provider.jsonl; then cat provider.jsonl; fi")
        evidence["provider"] = [json.loads(line) for line in raw.splitlines()]
        require(sum(e["kind"] == "write" for e in evidence["provider"]) == {3: 0, 4: 1, 5: 8}[n],
                "wrong pre-interruption effects")
    if n == 1:
        docker("exec", cid, "test", "!", "-e", "/tmp/x2/audit")
    else:
        require(docker("exec", cid, "cat", "/tmp/x2/audit") == "A", "missing pre-fault audit")
    docker("exec", cid, "sh", "-ec", "cd /tmp/x2 && cp paused release.tmp && mv release.tmp assessed")
    return db, evidence


def publisher(n, logs, plan, live):
    events = logs["provider"]
    require(events[:len(live["provider"])] == live["provider"], "provider history changed")
    if n == 5:
        # X3-04 checks an ordered write/read sequence followed by retirement.
        check_ledger(4, plan, events, "")
        check_processes(4, logs["lifecycle"], logs["signer"])
        require(logs["broker"] == [dict(seq=i, event="confirmed") for i in range(1, 9)], "missing publication")
        return
    stage = PROOFS[n-1]
    draft = plan[0]
    sequence = ["unavailable"] if n == 3 else ["write", "read"]
    require(events == [dict(draft, kind=k) for k in sequence] +
            [dict(kind="retire", seq=0, action="", digest="", remote="")], "unexpected remote effect")
    require(logs["broker"] == [dict(seq=1, event=stage),
                               dict(seq=1, event="ambiguous" if n == 3 else "confirmed")], "wrong reconciliation")
    rows = logs["lifecycle"]
    require([(r["role"], r["event"]) for r in rows] == [
        ("provider", "started"), ("broker", "started"), ("writer", "started"),
        ("broker", stage), ("broker", "killed"), ("writer", "exited"),
        ("broker", "started"), ("writer", "started"), ("writer", "exited"),
        ("broker", "exited"), ("provider", "retired"), ("provider", "exited")], "wrong lifecycle")
    ids = [r["pid"] for r in rows]
    require(ids[1] == ids[3] == ids[4] == live["pid"] and ids[2] == ids[5]
            and ids[6] == ids[9] and ids[7] == ids[8] and ids[0] == ids[10] == ids[11]
            and len(set(ids)) == 5 and len(logs["signer"]) == n - 3, "publisher identity or signing")


def intent(item, epoch):
    return dict(item, operation="A", status="intent", remote="", epoch=epoch)


def inspect_trial(cid, t, oracle, pins):
    n = int(t["id"][-1])
    before, live = barrier(cid, t, n)
    report, db, files, audit = snapshot(cid, t, TABLE_SET)
    require(all(report[k] == t[k] for k in ("id", "mode", "backend", "run"))
            and report["result"] == t["expected"] and report["trace"] == trace(n)
            and report["proof"] == PROOFS[n-1] and report["reviewer"] == oracle["Reviewer"],
            "foreign or unexpected result")
    services = report["services"]
    require(services[0] == live["service"] and len(set(services)) == len(services) ==
            report["epoch"] == (1 if n in (3, 4) else 2), "service replacement")
    check_store(report, db, files, audit, oracle, pins, t, approved=True, claimed=n not in (1, 5))
    check_store(report, before, files, "" if n == 1 else "A", oracle, pins, t, approved=True, claimed=n != 1)
    plan = publication_plan(oracle, pins)
    prior = [intent(plan[0], 1)] if n in (3, 4, 7) else []
    if n == 5:
        prior = [dict(item, operation="A", status="confirmed", epoch=1) for item in plan]
        require(docker("exec", cid, "cat", "/tmp/x2/restore.lock") == t["run"]
                and docker("exec", cid, "cat", "/tmp/x2/withheld") == "A" and not audit, "audit tail")
    require(sorted(before["effects"], key=lambda r: r["seq"]) == prior, "barrier journal")
    after = {4: [dict(plan[0], operation="A", status="confirmed", epoch=1)],
             5: [], 8: [intent(plan[0], 2)]}.get(n, prior)
    require(db["effects"] == after, "recovered journal")
    # A pre-spend restore retains only the two original request and decision receipts.
    stable = ("state", "objects", "decisions", "proposals", "revocations") if n == 5 else TABLES
    left, right = normalized(before), normalized(db)
    require(all(left[k] == right[k] for k in stable)
            and len(db["receipts"]) == 2 + int(bool(audit)), "recovery changed committed state")
    if n == 5:
        require(all(r in before["receipts"] for r in db["receipts"]), "substituted restore")
    if n >= 7:
        live["promotion"] = promotion(cid, n, live["stream"], services, db)
    logs = {}
    if n in (3, 4, 5):
        logs = ledgers(cid)
        publisher(n, logs, plan, live)
        require([(s["seq"], s["action"]) for s in logs["signer"]] ==
                [(x["seq"], x["action"]) for x in plan[:{3: 0, 4: 1, 5: 8}[n]]], "signer mismatch")
    else:
        docker("exec", cid, "sh", "-ec", "test -z \"$(find /tmp/x2 -name '*.jsonl')\"")
    diagnostics = docker("logs", cid)
    require(not any(k in diagnostics for k in CANARIES), "canary exposure")
    claims = len(db["reservations"])
    writes = sum(e["kind"] == "write" for e in logs.get("provider", []))
    here = Path(__file__).parent
    tools = sha(b"".join((here / name).read_bytes() for name in
                         ("verify.py", "verify_x2.py", "verify_x3.py", "verify_x5.py")))
    return dict(variation="default", result=report["result"], trace=report["trace"], proof=report["proof"],
                services=services, epoch=report["epoch"], live=live, ledgers=logs, objects=len(files),
                beforeClaims=len(before["reservations"]), sqlClaims=claims, audit=audit,
                claims=claims + int(n == 5), consumptions=len(db["consumptions"]), effects=writes,
                journal=db["effects"], tools=tools, fixture=sha((here / "x2-fixture.json").read_bytes()))


if __name__ == "__main__":
    signal.signal(signal.SIGTERM, lambda *_: sys.exit(1))
    verify_matrix(matrix, 52, inspect_trial)
