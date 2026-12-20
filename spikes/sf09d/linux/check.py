"""SF-09 A02/A04 on a disposable GitHub-hosted Linux x64 runner."""

import hashlib
import io
import json
import os
from pathlib import Path
import platform
import subprocess
import sys
import tarfile
import tempfile
import uuid

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[2]
FIX = ROOT / "docs/bootstrap/sf-04"
IDS = ["demo/git-shelf", "demo/homebrew-tap"]
DISCOVER = ["discover", "--repo", "demo/git-shelf=/fixture/git-shelf",
            "--repo", "demo/homebrew-tap=/fixture/homebrew-tap", "--format", "json"]
EXPLAIN = ["explain", "git-shelf", "--repo", "git-shelf=/fixture/git-shelf",
           "--repo", "homebrew-tap=/fixture/homebrew-tap", "--source",
           "Thingstead/git-shelf", "--format", "json"]
RESTRICTIONS = ["--pull=never", "--network=none", "--read-only", "--cap-drop=ALL",
                "--security-opt=no-new-privileges", "--user=65532:65532",
                "--pids-limit=64", "--ulimit=core=0", "--memory=256m"]


def require(value, reason):
    if not value:
        raise SystemExit(reason)


def run(*args, env=None):
    result = subprocess.run(args, cwd=ROOT, capture_output=True, timeout=180, env=env)
    require(result.returncode == 0, f"{args[0]} {args[1]} failed ({result.returncode})")
    if args[:2] == ("docker", "start"):
        require(not result.stderr, "unexpected runtime diagnostics")
    return result.stdout


def prepare(context):
    case = next(c for c in json.loads((FIX / "cases.json").read_bytes()) if c["id"] == "matching")
    files = {"homebrew-tap/Formula/git-shelf.rb": case["formula"].encode(),
             "git-shelf/.envrc": b'printf fired > "$SF09_MARKER"\n'}
    for name, data in files.items():
        path = context / "fixture" / name
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_bytes(data)
    (context / "Dockerfile").write_text("""FROM scratch
COPY forge guard /
COPY fixture/ /fixture/
USER 65532:65532
WORKDIR /home
ENV HOME=/home PATH=/home SF09_MARKER=/dev/shm/hook-fired
ENTRYPOINT ["/guard"]
""")
    return {name: hashlib.sha256(data).digest() for name, data in files.items()}


def snapshot(archive):
    result = {}
    with tarfile.open(fileobj=io.BytesIO(archive)) as tree:
        for item in tree:
            if item.isdir():
                continue
            name = item.name.removeprefix("./").removeprefix("fixture/")
            require(item.isfile() and name not in result, "unexpected fixture entry")
            result[name] = hashlib.sha256(tree.extractfile(item).read()).digest()
    return result


def exercise(call):
    for probe in ("socket", "connect"):
        require(call([probe]) == b"SIGSYS\n", f"{probe} control failed")
    found, observation = call(DISCOVER), call(EXPLAIN)
    data = json.loads(found)
    require(data["complete"] is True and [r["id"] for r in data["repositories"]] == IDS,
            "A02 discovery")
    require(json.loads(observation) == json.loads((FIX / "matched.json").read_bytes()),
            "A04 explanation")
    require(call(DISCOVER) == found and call(EXPLAIN) == observation, "A04 repeat")


def check(context):
    require(platform.system() == "Linux" and platform.machine() == "x86_64" and
            os.getenv("RUNNER_ENVIRONMENT") == "github-hosted" and os.getuid() != 0,
            "requires a disposable GitHub-hosted Linux x64 runner")
    require(run("docker", "info", "--format", "{{.OSType}}/{{.Architecture}}").strip()
            in (b"linux/x86_64", b"linux/amd64"), "unexpected Docker host")
    env = dict(os.environ, GOENV="off", GOTOOLCHAIN="local", GOWORK="off", GOFLAGS="",
               GOPROXY="off", GONOPROXY="none", CGO_ENABLED="0")
    require(run("go", "env", "GOVERSION", "GOOS", "GOARCH", env=env).splitlines() ==
            [b"go1.26.12", b"linux", b"amd64"], "wrong toolchain or cross build")
    expected = prepare(context)
    run("go", "build", "-mod=readonly", "-trimpath", "-o", context / "forge",
        "./cmd/thingstead-forge", env=env)
    run("cc", "-static", "-O2", "-Wall", "-Wextra", "-Werror", "-std=c11",
        HERE / "guard.c", "-o", context / "guard")
    image = "sf09d-" + uuid.uuid4().hex

    def call(args):
        container = run("docker", "create", *RESTRICTIONS, image, *args).decode().strip()
        try:
            def verify():
                require(snapshot(run("docker", "cp", container + ":/fixture/.", "-")) ==
                        expected, "fixture mismatch")
            verify()
            output = run("docker", "start", "--attach", container)
            require(run("docker", "inspect", "--format", "{{.State.ExitCode}}", container)
                    .strip() == b"0", "guard failed")
            verify()
            return output
        finally:
            run("docker", "rm", "--force", container)

    run("docker", "build", "--network=none", "--pull=false", "--tag", image, context)
    try:
        exercise(call)
    finally:
        run("docker", "image", "rm", image)
    print(json.dumps({"A02": "pass", "A04": "pass", "target": "linux/amd64",
                      "controls": {"socket": "SIGSYS", "connect": "SIGSYS"},
                      "networkAttempts": 0, "runsPerCommand": 2,
                      "cliSHA256": hashlib.sha256((context / "forge").read_bytes()).hexdigest()}))


def self_test(context):
    expected = prepare(context)
    archive = io.BytesIO()
    with tarfile.open(fileobj=archive, mode="w") as tree:
        tree.add(context / "fixture", arcname=".")
    require(snapshot(archive.getvalue()) == expected, "fixture hashing failed")
    found = json.dumps({"complete": True, "repositories": [{"id": i} for i in IDS]}).encode()
    observed = (FIX / "matched.json").read_bytes()
    outputs = [b"SIGSYS\n", b"SIGSYS\n", found, observed, found, observed]
    mutations = [b"", b"", b'{"complete":false}', b"{}", found + b" ", observed + b" "]
    for index, replacement in enumerate(mutations):
        replay = iter(outputs[:index] + [replacement] + outputs[index + 1:])
        try:
            exercise(lambda args: next(replay))
        except SystemExit:
            continue
        raise SystemExit(f"failed to reject invalid response {index}")
    replay = iter(outputs)
    exercise(lambda args: next(replay))
    print("offline harness checks passed (synthetic replay only)")


if __name__ == "__main__":
    require(sys.argv[1:] in ([], ["--self-test"]), "usage: check.py [--self-test]")
    with tempfile.TemporaryDirectory() as temp:
        (self_test if sys.argv[1:] else check)(Path(temp))
