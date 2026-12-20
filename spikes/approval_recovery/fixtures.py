"""Link the reviewed Go fixture model to the disposable storage probes."""
import base64
import json
from pathlib import Path
import subprocess

from tools.sf08 import rehearsal
from .storage import require

HERE = Path(__file__).resolve().parent
CATALOG = HERE.parents[1] / "docs/bootstrap/approval-store/cases.json"
CASES = {c["id"]: c for c in json.loads(CATALOG.read_bytes()) if c["id"].startswith("R")}
VARIANTS = {
    "R01": ["race"], "R02": ["sync", "commit"], "R03": ["network", "second"],
    "R04": ["serialization"],
    "R05": [f"{ref}-{action}" for ref in ("object", "operation") for action in ("read", "claim", "append")],
    "R06": ["failover"], "R07": ["stale"], "R08": ["owner", "policy"],
}


def fixture():
    c = rehearsal.fixture()
    inv = rehearsal.inspect(c)[0]
    files = dict(c.files)
    extra = dict(Freeze=c.freeze, Notes=c.notes, Observation=c.evidence)

    def encode(value):
        return base64.b64encode(value).decode("ascii")

    def pin(value):
        return dict(Bytes=len(value), SHA256=rehearsal.sha(value))

    evidence = dict(Files={k: encode(v) for k, v in files.items()}, Readback=True,
                    **{k: encode(v) for k, v in extra.items()})
    pins = dict(RepositoryName=inv.repository, Commit=inv.revision, Tag=inv.tag,
                Targets=inv.targets, Files={k: pin(v) for k, v in files.items()},
                Accepted=True, Cleanup=True, GatesPassed=True, ExpiresAt=200,
                **{k: pin(v) for k, v in extra.items()})
    return dict(Evidence=evidence, Verification=pins)


def traces(backend):
    batch = [(case, mode, variation) for case, spec in CASES.items()
             if spec["scope"] in (backend, "both")
             for mode in ("individual", "organization") for variation in VARIANTS[case]]
    data = fixture()
    requests = [dict(Mode=mode, Count={"R06": 1, "R07": 8}.get(case, 0), **data)
                for case, mode, _ in batch]
    command = ["go", "run", str(HERE / "testdata/oracle.go")]
    output = subprocess.run(command, input=json.dumps(requests), stdout=subprocess.PIPE,
                            check=True, timeout=90, text=True)
    for (case, mode, variation), row in zip(batch, output.stdout.splitlines(), strict=True):
        trace = json.loads(row)
        require(trace["Reviewer"] == ("Ari" if mode == "individual" else "Bo"), "wrong reviewer")
        require(rehearsal.sha(trace["Presentation"].encode()) == trace["Digest"], "tuple drift")
        yield case, mode, variation, trace
