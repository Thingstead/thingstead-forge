"""Synthetic controls only. No listener, live logging, host policy or Forge."""
from datetime import datetime, timezone
import json
import os
import subprocess
import unittest
from unittest.mock import MagicMock, patch

from spikes.sf17b import run


class ObservationTests(unittest.TestCase):
    def setUp(self):
        self.start = 1700000000
        self.session = dict(name="s17abcdef1234", pid=47, parent=42, tcp=53000, udp=53001,
                            launched=self.start, released=self.start+1, reaped=self.start+4,
                            private="/outside/private", fixture="/demo/fixture")
        self.health = dict(started=self.start-1, stopped=self.start+5, ready=True, before=True,
                           after=True, dropped=0, policyBeforeLaunch=True)
        self.operations = [
            "network-outbound 127.0.0.1:53000",
            "network-outbound 127.0.0.1:53001",
            "file-read-data /outside/private",
            "file-write-data /demo/fixture",
        ]

    def record(self, operation, pid=47, offset=2):
        return json.dumps(dict(processImagePath="/kernel",
                               timestamp=datetime.fromtimestamp(self.start+offset, timezone.utc).isoformat(),
                               eventMessage=f"Sandbox: s17abcdef1234({pid}) deny(1) {operation}")).encode()

    def events(self):
        return [self.record(op) for op in self.operations]

    def test_m05_correlate_only_matching_denials(self):
        result = run.correlate(self.session, self.events())
        self.assertEqual(set(result), {"tcp", "udp", "private", "fixture"})
        self.assertNotIn("/outside", json.dumps(result))
        for bad in [self.record(self.operations[0], pid=46),
                    self.record(self.operations[0], offset=0),
                    self.record(self.operations[0], offset=5),
                    self.record("network-outbound 127.0.0.1:530001"),
                    self.record("file-read-data /outside/private2"),
                    self.record("file-write-data /demo/fixture").replace(b"kernel", b"someone"),
                    self.record(self.operations[0]).replace(b"abcdef", b"zzzzzz"),
                    b"ignored", b"{}", b"[]"]:
            with self.subTest(bad=bad):
                self.assertFalse(run.correlate(self.session, [bad]))

    def test_m05_filter_rejects_non_control_names(self):
        self.assertIn("s17abcdef1234(", run.predicate(self.session["name"]))
        for name in ("", "forge", "s17*", 's17" OR TRUEPREDICATE'):
            with self.assertRaises(RuntimeError):
                run.predicate(name)

    def test_m06_silent_or_unavailable_cannot_pass(self):
        self.assertFalse(run.covered(self.session, self.health, {}))
        events = run.correlate(self.session, self.events())
        for change in [dict(ready=None), dict(before=False), dict(after=False), dict(dropped=None),
                       dict(started=self.start+1), dict(stopped=self.start+3)]:
            self.assertFalse(run.covered(self.session, dict(self.health, **change), events))

    def test_m07_missing_private_or_write_control(self):
        for operation in self.operations[2:]:
            records = [self.record(op) for op in self.operations if op != operation]
            self.assertFalse(run.covered(self.session, self.health,
                                         run.correlate(self.session, records)))

    def test_m08_rejection_matrix(self):
        events = run.correlate(self.session, self.events())
        self.assertTrue(run.covered(self.session, self.health, events))
        self.assertFalse(run.covered(self.session, dict(self.health, policyBeforeLaunch=False), events))
        self.assertFalse(run.covered(self.session, dict(self.health, dropped=1), events))
        for change in [dict(pid=None), dict(parent=None), dict(parent=47)]:
            self.assertFalse(run.covered(dict(self.session, **change), self.health, events))
        self.assertFalse(run.covered(self.session, self.health, dict(events, tcp=[])))
        self.assertFalse(run.covered(self.session, self.health, dict(events, udp=events["udp"]*2)))
        self.assertTrue(run.fault_controls())

    def test_observer_health_does_not_imply_readiness(self):
        self.assertEqual(run.warmup(None), "unavailable")
        proc = MagicMock()
        self.assertEqual(run.warmup(proc), "exited")
        proc.wait.side_effect = subprocess.TimeoutExpired("log", 1)
        self.assertEqual(run.warmup(proc), "running, readiness unknown")

    def test_distinct_ports_and_bounded_collision_retries(self):
        with patch.object(run.socket, "socket") as factory:
            udp = factory.return_value.__enter__.return_value
            udp.getsockname.side_effect = [(run.LOCAL, port) for port in [42, 42, 43] + [42]*8]
            with run.datagrams(42) as listener:
                self.assertIs(udp, listener)
            self.assertEqual(factory.call_count, 3)
            with self.assertRaisesRegex(RuntimeError, "ambiguous"):
                with run.datagrams(42):
                    self.fail("unexpected listener")
            self.assertEqual(factory.return_value.__exit__.call_count, 11)

    def test_refuse_unsupported_host_before_controls(self):
        with patch.dict(os.environ, {}, clear=True), patch.object(run, "trial") as trial:
            with self.assertRaises(RuntimeError):
                run.run("a"*40, "macos26", "1")
            trial.assert_not_called()
