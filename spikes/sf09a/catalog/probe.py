"""Independent SF-09A process and storage checks for one native catalog binary."""

import hashlib
import json
import os
from pathlib import Path
import shutil
import sqlite3
import statistics
import subprocess
import sys
import tempfile
import threading
import time
from contextlib import closing

SF04 = Path(__file__).resolve().parents[3] / "docs/bootstrap/sf-04"
FORMULA = next(
    item["formula"].encode()
    for item in json.loads((SF04 / "cases.json").read_bytes())
    if item["id"] == "matching"
)
RELATION = json.loads((SF04 / "matched.json").read_bytes())["relationships"][0]
A = b"git-shelf v1.0.0\n"
B = b"git-shelf v1.0.1\n"


def require(condition, message):
    if not condition:
        raise RuntimeError(message)


def digest(data):
    return hashlib.sha256(data).hexdigest()


def launch(command, options, error=None):
    """Measure individual children. Never report a cumulative RSS high-water mark."""
    peak = None
    start = time.monotonic_ns()
    with subprocess.Popen(command, stdin=subprocess.DEVNULL, **options) as child:
        try:
            if sys.platform in ("linux", "darwin"):
                # wait4 must reap the process before subprocess does. Output from
                # this fixed command is small. A blocked pipe hits the same bound.
                while True:
                    pid, status, usage = os.wait4(child.pid, os.WNOHANG)
                    if pid:
                        child.returncode = os.waitstatus_to_exitcode(status)
                        peak = usage.ru_maxrss * (1024 if sys.platform == "linux" else 1)
                        break
                    if time.monotonic_ns() - start > 5_000_000_000:
                        raise TimeoutError("catalog timeout")
                    time.sleep(0.0005)
            stdout, stderr = child.communicate(timeout=5)
        finally:
            if child.returncode is None:
                child.kill()
                child.wait()
    ms = (time.monotonic_ns() - start) / 1e6
    if error:
        require(child.returncode == 1 and not stdout and stderr == error + b"\n", error)
        return ms
    require(child.returncode == 0 and not stderr, "unexpected catalog failure")
    return json.loads(stdout), {"ms": ms, "peakBytes": peak}


def interrupt(command, options):
    with subprocess.Popen(command, stdin=subprocess.PIPE, **options) as writer:
        deadline = threading.Timer(5, writer.kill)
        deadline.start()
        try:
            require(writer.stdout.readline() == b"ready\n", "missing transaction checkpoint")
            require(writer.poll() is None, "writer exited before kill")
            writer.kill()
            require(writer.wait(timeout=5) != 0, "writer committed")
        finally:
            deadline.cancel()
            writer.kill()
            writer.wait()


def trial(binary, case, root):
    home = root / "home"
    home.mkdir()
    env = {k: os.environ[k] for k in ("SystemRoot", "WINDIR") if k in os.environ}
    env.update(HOME=str(home), USERPROFILE=str(home), TMPDIR=str(root),
               TEMP=str(root), TMP=str(root), PATH="")
    options = dict(cwd=root, env=env, stdout=subprocess.PIPE, stderr=subprocess.PIPE)
    db = root / "catalog.db"
    formula = root / "homebrew-tap/Formula/git-shelf.rb"
    archive = root / "git-shelf/git-shelf.tar.gz"
    formula.parent.mkdir(parents=True)
    archive.parent.mkdir()
    formula.write_bytes(FORMULA)
    archive.write_bytes(A)
    put = [binary, "put", db, formula, archive]
    read = [binary, "read", db]
    original, write_stats = launch(put, options)
    require(original["schema"] == 1 and original["generation"] == 1, "generation")
    require(original["formulaSHA256"] == digest(FORMULA), "formula revision")
    require(original["payloadSHA256"] == digest(A), "payload revision")
    require(original["relationship"] == RELATION, "relationship")
    require(original["integrity"] == "ok", "integrity")
    require(original["sourceID"] and original["compileOptions"], "missing build data")
    reopened, read_stats = launch(read, options)
    require(reopened == original, "reopen mismatch")
    if case == "B08":
        return {"put": write_stats, "read": read_stats}
    if case == "B01":
        with closing(sqlite3.connect(db)) as oracle:
            require(oracle.execute("PRAGMA user_version").fetchone() == (1,), "schema")
            rows = oracle.execute("SELECT generation, formula, payload, relationship FROM catalog").fetchall()
            require(len(rows) == 1 and rows[0][:3] == (1, digest(FORMULA), digest(A)), "stored row")
            require(json.loads(rows[0][3]) == RELATION, "stored relationship")
        return original
    if case == "B02":
        return reopened["payloadSHA256"]
    archive.write_bytes(B)
    if case == "B04":
        expected = dict(original, generation=2, payloadSHA256=digest(B))
        require(expected["payloadSHA256"] != digest(A), "expected mismatch")
        require(launch(put, options)[0] == expected, "update")
        require(launch(read, options)[0] == expected, "reopen B")
        return expected["payloadSHA256"]
    if case == "B07":
        copy = root / "future.db"
        shutil.copyfile(db, copy)
        with closing(sqlite3.connect(copy)) as oracle:
            oracle.execute("PRAGMA user_version=2")
        before = digest(copy.read_bytes())
        for command in ([binary, "read", copy], [binary, "put", copy, formula, archive]):
            launch(command, options, b"unsupported schema")
            require(digest(copy.read_bytes()) == before, "modified newer database")
        return before
    if case == "B05":
        interrupt([binary, "hold", db, formula, archive], options)
        result = "intact after kill"
    elif case == "B06":
        with closing(sqlite3.connect(db)) as oracle:
            oracle.execute("BEGIN IMMEDIATE")
            elapsed = launch(put, options, b"busy")
            require(240 <= elapsed < 2000, "busy timeout")
            oracle.rollback()
        result = {"busyMs": elapsed}
    else:
        raise ValueError(case)
    require(launch(read, options)[0] == original, "partial update")
    return result


def probe(binary):
    def run(case):
        with tempfile.TemporaryDirectory(prefix="Forge Test ") as temp:
            return trial(binary, case, Path(temp).resolve())

    report = {case: run(case) for case in ("B01", "B02", "B04", "B05", "B06", "B07")}
    samples = [run("B08") for _ in range(10)]
    elapsed = [s["put"]["ms"] + s["read"]["ms"] for s in samples]
    report["B08"] = {"samples": samples, "firstMs": elapsed[0],
                     "medianRemainingMs": statistics.median(elapsed[1:])}
    return report


if __name__ == "__main__":
    print(json.dumps(probe(Path(sys.argv[1]).resolve(strict=True))))
