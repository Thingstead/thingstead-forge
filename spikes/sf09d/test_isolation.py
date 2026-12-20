"""Policy, admission and observation checks without native child launches."""
import errno
from pathlib import Path
import tempfile
import unittest
from unittest.mock import Mock, patch

from spikes.sf09d import isolation, probe


class IsolationTest(unittest.TestCase):
    def test_local_refusal_before_probe_or_listener(self):
        with tempfile.TemporaryDirectory() as folder, patch.dict("os.environ", {}, clear=True), \
                patch("subprocess.Popen") as child, patch("socket.socket") as listener:
            with self.assertRaisesRegex(RuntimeError, "backend-unavailable"):
                isolation.run(Path(folder))
            child.assert_not_called()
            listener.assert_not_called()

    def test_missing_input_or_io_error_never_counts_as_denial(self):
        for code in (errno.ENOENT, errno.EIO, errno.EBADF, errno.ETIMEDOUT):
            with self.subTest(code=code), self.assertRaises(SystemExit):
                probe.denied(Mock(side_effect=OSError(code, "injected")), 99)
        for code in (errno.EPERM, errno.EACCES):
            probe.denied(Mock(side_effect=OSError(code, "denied")), 99)
        with self.assertRaises(SystemExit):
            probe.denied(Mock(return_value=0), 99)

    def test_unknown_or_missing_guarantee_is_fatal(self):
        for result in (-1, 0):
            for name in (b"network-outbound", b"network-inbound", b"network-bind", b"process-fork",
                         b"process-exec*", b"process-exec-interpreter"):
                def check(pid, op, *args):
                    return result if op == name else 1
                with self.subTest(op=name, value=result), self.assertRaises(SystemExit):
                    probe.verify_restrictions(check)

    def test_external_observer_requires_positive_and_negative_evidence(self):
        root = Path("/synthetic")
        # The checks include both allowed and denied operations.
        for result in (-1, 0, 1):
            with self.subTest(value=result), self.assertRaises(RuntimeError):
                isolation.audit(Mock(return_value=result), 42, root)

    def test_audit_requires_every_kernel_observation(self):
        expected = [1, 1, 1, 1, 1, 0, 1, 1, 0]
        isolation.audit(Mock(side_effect=expected), 42, Path("/synthetic"))
        for index in range(len(expected)):
            varied = expected.copy()
            varied[index] = 1 - varied[index]
            with self.subTest(index=index), self.assertRaises(RuntimeError):
                isolation.audit(Mock(side_effect=varied), 42, Path("/synthetic"))

    def test_cleanup_failure_overrides_successful_probe(self):
        child = Mock(pid=42, returncode=0)
        child.stdout.read.return_value = b"!"
        child.communicate.return_value = (b"", b"")
        with patch.object(isolation, "require_host"), patch("subprocess.Popen", return_value=child), \
                patch("select.select", return_value=([child.stdout], [], [])), \
                patch("os.getpgid", create=True, return_value=42), patch.object(probe, "policy_check"), \
                patch.object(isolation, "audit"), patch.object(isolation, "cleanup", return_value="ok"), \
                patch.object(isolation, "gone", side_effect=[True, False]) as observed:
            with self.assertRaisesRegex(RuntimeError, "quarantine"):
                isolation.measure("E06", Path("/synthetic"))
            observed.assert_called_with(-42)
