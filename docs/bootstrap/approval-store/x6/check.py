"""Validate the proposed X6 catalog offline without granting or exercising access."""
import csv
from pathlib import Path

HERE = Path(__file__).resolve().parent
# Pin the required execution boundary as well as the oracle for each case.
PLAN = {
    "A": "inspect/ready model/blocked model/blocked model/blocked probe/denied "
         "probe/created probe/denied model/blocked",
    "B": "service/claimed service/denied service/denied service/denied service/denied "
         "service/denied service/claimed service/hold",
    "C": "private/published private/staged private/staged model/hold model/hold "
         "model/hold private/tagged private/published service/hold model/hold",
    "D": "private/observed model/blocked model/warning offline/verified offline/verified "
         "service/hold model/warning inspect/clean",
}
COLUMNS = ["id", "channel", "setup", "action", "expected", "proof"]


def validate(rows, handoff):
    if not rows or rows[0] != COLUMNS:
        raise ValueError("X6 catalog header changed")
    sections = handoff.split("\n## X6")[1:]
    index = 1
    for (gate, plan), section in zip(PLAN.items(), sections, strict=True):
        cases = plan.split()
        span = f"X6{gate}-01–X6{gate}-{len(cases):02}"
        if not section.startswith(gate + " · ") or span not in section:
            raise ValueError(f"missing X6{gate} handoff or range")
        for stage in ("Specify", "Translate", "Execute", "Assess", "Deliver"):
            if section.count(f"- **{stage}** — ") != 1:
                raise ValueError(f"invalid X6{gate} {stage} stage")
        for number, pair in enumerate(cases, 1):
            key = f"X6{gate}-{number:02}"
            row = rows[index] if index < len(rows) else []
            if (len(row) != len(COLUMNS) or row[0] != key
                    or any(not value.strip() for value in row)
                    or (row[1], row[4]) != tuple(pair.split("/"))):
                raise ValueError(f"invalid {key} fixture")
            index += 1
    if index != len(rows):
        raise ValueError("unexpected X6 fixtures")


with (HERE / "cases.csv").open(encoding="utf-8", newline="") as stream:
    rows = list(csv.reader(stream, strict=True))
handoff = (HERE / "handoff.md").read_text(encoding="utf-8")
validate(rows, handoff)

controls = [
    (rows[:-1], handoff),
    (rows + [rows[-1]], handoff),
    ([rows[0], rows[2], *rows[2:]], handoff),
    (rows, handoff.replace("X6C-10", "X6C-08")),
    (rows, handoff.replace("**Assess**", "**Execute**", 1)),
]
for column, value in [(1, "model"), (4, "denied"), (5, "")]:
    changed = rows[1].copy()
    changed[column] = value
    controls.append(([rows[0], changed, *rows[2:]], handoff))
for mutation in controls:
    try:
        validate(*mutation)
    except ValueError:
        continue
    raise AssertionError("invalid private rehearsal plan accepted")
print(f"X6 specification validated: {len(rows)-1} fixtures, four handoffs, "
      f"{len(controls)} negative checks")
