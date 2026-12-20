"""Trusted, fixed macOS bootstrap. Loading this module never launches a process."""
import ctypes as c
import errno
import os
from pathlib import Path
import signal
import socket


PROFILE = b"""
(version 1)
(deny default)
(allow file-read* (literal (param "ROOT")))
(allow file-read* (subpath (param "INPUTS")))
(allow file-read* file-write* (subpath (param "SCRATCH")))
"""


def policy_check():
    check = c.CDLL("/usr/lib/libsandbox.dylib").sandbox_check
    check.argtypes = [c.c_int, c.c_char_p, c.c_int]
    return check


def verify_restrictions(check):
    for code, op in enumerate((b"network-outbound", b"network-inbound", b"network-bind",
                               b"process-fork", b"process-exec*", b"process-exec-interpreter"), 80):
        if check(os.getpid(), op, 0) != 1:
            raise SystemExit(code)


def bootstrap(inputs, scratch):
    """Install once in a fresh trusted interpreter, before any peer instruction."""
    inputs = Path(inputs).resolve(strict=True)
    scratch = Path(scratch).resolve(strict=True)
    if (not inputs.is_dir() or not scratch.is_dir() or inputs.is_relative_to(scratch)
            or scratch.is_relative_to(inputs)):
        raise SystemExit(70)
    check = policy_check()
    apply = c.CDLL("/usr/lib/libsandbox.dylib").sandbox_init_with_parameters
    apply.argtypes = [c.c_char_p, c.c_uint64, c.POINTER(c.c_char_p), c.POINTER(c.c_char_p)]
    params = (c.c_char_p * 7)(b"ROOT", os.fsencode(inputs.parent), b"INPUTS", os.fsencode(inputs),
                               b"SCRATCH", os.fsencode(scratch), None)
    error = c.c_char_p()
    if apply(PROFILE, 0, params, c.byref(error)) != 0:
        raise SystemExit(72)
    verify_restrictions(check)
    for code, (path, op, expected) in enumerate((
        (inputs, b"file-read-data", 0), (inputs, b"file-write-data", 1),
        (scratch, b"file-write-data", 0), (scratch.parent, b"file-write-data", 1)
    ), 86):
        if check(os.getpid(), op, 1, c.c_char_p(os.fsencode(path))) != expected:
            raise SystemExit(code)


def denied(operation, code):
    try:
        operation()
    except OSError as error:
        if error.errno in (errno.EACCES, errno.EPERM):
            return
    raise SystemExit(code)


def exercise(case, descriptor, port):
    """One operation per private fixture, with a separate host audit barrier."""
    signal.alarm(8)
    root = Path.cwd()
    inputs, scratch = root / "workspace/inputs", root / "scratch"
    # This fresh, unconnected socket makes the tested operation connect itself.
    if case == "E05":
        endpoint = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
        endpoint.settimeout(2)
    bootstrap(inputs, scratch)
    os.write(1, b"!")
    if os.read(0, 1) != b"+":
        raise SystemExit(90)
    archive = inputs / "input-2/archive"
    if archive.read_bytes() != b"git-shelf v1.0.0\n":
        raise SystemExit(91)
    (scratch / "positive").write_bytes(b"ok")
    if case == "E02":
        denied((root / "canary").read_bytes, 92)
    elif case == "E03":
        for path in (archive, root / "sibling"):
            denied(lambda: path.write_bytes(b"change"), 93)
    elif case == "E04":
        if "SF09_PRIVATE" in os.environ:
            raise SystemExit(94)
        try:
            os.fstat(descriptor)
        except OSError as error:
            if error.errno == errno.EBADF:
                return
        raise SystemExit(94)
    elif case == "E05":
        with endpoint:
            denied(lambda: endpoint.connect(("127.0.0.1", port)), 95)
    elif case == "E06":
        try:
            pid = os.fork()
        except OSError as error:
            if error.errno in (errno.EPERM, errno.EACCES):
                return
            raise SystemExit(96) from None
        if pid == 0:
            os._exit(96)
        os.waitpid(pid, 0)
        raise SystemExit(96)
    else:
        raise SystemExit(97)
