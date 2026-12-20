"""Replay C01–C08 on test transports and repeat A08 without launching plugins."""
import copy
from dataclasses import replace
import io
import json
import os
from pathlib import Path
import platform
import sys
from tempfile import TemporaryDirectory

from spikes.sf09a import run as packaging
from spikes.sf09b.host import (
    Descriptor, EXPECTED, GOLDEN, INPUTS, Refusal, admit, encode, verify,
)

HERE = Path(__file__).resolve().parent
GO = HERE / "gopeer"


def refused(reason, function, *args, **kwargs):
    try:
        function(*args, **kwargs)
    except Refusal as exc:
        if str(exc) == reason:
            return
        raise
    raise AssertionError("expected " + reason)


def snapshot(root):
    return {p: packaging.digest(p) for p in root.rglob("*") if p.is_file()}


def replay(bridge, requests):
    """One fresh session. Only repository-owned test code handles these bytes."""
    with TemporaryDirectory(prefix="SF09 replay ") as temp:
        work = Path(temp).resolve()
        inputs = work / "inputs"
        for ref, payload in INPUTS.items():
            view = inputs / ref
            view.mkdir(parents=True)
            (view / "archive").write_bytes(payload)
            (view / "expected.sha256").write_bytes((EXPECTED + "\n").encode())
            for file in view.iterdir():
                file.chmod(0o444)
        before = snapshot(inputs)
        if bridge is None:
            from spikes.sf09b import peer
            output = io.BytesIO()
            try:
                peer.serve(io.BytesIO(requests), output, work)
                status = "ok"
            except ValueError:
                status = "protocol"
            replies = output.getvalue()
        else:
            (work / "requests.jsonl").write_bytes(requests)
            env = {"SF09_REPLAY": str(work), "HOME": str(work), "PATH": ""}
            if packaging.WINDOWS:
                env["SystemRoot"] = os.environ["SystemRoot"]
            packaging.command(bridge, "-test.run=^TestReplay$", cwd=work, env=env, timeout=10)
            status = (work / "status.txt").read_text().strip()
            replies = (work / "replies.jsonl").read_bytes()
        packaging.check(snapshot(inputs) == before, "changed input view")
        return status, replies


def exchange(bridge, conversation):
    requests = b"".join(encode(f) for f in conversation if "method" in f)
    status, replies = replay(bridge, requests)
    packaging.check(status == "ok", "peer rejected conversation")
    return verify(conversation, replies)


def check_faults(replies):
    # Mutate actual peer replies, one fault at a time. The verifier publishes
    # results only after validating the complete expected response sequence.
    variants = []
    for index, changes in [(1, {"attempt": "stale"}), (1, {"approved": True}),
                           (1, {"installation": "confirmed"}), (2, {"checksum": "match"})]:
        frames = copy.deepcopy(replies)
        frames[index]["result"].update(changes)
        variants.append(frames)
    variants.append([replies[0], dict(replies[1], id="wrong"), *replies[2:]])
    variants.append([*replies[:2], *replies[1:]])
    for frames in variants:
        refused("protocol", verify, GOLDEN, b"".join(map(encode, frames)))


def qualify_wire(bridge, files, pin):
    observed = tuple(map(packaging.digest, files))
    refused("incompatible", admit, replace(pin, protocol="steadkit/9"), observed)
    refused("denied", admit, replace(pin, capabilities=("release.inspect", "publish")), observed)
    refused("backend-unavailable", admit, pin, observed, external=True)
    for index in range(len(files)):
        changed = list(observed)
        changed[index] = "0" * 64
        refused("denied", admit, pin, tuple(changed))
    admit(pin, observed)
    frames = exchange(bridge, GOLDEN)
    replies = [f for f in frames if "method" not in f]
    # Stop the simulated bad handshake before dispatching any invocation.
    hello = copy.deepcopy(replies[0])
    hello["result"]["protocol"] = "steadkit/9"
    refused("incompatible", verify, GOLDEN[:2], encode(hello))
    incompatible = encode(GOLDEN[0]).replace(b"steadkit/0.1", b"steadkit/9")
    status, wire = replay(bridge, incompatible)
    packaging.check(status == "ok", "version refusal")
    verify([dict(jsonrpc="2.0", id="r1", error=dict(code=-32002, message="incompatible"))], wire)
    for ref in ("input-99", "input-1"):
        request = copy.deepcopy(GOLDEN[2])
        request["params"]["inputRef"] = ref
        unavailable = dict(jsonrpc="2.0", id=request["id"],
                           error=dict(code=-32001, message="input unavailable"))
        exchange(bridge, [*GOLDEN[:2], request, unavailable, *GOLDEN[-2:]])
    check_faults(replies)
    for invalid in (b"[]\n", b'{"id":"x","id":"y"}\n', encode(GOLDEN[2]),
                    encode(GOLDEN[0])[:-1], b"\xff\n"):
        packaging.check(replay(bridge, invalid) == ("protocol", b""), "malformed request")
    return frames


def run(tmp):
    cmd = packaging.command
    revision = cmd("git", "rev-parse", "HEAD")
    packaging.check(not cmd("git", "status", "--porcelain"), "use a clean committed checkout")
    packaging.check(cmd("go", "env", "GOVERSION") == "go1.26.12", "Go toolchain")
    packaging.check(cmd("go", "env", "GOOS", "GOARCH") ==
                    cmd("go", "env", "GOHOSTOS", "GOHOSTARCH"), "cross build")
    cli = tmp / ("forge" + packaging.EXT)
    build = tmp / ("gopeer" + packaging.EXT)
    bridge = tmp / ("replay.test" + packaging.EXT)
    cmd("go", "build", "-trimpath", "-mod=readonly", "-o", cli, "./cmd/thingstead-forge")
    cmd("go", "build", "-trimpath", "-o", build, ".", cwd=GO)
    cmd("go", "test", "-c", "-o", bridge, ".", cwd=GO)
    extracted, metrics = packaging.archive(build, tmp / "Go peer")
    packaging.inspect(extracted, metrics)
    go_pin = Descriptor((metrics["sha256"],))
    python_files = (Path(sys.executable).resolve(), HERE / "peer.py")
    python_pin = Descriptor(tuple(map(packaging.digest, python_files)))
    go_frames = qualify_wire(bridge, (extracted,), go_pin)
    py_frames = qualify_wire(None, python_files, python_pin)
    packaging.check(go_frames == py_frames == GOLDEN, "C01 parity")
    extracted.unlink()
    build.unlink()
    app = tmp / "git-shelf"
    app.mkdir()
    env = {"HOME": str(tmp), "PATH": ""}
    if packaging.WINDOWS:
        env["SystemRoot"] = os.environ["SystemRoot"]
    result = json.loads(cmd(cli, "discover", "--repo", f"demo/git-shelf={app}",
                            "--format", "json", cwd=tmp, env=env, timeout=10))
    packaging.check(result["complete"] and [r["id"] for r in result["repositories"]]
                    == ["demo/git-shelf"], "A08 discovery")
    return dict(revision=revision, host=platform.platform(), go=cmd("go", "version"),
                python=platform.python_version(), pythonDigests=python_pin.digests,
                A08=metrics, transport="simulated", externalLaunches=0,
                cases=[f"C{i:02}" for i in range(1, 9)], frames=go_frames)


if __name__ == "__main__":
    with TemporaryDirectory() as tmp:
        print(json.dumps(run(Path(tmp).resolve()), indent=2))
