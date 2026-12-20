"""Negative preflight checks. Never run a peer or create a process."""
from pathlib import Path
from tempfile import TemporaryDirectory
import unittest
from unittest.mock import patch

from spikes.sf09c.containment import launch, Unavailable


class Admission(unittest.TestCase):
    def test_unknown_case(self):
        with TemporaryDirectory() as tmp, patch("subprocess.Popen") as start:
            with self.assertRaises(ValueError):
                launch("external", Path(tmp))
            start.assert_not_called()

    def test_missing_backend(self):
        with TemporaryDirectory() as tmp, patch("subprocess.Popen") as start:
            with patch("sys.platform", "linux"), self.assertRaises(Unavailable):
                launch("golden", Path(tmp))
            start.assert_not_called()

    def test_failed_probe(self):
        with TemporaryDirectory() as tmp, patch("subprocess.Popen") as start:
            with patch("subprocess.run") as probe, self.assertRaises(Unavailable):
                probe.return_value.returncode = 71
                launch("golden", Path(tmp))
            start.assert_not_called()
