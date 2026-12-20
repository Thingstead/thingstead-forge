"""SF-17A preflight. Only the fixed control can run. Forge stays pending."""
from contextlib import contextmanager
import ctypes as c
import errno
import fcntl
import json
import os
from pathlib import Path
import platform
import re
import secrets
import select
import shutil
import subprocess
import sys
import zlib
from tempfile import TemporaryDirectory
from unittest.mock import patch

from spikes.sf09a.run import check, command, digest, inspect
from spikes.sf09c.observer import gone
from spikes.sf09c.supervisor import cleanup
from spikes.sf09d.probe import policy_check
from spikes.sf09e.package import build, extract, identity, verify_stamp

HERE = Path(__file__).resolve().parent
PROFILE = HERE / "runtime.sb"
CONTROL = HERE / "control.c"
TOOLS = ("go", "python3", "node", "mise", "thingstead-forge", "plugin")


def require(host, image, version):
    check(host["system"] == "Darwin" and host["machine"] == "arm64"
          and host["translated"] == 0, "native Apple Silicon required")
    check(host["runner"] == "github-hosted" and image and version
          and (host["image"], host["version"]) == (image, version)
          and re.fullmatch(r"macos[0-9]+(?:-arm64)?", image)
          and re.fullmatch(r"[0-9.]+", version), "runner image mismatch")
    check(host["uid"] == host["euid"] > 0 and host["gid"] == host["egid"] > 0,
          "unprivileged session required")


def translation():
    # Native macOS may omit this sysctl entirely. Other errors are inconclusive.
    flag = c.c_int()
    size = c.c_size_t(c.sizeof(flag))
    libc = c.CDLL(None, use_errno=True)
    result = libc.sysctlbyname(b"sysctl.proc_translated", c.byref(flag),
                               c.byref(size), None, c.c_size_t(0))
    if result:
        return 0 if c.get_errno() == errno.ENOENT else None
    return flag.value if size.value == c.sizeof(flag) else None


def libraries(names):
    allowed = {
        "/usr/lib/libSystem.B.dylib", "/usr/lib/libresolv.9.dylib",
        "/System/Library/Frameworks/CoreFoundation.framework/Versions/A/CoreFoundation",
        "/System/Library/Frameworks/Security.framework/Versions/A/Security",
    }
    check(names and set(names) <= allowed, "unexpected runtime library")


def compare(first, second):
    check(first == second, "non-reproducible archive, CLI or dependencies")


def generation(revision, dest):
    dest.mkdir(mode=0o700)
    archive, packed, cli = build(revision, dest)
    stage = dest / "stage"
    stage.mkdir(mode=0o700)
    for wrong_pack, wrong_cli in (("0"*64, cli), (packed, "0"*64)):
        try:
            extract(archive, stage, wrong_pack, wrong_cli)
        except RuntimeError as error:
            check(str(error) in ("archive digest", "executable digest") and not list(stage.iterdir()),
                  "digest control")
        else:
            raise RuntimeError("accepted wrong digest")
    path = extract(archive, stage, packed, cli)
    check(digest(path) == cli, "extraction mismatch")
    verify_stamp(command("go", "version", "-m", path), revision)
    report = {}
    inspect(path, report)
    libraries(report["directLibraries"])
    return dict(archive=packed, executable=cli, libraries=report["directLibraries"])


def prepare(root):
    home, scratch, inputs = (root / name for name in ("home", "scratch", "workspace"))
    for folder in (home, scratch, inputs):
        folder.mkdir(mode=0o700)
    (inputs / "fixture").write_bytes(b"A")
    return {"PATH": "", "HOME": str(home), "TMPDIR": str(scratch)}


def tool_controls(root):
    # Always install inert sentinels, even for tools absent from the image.
    # Include real installed commands by absolute path without invoking them.
    outside = root / "excluded"
    outside.mkdir(mode=0o700)
    paths = []
    for name in TOOLS:
        marker = outside / name
        marker.write_bytes(b"inert")
        marker.chmod(0o700)
        paths.append(marker)
        found = shutil.which(name)
        if found:
            paths.append(Path(found).resolve(strict=True))
    with patch.dict(os.environ, {"PATH": ""}):
        check(all(path.is_absolute() and os.access(path, os.X_OK) for path in paths),
              "missing empty-PATH control")
    return paths


@contextmanager
def private(path):
    marker = secrets.token_hex(16)
    path.write_text(marker)
    with path.open("rb") as source:
        fd = fcntl.fcntl(source, fcntl.F_DUPFD, 64)
        try:
            os.set_inheritable(fd, True)
            check(os.get_inheritable(fd) and os.pread(fd, 128, 0) == marker.encode(),
                  "missing parent descriptor control")
            with patch.dict(os.environ, {"SF17_PRIVATE": marker}):
                yield fd
        finally:
            os.close(fd)


