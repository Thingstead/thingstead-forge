"""SF-08D · synthetic release effects only."""
from concurrent.futures import ThreadPoolExecutor
from dataclasses import replace
from threading import Barrier
import unittest
from unittest.mock import patch

from . import publication as p
from . import rehearsal as c


class PublicationTests(unittest.TestCase):
    def test_o01_staging_conflict(self):
        for fault in ("missing", "extra", "rename", "bytes", "notes", "target", "tag", "owner"):
            with self.subTest(fault=fault):
                s = p.Simulation()
                with self.assertRaises(p.Interrupted):
                    s.resume(("before", "publish"))
                r = s.remote
                key = next(iter(r.assets))
                if fault == "missing":
                    r.assets.pop(key)
                elif fault == "extra":
                    r.assets["other"] = b"extra"
                elif fault == "rename":
                    r.assets["other"] = r.assets.pop(key)
                elif fault == "bytes":
                    r.assets[key] = b"x" * len(r.assets[key])
                else:
                    setattr(r, fault, "changed")
                with self.assertRaises(p.Halt):
                    s.resume()
                self.assertFalse(r.visible)
                self.assertEqual(len(r.writes), 7)

    def test_o02_all_crash_windows(self):
        for effect in p.Simulation().steps:
            for when in ("before", "after"):
                with self.subTest(when=when, effect=effect):
                    s = p.Simulation()
                    with self.assertRaises(p.Interrupted):
                        s.resume((when, effect))
                    self.assertEqual(s.intent, effect)
                    receipt = s.resume()
                    self.assertEqual(s.resume(), receipt)
                    self.assertEqual(s.remote.writes, list(s.steps))
                    self.assertEqual(s.recorder.audit, ["recorded"])

    def test_o02_race_and_stop(self):
        s = p.Simulation()
        barrier = Barrier(2)

        def worker(_):
            barrier.wait()
            return s.resume()

        with ThreadPoolExecutor(2) as pool:
            a, b = pool.map(worker, range(2))
        self.assertEqual(a, b)
        self.assertEqual(s.remote.writes, list(s.steps))
        for fault in ("starter", "revoked", "expired", "policy", "unknown", "main"):
            with self.subTest(fault=fault):
                s = p.Simulation()
                with self.assertRaises(p.Interrupted):
                    s.resume(("after", s.steps[1]))
                if fault == "starter":
                    s.remote.assets[s.steps[1]] = b""
                elif fault == "expired":
                    s.now = s.decision.expires
                elif fault == "policy":
                    s.policy = replace(s.policy, revision="changed")
                elif fault == "unknown":
                    s.remote.readable = False
                elif fault == "main":
                    s.main = "changed"
                else:
                    s.revoked = True
                with self.assertRaises(p.Halt):
                    s.resume()
                self.assertEqual(len(s.remote.writes), 2)

    def test_o02_replaced_remote_identity(self):
        for kind in ("release", "asset"):
            s = p.Simulation()
            with self.assertRaises(p.Interrupted):
                s.resume(("before", "tag"))
            if kind == "release":
                s.remote.release_id = "other"
            else:
                s.remote.asset_ids[s.steps[1]] = "other"
            with self.assertRaises(p.Halt):
                s.resume()
            self.assertFalse(s.remote.visible)

    def test_o03_fresh_downloads(self):
        s = p.Simulation()
        s.resume()
        for _ in range(2):
            report = s.observe()
            self.assertEqual(report["downloads"], s.decision.inventory.assets)
            self.assertEqual(report["status"], "verified")
        self.assertEqual(s.remote.reads, list(s.urls) * 2)
        self.assertEqual(len(set(s.urls)), 5)

    def test_o04_replaced_checksums(self):
        s = p.Simulation()
        s.resume()
        assets = s.remote.assets
        assets[next(k for k in assets if k.endswith(".tar.gz"))] = b"changed"
        assets["SHA256SUMS"] = c.sums({"assets/" + k: v for k, v in assets.items()})
        with patch.object(p, "replay", side_effect=AssertionError):
            self.assertEqual(s.observe()["status"], "warning")

    def test_o05_native_controls(self):
        self.check_rejections([f"V0{i}" for i in range(1, 9)])

    def test_o06_offline_source(self):
        self.check_rejections([f"S0{i}" for i in range(5, 9)])

    def check_rejections(self, cases):
        for case in cases:
            s = p.Simulation()
            s.resume()
            report = s.observe(fail=case)
            self.assertEqual(report["status"], "warning")
            self.assertEqual(report["failed"], case)

    def test_o07_incident(self):
        s = p.Simulation()
        receipt = s.resume()
        s.remote.assets.pop("SHA256SUMS")
        report = s.observe()
        self.assertEqual(report["status"], "warning")
        self.assertFalse(report["recommended"])
        self.assertTrue(report["newVersionRequired"])
        self.assertEqual(report["release"], receipt)
        self.assertEqual(s.observations, [report])
        self.assertEqual(len(report["observed"]), 4)
        self.assertEqual(s.correction(s.bound.tag), "version unavailable")
        self.assertEqual(s.correction("v0.1.0-alpha.2"), "new review required")
        self.assertEqual(s.remote.writes, list(s.steps))
        self.assertEqual(s.remote.tag, s.main)
        self.assertEqual(s.recorder.attempt(c.Request(), s.candidate), "decision consumed")

    def test_o08_offline_retrospective(self):
        with patch("socket.socket", side_effect=AssertionError), \
                patch("subprocess.Popen", side_effect=AssertionError):
            s = p.Simulation()
            policy = s.policy
            receipt = s.resume()
            a = s.observe()
            b = s.observe(retrospective=True)
            self.assertEqual(a, b)
            self.assertEqual(a["release"], receipt)
            self.assertEqual(len(a["cases"]), 12)
            self.assertEqual(len(s.lessons), 1)
            self.assertEqual(s.policy, policy)
            self.assertEqual(s.recorder.audit, ["recorded"])
            self.assertFalse(p.simulate()["publication"])

    def test_o05_o06_independent_replay(self):
        from pathlib import Path
        from tempfile import TemporaryDirectory
        from . import retention, verify

        with TemporaryDirectory() as tmp:
            root = Path(tmp)
            files = {k.removeprefix("linux_amd64-"): v for k, v in c.fixture().files}
            for key, data in files.items():
                path = root / "candidate" / key
                path.parent.mkdir(exist_ok=True, parents=True)
                path.write_bytes(data)
            pins = {k: c.sha(v) for k, v in files.items()}
            report = dict(assets=pins, revision="test", cases=verify.CASES, tests=["first"])
            (root / "observation.json").write_bytes(c.encode(report))

            def run(revision, folder, trusted, rehearsal):
                self.assertTrue(rehearsal)
                self.assertEqual(trusted, pins)
                self.assertEqual(verify.read(folder, pins), files)
                self.assertFalse(folder.is_relative_to(root))
                return dict(report, tests=["second"])

            with patch.object(retention, "validate", return_value=c.sha(c.encode(report))), \
                    patch.object(verify, "run", side_effect=run), patch.object(verify, "test_evidence"):
                self.assertEqual(p.roundtrip(root, "test")["downloads"], 5)
            with patch.object(retention, "validate", return_value=c.sha(c.encode(report))), \
                    patch.object(verify, "run", return_value=dict(report, cases=[])), \
                    patch.object(verify, "test_evidence"):
                with self.assertRaises(p.Halt):
                    p.roundtrip(root, "test")
