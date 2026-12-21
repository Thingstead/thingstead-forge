"""Independent X2 assessor. Inspect quiescent SQL and object state from outside the service."""
import argparse
import base64
import csv
import hashlib
import json
import os
from pathlib import Path
import re
import secrets
import signal
import sqlite3
import subprocess
import sys
import tempfile
import time

from verify import CANARIES, COMMANDS, TMP, cleanup, docker, inspect_created, require

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
CATALOG = ROOT / "docs/bootstrap/approval-store/integration/cases.csv"
TABLES = ("state", "proposals", "objects", "decisions", "revocations", "reservations",
          "consumptions", "journal", "outbox", "receipts")
PROOFS = ("reopened", "staged-retry", "version-mismatch", "one-winner", "recovered-receipt",
          "revoked", "exclusive-owner", "serialization-retry")
MODES = ("individual", "organization")


def sha(data):
    return hashlib.sha256(data).hexdigest()


def reference():
    # Reuse the reviewed R oracle, independent of the X2 program and database.
    fixture = json.loads((HERE / "x2-fixture.json").read_bytes())
    batch = [dict(fixture, Mode=mode, Count=0) for mode in MODES]
    result = subprocess.check_output(
        ["go", "run", "spikes/approval_recovery/testdata/oracle.go"], cwd=ROOT,
        env=dict(os.environ, GOPROXY="off", GOWORK="off", GOTOOLCHAIN="local"),
        input=json.dumps(batch).encode(), timeout=90)
    oracle = dict(zip(MODES, map(json.loads, result.splitlines()), strict=True))
    evidence = fixture["Evidence"]
    files = dict(evidence["Files"], **{k: evidence[k] for k in ("Freeze", "Observation", "Notes")})
    require(len(files) == 11, "incomplete reference evidence")
    return oracle, {name: sha(base64.b64decode(value, validate=True)) for name, value in files.items()}


def database(cid, backend, tables=TABLES, *, promoted=False, live=False):
    socket = "/tmp/next" if promoted else "/tmp/x2"
    require(tables in (TABLES, TABLES + ("effects",), TABLES + ("effects", "replay_changes")), "unexpected inspection tables")
    if backend == "shared":
        # Only fixed table names. One read-only transaction, no provider-supplied SQL.
        require(docker("exec", cid, "psql", "-XqAt", "-h", socket, "-U", "postgres",
                       "-c", "SHOW listen_addresses") == "", "PostgreSQL TCP listener")
        queries = [f"SELECT coalesce(jsonb_agg(t), '[]') FROM {name} t" for name in tables]
        sql = "BEGIN ISOLATION LEVEL REPEATABLE READ READ ONLY;" + ";".join(queries) + ";COMMIT"
        rows = docker("exec", cid, "psql", "-XqAt", "-v", "ON_ERROR_STOP=1",
                      "-h", socket, "-U", "postgres", "-c", sql)
        return dict(zip(tables, map(json.loads, rows.splitlines()), strict=True))

    # The service is closed. Reject a live WAL instead of ignoring uncheckpointed writes.
    if not live:
        docker("exec", cid, "test", "!", "-s", "/tmp/x2/store.db-wal")
    with tempfile.TemporaryDirectory() as tmp:
        snapshot = Path(tmp) / "store.db"
        with snapshot.open("xb") as output:
            subprocess.run(["docker", "exec", cid, "cat", "/tmp/x2/store.db"],
                           stdout=output, check=True, timeout=15)
        # X5 pauses the sole writer while both files are copied. Open the
        # private copy with WAL recovery enabled, never the live database.
        if live:
            with (Path(tmp) / "store.db-wal").open("xb") as output:
                subprocess.run(["docker", "exec", cid, "cat", "/tmp/x2/store.db-wal"],
                               stdout=output, check=True, timeout=15)
        flags = "?mode=ro" if live else "?mode=ro&immutable=1"
        db = sqlite3.connect(snapshot.as_uri() + flags, uri=True)
        try:
            require(db.execute("PRAGMA integrity_check").fetchall() == [("ok",)], "SQLite integrity")
            require(not db.execute("PRAGMA foreign_key_check").fetchall(), "SQLite references")
            db.row_factory = sqlite3.Row
            return {name: [dict(r) for r in db.execute(f"SELECT * FROM {name}")] for name in tables}
        finally:
            db.close()


