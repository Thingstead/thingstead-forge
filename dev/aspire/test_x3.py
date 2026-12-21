"""Negative controls for publication evidence. No Docker access."""
import unittest

from verify_x3 import check_ledger, check_processes, matrix


class PublicationAssessment(unittest.TestCase):
    def test_scope(self):
        cells = {(r["id"], r["variation"], r["launcher"], r["mode"], r["backend"]) for r in matrix()}
        self.assertEqual(len(cells), 72)
        self.assertEqual({v for c, v, *_ in cells if c == "X3-02"}, {"repository", "installation"})

    def test_no_blind_retry(self):
        item = {"seq": 1, "action": "draft", "digest": "abc", "remote": "remote-1"}
        write = dict(item, kind="write")
        read = dict(item, kind="read")
        retire = dict(kind="retire", seq=0, action="", digest="", remote="")
        check_ledger(3, [item], [write, read, retire], "")
        for events in ([write, write, read, retire], [write, retire], [read, write, retire],
                       [write, dict(read, remote="foreign"), retire],
                       [write, read, retire, dict(item, kind="download")]):
            with self.assertRaises(RuntimeError):
                check_ledger(3, [item], events, "")

    def test_reader_lifetime(self):
        rows = [dict(role=role, event=event, pid=pid) for role, event, pid in [
            ("provider", "started", 2), ("broker", "started", 3), ("writer", "started", 4),
            ("writer", "exited", 4), ("broker", "exited", 3), ("provider", "retired", 2),
            ("observer", "exited", 5), ("provider", "exited", 2)]]
        check_processes(8, rows, [])
        for altered in (rows[:5] + rows[6:], rows[:6] + [dict(rows[6], pid=4)] + rows[7:],
                        rows[:3] + [rows[6]] + rows[3:6] + rows[7:]):
            with self.assertRaises(RuntimeError):
                check_processes(8, altered, [])

    def test_open_intent_stays_unconfirmed(self):
        from verify_x3 import check_effects
        item = dict(seq=1, action="draft", remote="remote-1", digest="abc")
        row = dict(item, epoch=1, operation="A", status="intent", remote="")
        signer = dict(pid=19, seq=1, action="draft")
        check_effects(5, [item], [row], [signer])
        for change in (dict(epoch=2), dict(status="confirmed"), dict(remote="remote-1"),
                       dict(digest="drift"), dict(operation="B")):
            with self.assertRaises(RuntimeError):
                check_effects(5, [item], [row | change], [signer])

    def test_corruption_must_be_detected(self):
        plan = [dict(seq=i, action=str(i), digest="exact", remote=f"remote-{i}") for i in range(1, 9)]
        events = [dict(item, kind=k) for item in plan for k in ("write", "read")]
        events.append(dict(kind="retire", seq=0, action="", digest="", remote=""))
        events += [dict(item, kind="download") for item in plan[1:6]]
        check_ledger(8, plan, events, "")
        with self.assertRaises(RuntimeError):
            check_ledger(7, plan, events, "changed")
        events[-5]["digest"] = "changed"
        check_ledger(7, plan, events, "changed")
        with self.assertRaises(RuntimeError):
            check_ledger(8, plan, events, "")
