"""Run the fixed X1 matrix against an independently pinned local image."""
import argparse
import hashlib
import json
import os
import re
import secrets
import signal
import subprocess
import sys
import time
from itertools import product
from pathlib import Path

COMMANDS = {"aspire": ["dotnet", "bin/Release/net10.0/Lab.dll"], "headless": ["/lab", "headless"]}
ENDPOINTS = ("127.0.0.1:18081", "127.0.0.1:18082")
TMP = {"/tmp": "rw,nosuid,nodev,noexec,size=256m,mode=1777",
       "/src/obj": "rw,nosuid,nodev,noexec,size=16m,mode=1777"}
CANARIES = ("X1_PARENT_CANARY", "X1_REQUEST_CANARY")


def require(ok, reason):
    if not ok:
        raise RuntimeError(reason)


def docker(*args, timeout=15):
    result = subprocess.run(["docker", *args], capture_output=True, timeout=timeout)
    require(result.returncode == 0, f"Docker {args[0]} failed")
    output = result.stdout + result.stderr if args[0] == "logs" else result.stdout
    return output.decode().strip()


def preflight(pin, image, launcher, command, endpoints, isolated):
    if not isolated:
        return "isolation"
    if image != pin or command != COMMANDS[launcher]:
        return "inventory"
    if endpoints != ENDPOINTS:
        return "endpoint"
    return None


def inspect_created(name, pin, command):
    info, = json.loads(docker("container", "inspect", name))
    host = info["HostConfig"]
    env = info["Config"]["Env"]
    return (not any(v.partition("=")[0].lower().endswith("_proxy") for v in env)
            and info["State"]["Status"] == "created" and info["Image"] == pin
            and info["Config"]["Cmd"] == command and not info["Config"]["Entrypoint"]
            and info["Config"]["User"] == "1654:1654" and host["NetworkMode"] == "none"
            and host["ReadonlyRootfs"] and not host["Privileged"] and not host["CapAdd"]
            and host["CapDrop"] == ["ALL"] and "no-new-privileges" in host["SecurityOpt"]
            and not host["Binds"] and not host["PortBindings"] and host["Tmpfs"] == TMP
            and not info["Mounts"] and not host["Devices"])


def cleanup(name):
    # Only remove the immutable ID returned by our own successful create.
    def present():
        return docker("ps", "-aq", "--filter", f"id={name}")

    if present():
        docker("rm", "-fv", name)
    require(not present(), "container survived cleanup")


def observe(name, case):
    target = "timeout" if case == "X1-05" else "driver"
    # Fixed commands only. Inspect the process table and files independently of launcher logs.
    result = docker("exec", name, "sh", "-ec", """
        until test -f /tmp/x1-"$1"; do sleep .1; done
        for f in /tmp/x1-*; do printf '%s=%s\n' "${f#/tmp/x1-}" "$(cat "$f")"; done
        ps -eo args | grep '^/lab probe ' | awk '{print "process=" $3}'
    """, "observe", target, timeout=120)
    if case == "X1-05":
        expected = ["schema=v0", "storage=stale", "stale=stale", "timeout=blocked", "process=storage"]
    else:
        status = {"X1-01": "ready", "X1-06": "denied", "X1-07": "clean", "X1-08": "armed"}[case]
        expected = ["schema=v1", "storage=ready", "peer=ready", "driver=" + status,
                    "process=storage", "process=peer", "process=driver"]
    require(sorted(result.splitlines()) == sorted(expected), "unexpected process or readiness evidence")
    # Only loopback is present. Check a reserved documentation address has no route.
    docker("exec", name, "bash", "-ec", """
        test "$(ls /sys/class/net)" = lo
        if (: >/dev/tcp/192.0.2.1/1) 2>/tmp/denial; then exit 1; fi
        grep -qi 'network is unreachable' /tmp/denial
        for file in /tmp/aspire-dcp*/resource-*.log; do
            test -f "$file" || continue
            if grep -aqE 'X1_(REQUEST|PARENT)_CANARY' "$file"; then exit 1; else test $? = 1; fi
        done
    """)
    if case == "X1-08":
        docker("kill", name)
    logs = docker("logs", name)
    require(not any(marker in logs for marker in CANARIES), "diagnostic disclosure")
    return sorted(expected) + ["egress-denied", "diagnostics-clean"]


def trial(pin, launcher, backend, case, variant, run):
    require(re.fullmatch("[0-9a-f]{16}", run), "invalid run")
    name = "forge-x1-" + run
    command = COMMANDS[launcher] + [case, backend]
    image = "sha256:" + "0" * 64 if variant == "image" else pin
    executable = ["/unlisted"] if variant == "executable" else command[:-2]
    endpoints = ("external.invalid",) if case == "X1-04" else ENDPOINTS
    reason = preflight(pin, image, launcher, executable, endpoints, case != "X1-02")
    expected = {"X1-02": "isolation", "X1-03": "inventory", "X1-04": "endpoint"}.get(case)
    require(reason == expected, "incorrect preflight decision")
    if reason:
        return ["blocked=" + reason, "no-create"]
    started = time.monotonic()
    cid = docker("create", "--pull=never", "--name", name, "--network", "none",
               "--read-only", "--cap-drop", "ALL", "--security-opt", "no-new-privileges",
               "--pids-limit", "256", "--memory", "1g", "--env", "X1_RUN=" + run,
               *(arg for k, v in TMP.items() for arg in ("--tmpfs", k + ":" + v)), pin, *command)
    require(re.fullmatch("[a-f0-9]{64}", cid), "unexpected container ID")
    try:
        require(inspect_created(cid, pin, command), "isolation not attested")
        docker("start", cid)
        evidence = observe(cid, case)
    finally:
        cleanup_start = time.monotonic()
        cleanup(cid)
        if case == "X1-08":
            cleanup(cid)
        require(time.monotonic() - cleanup_start <= 60, "cleanup timeout")
    require(time.monotonic() - started <= 300, "trial timeout")
    return evidence + (["interrupted", "removed-twice"] if case == "X1-08" else ["removed"])


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("pin")
    args = parser.parse_args()
    require(re.fullmatch("sha256:[0-9a-f]{64}", args.pin), "require immutable image ID")
    root = Path(__file__).resolve().parent
    revision = subprocess.check_output(["git", "rev-parse", "HEAD"], cwd=root, text=True).strip()
    require(not subprocess.check_output(["git", "status", "--porcelain", "--", "."], cwd=root),
            "commit the lab before recording a run")
    catalog = root.parents[1] / "docs/bootstrap/approval-store/integration/cases.csv"
    digest = hashlib.sha256(catalog.read_bytes()).hexdigest()
    os.environ["X1_PARENT_CANARY"] = "X1_PARENT_CANARY"
    for launcher, backend, n in product(COMMANDS, ("local", "shared"), range(1, 9)):
        case = f"X1-{n:02}"
        for variant in (["executable", "image"] if n == 3 else ["default"]):
            run = secrets.token_hex(8)
            evidence = trial(args.pin, launcher, backend, case, variant, run)
            print(json.dumps(dict(id=case, run=run, launcher=launcher, backend=backend, mode="none",
                                  variation=variant, image=args.pin, synthetic=True,
                                  source=revision, catalog=digest, attempt=1, cleanup="clean",
                                  claims=0, effects=0, consumptions=0,
                                  evidence=evidence)), flush=True)


if __name__ == "__main__":
    signal.signal(signal.SIGTERM, lambda *_: sys.exit(1))
    main()
