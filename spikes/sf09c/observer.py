"""Independent observations for one single-threaded, confined test run."""
import os
import signal
from threading import Event, Thread
from time import monotonic
from unittest.mock import patch


def require(condition, reason):
    if not condition:
        raise RuntimeError(reason)


def gone(target):
    # A negative target checks the entire process group without sending a signal.
    try:
        os.kill(target, 0)
    except ProcessLookupError:
        return True
    except OSError:
        return False  # Missing visibility cannot establish cleanup.
    return False


def observe(scenario, work, supervise):
    """Time the real launch and termination, independently of reported durations."""
    from spikes.sf09c import containment

    launch = containment.launch
    killpg = os.killpg
    stop = Event()
    seen = {}
    marker = work / "cancel.received"
    grandchild = work / "grandchild.pid"
    require(not marker.exists() and not grandchild.exists(), "stale observer markers")

    def watch():
        # Do not raise from the launch wrapper while it owns an unreaped child.
        try:
            while not stop.wait(0.005):
                if scenario == "invoke-hang" and marker.exists():
                    seen["cancel"] = monotonic()
                    return
                if scenario == "grandchild" and grandchild.exists():
                    with grandchild.open("rb") as stream:
                        value = stream.read(32).strip()
                    if not value:
                        continue
                    pid = int(value)
                    if pid > 1 and pid != seen["leader"] and os.getpgid(pid) == seen["leader"]:
                        seen["descendant"] = pid
                    return
        except (OSError, ValueError, OverflowError):
            return  # Missing positive evidence fails the case below.

    def record_launch(*args, **kwargs):
        child = launch(*args, **kwargs)
        seen["leader"] = child.pid
        seen["started"] = monotonic()
        return child

    def record_signal(group, sig):
        if sig == signal.SIGKILL and group == seen.get("leader"):
            seen.setdefault("kill", monotonic())
        return killpg(group, sig)

    observer = Thread(target=watch, daemon=True)
    if scenario in ("invoke-hang", "grandchild"):
        observer.start()
    try:
        with patch.object(containment, "launch", record_launch), patch.object(os, "killpg", record_signal):
            start = monotonic()
            report = supervise(scenario, work)
            end = monotonic()
    finally:
        stop.set()
        if observer.ident is not None:
            observer.join(timeout=1)

    leader = seen["leader"]
    require(leader > 1 and leader == report["pid"], "launch identity mismatch")
    require(gone(leader) and gone(-leader), "quarantine: process or group survives")
    require(report["cleanup"] == "ok" and report["cleanupMs"] <= 2000, "quarantine: cleanup")
    if "kill" in seen:
        require(end - seen["kill"] <= 2, "quarantine: termination exceeded cleanup budget")
    wall = end - start
    require(wall <= 32.25, "session and cleanup budget")
    require(abs(wall * 1000 - report["elapsedMs"]) <= 250, "inconsistent elapsed time")
    if scenario in ("init-hang", "invoke-hang", "grandchild"):
        expected = {"init-hang": 2, "invoke-hang": 6, "grandchild": 1}[scenario]
        require("kill" in seen, "missing termination signal")
        elapsed = seen["kill"] - seen["started"]
        require(expected <= elapsed <= expected + 0.25, "termination outside deadline window")
    if scenario == "invoke-hang":
        require("cancel" in seen and 5 <= seen["cancel"] - seen["started"] <= 5.25,
                "missing or mistimed cancellation")
        require(0.75 <= seen["kill"] - seen["cancel"] <= 1.25, "cancellation grace")
    if scenario == "grandchild":
        require("descendant" in seen, "missing live grandchild in launch group")
        require(gone(seen["descendant"]), "quarantine: descendant survives")
    return dict(report, wallMs=wall * 1000, grandchildObserved="descendant" in seen)
