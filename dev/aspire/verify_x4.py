"""Freeze and assess the parent approval catalog against both launch paths."""
import argparse
from concurrent.futures import ThreadPoolExecutor
import json
from pathlib import Path
import re
import secrets
import signal
import subprocess
import sys

from verify import CANARIES, COMMANDS, docker, require
from verify_x2 import CATALOG, HERE, ROOT, MODES, TABLES, reference, run, sha, snapshot
from replay_remote import inspect_remote

SCOPE = CATALOG.with_name("replay.json")
CASES = CATALOG.parent.parent / "cases.json"
VARIANTS = HERE / "x2/variants.json"
SCOPE_PIN = "a0494cba7d01f921d36f374f4d1ad90fc006127c7d869bb8353a1c6b1463dee6"
VARIANT_PIN = "e8bc24d941888788e3abe6b6ccf7e086b79cba3a2e1fea9b9b78647a8072a65f"
PROOF = {
    "I": "owner-worker direct-owner machine-review distinct-humans alias-review broken-chain organization-minimum opaque-binding",
    "E": "same-request original-preserved file-pin independent-pins incomplete-verification changed-presentation terminal-denial incomplete-readback",
    "C": "same-receipt one-winner one-reservation expired stale-authority foreign-conflict atomic-rollback recovered-receipt",
    "J": "resume lost-draft lost-upload starter lease generation authority lost-visibility",
    "R": "busy-retry disk-full exclusive-owner commit-retry tenant-isolation unfenced stale-restore migration-held",
    "P": "scoped substitution discard refresh revoked unsupported mismatch observed",
}


def pinned(path, pin):
    data = path.read_bytes().replace(b"\r\n", b"\n")
    require(sha(data) == pin, "input drift")
    return json.loads(data)


scope = pinned(SCOPE, SCOPE_PIN)
catalog = {c["id"]: c for c in pinned(CASES, scope["catalogSha256"])}
variants = pinned(VARIANTS, VARIANT_PIN)


def matrix():
    require(len(catalog) == 48 and catalog.keys() == variants.keys(), "catalog coverage")
    trials = []
    for case, row in catalog.items():
        group = row["scope"]
        require(case in scope[group], "scope mismatch")
        modes = {"personal": ["individual"], "organization": ["organization"]}.get(group, MODES)
        backends = [group] if group in ("local", "shared") else ["local", "shared"]
        require(variants[case] and len(set(variants[case])) == len(variants[case]), "variation mismatch")
        for index, variant in enumerate(variants[case]):
            for backend in backends:
                for mode in modes:
                    for launcher in COMMANDS:
                        trials.append(dict(id=case, backend=backend, mode=mode, launcher=launcher,
                                           variation=variant, run=secrets.token_hex(8), base=index == 0,
                                           attempt=1, synthetic=True))
    require(sum(t["base"] for t in trials) == 332 and len({t["run"] for t in trials}) == len(trials),
            "base coverage or run collision")
    return sorted(trials, key=lambda t: not t["base"])


def expected(t):
    case = t["id"]
    return catalog[case]["expect"] | {"proof": PROOF[case[0]].split()[int(case[-1])-1]}


def check_packet(plan, rows):
    require(len(rows) == len(plan), "incomplete packet")
    for trial, row in zip(plan, rows, strict=True):
        for key, value in (trial | expected(trial) | {"cleanup": "clean"}).items():
            require(type(row.get(key)) is type(value) and row[key] == value, f"packet mismatch {key}")


def controls(plan, rows):
    for change in (rows[1:], rows + rows[:1], [rows[1]] + rows[1:], rows[::-1],
                   *([rows[0] | delta] + rows[1:] for delta in
                     ({"claims": 99}, {"effects": 1}, {"run": "foreign"}, {"result": "skipped"},
                      {"proof": ""}, {"cleanup": "unknown"}))):
        try:
            check_packet(plan, change)
        except RuntimeError:
            continue
        raise RuntimeError("accepted corrupt packet")


def history(case, v):
    submit = ["submit:pending"]
    approved = submit + ["approve:approved"]
    claim = ["claim:claimed"]
    denied = ["claim:denied"]
    if case[0] in "IE":
        return {
            "I01": approved, "I04": approved, "I02": ["submit:reject", "approve:reject"],
            "I03": submit + ["approve:reject"], "I05": submit + ["approve:reject"],
            "I07": ["submit:hold"] * 2, "E01": submit * 2,
            "E02": submit + ["submit:reject", "lookup:pending"],
            "E06": submit + ["approve:reject"], "E07": submit + ["deny:denied", "approve:denied"],
            "E08": ["submit:hold"],
        }.get(case, ["submit:reject"])
    if case == "R02":
        return ["submit:rollback", "reopen:verified"]
    if case == "R03":
        return ["owner:blocked"]
    return approved + {
        "C01": claim * 2, "C02": claim + denied * 7, "C03": approved + claim + denied,
        "C04": denied, "C05": ["revoke:revoked" if v == "revoked" else "remove:removed"] + denied,
        "C06": ["conflict:installed"] + denied, "C07": ["claim:rollback", "reopen:verified"],
        "C08": ["claim:lost", "lookup:claimed"] + claim,
        "R01": claim + ["retry:busy"] + denied + ["lookup:claimed"],
        "R04": claim + ["retry:40001"], "R05": claim + [v.split("-")[-1] + ":denied"],
        "R08": claim + ["change:changed", "migrate:held"],
    }[case]


