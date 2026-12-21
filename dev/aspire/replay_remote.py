"""Reconstruct X4 publication receipts using the SQL snapshot and separate ledgers."""
import base64
import json

from verify import docker, require
from verify_x3 import HERE, check_ledger, ledgers, publication_plan, sha


def history(case):
    trace = ["submit:pending", "approve:approved"]
    if case == "R07":
        trace.append("checkpoint:saved")
    trace.append("claim:claimed")
    trace += {
        "J01": ["writer:intent", "writer:interrupted"],
        "J05": ["takeover:hold"],
        "J06": ["writer:intent", "writer:exited", "begin:denied"],
        "P05": ["writer:staged", "writer:exited", "revoke:revoked"],
        "R06": ["begin:hold", "takeover:hold"],
    }.get(case, [])
    writer = {
        "J01": "staged", "J02": "staged", "J03": "staged", "J04": "hold",
        "J05": "hold", "J06": "reject", "J07": "hold", "J08": "published",
        "P01": "claimed", "P02": "reject", "P03": "hold", "P04": "staged",
        "P05": "hold", "P06": "reject", "P07": "published", "P08": "published",
        "R06": "hold", "R07": "published",
    }[case]
    trace += ["writer:" + writer, "writer:exited", "capability:retired"]
    if case == "P07":
        trace += ["observer:warning", "observation:saved"]
    if case == "P08":
        trace += ["observer:observed", "observation:saved", "observation:duplicate", "claim:denied"]
    if case == "R07":
        trace += ["restore:restored", "claim:hold"]
    return trace


def lifecycle(case, rows, signers):
    order = ["provider:started", "broker:started", "writer:started"]
    if case == "J01":
        order += ["writer:interrupted", "writer:started"]
    if case == "J06":
        order += ["writer:exited", "broker:exited", "broker:started", "writer:started"]
    if case == "P05":
        order += ["writer:exited", "writer:started"]
    order += ["writer:exited", "broker:exited", "provider:retired"]
    if case in ("P07", "P08"):
        order.append("observer:exited")
    order.append("provider:exited")
    require([r["role"] + ":" + r["event"] for r in rows] == order, "incorrect process barriers")
    active, pids = {}, set()
    for row in rows:
        role, pid, event = row["role"], row["pid"], row["event"]
        require(set(row) == {"role", "pid", "event"} and type(pid) is int and pid > 0,
                "unexpected process record")
        if event == "started" or role == "observer":
            require(pid not in pids and role not in active, "process identity reused")
            pids.add(pid)
            active[role] = pid
        require(active[role] == pid, "wrong process")
        if event in ("exited", "interrupted"):
            del active[role]
    require(not active, "unreaped peer")
    for signer in signers:
        pid = signer["pid"]
        require(type(pid) is int and pid > 0 and pid not in pids, "signer identity reused")
        pids.add(pid)


def broker_history(case, variation, writes):
    special = {
        "J01": [(1, "intent"), (1, "confirmed")],
        "J06": [(1, "intent"), (1, "denied")],
        "P01": [(1, "claimed")],
        "P02": [(1, variation if variation in ("repository", "installation") else "denied")],
        "P03": [(1, "ambiguous")],
    }
    if case in special:
        return special[case]
    events = [(n + 1, "confirmed") for n in range(writes)]
    if case in ("J02", "J03", "J04", "J05", "J08", "R06"):
        events.insert(-1, (writes, "lost"))
    if case in ("J04", "J05", "R06"):
        events[-1] = (writes, "ambiguous")
    if case in ("J05", "R06"):
        events.append((1, "ambiguous"))
    if case in ("J07", "P05", "P06"):
        events.append((2, "denied" if case == "P06" else "ambiguous"))
    return events


def check_provider(case, plan, rows):
    if case in ("P07", "P08"):
        raw = json.loads((HERE / "x2-fixture.json").read_bytes())["Evidence"]["Files"]
        corrupt = sha(base64.b64decode(raw[plan[1]["action"]], validate=True) + b"!")
        check_ledger(int(case[-1]), plan, rows, corrupt)
        return
    expected = []
    if case == "J01":
        expected.append(dict(plan[0], kind="absent"))
    for item in plan:
        expected.append(dict(item, kind="write"))
        if case in ("J05", "R06"):
            expected.extend([dict(item, kind="unavailable")] * 2)
        else:
            starter = case == "J04" and item["seq"] == 2
            expected.append(dict(item, kind="starter" if starter else "read"))
    expected.append(dict(seq=0, action="", digest="", remote="", kind="retire"))
    require(rows == expected, "incorrect remote write, readback or retirement")


def inspect_remote(cid, trial, report, db, oracle, pins):
    case = trial["id"]
    require(report["trace"] == history(case), "publication trace mismatch")
    require(report["epoch"] == (2 if case in ("J06", "R06") else 1), "publication epoch")
    logs = ledgers(cid)
    require(set(logs) == {"provider", "lifecycle", "broker", "signer"}, "unexpected ledger")
    lifecycle(case, logs["lifecycle"], logs["signer"])
    counts = {"J": (1, 1, 2, 2, 1, 0, 1, 8), "P": (0, 0, 0, 2, 1, 1, 8, 8)}
    writes = ({"R06": 1, "R07": 8}[case] if case.startswith("R")
              else counts[case[0]][int(case[-1]) - 1])
    plan = publication_plan(oracle, pins)
    check_provider(case, plan[:writes], logs["provider"])
    events = broker_history(case, trial["variation"], writes)
    require(logs["broker"] == [dict(seq=n, event=e) for n, e in events], "incorrect broker response")
    signed = writes + int(case in ("P01", "P03"))
    for item, row in zip(plan[:signed], logs["signer"], strict=True):
        require(row == dict(pid=row["pid"], action=item["action"], seq=item["seq"]), "signer scope")
    intents = writes + int(case in ("J06", "P01", "P03"))
    expected = [dict(item, operation="A", epoch=1, status="confirmed") for item in plan[:intents]]
    if case in ("J04", "J05", "J06", "P01", "P03", "R06"):
        expected[-1].update(remote="", status="intent")
    if case == "R07":
        expected = []
    require(sorted(db["effects"], key=lambda row: row["seq"]) == expected, "journal mismatch")
    if case in ("P07", "P08"):
        record = json.loads(docker("exec", cid, "cat", "/tmp/x2/observation.json"))
        require(record == dict(run=trial["run"], digest=report["digest"],
                               status="observed" if case == "P08" else "warning",
                               recommended=case == "P08", newVersion=case == "P07"),
                "invalid observation export")
        logs["observation"] = record
    else:
        docker("exec", cid, "test", "!", "-e", "/tmp/x2/observation.json")
    return dict(effects=sum(r["kind"] == "write" for r in logs["provider"]), ledgers=logs,
                confirmations=sum(r["status"] == "confirmed" for r in db["effects"]))
