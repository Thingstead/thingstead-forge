"""Only the reviewed synthetic fault script can cross this macOS test boundary."""
import os
from pathlib import Path
import subprocess
import sys

from spikes.sf09b.host import GOLDEN, encode


class Unavailable(Exception):
    pass


CASES = {
    "duplicate": ("D01", "protocol"), "batch": ("D01", "protocol"),
    "method": ("D01", "protocol"), "utf8": ("D01", "protocol"),
    "frame-max": ("D02", "ok"), "frame-over": ("D02", "limit"),
    "stderr-max": ("D03", "ok"), "stderr-over": ("D03", "limit"),
    "truncated": ("D04", "protocol"), "empty": ("D04", "exit"),
    "init-hang": ("D05", "timeout"), "invoke-hang": ("D05", "timeout"),
    "golden": ("D06", "ok"), "late": ("D06", "protocol"),
    "grandchild": ("D07", "timeout"), "crash": ("D08", "exit"),
}

# sandbox-exec receives parameters separately from the fixed profile. No shell.
PROFILE = """
(version 1)
(deny default)
(allow process-exec (literal (param "PYTHON")))
(allow sysctl-read)
(allow file-read-metadata)
(allow file-map-executable (subpath "/System") (subpath "/usr/lib")
                           (subpath "/private/var/db/dyld") (subpath (param "RUNTIME")))
(allow file-read* (subpath "/System") (subpath "/usr") (subpath "/Library/Apple")
                  (subpath "/private/var/db/dyld") (subpath (param "RUNTIME"))
                  (literal "/dev/null") (literal "/dev/urandom"))
(allow file-read* file-write* (subpath (param "WORK")))
"""

# Refuse unknown query results. Check the same restrictions again inside the
# actual interpreter before executing the fixed fault script.
PROBE = """
import ctypes as c, os, sys
check = c.CDLL('/usr/lib/libsandbox.dylib').sandbox_check
check.argtypes = [c.c_int, c.c_char_p, c.c_int]
for op in (b'network-inbound', b'network-outbound', b'network-bind'):
    if check(os.getpid(), op, 0) != 1:
        sys.exit(73)
for op in (b'file-read-data', b'file-write-data'):
    if check(os.getpid(), op, 1, c.c_char_p(os.fsencode(sys.argv[1]))) != 1:
        sys.exit(74)
"""


def settings(work, fork):
    if sys.platform != "darwin" or os.geteuid() == 0:
        raise Unavailable("requires an unprivileged macOS sandbox")
    work = work.resolve(strict=True)
    if work.stat().st_uid != os.getuid() or work.stat().st_mode & 0o077 or any(work.iterdir()):
        raise Unavailable("requires fresh private scratch")
    runtime = Path(sys.base_prefix).resolve()
    python = Path(sys.executable).resolve()
    if runtime == Path("/") or not python.is_relative_to(runtime):
        raise Unavailable("unsupported interpreter layout")
    profile = PROFILE + ("(allow process-fork)\n" if fork else "")
    args = ["/usr/bin/sandbox-exec", "-D", f"WORK={work}", "-D", f"RUNTIME={runtime}",
            "-D", f"PYTHON={python}", "-p", profile, str(python), "-I", "-S", "-B", "-c"]
    env = {"HOME": str(work), "TMPDIR": str(work), "PATH": ""}
    # Query a file outside scratch without opening it.
    outside = str(Path(__file__).resolve())
    try:
        result = subprocess.run([*args, PROBE, outside], cwd=work, env=env, timeout=5,
                                stdin=subprocess.DEVNULL, stdout=subprocess.DEVNULL,
                                stderr=subprocess.PIPE)
    except (OSError, subprocess.TimeoutExpired):
        raise Unavailable("sandbox probe unavailable") from None
    if result.returncode:
        # Classify the fixed startup probe only. Never echo raw loader messages.
        reason = "probe"
        for token, category in ((b"dyld", "loader"), (b"Library not loaded", "library"),
                                (b"Fatal Python error", "interpreter"), (b"ImportError", "import"),
                                (b"sandbox_apply", "nested policy"), (b"Operation not permitted", "policy")):
            if token in result.stderr:
                reason = category
                break
        raise Unavailable(f"sandbox {reason} denied ({result.returncode})")
    return args, env, outside


def launch(scenario, work):
    if scenario not in CASES:
        raise ValueError("unknown fault")
    args, env, outside = settings(work, scenario == "grandchild")
    if os.environ.get("RUNNER_ENVIRONMENT") != "github-hosted":
        raise Unavailable("requires a disposable GitHub-hosted runner")
    # Snapshot the reviewed script into argv. No user-supplied command or path.
    program = PROBE + Path(__file__).with_name("fault.py").read_text(encoding="utf-8")
    frames = [encode(frame) for frame in GOLDEN]
    program += "\nexercise(sys.argv[2], " + repr(frames) + ")\n"
    return subprocess.Popen([*args, program, outside, scenario], cwd=work, env=env,
                            start_new_session=True, close_fds=True, bufsize=0,
                            stdin=subprocess.PIPE, stdout=subprocess.PIPE, stderr=subprocess.PIPE)
