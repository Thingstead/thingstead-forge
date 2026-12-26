"""Q04–Q09 against one extracted Linux CLI in a disposable scratch image."""
from hashlib import sha256
import json
import os
from pathlib import Path
import platform
import shutil
import subprocess
import sys
from tempfile import TemporaryDirectory
from time import monotonic
import uuid

from spikes.sf09b.run import HERE as PEERS, refused
from spikes.sf09d.admission import dispatch, guarantees, pin
from spikes.sf09d.linux.check import FIX, IDS, RESTRICTIONS, prepare, require, run, snapshot
from .session import MATCH, decode, mcp

ROOT = "/fixture/Forge Test"
BIND = ["--repo", f"git-shelf={ROOT}/git-shelf", "--repo",
        f"homebrew-tap={ROOT}/homebrew-tap", "--source", "Thingstead/git-shelf"]
DISCOVER = ["discover", "--repo", f"demo/git-shelf={ROOT}/git-shelf",
            "--repo", f"demo/homebrew-tap={ROOT}/homebrew-tap", "--format", "json"]
EXPLAIN = ["explain", "git-shelf", *BIND, "--format", "json"]
RECALL = ["recall", "D-001", "--knowledge", f"{ROOT}/knowledge"]
HELP = {
    "explain": "SUBJECT --repo ID=PATH --repo ID=PATH --source OWNER/REPO [--format text|json]",
    "discover": "--repo ID=PATH [--repo ID=PATH ...] [--profile FILE] [--format text|json]",
    "mcp serve": "SUBJECT --repo ID=PATH --repo ID=PATH --source OWNER/REPO",
    "recall": "ID --knowledge PATH [--repo ID=PATH --repo ID=PATH --source OWNER/REPO] [--format text|json]",
    "init": "--workspace DIR --name ID --repo ID=DIR [--repo ID=DIR ...] [--format text|json]",
}
USAGE = {name: f"Usage: thingstead-forge {name} {args}\n".encode() for name, args in HELP.items()}
KNOWLEDGE = FIX.parent / "sf-07"


def exercise(call, tmp):
    for probe in ("socket", "connect"):
        require(call([probe]) == b"SIGSYS\n", f"{probe} control failed")
    require(call(["--help"]) == b"".join(USAGE.values()), "global help")
    for name, usage in USAGE.items():
        require(call([*name.split(), "--help"]) == usage, "command help")

    def observe():
        return call(DISCOVER), call(EXPLAIN)

    baseline = observe()
    found = decode(baseline[0])
    require(found["complete"] is True and [r["id"] for r in found["repositories"]] == IDS,
            "incomplete discovery")
    require(decode(baseline[1]) == MATCH and observe() == baseline, "explanation or repeat")
    for name, bindings in (("unbound", []), ("confirmed", BIND)):
        result = decode(call([*RECALL, *bindings, "--format", "json"]))
        require(result == decode((KNOWLEDGE / f"{name}.json").read_bytes()), "recall " + name)
    call(["mcp", "serve", "git-shelf", *BIND])

    # The host's injected admission conditions must leave the same core usable.
    launches, reasons = [], []
    image = tmp / "peer.py"
    shutil.copyfile(PEERS / "peer.py", image)
    descriptor = pin(image)
    replacement = tmp / "replacement"
    replacement.write_bytes(b"changed")
    replacement.replace(image)
    refused("denied", dispatch, descriptor, image, guarantees, launches.append)
    shutil.copyfile(PEERS / "peer.py", image)
    for guarantee in ("backend", "network"):
        reason = "backend-unavailable " + guarantee
        refused(reason, dispatch, descriptor, image, guarantees - {guarantee}, launches.append)
        reasons.append(reason)
        require(observe() == baseline, "core fallback changed")
    require(not launches, "unexpected peer launch")
    return dict(E01="denied", E07=reasons, E08="byte-identical", refusedLaunchCount=len(launches))


def stage(context, cli, planted):
    prepare(context)
    fixture = context / "fixture"
    if not planted:
        (fixture / "git-shelf/.envrc").unlink()
    folder = fixture / "Forge Test"
    folder.mkdir()
    for name in ("git-shelf", "homebrew-tap"):
        (fixture / name).rename(folder / name)
    shutil.copytree(KNOWLEDGE / "knowledge", folder / "knowledge")
    shutil.copyfile(cli, context / "forge")
    (context / "forge").chmod(0o555)
    (context / "Dockerfile").write_text("""FROM scratch
COPY guard /
COPY ["forge", "/Forge Test/thingstead-forge"]
COPY fixture/ /fixture/
USER 65532:65532
WORKDIR /home
ENV HOME=/home PATH=/home SF09_MARKER=/dev/shm/hook-fired
ENTRYPOINT ["/guard"]
""")
    return {p.relative_to(fixture).as_posix(): sha256(p.read_bytes()).digest()
            for p in fixture.rglob("*") if p.is_file()}


