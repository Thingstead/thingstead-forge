"""Negative controls for the independent assessor. No service or Docker needed."""
import unittest

from verify_x2 import assess, check_trace, matrix, sha


class Assessment(unittest.TestCase):
    def test_coverage(self):
        rows = list(matrix())
        cells = {(r["launcher"], r["backend"], r["mode"], r["id"]) for r in rows}
        self.assertEqual(len(rows), 56)
        self.assertEqual(len(cells), 56)
        for _, backend, _, case in cells:
            self.assertNotIn((case, backend), {("X2-07", "shared"), ("X2-08", "local")})

    def test_client_order(self):
        grant = ["submit:pending", "approve:approved"]
        check_trace(4, grant + ["claim:denied", "claim:claimed"])
        for case, history in [(4, ["claim:claimed"] * 2), (5, ["claim:lost", "claim:claimed"]),
                              (6, ["claim:denied"]), (8, ["claim:claimed"])]:
            with self.assertRaises(RuntimeError):
                check_trace(case, grant + history)

    def test_cannot_pass_by_label(self):
        trial = dict(id="X2-01", mode="individual", backend="local", run="a", expected="pending")
        h = sha(b"request")
        report = dict(trial, digest=h, proof="reopened", epoch=2, retries=0, result="pending",
                      reviewer="Ari", trace=["submit:pending", "lookup:pending"])
        oracle = dict(Request="other", Presentation="other", Reviewer="Ari")
        db = dict(state=[dict(run_id="a", mode="individual", schema_version=1, policy=1)],
                  proposals=[dict(id="request", presentation="request", digest=h, status="pending")],
                  objects=[dict(name="recipe", digest=h, version=h, proposal="request")],
                  decisions=[], revocations=[], reservations=[], consumptions=[], journal=[],
                  outbox=[], receipts=[])
        pins = {"recipe": h}
        assess(report, db, {h: h}, "", oracle, pins, trial)
        for data, files in [(db, {}), (db, {h: "changed"}), (dict(db, reservations=[{}]), {h: h}),
                            (dict(db, objects=[]), {h: h}), (dict(db, journal=[{}]), {h: h})]:
            with self.assertRaises(RuntimeError):
                assess(report, data, files, "", oracle, pins, trial)