def audit(query, pid, inputs, paths):
    for operation in (b"network-inbound", b"network-outbound", b"network-bind", b"process-fork"):
        check(query(pid, operation, 0) == 1, "incomplete pre-launch policy")
    fixture = c.c_char_p(os.fsencode(inputs / "fixture"))
    check(query(pid, b"file-read-data", 1, fixture) == 0 and
          query(pid, b"file-write-data", 1, fixture) == 1, "read-only fixture policy")
    for path in paths:
        check(query(pid, b"file-read-data", 1, c.c_char_p(os.fsencode(path))) == 1,
              "private path visible")


def startup_error(status, stderr):
    # Keep untrusted child text and host paths out of CI.
    category = "no diagnostic"
    if stderr:
        category = "loader" if b"dyld" in stderr else "launcher or control"
    return RuntimeError(f"control startup unavailable ({status}, {category})")


def observe(root, env, binary, paths, fd):
    inputs = root / "workspace"
    args = ["/usr/bin/sandbox-exec", "-D", f"ENTRY={binary}", "-D", f"INPUTS={inputs}",
            "-D", "SCRATCH=" + env["TMPDIR"], "-D", "HOME=" + env["HOME"],
            "-f", PROFILE, binary, env["HOME"], env["TMPDIR"], str(fd), *paths]
    child = subprocess.Popen(args, env=env, cwd=inputs, start_new_session=True,
                             close_fds=True, bufsize=0, stdin=subprocess.PIPE,
                             stdout=subprocess.PIPE, stderr=subprocess.PIPE)
    try:
        ready = select.select([child.stdout], [], [], 8)[0] and child.stdout.read(1) == b"!"
        if not ready:
            status = child.poll()
            os.set_blocking(child.stderr.fileno(), False)
            raise startup_error(status, child.stderr.read(4096) if status is not None else b"")
        check(os.getpgid(child.pid) == child.pid, "missing private process group")
        audit(policy_check(), child.pid, inputs, paths)
        output, errors = child.communicate(b"+", timeout=5)
        check(not output and not errors and child.returncode == 0,
              f"control rejected ({child.returncode})")
    finally:
        result = cleanup(child)
        for stream in (child.stdin, child.stdout, child.stderr):
            stream.close()
        check(result == "ok" and gone(child.pid) and gone(-child.pid),
              "quarantine required, uncertain cleanup")


def run(revision, image, version):
    check(sys.platform == "darwin" and os.getenv("RUNNER_ENVIRONMENT") == "github-hosted",
          "requires disposable hosted macOS")
    host = dict(system=platform.system(), machine=platform.machine(), translated=translation(),
                runner=os.getenv("RUNNER_ENVIRONMENT"), image=os.getenv("ImageOS"),
                version=os.getenv("ImageVersion"), uid=os.getuid(), euid=os.geteuid(),
                gid=os.getgid(), egid=os.getegid())
    require(host, image, version)
    tree = identity(revision)
    host.update(osVersion=command("sw_vers", "-productVersion"), osBuild=command("sw_vers", "-buildVersion"))
    check(command("go", "env", "GOVERSION", "GOOS", "GOARCH", "GOHOSTOS", "GOHOSTARCH", "CGO_ENABLED")
          == "go1.26.12\ndarwin\narm64\ndarwin\narm64\n1", "unexpected toolchain")
    with TemporaryDirectory(prefix="SF17 session ") as temp:
        root = Path(temp).resolve()
        first = generation(revision, root / "first")
        second = generation(revision, root / "second")
        compare(first, second)
        binary = root / "control"
        command("/usr/bin/clang", "-arch", "arm64", "-Wall", "-Werror", CONTROL, "-o", binary)
        binary.chmod(0o500)
        env = prepare(root)
        tools = tool_controls(root)
        canary = root / "private"
        pins = dict(policy=digest(PROFILE), source=digest(CONTROL), control=digest(binary))
        with private(canary) as fd:
            observe(root, env, binary, [canary, *tools], fd)
        check((root / "workspace/fixture").read_bytes() == b"A" and
              not any(Path(env["HOME"]).iterdir()) and not any(Path(env["TMPDIR"]).iterdir()),
              "unexpected runtime modifications")
    check(not root.exists() and identity(revision) == tree, "cleanup or revision drift")
    return dict(revision=revision, tree=tree, host=host, builds=[first, second],
                recipe=dict(go="1.26.12", cgo=1, flags=["-trimpath", "-mod=readonly"],
                            python=platform.python_version(), zlib=zlib.ZLIB_RUNTIME_VERSION,
                            compiler=command("/usr/bin/clang", "--version").splitlines()[0]),
                pins=pins, tools=TOOLS, absolutePaths=len(tools), cleanup="ok",
                M01="pass", M02="pass", M03="pass", M04="pass",
                qualification="pending", forgeLaunches=0)


if __name__ == "__main__":
    try:
        print(json.dumps(run(*sys.argv[1:]), sort_keys=True))
    except RuntimeError as error:
        sys.exit(f"SF-17A stopped, no admission. {error}")
    except (OSError, subprocess.SubprocessError):
        sys.exit("SF-17A unavailable, no admission")
