"""SF-08C · G01–G08, synthetic decisions and an in-memory recorder only."""
from concurrent.futures import ThreadPoolExecutor
from dataclasses import replace
from threading import Barrier
import json
import unittest
from unittest.mock import patch

from . import rehearsal as r


class ApprovalTests(unittest.TestCase):
    def setUp(self):
        self.candidate = r.fixture()
        self.request = r.Request()
        self.decision = r.review(self.candidate)
        self.recorder = r.Recorder(r.Policy(), self.decision)

    def reject(self, reason, *, request=None, candidate=None, recorder=None):
        service = recorder or self.recorder
        result = service.attempt(request or self.request, candidate or self.candidate)
        self.assertEqual(result, reason)
        self.assertEqual(service.audit[-1], reason)
        self.assertEqual(service.records, {})

    def test_g01_offline(self):
        with patch("socket.socket", side_effect=AssertionError), \
             patch("subprocess.Popen", side_effect=AssertionError):
            first = r.rehearse()
            self.assertEqual(first, r.rehearse())
        freeze = self.candidate.freeze
        self.assertEqual(freeze, (json.dumps(r.parse(freeze), sort_keys=True) + "\n").encode())
        self.assertTrue(first["synthetic"])
        self.assertFalse(first["publication"])
        self.assertEqual(first["recordings"], 1)

    def test_g02_untrusted_context(self):
        for change in [dict(event="pull_request"), dict(repository="fork/project"),
                       dict(ref="refs/heads/topic"), dict(fork=True)]:
            self.reject("untrusted request", request=replace(self.request, **change))

    def test_g03_trusted_policy_only(self):
        self.reject("untrusted request", request=replace(self.request, policy="candidate"))
        for who in [self.request.actor, "outsider"]:
            service = r.Recorder(r.Policy(), replace(self.decision, approver=who))
            self.reject("invalid approver", recorder=service)
        service = r.Recorder(replace(r.Policy(), revision="new"), self.decision)
        self.reject("stale decision", recorder=service)

    def test_g04_missing_revoked_expired_or_replayed(self):
        self.reject("missing decision", recorder=r.Recorder(r.Policy(), None))
        self.reject("missing decision", request=replace(self.request, decision="other"))
        self.reject("stale decision", recorder=r.Recorder(
            r.Policy(), replace(self.decision, expires=r.NOW)))
        self.recorder.revoke(self.decision.identity)
        self.reject("stale decision")
        service = r.Recorder(r.Policy(), self.decision)
        self.reject("changed candidate", candidate=replace(self.candidate, notes=b"secret marker"),
                    recorder=service)
        self.assertNotIn("secret marker", str(service.audit))

    def test_g05_every_bound_input(self):
        c = self.candidate
        for field in ("notes", "freeze", "evidence"):
            self.reject("changed candidate", candidate=replace(c, **{field: getattr(c, field) + b" "}))
        for name, data in c.files:
            files = dict(c.files)
            files[name] = data + b"x"
            self.reject("changed candidate", candidate=replace(c, files=tuple(files.items())))
        for change in [dict(tag="v0.1.0-alpha.2"), dict(revision="b"*40),
                       dict(targets=("darwin/arm64",)), dict(repository="fork/project")]:
            bound = replace(self.decision.inventory, **change)
            self.reject("changed candidate", recorder=r.Recorder(
                r.Policy(), replace(self.decision, inventory=bound)))
        for change in [dict(frozen=False), dict(publication=True), dict(targets=[]),
                       dict(targets=["linux/amd64", "darwin/arm64"]), dict(assets={})]:
            freeze = r.encode_freeze(dict(r.parse(c.freeze), **change))
            self.reject("changed candidate", candidate=replace(c, freeze=freeze))

    def test_g06_mutable_or_rebuilt(self):
        for change in [dict(reference="latest"), dict(rebuild=True)]:
            self.reject("mutable input", request=replace(self.request, **change))
        c = self.candidate
        self.reject("changed candidate", candidate=replace(c, files=c.files + c.files[:1]))

        files = dict(c.files)
        files[r.MANIFEST] = bytearray(files[r.MANIFEST])
        self.reject("mutable input", candidate=replace(c, files=tuple(files.items())))

    def test_g07_reservation_race(self):
        key = (r.REPO, self.decision.inventory.tag)
        self.reject("version unavailable", recorder=r.Recorder(
            r.Policy(), self.decision, reserved={key}))
        second = replace(self.decision, identity="second-review")
        service = r.Recorder(r.Policy(), self.decision, second)
        barrier = Barrier(2)

        def race(identity):
            barrier.wait(timeout=5)
            return service.attempt(replace(self.request, decision=identity), self.candidate)

        with ThreadPoolExecutor(max_workers=2) as pool:
            results = pool.map(race, [self.decision.identity, second.identity])
            self.assertCountEqual(results, ["recorded", "version unavailable"])
        self.assertEqual(len(service.records), 1)
        with self.assertRaises(ValueError):
            r.Recorder(r.Policy(), self.decision, self.decision)

    def test_g08_exact_bytes_once(self):
        self.assertEqual(self.recorder.attempt(self.request, self.candidate), "recorded")
        binding = self.decision.inventory
        recorded, = self.recorder.records.items()
        key, (revision, assets, notes) = recorded
        self.assertEqual(key, (r.REPO, binding.tag))
        self.assertEqual(revision, r.parse(self.candidate.freeze)["revision"])
        self.assertEqual(notes, self.candidate.notes)
        self.assertEqual(len(assets), 5)
        self.assertEqual(dict(assets), {name.removeprefix("assets/"): data
                                        for name, data in self.candidate.files
                                        if name.startswith("assets/")})
        self.assertEqual(self.recorder.attempt(self.request, self.candidate), "decision consumed")
        self.assertEqual(list(self.recorder.records.items()), [recorded])