def canonical(value):
    return json.dumps(value, sort_keys=True, separators=(",", ":")) + "\n"


def presentation(case, oracle, request):
    display = json.loads(oracle["Presentation"])
    display["requestId"] = request
    if case in ("I04", "I05"):
        links = []
        if case == "I04":
            display["submitterId"] = "fixture:Ari"
        else:
            for source, target in (("Ari", "M"), ("M", "W")):
                links.append({"from": "fixture:"+source, "to": "fixture:"+target,
                              "issuedAt": 90, "expiresAt": 200, "audience": "thingstead-forge/approval/submit"})
        display["delegationSha256"] = sha(canonical(links).encode())
    return canonical(display)


def inspect_store(t, report, db, files, audit, oracle, pins):
    case, v = t["id"], t["variation"]
    require(db["state"] == [dict(id=1, policy=1, run_id=t["run"], tenant="T",
                                 mode=t["mode"], schema_version=1)], "foreign binding")
    absent = case in "I02 I06 I07 I08 E03 E04 E05 E08 R02 R03".split()
    pending = case in "I03 I05 E01 E02 E06".split()
    count = 0 if absent else 2 if case == "C03" else 1
    decisions = 0 if pending else count
    require(len(db["proposals"]) == count and len(db["objects"]) == count * len(pins)
            and len(db["decisions"]) == decisions, "request or decision cardinality")
    wanted = set(pins.values()) if count or (case, v) == ("R02", "db-commit") else set()
    if case == "E08":
        wanted = set(pins.values()) - {pins["Notes"]} if v == "partial" else {pins["Freeze"]}
    require(files == {h: h for h in wanted}, "unlinked or mutated bytes")
    status = "pending" if pending else "denied" if case == "E07" else "approved"
    for p in db["proposals"]:
        display = presentation(case, oracle, p["id"])
        require(p["id"] and p["presentation"] == display and p["digest"] == sha(display.encode())
                and p["status"] == status and bool(p["challenge"]) == pending, "presentation drift")
        linked = {o["name"]: o["version"] for o in db["objects"]
                  if o["proposal"] == p["id"] and o["digest"] == o["version"]}
        require(linked == pins, "object inventory")
        if decisions:
            decision, = [d for d in db["decisions"] if d["proposal"] == p["id"]]
            require(decision["digest"] == p["digest"] and decision["reviewer"] == oracle["Reviewer"]
                    and (decision["issued"], decision["expires"]) == (100, 200), "decision binding")
    require(report["digest"] in ([p["digest"] for p in db["proposals"]] or [""]), "digest mismatch")
    version = "forge.invalid/17/" + json.loads(oracle["Presentation"])["release"]["tag"]
    changes = []
    if case in ("C06", "R08"):
        changes = [dict(kind=v, target=version)]
    if (case, v) == ("C05", "removed"):
        changes = [dict(kind=v, target=oracle["Reviewer"])]
    require(db["replay_changes"] == changes, "authority change mismatch")
    revoked = case == "P05" or (case, v) == ("C05", "revoked")
    require(db["revocations"] == ([dict(decision=db["decisions"][0]["decision"], reason="withdrawn")]
                                  if revoked else []), "revocation mismatch")
    receipts = {row["operation"]: json.loads(row["result"]) for row in db["receipts"]}
    total = {"C02": 10, "C03": 6, "C07": 2, "R01": 4, "R02": 0, "R03": 0,
             "R07": 2, "P08": 4}.get(case, 3 + int(revoked))
    if case[0] in "IE":
        total = 1 if case in "I06 I08 E01 E02 E03 E04 E05 E08".split() else 3 if case == "E07" else 2
    require(len(receipts) == total, "unexpected receipt count")
    statuses = [r["status"] for r in receipts.values()]
    require(statuses.count("pending") == count and statuses.count("approved") == decisions - int(case == "E07")
            and statuses.count("revoked") == int(revoked), "receipt outcome mismatch")
    if case in ("C02", "C03"):
        require(statuses.count("denied") == total - 2 * count - 1, "race loser receipts")
    wins = [k for k, r in receipts.items() if r["status"] == "claimed"]
    claims = len(db["reservations"])
    require(all(len(db[k]) == claims for k in ("consumptions", "journal", "outbox"))
            and len(wins) == claims, "partial consumption")
    if claims:
        reservation, = db["reservations"]
        key, = wins
        require(key == audit == reservation["operation"] and reservation["version"] == version
                and reservation["receipt"] == receipts[key]["token"]
                and db["journal"] == [dict(operation=key, kind="claimed")]
                and db["outbox"] == [dict(operation=key, acked=1)], "claim linkage")
        spent, = db["consumptions"]
        require(spent["operation"] == key and any(d["decision"] == spent["decision"]
                and d["digest"] == receipts[key]["digest"] for d in db["decisions"]), "spent decision")
    else:
        require(audit == ("A" if case == "R07" else ""), "orphan audit")
    # R05 counts only the foreign request. R07 retains a spend outside restored SQL.
    if case == "R05":
        require(claims == 1 and audit == "A", "victim record lost")
    if case == "R07":
        require(not claims and audit == "A", "restore checkpoint")
    subject = 0 if case == "R05" else int(bool(audit))
    return dict(claims=subject, consumptions=subject, sqlClaims=claims, audit=audit,
                objects=len(files), decisions=decisions, receipts=len(receipts),
                statuses={k: r["status"] for k, r in receipts.items()}, changes=changes)


