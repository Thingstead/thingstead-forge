"""Check the synthetic release against SQL, separate process ledgers and original pins."""
import base64
import csv
import json
import secrets
import signal
import sys

from verify import CANARIES, COMMANDS, docker, require
from verify_x2 import CATALOG, HERE, MODES, TABLES, check_store, sha, snapshot, verify_matrix

PROOFS = ("unbound", "scope", "duplicate", "lost-reply", "ambiguous", "active-writer", "mismatch", "exact")
COUNTS = (0, 0, 1, 2, 1, 8, 8, 8)


def matrix():
    cases = [c for c in csv.DictReader(CATALOG.read_text().splitlines()) if c["id"].startswith("X3-")]
    require([c["id"] for c in cases] == [f"X3-{i:02}" for i in range(1, 9)], "case drift")
    for c in cases:
        require(c["backend"] == "both", "backend drift")
        variants = ("repository", "installation") if c["id"] == "X3-02" else ("default",)
        for variant in variants:
            for backend in ("local", "shared"):
                for mode in MODES:
                    for launcher in COMMANDS:
                        yield dict(id=c["id"], expected=c["expected"], run=secrets.token_hex(8),
                                   variation=variant, launcher=launcher, mode=mode, backend=backend)


def check_processes(n, rows, signers):
    order = ["provider:started", "broker:started", "writer:started"]
    if n == 6:
        order.append("observer:exited")
    order += ["writer:exited", "broker:exited", "provider:retired"]
    if n >= 7:
        order.append("observer:exited")
    order.append("provider:exited")
    require([r["role"] + ":" + r["event"] for r in rows] == order, "process order")
    pids = {}
    for r in rows:
        require(set(r) == {"role", "event", "pid"} and type(r["pid"]) is int and r["pid"] > 0
                and pids.setdefault(r["role"], r["pid"]) == r["pid"], "unexpected process")
    ids = list(pids.values()) + [s["pid"] for s in signers]
    require(len(set(ids)) == len(ids), "process identity reused")


def check_ledger(n, plan, events, corrupt):
    # Rebuild every expected event, including the exact read after each mutation.
    expected = []
    for item in plan:
        expected.append(dict(item, kind="write"))
        read = dict(item, kind="read")
        if n == 5:
            read["remote"] = "foreign"
        expected.append(read)
    marker = dict(seq=0, action="", digest="", remote="")
    if n == 6:
        expected.append(dict(marker, kind="blocked"))
    expected.append(dict(marker, kind="retire"))
    if n >= 7:
        for item in plan[1:6]:
            download = dict(item, kind="download")
            if n == 7 and item["seq"] == 2:
                download["digest"] = corrupt
            expected.append(download)
    require(events == expected, "remote order, identity, readback or download mismatch")


def publication_plan(oracle, pins):
    release = json.loads(oracle["Presentation"])["release"]
    assets = sorted(k for k in pins if k.startswith("assets/"))
    require(len(assets) == 5, "expected five public assets")
    actions = [("draft", pins["Notes"]), *((name, pins[name]) for name in assets),
               ("tag", sha(release["commit"].encode())), ("visibility", sha(release["tag"].encode()))]
    return [dict(seq=i, action=name, digest=digest, remote=f"remote-{i}")
            for i, (name, digest) in enumerate(actions, 1)]


def check_effects(n, plan, rows, signers):
    expected = [dict(item, operation="A", epoch=1, status="confirmed") for item in plan]
    if n == 5:
        expected[0].update(status="intent", remote="")
    require(sorted(rows, key=lambda r: r["seq"]) == expected, "intent or confirmation mismatch")
    for s, item in zip(signers, plan, strict=True):
        require(set(s) == {"seq", "action", "pid"} and s["seq"] == item["seq"]
                and s["action"] == item["action"] and type(s["pid"]) is int and s["pid"] > 0,
                "signer scope mismatch")


def history(n):
    trace = ["submit:pending", "approve:approved"]
    if n != 1:
        trace.append("claim:claimed")
    trace.append("writer:" + ("denied", "denied", "staged", "staged", "hold",
                              "published", "published", "published")[n-1])
    if n == 6:
        trace.append("observer:blocked")
    trace.extend(["writer:exited", "capability:retired"])
    if n >= 7:
        trace.append("observer:warning" if n == 7 else "observer:observed")
    return trace


def broker_history(n, variation):
    if n == 1:
        return [(1, "unbound")]
    if n == 2:
        return [(1, variation)]
    if n == 3:
        return [(1, "confirmed"), (1, "duplicate")]
    if n == 4:
        return [(1, "confirmed"), (2, "lost"), (2, "confirmed")]
    if n == 5:
        return [(1, "ambiguous"), (2, "denied")]
    return [(i, "confirmed") for i in range(1, 9)]


def ledgers(cid):
    # Fixed paths only. Never evaluate a command or filename from the trial.
    raw = docker("exec", cid, "sh", "-ec", """
        cd /tmp/x2
        for f in lifecycle provider broker signer; do
            echo "==$f"
            if test -f "$f.jsonl"; then cat "$f.jsonl"; else test "$f" = signer; fi
        done
    """)
    logs = {}
    for line in raw.splitlines():
        if line.startswith("=="):
            name = line[2:]
            require(name not in logs, "duplicate ledger")
            logs[name] = []
        else:
            logs[name].append(json.loads(line))
    return logs


def inspect_publication(cid, trial, oracle, pins):
    report, db, files, audit = snapshot(cid, trial, TABLES + ("effects",))
    n = int(trial["id"][-1])
    require(all(report[k] == trial[k] for k in ("id", "mode", "backend", "run"))
            and report["variant"] == trial["variation"], "foreign trial")
    require(report["result"] == trial["expected"] and report["proof"] == PROOFS[n-1]
            and report["trace"] == history(n) and report["epoch"] == 1
            and report["reviewer"] == oracle["Reviewer"], "publication trace mismatch")
    check_store(report, db, files, audit, oracle, pins, trial, approved=True, claimed=n != 1)
    logs = ledgers(cid)
    plan = publication_plan(oracle, pins)[:COUNTS[n-1]]
    check_processes(n, logs["lifecycle"], logs["signer"])
    check_effects(n, plan, db["effects"], logs["signer"])
    require(logs["broker"] == [dict(seq=i, event=e) for i, e in broker_history(n, trial["variation"])],
            "broker fault evidence")
    corrupt = ""
    if n == 7:
        original = json.loads((HERE / "x2-fixture.json").read_bytes())["Evidence"]["Files"]
        corrupt = sha(base64.b64decode(original[plan[1]["action"]], validate=True) + b"!")
    check_ledger(n, plan, logs["provider"], corrupt)
    diagnostics = docker("logs", cid)
    require(not any(marker in diagnostics for marker in CANARIES), "diagnostic disclosure")
    return dict(result=report["result"], proof=report["proof"], trace=report["trace"],
                epoch=report["epoch"], digest=report["digest"], claims=len(db["reservations"]),
                consumptions=len(db["consumptions"]), auditAcknowledged=bool(audit),
                effects=sum(r["kind"] == "write" for r in logs["provider"]),
                confirmations=sum(e["status"] == "confirmed" for e in db["effects"]),
                signerCalls=len(logs["signer"]), objects=len(files),
                downloads=sum(r["kind"] == "download" for r in logs["provider"]),
                ledgers=logs)


if __name__ == "__main__":
    signal.signal(signal.SIGTERM, lambda *_: sys.exit(1))
    verify_matrix(matrix, 72, inspect_publication)
