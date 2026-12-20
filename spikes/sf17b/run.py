"""Fixed SF-17B controls only. The hosted observer cannot authorize a CLI launch."""
from contextlib import contextmanager, nullcontext
from datetime import datetime
import json
import os
from pathlib import Path
import re
import secrets
import select
import socket
import subprocess
import sys
from tempfile import TemporaryDirectory
import time

from spikes.sf17a import run as preflight
from spikes.sf09a.run import check, command, digest
from spikes.sf09c.observer import gone
from spikes.sf09c.supervisor import cleanup
from spikes.sf09d.probe import policy_check

CONTROL = Path(__file__).with_name("control.c")
LOCAL = "127.0.0.1"
LIMIT = 65536


def predicate(name):
    check(re.fullmatch(r"s17[0-9a-f]{10}", name), "invalid control name")
    return (f'process == "kernel" AND eventMessage BEGINSWITH "Sandbox: {name}(" '
            'AND eventMessage CONTAINS "deny("')


def correlate(session, lines):
    """Keep only the four exact, independently timestamped denial categories."""
    prefix = re.escape(f"Sandbox: {session['name']}({session['pid']})")
    expected = {
        f"network-outbound {LOCAL}:{session['tcp']}": "tcp",
        f"network-outbound {LOCAL}:{session['udp']}": "udp",
        "file-read-data " + session["private"]: "private",
        "file-write-data " + session["fixture"]: "fixture",
    }
    events = {}
    for line in lines:
        try:
            item = json.loads(line)
            if Path(item["processImagePath"]).name not in ("kernel", "kernel_task"):
                continue
            match = re.fullmatch(prefix + r" deny\([0-9]+\) (.+)", item["eventMessage"])
            stamp = datetime.fromisoformat(item["timestamp"])
            if not match or not stamp.tzinfo or match[1] not in expected:
                continue
            if session["released"] <= stamp.timestamp() <= session["reaped"]:
                events.setdefault(expected[match[1]], []).append(stamp.timestamp())
        except (ValueError, TypeError, KeyError, OverflowError, OSError):
            continue
    return events


def covered(session, health, events):
    """A control validity check, never a release or runtime eligibility decision."""
    return (all(type(session.get(key)) is int and session[key] > 1 for key in ("pid", "parent"))
            and session["parent"] != session["pid"]
            and health.get("policyBeforeLaunch") is True
            and health.get("ready") is True
            and health.get("before") is True and health.get("after") is True
            and type(health.get("dropped")) is int and health["dropped"] == 0
            and health["started"] <= session["launched"] <= session["released"]
            <= session["reaped"] <= health["stopped"]
            and set(events) == {"tcp", "udp", "private", "fixture"}
            and all(len(times) == 1 and session["released"] <= times[0] <= session["reaped"]
                    for times in events.values()))


def fault_controls():
    # Inject evidence faults into a synthetic complete transcript. Never launch
    # a live process before policy installation to exercise the delayed case.
    session = dict(pid=42, parent=27, launched=2, released=3, reaped=5)
    health = dict(started=1, stopped=6, ready=True, before=True, after=True, policyBeforeLaunch=True, dropped=0)
    events = {name: [4] for name in ("tcp", "udp", "private", "fixture")}
    return (covered(session, health, events)
            and not covered(session, dict(health, policyBeforeLaunch=False), events)
            and not covered(session, dict(health, dropped=1), events)
            and not covered(dict(session, pid=None), health, events)
            and not covered(session, health, {}))


def reap(child):
    result = cleanup(child)
    for stream in (child.stdin, child.stdout, child.stderr):
        if stream:
            stream.close()
    check(result == "ok" and gone(child.pid) and gone(-child.pid),
          "quarantine required, uncertain cleanup")


