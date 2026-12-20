"""Disposable recovery adapters. SQL and identifiers are private fixture data only."""
from contextlib import contextmanager
import errno
import hashlib
import os
from pathlib import Path
import secrets
import subprocess
import sys
import threading
import queue

TABLES = ("objects", "decisions", "versions", "spent", "operations", "journal", "fences")
DDL = """
CREATE TABLE objects (scope text, version text, digest text, size integer, PRIMARY KEY(scope,version));
CREATE TABLE decisions (scope text, decision text, version text, reviewer text, digest text, expires integer,
 PRIMARY KEY(scope,decision), FOREIGN KEY(scope,version) REFERENCES objects(scope,version));
CREATE TABLE versions (host text, repo text, tag text, scope text, decision text,
 PRIMARY KEY(host,repo,tag), UNIQUE(scope,decision), FOREIGN KEY(scope,decision) REFERENCES decisions(scope,decision));
CREATE TABLE spent (scope text, decision text, PRIMARY KEY(scope,decision),
 FOREIGN KEY(scope,decision) REFERENCES versions(scope,decision));
CREATE TABLE operations (scope text, operation text, decision text, claim_key text, generation integer,
 PRIMARY KEY(scope,operation), UNIQUE(scope,decision), UNIQUE(scope,claim_key),
 FOREIGN KEY(scope,decision) REFERENCES spent(scope,decision));
CREATE TABLE journal (scope text, operation text, seq integer, event text,
 PRIMARY KEY(scope,operation,seq), FOREIGN KEY(scope,operation) REFERENCES operations(scope,operation));
CREATE TABLE fences (scope text PRIMARY KEY, reason text);
CREATE TABLE binding (scope text PRIMARY KEY, owner text, policy text);
INSERT INTO binding VALUES ('T','host1','policy1');
"""


def require(condition, message):
    if not condition:
        raise RuntimeError(message)


class Failure(Exception):
    """Expected database fault, identified by SQLite name or SQLSTATE."""


class Client:
    def __init__(self, command):
        self.process = subprocess.Popen(command, stdin=subprocess.PIPE, stdout=subprocess.PIPE,
                                        stderr=subprocess.PIPE, text=True)
        self.lines = queue.Queue()
        self.reader = threading.Thread(target=self._read, daemon=True)
        self.reader.start()

    def _read(self):
        for line in self.process.stdout:
            self.lines.put(line.rstrip("\n"))
        self.lines.put(None)

    def execute(self, sql):
        # A result marker allows two independent transactions to stay open at
        # a deterministic barrier. All SQL in this spike uses fixed literals.
        end = secrets.token_hex(16)
        self.process.stdin.write(sql.replace("\n", " ") + f"; SELECT '{end}';\n")
        self.process.stdin.flush()
        rows = []
        while True:
            row = self.lines.get(timeout=20)
            if row is None:
                error = self.process.stderr.read()
                for code in ("SQLITE_BUSY", "SQLITE_FULL", "40001"):
                    if code in error:
                        raise Failure(code)
                raise RuntimeError("disposable SQL client terminated unexpectedly")
            if row == end:
                return rows
            rows.append(row)

    def close(self):
        p = self.process
        try:
            p.stdin.close()
            p.wait(timeout=10)
        except (BrokenPipeError, subprocess.TimeoutExpired):
            p.kill()
            p.wait()
        finally:
            self.reader.join(timeout=2)
            p.stdout.close()
            p.stderr.close()


class Database:
    def __init__(self, backend, root):
        self.root = root
        self.backend = backend
        self.schema = "trial_" + secrets.token_hex(12)
        self.path = root / "trial.db"
        if backend == "shared":
            wrapper = Path(os.environ["FORGE_TEST_PSQL"])
            require(wrapper.is_absolute() and wrapper.is_file(), "need disposable psql wrapper")
            self.command = [str(wrapper), "-X", "-qAt", "-v", "ON_ERROR_STOP=1", "-v", "VERBOSITY=verbose"]
            self.begin = "BEGIN ISOLATION LEVEL SERIALIZABLE"
        else:
            require(backend == "local", "unknown backend")
            self.path.touch(mode=0o600, exist_ok=False)
            self.command = [sys.executable, "-I", str(Path(__file__).with_name("sqlite_client.py")), str(self.path)]
            self.begin = "BEGIN IMMEDIATE"

    @contextmanager
    def connect(self, setup=False):
        client = Client(self.command)
        try:
            if self.backend == "shared" and not setup:
                client.execute(f"SET search_path TO {self.schema}; SET statement_timeout='10s'")
            yield client
        finally:
            client.close()

    def query(self, sql):
        with self.connect() as client:
            return client.execute(sql)

    @contextmanager
    def disposable(self):
        if self.backend == "shared":
            with self.connect(setup=True) as client:
                client.execute(f"CREATE SCHEMA {self.schema}")
        try:
            self.query(DDL)
            yield self
        finally:
            if self.backend == "shared":
                with self.connect(setup=True) as client:
                    client.execute(f"DROP SCHEMA {self.schema} CASCADE")
                    require(client.execute(f"SELECT count(*) FROM pg_namespace WHERE nspname='{self.schema}'") == ["0"],
                            "schema cleanup incomplete")

    def rows(self):
        with self.connect() as client:
            return {name: client.execute(f"SELECT * FROM {name} ORDER BY 1,2") for name in TABLES}


def sync_dir(root):
    fd = os.open(root, os.O_RDONLY)
    try:
        os.fsync(fd)
    finally:
        os.close(fd)


def write_object(root, payload, full=False):
    """File adapter and versioned private object stand-in for shared trials."""
    version = secrets.token_hex(16)
    staging = root / ("stage-" + version)
    final = root / ("object-" + version)
    try:
        with staging.open("xb") as stream:
            os.fchmod(stream.fileno(), 0o600)
            stream.write(payload)
            stream.flush()
            if full:
                raise OSError(errno.ENOSPC, "injected before object sync")
            os.fsync(stream.fileno())
        os.link(staging, final)
    finally:
        staging.unlink(missing_ok=True)
    sync_dir(root)
    digest = hashlib.sha256(payload).hexdigest()
    require(final.read_bytes() == payload, "object readback mismatch")
    return version, digest, len(payload)
