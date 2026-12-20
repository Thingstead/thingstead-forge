"""Offline specification checks. These do not execute release or native cases."""
import json
import re
from copy import deepcopy
from pathlib import Path

from jsonschema import Draft202012Validator, ValidationError

HERE = Path(__file__).resolve().parent


def unique(pairs):
    result = {}
    for key, value in pairs:
        if key in result:
            raise ValueError(f"duplicate JSON key {key}")
        result[key] = value
    return result


def invalid(value):
    raise ValueError(f"invalid JSON number {value}")


def parse(text):
    return json.loads(text, object_pairs_hook=unique, parse_constant=invalid)


def read(path):
    return parse(path.read_text(encoding="utf-8"))


def reject(check, value):
    try:
        check(value)
    except (ValueError, ValidationError):
        return
    raise AssertionError("accepted a negative specification example")


schema = read(HERE / "release-manifest.schema.json")
Draft202012Validator.check_schema(schema)
validator = Draft202012Validator(schema)


def manifest(doc):
    validator.validate(doc)
    for item in doc["artifacts"]:
        suffix = item["kind"]
        if suffix == "binary":
            suffix = f"{item['os']}_{item['architecture']}"
        if item["filename"] != f"thingstead-forge_{doc['version']}_{suffix}.tar.gz":
            raise ValueError("inconsistent filename")


reject(parse, '{"version":"a","version":"b"}')
reject(parse, '{"bytes":NaN}')
linux = read(HERE / "examples/linux.json")
both = read(HERE / "examples/linux-macos.json")
manifest(linux)
manifest(both)
if both["artifacts"][0]["os"] != "linux" or len(both["artifacts"]) != 4:
    raise ValueError("expected both targets")
if len(linux["artifacts"]) != 3 or linux["artifacts"][0]["os"] != "linux":
    raise ValueError("expected Linux alone")
items = both["artifacts"]
manifest(dict(both, artifacts=items[1:]))
for change in [
    {"approval": True}, {"version": "0.1.0-alpha.2"}, {"version": "0.1.0-alpha.0"},
    {"schemaVersion": "v2"}, {"artifacts": items[2:]}, {"artifacts": items[:-1]},
    {"artifacts": [items[1], items[0], *items[2:]]},
    {"artifacts": [items[0], items[0], *items[2:]]},
]:
    reject(manifest, dict(both, **change))
for key, value in [
    ("os", "windows"), ("filename", "../archive"), ("bytes", 0),
    ("sha256", "x" * 64), ("qualificationSha256", ""), ("approved", True),
]:
    bad = deepcopy(both)
    bad["artifacts"][0][key] = value
    reject(manifest, bad)


def check_cases(rows, assignments):
    if [row["id"] for row in rows] != list(assignments):
        raise ValueError("incorrect case IDs or order")
    for row in rows:
        if set(row) != {"id", "handoff", "action", "expect"} or any(
            not isinstance(value, str) or not value.strip() for value in row.values()
        ):
            raise ValueError("invalid case fields")
        if row["handoff"] != assignments[row["id"]]:
            raise ValueError(f"wrong handoff for {row['id']}")


for folder, groups in [
    (HERE, {
        "R": "A" * 8, "P": "A" * 8, "S": "AAAABBBB",
        "V": "B" * 8, "G": "C" * 8, "O": "D" * 8,
    }),
    (HERE.parent / "sf-17", {"M": "AAAABBBBCCCCCCCC"}),
]:
    assignments = {
        f"{group}{index:02}": folder.name.upper() + phase
        for group, phases in groups.items()
        for index, phase in enumerate(phases, 1)
    }
    rows = read(folder / "cases.json")
    check_cases(rows, assignments)
    for bad in [
        rows[1:], rows[::-1], [rows[0], *rows[:-1]],
        [dict(rows[0], handoff="wrong"), *rows[1:]],
    ]:
        reject(lambda data: check_cases(data, assignments), bad)
    sections = (folder / "handoff.md").read_text(encoding="utf-8").split("\n## ")[1:]
    if [s.split()[0] for s in sections] != list(dict.fromkeys(assignments.values())):
        raise ValueError("invalid handoff sequence")
    for section in sections:
        if re.findall(r"^- \*\*(\w+)\*\*", section, re.M) != [
            "Specify", "Translate", "Execute", "Assess", "Deliver"
        ]:
            raise ValueError("incomplete STEAD handoff")

print("Validated two manifest examples, negative controls, 48 + 16 case definitions and seven handoffs.")
