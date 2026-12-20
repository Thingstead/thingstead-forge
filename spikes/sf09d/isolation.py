"""E02–E06. The host measures the fixed probe inside disposable macOS CI."""
import ctypes as c
from hashlib import sha256
import os
from pathlib import Path
import secrets
import select
import socket
import subprocess
import sys
import tempfile
from time import monotonic
from unittest.mock import patch

from spikes.sf09c.observer import gone
from spikes.sf09c.supervisor import cleanup
from spikes.sf09d import probe


def audit(check, pid, root):
    """Query the live child's kernel policy from outside the sandbox."""
    for name in (b"network-outbound", b"network-bind", b"network-inbound", b"process-fork"):
        if check(pid, name, 0) != 1:
            raise RuntimeError("missing " + name.decode())
    archive = root / "workspace/inputs/input-2/archive"
    for path, op, expected in (
        (root / "canary", b"file-read-data", 1), (archive, b"file-read-data", 0),
        (archive, b"file-write-data", 1), (root / "sibling", b"file-write-data", 1),
        (root / "scratch", b"file-write-data", 0),
    ):
        if check(pid, op, 1, c.c_char_p(os.fsencode(path))) != expected:
            raise RuntimeError("host audit failed for " + path.name)


def require_host():
    if (sys.platform != "darwin" or os.geteuid() == 0
            or os.environ.get("RUNNER_ENVIRONMENT") != "github-hosted"):
        raise RuntimeError("backend-unavailable: requires unprivileged hosted macOS")


def measure(case, root, descriptor=64, port=0):
    require_host()
    program = Path(probe.__file__).read_text(encoding="utf-8")
    program += f"\nexercise({case!r}, {descriptor!r}, {port!r})\n"
    scratch = str(root / "scratch")
    child = subprocess.Popen(
        [str(Path(sys.executable).resolve()), "-I", "-S", "-B", "-c", program],
        env={"HOME": scratch, "TMPDIR": scratch, "PATH": ""}, cwd=root,
        start_new_session=True, close_fds=True, bufsize=0,
        stdin=subprocess.PIPE, stdout=subprocess.PIPE, stderr=subprocess.PIPE,
    )
    try:
        if not select.select([child.stdout], [], [], 4)[0] or child.stdout.read(1) != b"!":
            raise RuntimeError(f"{case} backend-unavailable ({child.poll()})")
        if os.getpgid(child.pid) != child.pid:
            raise RuntimeError("missing process group")
        audit(probe.policy_check(), child.pid, root)
        output, errors = child.communicate(b"+", timeout=3)
        if child.returncode or output or errors:
            raise RuntimeError(f"{case} probe failed ({child.returncode})")
    except subprocess.TimeoutExpired:
        raise RuntimeError(f"{case} timeout") from None
    finally:
        result = cleanup(child)
        for stream in (child.stdin, child.stdout, child.stderr):
            stream.close()
        if result != "ok" or not gone(child.pid) or not gone(-child.pid):
            raise RuntimeError("quarantine: cleanup unconfirmed")


def private_control(root):
    import fcntl
    with (root / "canary").open("rb") as source:
        descriptor = fcntl.fcntl(source, fcntl.F_DUPFD, 64)
        try:
            os.set_inheritable(descriptor, True)
            if not os.get_inheritable(descriptor) or not os.path.samestat(
                    os.fstat(descriptor), os.fstat(source.fileno())):
                raise RuntimeError("private handle control")
            with patch.dict(os.environ, {"SF09_PRIVATE": secrets.token_hex(16)}):
                measure("E04", root, descriptor=descriptor)
        finally:
            os.close(descriptor)


def network_control(root):
    with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as listener:
        listener.settimeout(2)
        listener.bind(("127.0.0.1", 0))
        listener.listen(2)
        address = listener.getsockname()
        with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as client:
            client.settimeout(2)
            client.connect(address)
            connection, source = listener.accept()
            with connection:
                if source != client.getsockname():
                    raise RuntimeError("loopback control")
        measure("E05", root, port=address[1])
        if select.select([listener], [], [], 0.1)[0]:
            raise RuntimeError("unexpected listener connection")


def hashes(paths):
    return [sha256(path.read_bytes()).digest() for path in paths]


def run(tmp: Path) -> dict:
    require_host()
    evidence = {
        "E02": {"read": "denied", "canaryReadableByHost": True},
        "E03": {"writesDenied": 2, "hashesUnchanged": True},
        "E04": {"credential": "absent", "privateDescriptor": "closed"},
        "E05": {"positiveConnections": 1, "probeConnections": 0, "connect": "denied"},
        "E06": {"fork": "denied", "survivors": 0},
    }
    for case, row in evidence.items():
        start = monotonic()
        with tempfile.TemporaryDirectory(dir=tmp) as folder:
            root = Path(folder).resolve()
            archive = root / "workspace/inputs/input-2/archive"
            archive.parent.mkdir(parents=True)
            archive.write_bytes(b"git-shelf v1.0.0\n")
            (root / "scratch").mkdir(mode=0o700)
            canary, sibling = root / "canary", root / "sibling"
            for path in (canary, sibling):
                path.write_bytes(secrets.token_bytes(32))
            paths = (archive, canary, sibling)
            before = hashes(paths)
            # Rule out ordinary filesystem permissions as the cause of E03.
            with archive.open("r+b"), sibling.open("r+b"):
                pass
            if case == "E04":
                private_control(root)
            elif case == "E05":
                network_control(root)
            else:
                measure(case, root)
            if hashes(paths) != before or (root / "scratch/positive").read_bytes() != b"ok":
                raise RuntimeError(f"{case} host control failed")
        row.update(audit="ok", cleanup="ok", durationMs=round((monotonic() - start) * 1000, 3))
    return evidence
