"""Validate the proposal catalog only. No store, credentials or remote calls."""
import json
import re
from copy import deepcopy
from pathlib import Path

HERE = Path(__file__).resolve().parent
GROUPS = "IECJRP"
IDS = [f"{group}{n:02}" for group in GROUPS for n in range(1, 9)]
# Expected totals include pre-existing effects. A rejected call adds none.
TOTALS = {
    "pending": {(0, 0)}, "approved": {(0, 0)}, "denied": {(0, 0)},
    "rollback": {(0, 0)}, "claimed": {(1, 0)}, "staged": {(1, 1), (1, 2)},
    "published": {(1, 8)}, "observed": {(1, 8)}, "warning": {(1, 8)},
    "reject": {(0, 0), (1, 0), (1, 1)},
    "hold": {(0, 0), (1, 0), (1, 1), (1, 2), (1, 8)},
}


# Guard approval and terminal outcomes against accidental weakening.
SUCCESS = {
    "approved": {"I01", "I04"},
    "pending": {"E01"},
    "claimed": {"C01", "C02", "C03", "C08", "R01", "R04", "P01"},
    "staged": {"J01", "J02", "J03", "P04"},
    "published": {"J08"},
    "warning": {"P07"},
    "observed": {"P08"},
}


def unique(pairs):
    if len(dict(pairs)) != len(pairs):
        raise ValueError("duplicate field")
    return dict(pairs)


def validate(rows, handoff):
    if [row["id"] for row in rows] != IDS:
        raise ValueError("expected six ordered groups of eight unique cases")
    if re.findall(r"^\| ([A-Z]01–[A-Z]08) \|", handoff, re.M) != [
        f"{g}01–{g}08" for g in GROUPS
    ]:
        raise ValueError("handoff coverage")
    for row in rows:
        key = row["id"]
        result = row["expect"]
        scope = {
            "I": ["personal"] * 3 + ["organization"] * 4 + ["both"],
            "R": ["local"] * 3 + ["shared"] * 3 + ["both"] * 2,
        }.get(key[0], ["both"] * 8)[int(key[1:]) - 1]
        if (set(row) != {"id", "scope", "setup", "action", "expect"}
                or row["scope"] != scope
                or set(result) != {"result", "claims", "effects", "proof"}
                or not all(isinstance(text, str) and text.strip()
                           for text in (row["setup"], row["action"], result["proof"]))):
            raise ValueError(f"{key} invalid fixture shape")
        for outcome, allowed in SUCCESS.items():
            if (result["result"] == outcome) != (key in allowed):
                raise ValueError(f"{key} inconsistent outcome")
        counts = result["claims"], result["effects"]
        if (any(type(n) is not int for n in counts)
                or counts not in TOTALS.get(result["result"], set())
                or (key[0] in "IE" and counts != (0, 0))
                or (key[0] == "C" and counts[1])):
            raise ValueError(f"{key} inconsistent receipt")


cases = json.loads((HERE / "cases.json").read_text(encoding="utf-8"), object_pairs_hook=unique)
handoffs = (HERE / "handoff.md").read_text(encoding="utf-8")
validate(cases, handoffs)


def reject(rows, text=handoffs):
    try:
        validate(rows, text)
    except ValueError:
        return
    raise AssertionError("invalid catalog accepted")


reject(cases[:-1])
reject([cases[1], *cases[1:]])
reject(cases, handoffs.replace("P01–P08", "P01–P07"))
for case_id, field, value in [
    ("I01", "effects", 1), ("E01", "proof", " "), ("C07", "claims", 1),
    ("C01", "claims", True), ("J08", "effects", 7), ("R01", "result", "unknown"),
    ("P08", "credential", "forbidden"), ("I05", "result", "approved"),
    ("P07", "result", "observed"),
]:
    damaged = deepcopy(cases)
    damaged[IDS.index(case_id)]["expect"][field] = value
    reject(damaged)
print("Approval store specification validated: 48 fixtures, six handoffs, twelve negative checks")
