"""Read-only, disposable Linux x64 build and standalone runtimes."""
from contextlib import contextmanager
from hashlib import sha256
from pathlib import Path
import subprocess
import uuid

from spikes.sf09a.run import ROOT, check, command
from spikes.sf09d.linux.check import RESTRICTIONS, run
from . import demos


@contextmanager
def image(context, guard, instructions):
    context.mkdir()
    run("cc", "-static", "-O2", "-Wall", "-Wextra", "-Werror", "-std=c11",
        guard, "-o", context / "guard")
    (context / "Dockerfile").write_text("FROM scratch\nCOPY guard /\n" + instructions + """
USER 65532:65532
ENTRYPOINT ["/guard"]
""")
    name = "sf08b-" + uuid.uuid4().hex
    run("docker", "build", "--network=none", "--pull=false", "--tag", name, context)
    try:
        yield name
    finally:
        run("docker", "image", "rm", name)


@contextmanager
def container(name, flags, args):
    cid = run("docker", "create", *flags, name, *args).decode().strip()
    try:
        yield cid
    finally:
        run("docker", "rm", "--force", cid)


def mount(source, dest):
    return ["--mount", f"type=bind,src={source},dst={dest},readonly"]


def tree(path):
    return {p.relative_to(path).as_posix(): sha256(p.read_bytes()).hexdigest()
            for p in path.rglob("*") if p.is_file()}


def diagnostics(result):
    # Child text may contain private fixture paths or arbitrary test output.
    output = result.stderr + result.stdout
    labels = {b"permission denied": "permissions", b"no such file": "missing input",
              b"SIGSYS": "network guard", b"bad system call": "network guard",
              b"read-only file system": "read-only write", b"no space": "scratch capacity",
              b"FAIL": "test failure", b"cannot find module": "module resolution"}
    return [label for pattern, label in labels.items() if pattern in output]


def source(tmp, offline, source_flags, controls, missing_package, package):
    src = tmp / "src"
    src.mkdir(mode=0o755)
    for key, (mode, data) in offline.items():
        path = src / key
        path.parent.mkdir(exist_ok=True, parents=True)
        path.write_bytes(data)
        path.chmod(mode)
    for path in [src, *src.rglob("*")]:
        if path.is_dir():
            path.chmod(0o755)
    expected = tree(src)
    flags = source_flags() + mount(Path(command("go", "env", "GOROOT")).resolve(), "/go") + mount(src, "/src")
    instructions = """WORKDIR /src
ENV PATH=/go/bin HOME=/tmp GOROOT=/go GOTOOLCHAIN=local GOWORK=off GOENV=off CGO_ENABLED=0
ENV GOPROXY=off GONOPROXY=none GOCACHE=/tmp/build GOMODCACHE=/tmp/modules GOMAXPROCS=2
"""
    with image(tmp / "compiler", Path(__file__).with_name("source_guard.c"), instructions) as name:
        def invoke(args, broken=False):
            with container(name, flags, args) as cid:
                result = subprocess.run(["docker", "start", "--attach", cid], capture_output=True,
                                        timeout=330)
                status = int(run("docker", "inspect", "--format", "{{.State.ExitCode}}", cid))
                if broken:
                    missing_package(status, result.stderr)
                else:
                    if status or result.returncode or result.stderr:
                        raise RuntimeError(f"offline {args[0]} failed ({status}, "
                                           f"client {result.returncode}, {diagnostics(result)})")
                return result.stdout

        controls(invoke)
        removed = src / "vendor" / package.decode()
        removed.rename(tmp / "excluded")
        try:
            invoke(["build"], broken=True)
        finally:
            (tmp / "excluded").rename(removed)
        binary = invoke(["build"])
        tests = invoke(["test"])
        check(b"ok" in tests and b"internal/cli" in tests and tree(src) == expected,
              "test evidence or source drift")
        return binary, tests.decode().splitlines()


def exercise(tmp, binary, planted, controls):
    fixture = tmp / "fixture"
    folder = fixture / "Forge Test"
    folder.mkdir(parents=True)
    fixture.chmod(0o755)
    folder.chmod(0o755)
    demos.stage(folder, planted)
    expected = tree(fixture)
    cli = tmp / "forge"
    cli.write_bytes(binary)
    cli.chmod(0o555)
    flags = RESTRICTIONS + mount(fixture, "/fixture") + mount(cli, "/Forge Test/thingstead-forge")
    instructions = """WORKDIR /home
ENV HOME=/home PATH=/home SF09_MARKER=/dev/shm/hook-fired
"""
    with image(tmp / "runtime", ROOT / "spikes/sf09e/linux/guard.c", instructions) as name:
        def call(args):
            serving = args[:2] == ["mcp", "serve"] and "--help" not in args
            with container(name, flags + (["--interactive"] if serving else []), args) as cid:
                if serving:
                    with subprocess.Popen(["docker", "start", "--attach", "--interactive", cid],
                                          stdin=subprocess.PIPE, stdout=subprocess.PIPE,
                                          stderr=subprocess.PIPE) as child:
                        demos.mcp(child, modern=args[4].startswith("homebrew-tap="))
                    output = None
                else:
                    output = run("docker", "start", "--attach", cid)
                check(run("docker", "inspect", "--format", "{{.State.ExitCode}}", cid).strip() == b"0",
                      "guard or runtime failed")
                return output

        controls(call)
        report = demos.exercise(call)
        check(tree(fixture) == expected and cli.read_bytes() == binary, "mounted inputs changed")
        return report
