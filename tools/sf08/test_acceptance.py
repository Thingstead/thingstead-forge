"""Synthetic dispatch inputs only. Never access Actions or run a candidate."""
from pathlib import Path
from tempfile import TemporaryDirectory
import unittest
from zipfile import ZipFile

from . import acceptance as a
from .candidate import sha


class Admission(unittest.TestCase):
    def setUp(self):
        temp = TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        self.root = Path(temp.name)
        self.path = self.root / "bundle.zip"
        self.meta = dict(id=12, expired=False, digest="sha256:" + "a"*64,
                         name="unsigned-linux-abc-23-1",
                         workflow_run=dict(id=23, head_branch="main", head_sha="abc"))
        self.run = dict(id=23, run_attempt=1, head_sha="abc", head_branch="main",
                        event="workflow_dispatch", conclusion="success",
                        path=".github/workflows/retain-linux-preview.yml")

    def test_origin(self):
        def check(meta, run):
            a.origin(meta, run, "abc", "12", "a"*64)
        check(self.meta, self.run)
        for change in (dict(expired=True), dict(id=13), dict(name="other"), dict(digest="")):
            with self.assertRaises(RuntimeError):
                check(dict(self.meta, **change), self.run)
        for key in self.run:
            with self.assertRaises(RuntimeError):
                check(self.meta, dict(self.run, **{key: None}))

    def test_exact_transport(self):
        for extra in ("../escape", "other", None):
            with ZipFile(self.path, "w") as archive:
                for name in a.NAMES:
                    archive.writestr(name, b"data")
                if extra:
                    archive.writestr(extra, b"data")
            digest = sha(self.path.read_bytes())
            with self.assertRaises(RuntimeError):
                a.unpack(self.path, "0"*64, self.root / "bad")
            if extra:
                with self.assertRaises(RuntimeError):
                    a.unpack(self.path, digest, self.root / "bad")
                self.assertFalse((self.root / "bad").exists())
            else:
                a.unpack(self.path, digest, self.root / "good")
                self.assertEqual((self.root / "good/observation.json").read_bytes(), b"data")


class Assembly(unittest.TestCase):
    def test_separate_reviewer_inputs(self):
        from . import candidate as c, test_retention, verify as v

        fixture = test_retention.Retention()
        fixture.setUpClass()
        fixture.setUp()
        self.addCleanup(fixture.doCleanups)
        revision = fixture.revision
        folder = fixture.root / "candidate"
        build = c.read_record(folder / "build.json")
        build["recipe"].update(dict.fromkeys(
            "image imageVersion os git python zlib archive build compiler dependencies".split(),
            "synthetic"))
        generation = build["generations"][0]
        row = dict(generation, status="qualified", evidence="native", reviewed=True,
                   cleanup="ok", observer=True, control=True, event="push", mode="standalone",
                   gates={f"Q{i:02}": "pass" for i in range(1, 13)})
        archives = {key: (folder / "assets" / c.filename(a.TAG[1:], key)).read_bytes()
                    for key in generation["archives"]}
        pin = dict(build=sha(c.encode(build)), qualification=sha(c.encode(row)),
                   cli=row["cliSHA256"], archive=row["archiveSHA256"])
        review = dict(main=revision, tag=a.TAG, frozen=False, usedTags=[], targets={v.TARGET: pin})
        digest = sha(c.encode(review))
        with TemporaryDirectory() as tmp:
            base = Path(tmp)
            c.write(base / "expected", revision, a.TAG[1:], [(row, build, archives)])
            pins = v.snapshot(base / "expected")
            expected = sha(c.encode(pins))
            for index, (first, last) in enumerate(((digest, expected), ("", expected), (digest, ""))):
                root = base / str(index)
                retained = root / "retained"
                retained.mkdir(parents=True)
                c.write(retained / "candidate", revision, a.TAG[1:],
                        [(c.read_record(folder / "qualification.json"), build, archives)],
                        rehearsal=True)
                report = dict(fixture.report, assets=v.snapshot(retained / "candidate"))
                (retained / "observation.json").write_bytes(c.encode(report))
                if index:
                    with self.assertRaises(RuntimeError):
                        a.stage(root, revision, row, review, first, pins, last)
                else:
                    a.stage(root, revision, row, review, first, pins, last)
                    v.inspect(v.read(root / "final", pins), revision, False)
                    self.assertEqual(report["assets"], v.snapshot(retained / "candidate"))
