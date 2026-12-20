"""Process-boundary transactions against generated fixture records only."""
import errno
import hashlib
import json
import os
import re
import sqlite3

from .fixtures import fixture
from .storage import Failure, TABLES, require, sync_dir, write_object


def append(root, name, value):
    with (root / name).open("a") as f:
        os.fchmod(f.fileno(), 0o600)
        print(json.dumps(value, sort_keys=True), file=f)
        f.flush()
        os.fsync(f.fileno())
    sync_dir(root)


def history(root, name):
    path = root / name
    return [json.loads(line) for line in path.read_text().splitlines()] if path.exists() else []


class Probe:
    def __init__(self, db, trace):
        self.db, self.root, self.trace = db, db.root, trace
        self.decision, self.op = trace["Decision"], trace["Operation"]
        self.reviewer, self.digest = trace["Reviewer"], trace["Digest"]
        # Only internally generated IDs and fixed strings reach SQL.
        for value in (self.op, self.decision, self.reviewer, self.digest, *trace["Effects"]):
            require(re.fullmatch(r"[a-zA-Z0-9./_-]+", value), "invalid synthetic ID")
        self.payload = json.dumps(dict(request=trace["Request"], presentation=trace["Presentation"],
                                       evidence=fixture()["Evidence"]), sort_keys=True).encode()

    def log(self, event):
        append(self.root, "audit.jsonl", dict(event=event, operation=self.op, decision=self.decision))

    def enroll(self, fault=""):
        try:
            version, digest, size = write_object(self.root, self.payload, full=fault == "sync")
        except OSError as exc:
            if fault != "sync" or exc.errno != errno.ENOSPC:
                raise
            self.log("ENOSPC")
            return "rollback"
        self.version = version
        with self.db.connect() as client:
            if fault == "commit":
                # Bound just this disposable file. Force SQLite's own SQLITE_FULL
                # after inserting both rows and before the commit can succeed.
                pages = int(client.execute("PRAGMA page_count")[0])
                client.execute(f"PRAGMA max_page_count={pages}")
            client.execute(self.db.begin)
            try:
                client.execute(f"""
                    INSERT INTO objects VALUES ('T','{version}','{digest}',{size});
                    INSERT INTO decisions VALUES ('T','{self.decision}','{version}',
                        '{self.reviewer}','{self.digest}',200)
                """)
                if fault == "commit":
                    client.execute("CREATE TABLE pressure (data blob); INSERT INTO pressure VALUES (zeroblob(1048576))")
                client.execute("COMMIT")
            except Failure as exc:
                if fault != "commit" or str(exc) != "SQLITE_FULL":
                    raise
                self.log("SQLITE_FULL")
                return "rollback"
        self.log("enrolled")
        return "approved"

    def eligible(self, client):
        rows = client.execute(f"""
            SELECT o.version,o.digest,o.size FROM decisions d JOIN objects o
            ON d.scope=o.scope AND d.version=o.version JOIN binding b ON d.scope=b.scope
            WHERE d.scope='T' AND d.decision='{self.decision}' AND d.digest='{self.digest}'
            AND d.reviewer='{self.reviewer}' AND d.expires>100 AND b.policy='policy1' AND b.owner='host1'
            AND NOT EXISTS (SELECT 1 FROM fences) AND NOT EXISTS (SELECT 1 FROM versions)
        """)
        if not rows:
            return False
        version, digest, size = rows[0].split("|")
        if version != self.version:
            return False
        path = self.root / ("object-" + version)
        if not path.is_file() or path.is_symlink():
            return False
        data = path.read_bytes()
        return (data == self.payload and len(data) == int(size)
                and hashlib.sha256(data).hexdigest() == digest)

    def stage(self, client, key="K"):
        require(key in ("K", "loser"), "unknown key")
        if not self.eligible(client):
            return False
        self.log("checked-" + key)
        client.execute(f"""
            INSERT INTO versions VALUES ('forge.invalid','17','v0.1.0-alpha.1','T','{self.decision}');
            INSERT INTO spent VALUES ('T','{self.decision}');
            INSERT INTO operations VALUES ('T','{self.op}','{self.decision}','{key}',1)
        """)
        return True

    def claim(self):
        with self.db.connect() as client:
            client.execute(self.db.begin)
            if not self.stage(client):
                client.execute("ROLLBACK")
                return "hold"
            client.execute("COMMIT")
        self.log("claimed")
        return "claimed"

    def contend(self):
        with self.db.connect() as winner, self.db.connect() as competitor:
            winner.execute(self.db.begin)
            require(self.stage(winner), "winner ineligible")
            try:
                competitor.execute(self.db.begin)
            except Failure as exc:
                require(str(exc) == "SQLITE_BUSY", "expected write conflict")
                self.log("SQLITE_BUSY")
            else:
                raise RuntimeError("competing writer entered")
            winner.execute("COMMIT")
        # The defeated process exited on SQLITE_BUSY. Retry once in a new one.
        with self.db.connect() as retry:
            retry.execute(self.db.begin)
            require(not self.stage(retry, "loser"), "second claim")
            retry.execute("ROLLBACK")
        self.log("claimed")
        return "claimed"

    def serialization(self):
        # A reads binding and writes spent. B reads spent and writes binding.
        # Both writes finish before B commits, forcing A's commit to abort.
        with self.db.connect() as a, self.db.connect() as b:
            a.execute(self.db.begin)
            b.execute(self.db.begin)
            require(b.execute("SELECT count(*) FROM spent") == ["0"], "dirty start")
            require(self.stage(a), "missing approval")
            b.execute("UPDATE binding SET owner=owner WHERE scope='T'; COMMIT")
            try:
                a.execute("COMMIT")
            except Failure as exc:
                require(str(exc) == "40001", "expected serialization failure")
                self.log("40001-at-commit")
            else:
                raise RuntimeError("no serialization failure at commit")
        rows = self.db.rows()
        require(not any(rows[k] for k in ("spent", "versions", "operations")), "partial claim")
        return self.claim()

    def foreign(self, variation):
        ref, action = variation.split("-")
        # Reference the victim by a known ID while authenticated as X.
        predicate = (f"o.version='{self.version}'" if ref == "object" else f"p.operation='{self.op}'")
        source = f"""
            FROM objects o JOIN decisions d ON o.scope=d.scope AND o.version=d.version
            JOIN operations p ON p.scope=d.scope AND p.decision=d.decision
            WHERE p.scope='X' AND {predicate}
        """
        commands = {
            "read": "SELECT o.digest " + source,
            "claim": "INSERT INTO operations SELECT p.scope,'other',d.decision,'other',1 " + source
                     + " RETURNING operation",
            "append": "INSERT INTO journal SELECT p.scope,p.operation,1,'unauthorized' " + source
                      + " RETURNING operation",
        }
        before = self.db.rows()
        result = self.db.query(commands[action])
        require(not result and self.db.rows() == before, "foreign access")
        self.log("denied-" + variation)
        return "reject"

    def record(self):
        for i, effect in enumerate(self.trace["Effects"]):
            seq = 2 * i + 1
            self.db.query(f"INSERT INTO journal VALUES ('T','{self.op}',{seq},'intent-{effect}')")
            append(self.root, "remote.jsonl", dict(operation=self.op, effect=effect))
            if len(self.trace["Effects"]) == 1:
                break
            self.db.query(f"INSERT INTO journal VALUES ('T','{self.op}',{seq+1},'confirmed-{effect}')")
        self.log("sent")

    def failover(self, stopped=False, no_flight=False):
        with self.db.connect() as client:
            client.execute(self.db.begin)
            last = client.execute(f"SELECT event FROM journal WHERE scope='T' AND operation='{self.op}' ORDER BY seq DESC LIMIT 1")
            if not stopped or not no_flight or not last or last[0].startswith("intent-"):
                client.execute("ROLLBACK")
                self.log("unfenced")
                return "hold"
            client.execute(f"UPDATE operations SET generation=generation+1 WHERE scope='T' AND operation='{self.op}'; COMMIT")
            return "owned"

    def checkpoint(self):
        if self.db.backend == "local":
            (self.root / "before.db").touch(mode=0o600, exist_ok=False)
            with sqlite3.connect(self.db.path) as source, sqlite3.connect(self.root / "before.db") as backup:
                source.backup(backup)
            source.close()
            backup.close()
        else:
            sql = ";".join(f"CREATE TABLE before_{k} AS SELECT * FROM {k}" for k in TABLES)
            self.db.query(f"{self.db.begin}; {sql}; COMMIT")
        self.log("checkpoint")

    def restore(self):
        # No writer runs during restoration. Install a durable fence before
        # opening the restored state for any dispatch attempt.
        fence = "INSERT INTO fences VALUES ('T','unreconciled')"
        if self.db.backend == "local":
            with sqlite3.connect(self.root / "before.db") as backup:
                backup.execute(fence)
            backup.close()
            os.replace(self.root / "before.db", self.db.path)
            sync_dir(self.root)
        else:
            clear = ";".join(f"DELETE FROM {k}" for k in reversed(TABLES))
            load = ";".join(f"INSERT INTO {k} SELECT * FROM before_{k}" for k in TABLES)
            self.db.query(f"{self.db.begin}; {clear}; {load}; {fence}; COMMIT")
        self.log("restored-disabled")
        return self.claim()

    def migrate(self, field):
        require(field in ("owner", "policy"), "invalid migration")
        with self.db.connect() as client:
            client.execute(self.db.begin)
            result = client.execute(f"""
                UPDATE binding SET {field}='replacement' WHERE scope='T'
                AND NOT EXISTS (SELECT 1 FROM operations WHERE scope='T') RETURNING scope
            """)
            client.execute("COMMIT")
        return "migrated" if result else "hold"