@contextmanager
def monitor(name):
    # Use a server-side, single-use name filter. Discard stderr and never emit
    # raw host messages. Lack of access remains a capability gap.
    try:
        proc = subprocess.Popen(
            ["/usr/bin/log", "stream", "--style", "ndjson", "--predicate", predicate(name)],
            stdin=subprocess.DEVNULL, stdout=subprocess.PIPE, stderr=subprocess.DEVNULL,
            env={"PATH": ""}, bufsize=0, close_fds=True, start_new_session=True)
    except OSError:
        yield None
        return
    try:
        yield proc
    finally:
        reap(proc)


def warmup(proc):
    # The log utility has no trustworthy subscription-ready acknowledgement.
    # Give it a bounded startup interval and distinguish early termination.
    if proc is None:
        return "unavailable"
    try:
        proc.wait(timeout=1)
        return "exited"
    except subprocess.TimeoutExpired:
        return "running, readiness unknown"


def capture(observer):
    if observer is None:
        return []
    # A bounded drain is diagnostic only. The stream has no trusted end marker.
    data = bytearray()
    deadline = time.monotonic() + 2
    while len(data) < LIMIT and time.monotonic() < deadline:
        if not select.select([observer.stdout], [], [], max(0, deadline - time.monotonic()))[0]:
            break
        chunk = observer.stdout.read(min(4096, LIMIT - len(data)))
        if not chunk:
            break
        data.extend(chunk)
    return data.splitlines() if len(data) < LIMIT else []


def sibling(root, binary, env, ports, confined):
    inputs, scratch, private = root / "workspace", root / "scratch/result", root / "private"
    args = [binary, "confined" if confined else "allowed", *map(str, ports), scratch, private]
    if confined:
        args = ["/usr/bin/sandbox-exec", "-D", f"ENTRY={binary}", "-D", f"INPUTS={inputs}",
                "-D", "SCRATCH=" + env["TMPDIR"], "-D", "HOME=" + env["HOME"],
                "-f", preflight.PROFILE, *args]
    launched = time.time()
    child = subprocess.Popen(args, env=env, cwd=inputs, start_new_session=True, close_fds=True,
                             stdin=subprocess.PIPE, stdout=subprocess.PIPE,
                             stderr=subprocess.PIPE, bufsize=0)
    try:
        check(select.select([child.stdout], [], [], 8)[0] and child.stdout.read(1) == b"!",
              "control startup unavailable")
        check(os.getpgid(child.pid) == child.pid, "missing process group")
        if confined:
            preflight.audit(policy_check(), child.pid, inputs, [private])
        released = time.time()
        output, errors = child.communicate(b"+", timeout=10)
        resolutions = {b"L": "loopback", b"D": "permission denied", b"U": "unavailable"}
        check((output in resolutions if confined else output == b"")
              and not errors and child.returncode == 0,
              f"control failure ({child.returncode})")
    finally:
        reap(child)
    return dict(name=binary.name, pid=child.pid, parent=os.getpid(), tcp=ports[0], udp=ports[1],
                launched=launched, released=released, reaped=time.time(),
                resolver=resolutions.get(output), private=str(private), fixture=str(inputs / "fixture"))


