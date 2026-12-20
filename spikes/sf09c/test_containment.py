"""Negative preflight checks. Never run a peer or create a process."""
from pathlib import Path
from tempfile import TemporaryDirectory
import sys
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

    @unittest.skipUnless(sys.platform == "darwin", "macOS policy vocabulary")
    def test_exec_operations_are_queryable(self):
        import ctypes as c
        import os
        check = c.CDLL("/usr/lib/libsandbox.dylib").sandbox_check
        check.argtypes = [c.c_int, c.c_char_p, c.c_int]
        for op in (b"process-exec*", b"process-exec-interpreter"):
            self.assertIn(check(os.getpid(), op, 0), (0, 1))
