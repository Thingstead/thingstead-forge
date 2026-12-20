"""Offline oracle for the fixed SF-09B conversations. No plugin launcher."""
from dataclasses import dataclass
from hashlib import sha256
import io
import json
import math
import re
from pathlib import Path

from jsonschema import Draft202012Validator

SPEC = Path(__file__).resolve().parents[2] / "docs/bootstrap/sf-09"
SCHEMA = Draft202012Validator(json.loads((SPEC / "frame.schema.json").read_bytes()))
LIMIT = 65536
A = b"git-shelf v1.0.0\n"
B = b"git-shelf v1.0.1\n"
INPUTS = {"input-2": A, "input-3": B, "input-4": A}
EXPECTED = "8684cece55e6bf65f995adcf1dbfb8ce97f29fd03696ab779c116da1a2f0a4cc"


class Refusal(Exception):
    """Only a local classification may leave the test boundary."""


@dataclass(frozen=True)
class Descriptor:
    digests: tuple[str, ...]
    protocol: str = "steadkit/0.1"
    capabilities: tuple[str, ...] = ("release.inspect",)


def admit(pin, observed, *, external=False):
    if pin.protocol != "steadkit/0.1":
        raise Refusal("incompatible")
    if (pin.capabilities != ("release.inspect",) or pin.digests != observed
            or len(observed) not in (1, 2)
            or not all(re.fullmatch("[a-f0-9]{64}", value) for value in observed)):
        raise Refusal("denied")
    if external:
        raise Refusal("backend-unavailable")


def unique(pairs):
    obj = dict(pairs)
    if len(obj) != len(pairs):
        raise Refusal("protocol")
    return obj


def finite(value):
    number = float(value)
    if not math.isfinite(number):
        raise Refusal("protocol")
    return number


def decode(stream):
    line = stream.readline(LIMIT + 2)
    if len(line.removesuffix(b"\n")) > LIMIT:
        raise Refusal("limit")
    if not line.endswith(b"\n") or b"\r" in line:
        raise Refusal("protocol")
    try:
        frame = json.loads(line.decode("utf-8"), object_pairs_hook=unique,
                           parse_float=finite, parse_constant=finite)
        if isinstance(frame, dict) and isinstance(frame.get("result"), dict):
            result = frame["result"]
            if set(result) == {"protocol", "capability"} and result["protocol"] != "steadkit/0.1":
                raise Refusal("incompatible")
        if not SCHEMA.is_valid(frame):
            raise Refusal("protocol")
    except (ValueError, RecursionError):
        raise Refusal("protocol") from None
    return frame


def encode(frame):
    return json.dumps(frame, allow_nan=False, separators=(",", ":")).encode() + b"\n"


GOLDEN = [decode(io.BytesIO(line)) for line in
          (SPEC / "transcript.jsonl").read_bytes().splitlines(keepends=True)]


def verify(conversation, wire):
    """Compare in order, exposing no evidence until the last byte is checked."""
    stream = io.BytesIO(wire)
    observed = []
    attempts = {}
    for step in conversation:
        if "method" in step:
            if step["method"] == "invoke":
                attempts[step["id"]] = step["params"]
            observed.append(step)
            continue
        reply = decode(stream)
        if reply != step:
            raise Refusal("protocol")
        result = reply.get("result", {})
        if "checksum" in result:
            request = attempts.get(reply["id"])
            if not request or request["attempt"] != result["attempt"]:
                raise Refusal("protocol")
            payload = INPUTS.get(request["inputRef"])
            if payload is None:
                raise Refusal("protocol")
            actual = "match" if sha256(payload).hexdigest() == EXPECTED else "mismatch"
            if actual != result["checksum"]:
                raise Refusal("protocol")
        observed.append(reply)
    if stream.read(1):
        raise Refusal("protocol")
    return observed
