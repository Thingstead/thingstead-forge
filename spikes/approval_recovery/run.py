"""Explicitly invoked synthetic recovery qualification. No live approval import."""
import argparse
import json
from pathlib import Path

from .fixtures import CASES, traces
from .probes import Probe, history
from .storage import Database, require


def exercise(probe, case, variation):
    if case == "R03":
        host = "host2" if variation == "second" else "host1"
        local = variation != "network"
        owners = probe.db.query("SELECT owner FROM binding WHERE scope='T'")
        if not local or owners != [host]:
            probe.log("writer-refused-" + variation)
            return "hold"
        raise RuntimeError("unsupported topology accepted")
    if case == "R02":
        return probe.enroll(variation)
    require(probe.enroll() == "approved", "fixture enrollment failed")
    if case == "R01":
        return probe.contend()
    if case == "R04":
        return probe.serialization()
    if case == "R07":
        probe.checkpoint()
    require(probe.claim() == "claimed", "missing prerequisite claim")
    if case == "R05":
        return probe.foreign(variation)
    if case == "R08":
        return probe.migrate(variation)
    probe.record()
    if case == "R06":
        return probe.failover()
    require(case == "R07", "unknown trial")
    return probe.restore()


def trial(root, backend, case, mode, variation, trace, inspect=None):
    folder = root / f"{case}-{mode}-{variation}"
    folder.mkdir(mode=0o700)
    (folder / "trace.json").write_text(json.dumps(trace, sort_keys=True))
    with Database(backend, folder).disposable() as db:
        probe = Probe(db, trace)
        result = exercise(probe, case, variation)
        # All earlier clients have exited. Inspect from another process.
        rows = db.rows()
        (folder / "rows.json").write_text(json.dumps(rows, sort_keys=True))
        events = history(folder, "remote.jsonl")
        audit = history(folder, "audit.jsonl")
        require([e["effect"] for e in events] == trace["Effects"], "effect order or count")
        require(all(e["operation"] == probe.op for e in events + audit), "identity drift")
        for row in rows["objects"]:
            _, version, _, _ = row.split("|")
            require((folder / ("object-" + version)).read_bytes() == probe.payload, "object loss")
        if case == "R02":
            require(not any(rows.values()), "disk failure leaked eligible state")
        if case == "R06":
            require(len(rows["journal"]) == 1 and rows["operations"][0].endswith("|1"),
                    "writer or intent changed")
        if case == "R07":
            require(rows["fences"] == ["T|unreconciled"] and rows["decisions"] and
                    not rows["versions"] and not rows["spent"], "bad restore")
        if case == "R08":
            require(db.query("SELECT owner,policy FROM binding") == ["host1|policy1"], "binding moved")
        scope = "X" if case == "R05" else "T"
        claims = {x.split("|")[4] for x in rows["versions"] if x.split("|")[3] == scope}
        spent = {x.split("|")[1] for x in rows["spent"] if x.startswith(scope + "|")}
        operations = {x.split("|")[2] for x in rows["operations"] if x.startswith(scope + "|")}
        require(claims == spent == operations, "partial transaction")
        if case == "R07":
            external = {x["decision"] for x in audit if x["event"] == "claimed"}
            require(external == {probe.decision}, "missing independent history")
            claims.update(external)
            spent.update(external)
        summary = dict(id=case, mode=mode, backend=backend, variation=variation, attempt=1,
                       result=result, claims=len(claims), effects=len(events),
                       consumptions=len(spent), synthetic=True)
        for key in ("result", "claims", "effects"):
            require(summary[key] == CASES[case]["expect"][key], f"{case} mismatch in {key}")
        if inspect:
            inspect(db, summary)
    (folder / "receipt.json").write_text(json.dumps(summary, sort_keys=True))
    return summary


def run(backend, output, inspect=None):
    require(backend in ("local", "shared"), "invalid backend")
    output.mkdir(mode=0o700)
    for case, mode, variation, trace in traces(backend):
        yield trial(output, backend, case, mode, variation, trace, inspect)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("backend", choices=("local", "shared"))
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    for receipt in run(args.backend, args.output):
        print(json.dumps(receipt, sort_keys=True), flush=True)