def check_trace(n, trace):
    pending = ["submit:pending"]
    approved = pending + ["approve:approved"]
    expected = {
        1: pending + ["lookup:pending"],
        2: ["submit:interrupted"] + pending,
        3: approved + ["claim:denied"],
        4: approved + ["claim:claimed", "claim:denied"],
        5: approved + ["claim:lost", "lookup:claimed", "claim:claimed"],
        6: approved + ["revoke:revoked", "claim:denied"],
        7: pending + ["owner:blocked", "lookup:pending"],
        8: approved + ["claim:denied"],
    }
    if n == 4:
        trace = trace[:2] + sorted(trace[2:])
    require(trace == expected[n], "unexpected client history")


def assess(report, db, files, audit, oracle, pins, trial):
    n = int(trial["id"][-1])
    check_trace(n, report["trace"])
    require(report["reviewer"] == oracle["Reviewer"], "policy mismatch")
    approved = n not in (1, 2, 7)
    claimed = n in (4, 5)
    require(all(report[k] == trial[k] for k in ("id", "run", "mode", "backend")), "foreign result")
    require(report["result"] == trial["expected"] and report["proof"] == PROOFS[n-1],
            "unexpected disposition")
    require(report["epoch"] == (2 if n in (1, 2, 5) else 1), "restart mismatch")
    require(report["retries"] == int(n == 8), "serialization evidence")
    check_store(report, db, files, audit, oracle, pins, trial, approved, claimed,
                revoked=n == 6, policy=2 if n == 8 else 1)


def check_store(report, db, files, audit, oracle, pins, trial, approved, claimed, revoked=False, policy=1):
    state, = db["state"]
    require(state["run_id"] == trial["run"] and state["mode"] == trial["mode"]
            and state["schema_version"] == 1 and state["policy"] == policy,
            "stale or foreign binding")
    proposal, = db["proposals"]
    # Only the opaque request ID differs between the independent model and this submission.
    expected = oracle["Presentation"].replace(oracle["Request"], proposal["id"], 1)
    require(proposal["id"] and proposal["presentation"] == expected
            and sha(proposal["presentation"].encode()) == proposal["digest"] == report["digest"]
            == sha(expected.encode()), "presentation drift")
    require(proposal["status"] == ("approved" if approved else "pending"), "proposal disposition")
    require(len(db["objects"]) == len(pins) and all(
        row["proposal"] == proposal["id"] and row["version"] == row["digest"] == pins[row["name"]]
        for row in db["objects"]), "unlinked or changed evidence")
    require(set(files) == set(pins.values()) and all(k == v for k, v in files.items()),
            "unexpected, missing or corrupt object")
    require(len(db["decisions"]) == int(approved), "decision count")
    if approved:
        decision, = db["decisions"]
        require(decision["reviewer"] == oracle["Reviewer"] and decision["digest"] == proposal["digest"]
                and decision["proposal"] == proposal["id"], "wrong decision")
    require(len(db["revocations"]) == int(revoked), "revocation count")
    if revoked:
        require(db["revocations"][0]["decision"] == decision["decision"], "foreign revocation")
    for table in ("reservations", "consumptions", "journal", "outbox"):
        require(len(db[table]) == int(claimed), f"unexpected {table} count")
    committed = [r for r in db["receipts"] if json.loads(r["result"])["status"] == "claimed"]
    require(len(committed) == int(claimed), "unexpected successful receipt")
    if claimed:
        reservation, = db["reservations"]
        op = reservation["operation"]
        require(reservation["version"] == "forge.invalid/17/" + json.loads(expected)["release"]["tag"]
                and db["journal"][0]["kind"] == "claimed", "wrong release or journal event")
        require(all(db[t][0]["operation"] == op for t in ("consumptions", "journal", "outbox"))
                and db["consumptions"][0]["decision"] == decision["decision"]
                and db["outbox"][0]["acked"] == 1 and audit == op, "inconsistent claim")
        receipt, = [r for r in db["receipts"] if r["operation"] == op]
        require(json.loads(receipt["result"])["token"] == reservation["receipt"], "receipt drift")
    else:
        require(not audit, "unexpected audit")