def inspect_trial(cid, t, oracle, pins):
    # No fixture preloads. Inspect the empty namespace before releasing the client.
    docker("exec", cid, "sh", "-ec", """
        cd /tmp
        until test -e x2/ready; do sleep .05; done
        cd x2
        test ! -e store.db && test ! -e audit && test ! -e objects
        test ! -e provider.jsonl && test ! -e result.json
    """, timeout=60)
    if t["backend"] == "shared":
        require(docker("exec", cid, "psql", "-XqAt", "-h", "/tmp/x2", "-U", "postgres", "-c",
                       "SELECT count(*) FROM pg_tables WHERE schemaname='public'") == "0", "nonempty schema")
    docker("exec", cid, "touch", "/tmp/x2/proceed")
    report, db, files, audit = snapshot(cid, t, TABLES + ("effects", "replay_changes"))
    case = t["id"]
    require(all(report[k] == t[k] for k in ("id", "mode", "backend", "run"))
            and report["variant"] == t["variation"], "foreign trial")
    require(report["epoch"] == 1 + int(case in ("C07", "C08", "J06", "R01", "R02", "R06"))
            and report["retries"] == int(case in ("R01", "R04")), "restart or retry mismatch")
    evidence = inspect_store(t, report, db, files, audit, oracle, pins)
    if case[0] in "JP" or case in ("R06", "R07"):
        remote = inspect_remote(cid, t, report, db, oracle, pins)
    else:
        require(not db["effects"] and report["trace"] == history(case, t["variation"]), "unexpected history")
        docker("exec", cid, "sh", "-ec", "cd /tmp/x2 && test -z \"$(find . -name '*.jsonl')\"")
        remote = dict(effects=0)
    logs = docker("logs", cid)
    require(not any(c in logs for c in CANARIES), "diagnostic disclosure")
    return report | evidence | remote | dict(
        baseline=dict(claims=0, effects=0), barrier=t["variation"],
        catalogProof=catalog[case]["expect"]["proof"])


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("pin")
    image = parser.parse_args().pin
    require(re.fullmatch("sha256:[0-9a-f]{64}", image), "immutable image required")
    revision = subprocess.check_output(["git", "rev-parse", "HEAD"], cwd=ROOT, text=True).strip()
    require(not subprocess.check_output(["git", "status", "--porcelain"], cwd=ROOT), "dirty checkout")
    oracle, pins = reference()
    inputs = dict(source=revision, image=image, catalog=scope["catalogSha256"], variants=VARIANT_PIN,
                  scope=SCOPE_PIN, fixture=sha((HERE/"x2-fixture.json").read_bytes()),
                  assessor=sha(b"".join((HERE/name).read_bytes() for name in
                                        ("verify.py", "verify_x2.py", "verify_x3.py", "verify_x4.py", "replay_remote.py"))))
    plan = [t | inputs for t in matrix()]

    def execute(t):
        try:
            evidence = run(image, t, oracle[t["mode"]], pins, inspect_trial)
            row = t | evidence | {"cleanup": "clean"}
            check_packet([t], [row])
            return row
        except Exception as error:
            print(json.dumps(t | {"failure": type(error).__name__, "cleanup": "unverified"}), file=sys.stderr)
            raise

    rows = []
    with ThreadPoolExecutor(max_workers=4) as pool:
        for offset in range(0, len(plan), 4):
            for row in pool.map(execute, plan[offset:offset+4]):
                rows.append(row)
                print(json.dumps(row), flush=True)
    check_packet(plan, rows)
    controls(plan, rows)
    print(f"{len(rows)} receipts, 332 base cells, 10 corrupt packets rejected", file=sys.stderr)


if __name__ == "__main__":
    signal.signal(signal.SIGTERM, lambda *_: sys.exit(1))
    main()
