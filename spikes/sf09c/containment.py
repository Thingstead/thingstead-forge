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

# Load the trusted interpreter and stdlib before applying the inner sandbox.
# The responder needs no executable mappings, library reads or further exec.
# Use a parameter for the path so it cannot introduce profile expressions.
PROBE = """
import ctypes as c, os, signal, sys, time
lib = c.CDLL('/usr/lib/libsandbox.dylib')
apply = lib.sandbox_init_with_parameters
apply.argtypes = [c.c_char_p, c.c_uint64, c.POINTER(c.c_char_p), c.POINTER(c.c_char_p)]
params = (c.c_char_p * 3)(b'WORK', os.fsencode(os.getcwd()), None)
profile = b'(version 1)(deny default)(allow file-read* file-write* (subpath (param "WORK")))'
if sys.argv[2] == 'grandchild':
    profile += b'(allow process-fork)'
error = c.c_char_p()
if apply(profile, 0, params, c.byref(error)) != 0:
    sys.exit(72)
check = lib.sandbox_check
check.argtypes = [c.c_int, c.c_char_p, c.c_int]
# The bare process-exec alias returns EINVAL from sandbox_check on macOS.
for code, op in enumerate((b'network-inbound', b'network-outbound', b'network-bind',
                           b'process-exec*', b'process-exec-interpreter'), 80):
    if check(os.getpid(), op, 0) != 1:
        sys.exit(code)
for op in (b'file-read-data', b'file-write-data'):
    if check(os.getpid(), op, 1, c.c_char_p(os.fsencode(sys.argv[1]))) != 1:
        sys.exit(74)
if check(os.getpid(), b'process-fork', 0) != int(sys.argv[2] != 'grandchild'):
    sys.exit(75)
"""


def settings(work, fork):
    if sys.platform != "darwin" or os.geteuid() == 0:
        raise Unavailable("requires an unprivileged macOS sandbox")
    work = work.resolve(strict=True)
    if work.stat().st_uid != os.getuid() or work.stat().st_mode & 0o077 or any(work.iterdir()):
        raise Unavailable("requires fresh private scratch")
    args = [str(Path(sys.executable).resolve()), "-I", "-S", "-B", "-c"]
    env = {"HOME": str(work), "TMPDIR": str(work), "PATH": ""}
    # Query a file outside scratch without opening it.
    outside = str(Path(__file__).resolve())
    try:
        result = subprocess.run([*args, PROBE, outside, "grandchild" if fork else "probe"], cwd=work, env=env, timeout=5,
                                stdin=subprocess.DEVNULL, stdout=subprocess.DEVNULL,
                                stderr=subprocess.DEVNULL)
    except (OSError, subprocess.TimeoutExpired):
        raise Unavailable("sandbox probe unavailable") from None
    if result.returncode:
        category = {72: "application", 74: "workspace", 75: "fork", 80: "inbound",
                    81: "outbound", 82: "bind", 83: "exec", 84: "interpreter"}
        reason = category.get(result.returncode, "startup")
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