def snapshot(cid, trial, tables=TABLES):
    # Read inert data only after the coordinator has closed its service.
    raw = docker("exec", cid, "sh", "-ec", """
        until test -f /tmp/x2/result.json; do sleep .1; done
        test "$(ls /sys/class/net)" = lo
        test ! -e /tmp/x2/rpc
        test -z "$(ps -eo args | grep '^/x2 service$' || true)"
        cat /tmp/x2/result.json
    """, timeout=120)
    report = json.loads(raw)
    db = database(cid, trial["backend"], tables, promoted=trial["id"] in ("X5-07", "X5-08"))
    objects = docker("exec", cid, "sh", "-ec",
                     "cd /tmp/x2/objects && { test -z \"$(ls)\" || sha256sum -- *; } && test -z \"$(find . -mindepth 1 -name '.*')\"")
    files = {}
    for line in objects.splitlines():
        digest, name = line.split()
        require(name not in files and len(name) == 64, "invalid object inventory")
        files[name] = digest
    audit = docker("exec", cid, "sh", "-ec", "if test -e /tmp/x2/audit; then cat /tmp/x2/audit; fi")
    return report, db, files, audit


def inspect_trial(cid, trial, oracle, pins):
    report, db, files, audit = snapshot(cid, trial)
    assess(report, db, files, audit, oracle, pins, trial)
    if trial["id"] == "X2-03":
        changed = docker("exec", cid, "cat", "/tmp/x2/changed")
        require(changed == sha(b"different version") and changed != pins["recipe.json"],
                "version fault absent")
    logs = docker("logs", cid)
    require(not any(v in logs for v in CANARIES), "diagnostic disclosure")
    return {k: report[k] for k in ("result", "trace", "proof", "epoch", "retries", "digest")} | {
        "objects": len(files), "claims": len(db["reservations"]), "consumptions": len(db["consumptions"]),
        "effects": 0, "auditAcknowledged": bool(audit), "policyRevision": db["state"][0]["policy"]}


def run(pin, trial, oracle, pins, inspect=inspect_trial):
    command = ["/start-x2", trial["launcher"], trial["id"], trial["backend"], trial["mode"]]
    if "variation" in trial:
        command.append(trial["variation"])
    start = time.monotonic()
    cid = docker("create", "--name", "forge-" + (trial["id"][:2].lower() if trial["id"].startswith("X") else "x4") + "-" + trial["run"], "--pull=never", "--network", "none",
                 "--read-only", "--cap-drop", "ALL", "--security-opt", "no-new-privileges",
                 "--pids-limit", "256", "--memory", "1g", "--env", "X2_RUN=" + trial["run"],
                 *(arg for k, v in TMP.items() for arg in ("--tmpfs", k + ":" + v)), pin, *command)
    require(re.fullmatch("[a-f0-9]{64}", cid), "unexpected container ID")
    try:
        require(inspect_created(cid, pin, command), "missing isolation")
        docker("start", cid)
        result = inspect(cid, trial, oracle, pins)
    finally:
        stop = time.monotonic()
        cleanup(cid)
        require(time.monotonic() - stop <= 60, "cleanup timeout")
    require(time.monotonic() - start <= 300, "trial deadline")
    return result


def matrix():
    cases = [c for c in csv.DictReader(CATALOG.read_text().splitlines()) if c["id"].startswith("X2-")]
    require([c["id"] for c in cases] == [f"X2-{i:02}" for i in range(1, 9)], "case drift")
    for c in cases:
        for backend in ("local", "shared"):
            if c["backend"] not in ("both", backend):
                continue
            for mode in MODES:
                for launcher in COMMANDS:
                    yield dict(id=c["id"], expected=c["expected"], run=secrets.token_hex(8),
                               launcher=launcher, mode=mode, backend=backend)


def verify_matrix(cases, count, inspect):
    parser = argparse.ArgumentParser()
    parser.add_argument("pin")
    pin = parser.parse_args().pin
    require(re.fullmatch("sha256:[0-9a-f]{64}", pin), "require reviewed immutable image ID")
    revision = subprocess.check_output(["git", "rev-parse", "HEAD"], cwd=ROOT, text=True).strip()
    require(not subprocess.check_output(["git", "status", "--porcelain"], cwd=ROOT), "dirty checkout")
    oracle, pins = reference()
    trials = list(cases())
    require(len(trials) == count, "incomplete matrix")
    for trial in trials:
        result = run(pin, trial, oracle[trial["mode"]], pins, inspect)
        print(json.dumps(dict(**trial, **result, source=revision, image=pin, synthetic=True,
                              catalog=sha(CATALOG.read_bytes()), cleanup="clean", attempt=1)), flush=True)


if __name__ == "__main__":
    signal.signal(signal.SIGTERM, lambda *_: sys.exit(1))
    verify_matrix(matrix, 56, inspect_trial)
