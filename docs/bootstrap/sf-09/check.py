"""Validate the SF-09 design inputs offline, without launching a peer."""
import hashlib
import json
from pathlib import Path

from jsonschema import Draft202012Validator

ROOT = Path(__file__).resolve().parent


def require(condition, detail):
    if not condition:
        raise ValueError(detail)


def unique(pairs):
    result = dict(pairs)
    require(len(result) == len(pairs), "duplicate JSON key")
    return result


def read(name):
    return json.loads((ROOT / name).read_bytes(), object_pairs_hook=unique)


cases = read("cases.json")
expected = [f"{group}{n:02}" for group in "ABCDE" for n in range(1, 9)]
require([case["id"] for case in cases] == expected, "expected A01 through E08")
for case in cases:
    require(set(case) == {"id", "action", "expect"}, case["id"])
    require(all(isinstance(v, str) and v.strip() for v in case.values()), case["id"])
require(len({case["action"] for case in cases}) == 40, "duplicate action")

schema = read("frame.schema.json")
Draft202012Validator.check_schema(schema)
validator = Draft202012Validator(schema)
wire = (ROOT / "transcript.jsonl").read_bytes()
require(wire.endswith(b"\n") and b"\r" not in wire, "LF framing")
frames = []
for line in wire[:-1].split(b"\n"):
    require(len(line) <= 65536, "oversized frame")
    frame = json.loads(line.decode("utf-8"), object_pairs_hook=unique)
    validator.validate(frame)
    frames.append(frame)

sequence = [
    "initialize", "ready", "invoke", "evidence", "invoke", "evidence",
    "invoke", "cancel", "error", "cancelled", "shutdown", "stopped",
]
for frame, kind, number in zip(frames, sequence, "112233454566", strict=True):
    validator.evolve(schema=schema["$defs"][kind]).validate(frame)
    require(frame["id"] == f"r{number}", kind)
require(frames[0]["params"] == frames[1]["result"], "negotiation")
require(frames[7]["params"]["requestId"] == "r4", "cancel target")
require(frames[8]["error"]["code"] == -32800, "cancel response")
for index, number in [(2, 2), (4, 3), (6, 4)]:
    params = frames[index]["params"]
    require(params["inputRef"] == f"input-{number}", "binding")
    require(params["attempt"] == f"a{number}", "attempt")
    if number != 4:
        result = frames[index + 1]["result"]
        require(result["attempt"] == params["attempt"], "stale result")
        require(result["checksum"] == {2: "match", 3: "mismatch"}[number], "checksum")

digest = hashlib.sha256(b"git-shelf v1.0.0\n").hexdigest()
require(digest in (ROOT / "README.md").read_text(encoding="utf-8"), "fixture A")
print("SF-09 specification OK, 40 cases and 12 correlated frames")
