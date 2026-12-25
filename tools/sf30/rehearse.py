"""Local implementer calibration. Never accepts a candidate log as a trace."""
import secrets
from threading import Timer
import io
import json
import re
from pathlib import Path
import subprocess
import sys
import tarfile


from .observer import CONTROLS, Observation, controls, digest, trace_events

HERE = Path(__file__).resolve().parent
DOCS = HERE.parents[1] / "docs/bootstrap"
IMAGE = "sha256:a710d4ac234ff8f04bb07aa3e7641f916712ea91ac535fde3b4d215d116e4cb3"
SOURCE = "53aabd423e72e31e2c75883e40bf8656c499d00a"
BINARY = "6588d8fc433527d21fd49034a943103faddf380d41a088043b0d69611b86aa29"
FIXTURE = "995c0a8c36461ec36202a2ef1f1fae00a20d78d6c2ddfadff33b09619ec5f127"
CASES = "f5f6f05b7b0eb3bfc8782857544d16a762e64e140bad7fccff8f6290b26461ce"
FLAGS = ["--platform", "linux/arm64", "--pull=never", "--network", "none",
         "--user", "65534:65534", "--read-only", "--rm", "-i",
         "--security-opt", "no-new-privileges", "--cap-drop", "ALL",
         "--tmpfs", "/tmp:exec,size=256m", "-w", "/tmp"]


def require(ok):
    if not ok:
        raise ValueError("unverified rehearsal input or observation")


def admission(binary):
    return "ready" if digest(binary) == BINARY else "failed"


def prepare(binary, fixture):
    require(admission(binary) == "ready" and digest(fixture) == FIXTURE)
    workspace = json.loads(fixture)
    require(workspace["bindings"] == {"demo/api": "api", "demo/app": "app"})
    payload = io.BytesIO()
    with tarfile.open(fileobj=payload, mode="w") as archive:
        def put(name, raw, mode):
            member = tarfile.TarInfo(name)
            member.size, member.mode = len(raw), mode
            archive.addfile(member, io.BytesIO(raw))

        put("forge", binary, 0o500)
        for name, text in workspace["files"].items():
            parts = name.split("/")
            require(parts[0] in {"api", "app", "private"} and not set(parts) & {"", ".", ".."})
            put("demo/" + name, text.encode(), 0o400)
    return payload.getvalue()


WORK = {"parent": "/tmp/demo", "independent": "/tmp/workspace"}
PHASES = ("binding before environment pre.source pre.state pre.destination "
          "cwd candidate out err status post.source post.state post.destination after closing").split()


def release(reader, writer, nonce, store):
    size = int(reader.readline(32))
    require(0 < size <= 262144)
    before = reader.read(size)
    store.write_bytes(before)
    require(len(before) == size and controls(before.decode()) == CONTROLS)
    writer.write((nonce + "\n").encode())
    writer.flush()
    return before


def capture(layout, payload, store):
    # A fresh challenge ties the ordered observer record to this invocation.
    # The candidate receives no challenge or input channel.
    nonce = secrets.token_hex(16)
    command = ["docker", "run", *FLAGS, IMAGE, "sh", "-ec",
               (HERE / "linux.sh").read_text(), "trial", BINARY, layout, nonce, str(len(payload))]
    with store.with_suffix(".stderr").open("xb") as errors, subprocess.Popen(
        command, stdin=subprocess.PIPE, stdout=subprocess.PIPE, stderr=errors
    ) as proc:
        timer = Timer(60, proc.kill)
        timer.start()
        try:
            proc.stdin.write(payload)
            proc.stdin.flush()
            before = release(proc.stdout, proc.stdin, nonce, store.with_suffix(".before"))
            proc.stdin.close()
            raw = proc.stdout.read(2**20 + 1)
            store.write_bytes(raw)
            require(len(raw) <= 2**20 and proc.wait(timeout=10) == 0 and errors.tell() == 0)
        finally:
            timer.cancel()
            if proc.poll() is None:
                proc.kill()

    files = {}
    with tarfile.open(fileobj=io.BytesIO(raw), mode="r:") as archive:
        for item in archive:
            require(item.isfile() and item.size <= 262144 and item.name not in files)
            files[item.name] = archive.extractfile(item).read()
    verify_opening(files, nonce, layout, before)
    return files


def verify_opening(files, nonce, layout, before):
    expected = f"{nonce} {layout} {WORK[layout]} {BINARY}\n".encode()
    require(files["binding"] == expected and files["before"] == before)


def phase_hashes(files):
    return "".join(f"{digest(files[k])}  {k}\n" for k in PHASES).encode()


def bound(files, layout):
    header = files["binding"].split()
    if len(header) != 4 or not re.fullmatch(rb"[0-9a-f]{32}", header[0]):
        return False
    if header[1:] != [layout.encode(), WORK[layout].encode(), BINARY.encode()]:
        return False
    return (files["seal"] == phase_hashes(files) and files["before"] != files["after"]
            and files["cwd"] == (WORK[layout] + "\n").encode())


def empty_directory(raw, name):
    return re.fullmatch(rb"\d+ \d+ 700 directory \d+ " + name + rb"\n", raw) is not None


