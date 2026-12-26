"""Offline controls. No hosted access or external execution."""
from pathlib import Path
import os
from subprocess import CompletedProcess
import tempfile
import unittest
from unittest.mock import patch

from spikes.sf09e import platforms as p


class Platforms(unittest.TestCase):
    def test_refusal_requires_exact_streams_and_code(self):
        for command, message in p.REFUSAL.items():
            p.check_refusal(command, (3, b"", message))
            for change in [(2, b"", message), (3, b"x", message),
                           (3, b"", b""), (3, b"", message + b"secret")]:
                with self.assertRaises(RuntimeError):
                    p.check_refusal(command, change)

    def test_windows_integrity(self):
        for groups in [b"", b"S-1-16-12288", b"S-1-16-16384", b"S-1-16-81920",
                       b"S-1-16-8192 S-1-16-12288"]:
            self.assertFalse(p.medium(groups))
        self.assertTrue(p.medium(b'"label","S-1-16-8192","other"'))

    def test_absent_boundary(self):
        with tempfile.TemporaryDirectory() as folder:
            image = Path(folder) / "image"
            image.write_bytes(b"test data")
            with patch.object(p, "unprivileged", return_value=False), \
                    patch.object(p, "exercise") as exercise, patch.object(p, "catalogs") as catalogs:
                row = p.run(image, windows=True)
            exercise.assert_not_called()
            catalogs.assert_not_called()
            self.assertEqual(set(row["gates"].values()), {"pending"})

    def test_fallback_rejects_changed_baseline(self):
        with tempfile.TemporaryDirectory() as folder:
            with self.assertRaises(RuntimeError):
                p.fallback(Path(folder), lambda: b"changed", b"baseline")
            p.fallback(Path(folder), lambda: b"baseline", b"baseline")

    def test_windows_refusals_are_not_support(self):
        def respond(args, **kwargs):
            kind = args[1]
            if args[-1] == "--help":
                command = " ".join(args[1:-1])
                output = b"".join(f"Usage: thingstead-forge {cmd} args\n".encode()
                                  for cmd in ([command] if command else
                                              ["explain", "discover", "mcp serve", "recall", "init"]))
                return CompletedProcess(args, 0, output, b"")
            return CompletedProcess(args, 3, b"", p.REFUSAL[kind])

        with tempfile.TemporaryDirectory() as folder:
            image = Path(folder) / "image"
            image.write_bytes(b"test data")
            with patch.dict(os.environ, {"SystemRoot": folder}), \
                    patch.object(p, "unprivileged", return_value=True), \
                    patch.object(p, "catalogs", return_value={}), \
                    patch.object(p.subprocess, "run", side_effect=respond):
                row = p.run(image, windows=True)
            self.assertEqual(row["fallback"], "same-refusal")
            self.assertEqual(row["gates"]["Q09"], "pass")
            for name in ("Q05", "Q06", "Q07"):
                self.assertEqual(row["gates"][name], "unsupported")
            self.assertFalse(row["networkMonitor"])
            self.assertEqual(row["hookVariants"], 2)
