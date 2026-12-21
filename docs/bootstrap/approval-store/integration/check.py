"""Check the integration plan offline. Never launch services or certify a run."""
import csv
import hashlib
import json
from pathlib import Path

HERE = Path(__file__).resolve().parent
EXPECTED = {
    1: "ready blocked blocked blocked blocked denied clean clean",
    2: "pending pending denied claimed claimed denied blocked denied",
    3: "denied denied staged staged hold blocked warning observed",
    5: "rollback claimed hold staged hold claimed hold claimed",
}
SPECIAL = {"X2-07": "local", "X2-08": "shared", "X5-06": "local",
           "X5-07": "shared", "X5-08": "shared"}


def unique(pairs):
    if len(dict(pairs)) != len(pairs):
        raise ValueError("duplicate replay key")
    return dict(pairs)


def validate(rows, replay, text):
    expected = [(f"X{gate}-{i:02}", result) for gate, results in EXPECTED.items()
                for i, result in enumerate(results.split(), 1)]
    if rows[0] != ["id", "backend", "setup", "action", "expected", "proof"]:
        raise ValueError("invalid integration columns")
    for row, (key, result) in zip(rows[1:], expected, strict=True):
        if (len(row) != 6 or not all(value.strip() for value in row)
                or row[0] != key or row[1] != SPECIAL.get(key, "both") or row[4] != result):
            raise ValueError(f"invalid integration case {key}")
    raw = (HERE.parent / "cases.json").read_text(encoding="utf-8").encode("utf-8")
    plan = {"level": "L1", "catalogSha256": hashlib.sha256(raw).hexdigest()}
    for case in json.loads(raw, object_pairs_hook=unique):
        plan.setdefault(case["scope"], []).append(case["id"])
    sizes = {"both": 4, "personal": 2, "organization": 2, "local": 2, "shared": 2}
    if replay != plan or sum(len(plan[k]) * v for k, v in sizes.items()) != 166:
        raise ValueError("X4 catalog or coverage drift")
    gates = [line.split("|")[1].strip() for line in text.splitlines() if line.startswith("| X")]
    if gates != ["X1", "X2", "X3", "X4", "X5"]:
        raise ValueError("missing or unordered STEAD handoff")


with (HERE / "cases.csv").open(encoding="utf-8", newline="") as stream:
    rows = list(csv.reader(stream, strict=True))
plan = json.loads((HERE / "replay.json").read_text(encoding="utf-8"), object_pairs_hook=unique)
text = (HERE / "handoff.md").read_text(encoding="utf-8")
validate(rows, plan, text)

for mutation in [
    (rows[:-1], plan, text),
    ([rows[0], rows[2], *rows[2:]], plan, text),
    (rows, dict(plan, level="live"), text),
    (rows, dict(plan, both=plan["both"][:-1]), text),
    (rows, dict(plan, catalogSha256="0" * 64), text),
    (rows, plan, text.replace("| X4 |", "| X5 |")),
    *[(rows[:-1] + [rows[-1][:i] + [value] + rows[-1][i+1:]], plan, text)
      for i, value in [(1, "local"), (4, "ready"), (5, "")]],
]:
    try:
        validate(*mutation)
    except ValueError:
        continue
    raise AssertionError("invalid integration plan accepted")
print("SF-08D plan validated: 32 new cases, 48 replay cases, 166 replay cells, five handoffs")