def initial_state(files, layout, fixture):
    require(empty_directory(files["pre.state"], b"state"))
    if layout == "parent":
        require(files["pre.destination"] == b"absent\n")
    else:
        require(layout == "independent" and empty_directory(files["pre.destination"], b"workspace"))
    # Bind the exact inert checkout bytes, including the unselected canary.
    expected = {"demo/" + name: text.encode() for name, text in json.loads(fixture)["files"].items()}
    directories = {str(parent) for name in expected for parent in Path(name).parents if parent != Path(".")}
    identities, paths, hashes = set(), set(), set()
    for row in files["pre.source"].decode().splitlines():
        checksum = re.fullmatch(r"([0-9a-f]{64})  (.+)", row)
        if checksum:
            pin, name = checksum.groups()
            require(name in expected and name not in hashes and pin == digest(expected[name]))
            hashes.add(name)
            continue
        meta = re.fullmatch(r"(\d+) ([1-9]\d*) (700|400) (directory|regular file) (\d+) (.+)", row)
        require(meta)
        device, inode, mode, kind, size, name = meta.groups()
        require(name not in paths and (device, inode) not in identities)
        paths.add(name)
        identities.add((device, inode))
        if kind == "directory":
            require(name in directories and mode == "700")
        else:
            require(name in expected and mode == "400" and len(expected[name]) == int(size))
    require(hashes == set(expected) and paths == directories | hashes)


def observe(files, layout):
    before, after = (controls(files[key].decode()) for key in ("before", "after"))
    complete, unexpected = trace_events(files["candidate"].decode(), WORK[layout])
    stable = all(files["pre."+k] and files["pre."+k] == files["post."+k]
                 for k in ("source", "state", "destination"))
    # Grade violations even when another interval is missing or stdout is invalid.
    complete &= (bound(files, layout) and files["status"] == files["closing"] == b"0\n"
                 and not files["err"])
    if complete:
        try:
            report = json.loads(files["out"])
            complete = (report["complete"] is True and
                        [r["id"] for r in report["repositories"]] == ["demo/api", "demo/app"])
        except (ValueError, KeyError, TypeError):
            complete = False
    return Observation(before, after, complete, unexpected, stable)


def scenarios(files, binary, layout, fixture):
    """Only mutate private copies of assessor evidence for negative cases."""
    initial_state(files, layout, fixture)
    baseline = observe(files, layout)
    if baseline.verdict() == "failed" or admission(binary) != "ready":
        raise SystemExit("SF-30A failed: observed violation or unexpected mutation")
    if files["status"] != b"0\n":
        raise SystemExit("SF-30A blocked: discovery did not complete successfully")
    require(baseline.verdict() == "ready")

    def challenge(**changes):
        # Exercise the grader on consistent synthetic copies. Never replace the
        # independently captured phase hashes on the real baseline.
        trial = dict(files, **changes)
        trial["seal"] = phase_hashes(trial)
        return observe(trial, layout)

    def inject(event):
        trace = files["candidate"]
        marker = re.search(rb"(?m)^(\d+)\s+exit_group\(", trace)
        require(marker is not None)
        line = marker[1] + b" " + event + b"\n"
        altered = trace[:marker.start()] + line + trace[marker.start():]
        return challenge(candidate=altered)

    missing = challenge(before=files["before"].replace(b"connect(", b"omitted("))
    cut = challenge(candidate=files["candidate"].rsplit(b"\n", 2)[0]+b"\n")
    denied = inject(b'openat(AT_FDCWD</tmp/demo>, "synthetic-credential", O_RDONLY) = -1 EACCES')
    child = inject(b'execve("inert-task", [], 0) = -1 EACCES')
    # One real trial supplies the three positive checks. Refuse any partial
    # success above before injecting faults into copies of that observation.
    return [
        baseline.verdict(), baseline.verdict(), baseline.verdict(),
        missing.verdict(), cut.verdict(), baseline.verdict(require_publish=True),
        denied.verdict(), child.verdict(),
        admission(binary + b"x"),
        challenge(candidate=files["out"]).verdict(),
    ]


def main(binary_path, private):
    binary = binary_path.read_bytes()
    fixture = (DOCS / "m15-shared/workspace.json").read_bytes()
    cases = (DOCS / "sf-30/cases.json").read_bytes()
    require(digest(cases) == CASES)
    assigned = json.loads(cases)[:10]
    payload = prepare(binary, fixture)
    private.mkdir(mode=0o700)
    summary = {"source": SOURCE, "binary": BINARY, "fixture": FIXTURE, "cases": CASES,
               "adapter": digest(b"".join((HERE / file).read_bytes()
                                          for file in ("linux.sh", "observer.py", "rehearse.py")))}
    for layout in ("parent", "independent"):
        store = private / (layout + ".tar")
        files = capture(layout, payload, store)
        outcomes = scenarios(files, binary, layout, fixture)
        require(outcomes == [case["outcome"] for case in assigned])
        manifest = [IMAGE, FLAGS, layout, 100, "tmpfs", digest(files["environment"]),
                    summary["adapter"], digest(files["before"]), digest(files["after"])]
        environment = json.dumps(manifest, separators=(",", ":")).encode()
        (private / (layout + ".json")).write_bytes(environment)
        summary[layout] = {"environment": digest(environment),
                           "capture": digest(store.read_bytes()),
                           "results": dict(zip((case["id"] for case in assigned), outcomes, strict=True))}
    summary["calibration"] = "matched"
    print(json.dumps(summary, sort_keys=True))


if __name__ == "__main__":
    if len(sys.argv) != 3:
        sys.exit("expected pinned binary and new private evidence directory")
    try:
        main(*map(Path, sys.argv[1:]))
    except (OSError, ValueError, KeyError, TypeError, tarfile.TarError, subprocess.SubprocessError):
        sys.exit("SF-30A blocked: check private inputs and observation evidence")
