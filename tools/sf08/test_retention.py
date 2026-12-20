"""Check retention boundaries locally without uploading anything."""
from pathlib import Path
from tempfile import TemporaryDirectory
import unittest

from . import retention, test_verify, verify
from .candidate import encode


class Retention(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        test_verify.FinalBytes.setUpClass()
        cls.inputs = test_verify.FinalBytes.files
        cls.revision = test_verify.FinalBytes.revision

    def setUp(self):
        tmp = TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root = Path(tmp.name)
        for name, data in self.inputs.items():
            path = self.root / "candidate" / name
            path.parent.mkdir(parents=True, exist_ok=True)
            path.write_bytes(data)
        self.report = dict(
            revision=self.revision, target=verify.TARGET, rehearsal=True, frozen=False,
            publication=False, cleanup="ok", cases=verify.CASES, controls=verify.CONTROLS,
            variants=["clean", "hooks", "rebuilt"], demo=verify.DEMO,
            tests=[f"ok\tgithub.com/Thingstead/thingstead-forge/internal/{p}\t0.001s"
                   for p in verify.PACKAGES],
            assets=verify.snapshot(self.root / "candidate"), contributor="e" * 64,
            distribution=verify.parse(self.inputs["qualification.json"])["cliSHA256"])

    def validate(self, **changes):
        (self.root / "observation.json").write_bytes(encode(dict(self.report, **changes)))
        retention.validate(self.root, self.revision)

    def test_rehearsal_only(self):
        self.validate()
        for change in (dict(frozen=True), dict(publication=True), dict(rehearsal=False),
                       dict(cleanup="pending"), dict(assets={}), dict(tests=[]),
                       dict(distribution="0"*64), dict(extra="unreviewed")):
            with self.subTest(change=change), self.assertRaises(RuntimeError):
                self.validate(**change)

    def test_unexpected_uploads(self):
        extra = self.root / "private.txt"
        extra.write_text("sentinel")
        with self.assertRaises(RuntimeError):
            self.validate()
        extra.unlink()
        extra.symlink_to(self.root / "candidate/build.json")
        with self.assertRaises(RuntimeError):
            self.validate()