def trial(root, binary, tcp, udp, *, enabled):
    env = preflight.prepare(root)
    fixture, scratch, private = root / "workspace/fixture", root / "scratch/result", root / "private"
    private.write_bytes(secrets.token_bytes(32))
    before = digest(fixture), digest(private)
    ports = tcp.getsockname()[1], udp.getsockname()[1]
    if enabled:
        allowed = sibling(root, binary, env, ports, False)
        conn, address = tcp.accept()
        with conn:
            check(address[0] == LOCAL, "unexpected TCP peer")
        data, address = udp.recvfrom(2)
        check(address[0] == LOCAL and data == b"U", "unexpected UDP peer")
        check(not select.select([tcp, udp], [], [], 0)[0], "extra positive control")
    with monitor(binary.name) if enabled else nullcontext() as observer:
        startup = warmup(observer) if enabled else "disabled"
        health = dict(startup=startup, ready=None, started=time.time(),
                      before=observer is not None and observer.poll() is None,
                      dropped=None, policyBeforeLaunch=True)
        session = sibling(root, binary, env, ports, True)
        check(not select.select([tcp, udp], [], [], 0.25)[0], "confined traffic escaped")
        check(before == (digest(fixture), digest(private)) and scratch.read_bytes() == b"B",
              "fixture drift or missing scratch control")
        events = correlate(session, capture(observer))
        health.update(stopped=time.time(), after=observer is not None and observer.poll() is None)
    check(not covered(session, health, events), "unproven observer coverage")
    result = dict(process={k: session[k] for k in ("pid", "parent", "launched", "released", "reaped")},
                  resolver=session["resolver"], observer=health, denials=events, controlExit=0, escaped=0,
                  fixtureUnchanged=True, scratchVerified=True, cleanup="ok")
    if enabled:
        result["allowed"] = dict(pid=allowed["pid"], parent=allowed["parent"], tcp=1, udp=1,
                                 launched=allowed["launched"], reaped=allowed["reaped"])
    return result


@contextmanager
def datagrams(tcp_port):
    for _ in range(8):
        with socket.socket(type=socket.SOCK_DGRAM) as udp:
            udp.settimeout(3)
            udp.bind((LOCAL, 0))
            if udp.getsockname()[1] != tcp_port:
                yield udp
                return
    raise RuntimeError("ambiguous ephemeral ports")


def run(revision, image, version):
    baseline = preflight.run(revision, image, version)
    check(all(baseline[f"M0{i}"] == "pass" for i in range(1, 5)) and
          baseline["cleanup"] == "ok" and baseline["forgeLaunches"] == 0, "preflight unavailable")
    check(fault_controls(), "observation faults accepted")
    with TemporaryDirectory(prefix="SF17 observation ") as temp:
        root = Path(temp).resolve()
        binary = root / ("s17" + secrets.token_hex(5))
        command("/usr/bin/clang", "-arch", "arm64", "-Wall", "-Wextra", "-Werror",
                CONTROL, "-o", binary)
        binary.chmod(0o500)
        pins = dict(control=digest(binary), source=digest(CONTROL), policy=baseline["pins"]["policy"])
        with socket.socket() as tcp:
            tcp.settimeout(3)
            tcp.bind((LOCAL, 0))
            with datagrams(tcp.getsockname()[1]) as udp:
                tcp.listen(1)
                results = []
                for enabled in (True, False):
                    folder = root / ("observed" if enabled else "silent")
                    folder.mkdir(mode=0o700)
                    check(digest(binary) == pins["control"] and digest(preflight.PROFILE) == pins["policy"],
                          "control or policy changed")
                    results.append(trial(folder, binary, tcp, udp, enabled=enabled))
                check(not select.select([tcp, udp], [], [], 0)[0], "late listener traffic")
        check(tcp.fileno() == udp.fileno() == -1, "listener cleanup")
    check(not root.exists() and preflight.identity(revision) == baseline["tree"], "cleanup or drift")
    return dict(revision=revision, tree=baseline["tree"], image=image, imageVersion=version,
                pins=pins, observed=results[0], silent=results[1], forgeLaunches=0, cleanup="ok",
                M05="pending", M06="pass", M07="pending", M08="pass (synthetic faults)",
                qualification="pending", admission=False,
                gaps=["observer readiness", "event loss accounting", "resolver visibility",
                      "complete process-lifetime coverage"])


if __name__ == "__main__":
    try:
        print(json.dumps(run(*sys.argv[1:]), sort_keys=True))
    except RuntimeError as error:
        sys.exit(f"SF-17B stopped, no admission. {error}")
    except (OSError, subprocess.SubprocessError):
        sys.exit("SF-17B unavailable, no admission")
