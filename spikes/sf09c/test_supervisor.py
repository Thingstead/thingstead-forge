"""In-process deadline and framing controls. No child is started here."""
import os
import selectors
import unittest
from contextlib import ExitStack
from time import monotonic
from types import SimpleNamespace
from unittest.mock import Mock, patch

from spikes.sf09b.host import GOLDEN, LIMIT, Refusal, encode
from spikes.sf09c.supervisor import Channel, cleanup, dialogue


class PipeTest(unittest.TestCase):
    def setUp(self):
        stack = ExitStack()
        self.addCleanup(stack.close)

        def pipe():
            r, w = os.pipe()
            return (stack.enter_context(os.fdopen(r, "rb", 0)),
                    stack.enter_context(os.fdopen(w, "wb", 0)))

        self.requests, stdin = pipe()
        stdout, self.responses = pipe()
        stderr, self.errors = pipe()
        child = SimpleNamespace(stdin=stdin, stdout=stdout, stderr=stderr)
        selector = stack.enter_context(selectors.DefaultSelector())
        self.channel = Channel(child, selector)

    def test_blocked_write(self):
        with self.assertRaisesRegex(Refusal, "timeout"):
            self.channel.send(b"x" * (2 * LIMIT), monotonic() + 0.05)

    def test_truncated(self):
        self.responses.write(b'{"partial"')
        self.responses.close()
        with self.assertRaisesRegex(Refusal, "protocol"):
            self.channel.line(monotonic() + 1)

    def test_empty_exit(self):
        self.responses.close()
        with self.assertRaisesRegex(Refusal, "exit"):
            self.channel.line(monotonic() + 1)

    def test_two_replies_one_read(self):
        pair = [encode(GOLDEN[i]) for i in (8, 9)]
        self.responses.write(b"".join(pair))
        for line in pair:
            self.assertEqual(self.channel.line(monotonic() + 1), line)

    def test_partial_output_does_not_extend_deadline(self):
        self.responses.write(b"{")
        self.errors.write(b"private text")
        with self.assertRaisesRegex(Refusal, "timeout"):
            self.channel.line(monotonic() + 0.05)
        self.assertEqual(self.channel.stderr_bytes, 12)

    def test_stderr_accumulates_across_reads(self):
        for _ in range(8):
            self.errors.write(b"x" * 1024)
            self.channel.pump(monotonic() + 1)
        self.assertEqual(self.channel.stderr_bytes, 8192)
        self.errors.write(b"x")
        with self.assertRaisesRegex(Refusal, "limit"):
            self.channel.pump(monotonic() + 1)

    def test_frame_boundary_in_fragments(self):
        for _ in range(64):
            self.responses.write(b" " * 1024)
            self.channel.pump(monotonic() + 1)
        self.responses.write(b"\n")
        self.assertEqual(len(self.channel.line(monotonic() + 1)), LIMIT + 1)
        self.channel.buffer.extend(b" " * LIMIT)
        self.responses.write(b"x")
        with self.assertRaisesRegex(Refusal, "limit"):
            self.channel.line(monotonic() + 1)

    def test_cleanup_during_exit(self):
        # Darwin can refuse a group signal while the leader is exiting.
        child = SimpleNamespace(pid=12345, poll=Mock(side_effect=[None, 1]))
        with patch("os.killpg", side_effect=[PermissionError, ProcessLookupError]):
            self.assertEqual(cleanup(child), "ok")
            self.assertEqual(child.poll.call_count, 2)

    def test_cleanup_after_parent_exit(self):
        child = SimpleNamespace(pid=12345, poll=lambda: 0)
        with patch("os.killpg", side_effect=[None, None, ProcessLookupError]) as signal_group:
            self.assertEqual(cleanup(child), "ok")
            self.assertEqual(signal_group.call_count, 3)


class DialogueTest(unittest.TestCase):
    def test_timeout_preserved_when_cancel_fails(self):
        channel = Mock()
        channel.line.side_effect = [encode(GOLDEN[1]), Refusal("timeout"), Refusal("exit")]
        report = dict(cancelGraceMs=0)
        with self.assertRaisesRegex(Refusal, "timeout"):
            dialogue(channel, report, monotonic() + 30)
        self.assertTrue(report["cancelSent"])
        self.assertEqual(report["phase"], "invoke")
        self.assertIn(b'"requestId":"r2"', channel.send.call_args.args[0])

    def test_late_success_never_reaches_shutdown(self):
        channel = Mock()
        late = dict(GOLDEN[3], id="r4", result=dict(GOLDEN[3]["result"], attempt="a4"))
        channel.line.side_effect = [encode(f) for f in (GOLDEN[1], GOLDEN[3], GOLDEN[5], late)]
        report = dict(cancelGraceMs=0)
        with self.assertRaisesRegex(Refusal, "protocol"):
            dialogue(channel, report, monotonic() + 30)
        self.assertEqual(report["phase"], "cancel")
        self.assertEqual(channel.send.call_count, 5)
        channel.finish.assert_not_called()
