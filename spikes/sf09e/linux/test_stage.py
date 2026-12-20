"""The startup hook is the only difference between clean and planted inputs."""
from pathlib import Path
from tempfile import TemporaryDirectory
import unittest

from .check import stage


class StageTests(unittest.TestCase):
    def test_variants(self):
        with TemporaryDirectory() as temp:
            root = Path(temp)
            snapshots = []
            for planted in (False, True):
                context = root / str(planted)
                context.mkdir()
                snapshots.append(stage(context, Path(__file__), planted))
                self.assertTrue((context / "fixture/Forge Test/git-shelf").is_dir())
            clean, hooked = snapshots
            self.assertTrue(hooked.pop("Forge Test/git-shelf/.envrc"))
            self.assertEqual(clean, hooked)
