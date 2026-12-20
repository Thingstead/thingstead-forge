"""Offline durability tests. The shared adapter needs a disposable PostgreSQL instance."""
import json
import os
from pathlib import Path
import tempfile
import unittest

from . import run


class Recovery(unittest.TestCase):
    def exercise(self, backend):
        with tempfile.TemporaryDirectory() as root:
            out = Path(root) / "private"
            summaries = list(run.run(backend, out))
            self.assertEqual(len(summaries), {"local": 16, "shared": 22}[backend])
            self.assertEqual({s["mode"] for s in summaries}, {"individual", "organization"})
            for s in summaries:
                with self.subTest(**s):
                    folder = out / f"{s['id']}-{s['mode']}-{s['variation']}"
                    rows = json.loads((folder / "rows.json").read_bytes())
                    self.assertEqual(len(rows["operations"]), len(rows["spent"]))
                    self.assertEqual(len(rows["operations"]), len(rows["versions"]))
                    audit = [json.loads(line)["event"] for line in
                             (folder / "audit.jsonl").read_text().splitlines()]
                    if backend == "local":
                        self.assertEqual((folder / "trial.db").stat().st_mode & 0o777, 0o600)
                    if s["id"] == "R01":
                        self.assertEqual(audit.count("SQLITE_BUSY"), 1)
                    if s["id"] == "R04":
                        self.assertEqual(audit.count("checked-K"), 2)
                        self.assertEqual(audit.count("40001-at-commit"), 1)
                    if s["id"] == "R05":
                        self.assertEqual(len(rows["operations"]), 1)
                        self.assertEqual(s["claims"], 0)
                        self.assertFalse(rows["journal"])
                    if s["id"] == "R02":
                        self.assertEqual(audit, ["ENOSPC" if s["variation"] == "sync" else "SQLITE_FULL"])
                        self.assertFalse(rows["decisions"])
                        self.assertFalse(rows["objects"])
                    if s["id"] == "R07":
                        self.assertFalse(rows["operations"])
                        self.assertTrue(rows["decisions"])
                        self.assertEqual(len(rows["fences"]), 1)
                    self.assertTrue(s["synthetic"])

    def test_local(self):
        self.exercise("local")

    @unittest.skipUnless(os.environ.get("FORGE_TEST_PSQL"), "requires disposable PostgreSQL")
    def test_shared(self):
        self.exercise("shared")

    def test_object_loss_or_replacement_blocks_claim(self):
        from .fixtures import traces
        from .probes import Probe
        from .storage import Database

        _, _, _, trace = next(traces("local"))
        with tempfile.TemporaryDirectory() as root:
            folder = Path(root)
            with Database("local", folder).disposable() as db:
                probe = Probe(db, trace)
                self.assertEqual(probe.enroll(), "approved")
                obj = folder / ("object-" + probe.version)
                original = obj.read_bytes()
                obj.write_bytes(b"!" * len(original))
                self.assertEqual(probe.claim(), "hold")
                obj.unlink()
                self.assertEqual(probe.claim(), "hold")
                self.assertEqual(db.rows()["spent"], [])

    def test_private_object_installation_is_no_replace(self):
        from unittest.mock import patch
        from .storage import write_object

        with tempfile.TemporaryDirectory() as root:
            folder = Path(root)
            with patch("secrets.token_hex", return_value="fixed"):
                version, _, _ = write_object(folder, b"first")
                with self.assertRaises(FileExistsError):
                    write_object(folder, b"second")
            path = folder / ("object-" + version)
            self.assertEqual(path.read_bytes(), b"first")
            self.assertEqual(path.stat().st_mode & 0o777, 0o600)
            self.assertFalse(list(folder.glob("stage-*")))
