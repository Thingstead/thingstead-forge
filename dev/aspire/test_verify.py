import unittest
from unittest.mock import patch

import verify


class PreflightTests(unittest.TestCase):
    def test_no_side_effects(self):
        with patch("verify.docker") as engine:
            for case, variant in [("X1-02", "default"), ("X1-03", "image"),
                                  ("X1-03", "executable"), ("X1-04", "default")]:
                for launcher in verify.COMMANDS:
                    for backend in ("local", "shared"):
                        verify.trial("sha256:" + "a"*64, launcher, backend, case, variant, "a"*16)
            engine.assert_not_called()

    def test_cleanup_on_failure(self):
        with patch("verify.docker", return_value="f"*64), patch("verify.inspect_created", return_value=False), \
                patch("verify.cleanup") as cleanup:
            with self.assertRaisesRegex(RuntimeError, "isolation"):
                verify.trial("pin", "aspire", "shared", "X1-01", "default", "a"*16)
            cleanup.assert_called_once()

    def test_false_evidence(self):
        with patch("verify.docker", return_value="driver=ready"):
            with self.assertRaisesRegex(RuntimeError, "evidence"):
                verify.observe("name", "X1-01")
