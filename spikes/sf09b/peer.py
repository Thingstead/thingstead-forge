"""SteadKit 0.1 peer for trusted, staged SF-09 test inputs only."""
import hashlib
import json
from pathlib import Path
import re
import stat
import sys

CAPABILITY = "release.inspect"
VERSION = "steadkit/0.1"


def require(ok):
    if not ok:
        raise ValueError("protocol")


def unique(pairs):
    fields = dict(pairs)
    require(len(fields) == len(pairs))
    return fields


def identifier(value):
    require(isinstance(value, str) and re.fullmatch("[a-z][a-z0-9-]{0,31}", value))
    return value


def inspect(root, ref):
    # Only prebound fixture IDs can reach this function.
    directory = root / "inputs" / ref
    if not all(stat.S_ISDIR(p.lstat().st_mode) for p in (directory.parent, directory)):
        return None
    if not all(stat.S_ISREG((directory / name).lstat().st_mode) for name in ("archive", "expected.sha256")):
        return None
    with (directory / "archive").open("rb") as stream:
        payload = stream.read(65537)
    with (directory / "expected.sha256").open("rb") as stream:
        expected = stream.read(66)
    if len(payload) > 65536 or not re.fullmatch(rb"[0-9a-f]{64}\n", expected):
        return None
    actual = hashlib.sha256(payload).hexdigest().encode("ascii") + b"\n"
    return "match" if actual == expected else "mismatch"


def serve(inp, out, root):
    def reply(rid, **data):
        frame = {"jsonrpc": "2.0", "id": rid, **data}
        out.write(json.dumps(frame, separators=(",", ":")).encode("ascii") + b"\n")
        out.flush()

    ids, attempts = set(), set()
    initialized = False
    pending = None
    while True:
        line = inp.readline(65538)
        require(len(line) <= 65537 and line.endswith(b"\n") and b"\r" not in line)
        try:
            frame = json.loads(line.decode("utf-8"), object_pairs_hook=unique)
        except RecursionError:
            raise ValueError("protocol") from None
        require(isinstance(frame, dict) and frame.keys() == {"jsonrpc", "id", "method", "params"})
        require(frame["jsonrpc"] == "2.0" and isinstance(frame["params"], dict))
        rid = identifier(frame["id"])
        require(rid not in ids)
        ids.add(rid)
        method, params = frame["method"], frame["params"]
        require(initialized or method == "initialize")
        require(pending is None or method == "cancel")
        if method == "initialize":
            require(not initialized and params.keys() == {"protocol", "capability"})
            require(params["capability"] == CAPABILITY)
            version = params["protocol"]
            require(isinstance(version, str) and re.fullmatch(r"steadkit/[0-9]+(?:\.[0-9]+)?", version))
            if version != VERSION:
                reply(rid, error={"code": -32002, "message": "incompatible"})
                return
            initialized = True
            reply(rid, result=params)
        elif method == "invoke":
            require(params.keys() == {"capability", "attempt", "inputRef"})
            require(params["capability"] == CAPABILITY)
            attempt = identifier(params["attempt"])
            ref = identifier(params["inputRef"])
            require(attempt not in attempts)
            attempts.add(attempt)
            if ref == "input-4":
                pending = rid
                continue
            try:
                checksum = inspect(root, ref) if ref in ("input-2", "input-3") else None
            except OSError:
                checksum = None
            if checksum is None:
                reply(rid, error={"code": -32001, "message": "input unavailable"})
            else:
                reply(rid, result={"attempt": attempt, "checksum": checksum,
                                   "installation": "unknown", "publication": "unknown"})
        elif method == "cancel":
            require(pending is not None and params == {"requestId": pending})
            reply(pending, error={"code": -32800, "message": "cancelled"})
            pending = None
            reply(rid, result={"cancelled": True})
        elif method == "shutdown":
            require(not params)
            reply(rid, result={"stopped": True})
            return
        else:
            raise ValueError("protocol")


if __name__ == "__main__":
    try:
        serve(sys.stdin.buffer, sys.stdout.buffer, Path("."))
    except (OSError, ValueError):
        sys.exit(1)