def check(cli, tmp):
    require(platform.system() == "Linux" and platform.machine() == "x86_64" and
            os.getenv("RUNNER_ENVIRONMENT") == "github-hosted" and os.getuid() != 0,
            "requires a disposable GitHub-hosted Linux x64 runner")
    require(cli.is_absolute() and cli.is_file() and not cli.is_symlink(), "invalid extraction")
    require(run("docker", "info", "--format", "{{.OSType}}/{{.Architecture}}").strip()
            in (b"linux/x86_64", b"linux/amd64"), "unexpected Docker host")
    start = monotonic()
    digest = sha256(cli.read_bytes()).digest()
    clean, hooked = (variant(cli, tmp, digest, planted) for planted in (False, True))
    require(clean[0] == hooked[0], "admission mismatch between variants")
    print(json.dumps(dict(cliSHA256=digest.hex(), target="linux/amd64",
                          controls={"socket": "SIGSYS", "connect": "SIGSYS"},
                          networkAttempts=0, fixtureChanges=0, hookFired=False, hookVariants=2,
                          helpForms=6, recall=["unbound", "confirmed"], mcp="parity",
                          cleanup="ok", invocationMs={"clean": clean[1], "planted": hooked[1]},
                          durationMs=round((monotonic() - start) * 1000, 2),
                          **clean[0], **{f"Q{i:02}": "pass" for i in range(4, 10)})))


def variant(cli, tmp, digest, planted):
    context = tmp / ("planted" if planted else "clean")
    context.mkdir()
    expected = stage(context, cli, planted)
    run("cc", "-static", "-O2", "-Wall", "-Wextra", "-Werror", "-std=c11",
        Path(__file__).with_name("guard.c"), "-o", context / "guard")
    image = "sf09e-" + uuid.uuid4().hex
    durations = []

    def call(args):
        begin = monotonic()
        serving = args[:3] == ["mcp", "serve", "git-shelf"]
        flags = ["--interactive"] if serving else []
        container = run("docker", "create", *flags, *RESTRICTIONS, image, *args).decode().strip()
        try:
            def verify():
                require(snapshot(run("docker", "cp", container + ":/fixture/.", "-")) ==
                        expected, "fixture mismatch")
            verify()
            if not durations:
                binary = run("docker", "cp", container + ":/Forge Test/thingstead-forge", "-")
                require(snapshot(binary) == {"thingstead-forge": digest}, "wrong scratch CLI")
            if serving:
                with subprocess.Popen(["docker", "start", "--attach", "--interactive", container],
                                      stdin=subprocess.PIPE, stdout=subprocess.PIPE,
                                      stderr=subprocess.PIPE) as child:
                    mcp(child)
                output = None
            else:
                output = run("docker", "start", "--attach", container)
            require(run("docker", "inspect", "--format", "{{.State.ExitCode}}", container)
                    .strip() == b"0", "guard failed on " + args[0])
            verify()
            return output
        finally:
            run("docker", "rm", "--force", container)
            durations.append(round((monotonic() - begin) * 1000, 2))

    run("docker", "build", "--network=none", "--pull=false", "--tag", image, context)
    try:
        admission = exercise(call, tmp)
    finally:
        run("docker", "image", "rm", image)
    return admission, durations


def self_test(tmp):
    found = json.dumps({"complete": True, "repositories": [{"id": i} for i in IDS]}).encode()
    pair = [found, (FIX / "matched.json").read_bytes()]
    results = [b"SIGSYS\n", b"SIGSYS\n", b"".join(USAGE.values()), *USAGE.values(), *pair, *pair,
               (KNOWLEDGE / "unbound.json").read_bytes(), (KNOWLEDGE / "confirmed.json").read_bytes(),
               None, *pair, *pair]
    for index, value in enumerate(results):
        if value is None:  # The separate transcript tests exercise MCP's checks.
            continue
        responses = iter(results[:index] + [b"{}"] + results[index + 1:])
        try:
            exercise(lambda args: next(responses), tmp)
        except (SystemExit, KeyError):
            continue
        raise SystemExit(f"accepted invalid observation {index}")
    responses = iter(results)
    exercise(lambda args: next(responses), tmp)
    print("offline harness checks passed (synthetic replay only)")


if __name__ == "__main__":
    require(len(sys.argv) == 2, "expected absolute extracted CLI path or --self-test")
    with TemporaryDirectory() as folder:
        if sys.argv[1] == "--self-test":
            self_test(Path(folder))
        else:
            check(Path(sys.argv[1]), Path(folder))
