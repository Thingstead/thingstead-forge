import unittest
import verify_x4 as x


class ReplayTests(unittest.TestCase):
    def test_coverage(self):
        trials = x.matrix()
        for launcher in x.COMMANDS:
            subset = [t for t in trials if t['launcher'] == launcher]
            self.assertEqual(166, len({(t['id'], t['backend'], t['mode']) for t in subset}))
            self.assertEqual(48, len({t['id'] for t in subset}))
        self.assertEqual(len(trials), len({t['run'] for t in trials}))

    def test_corruption(self):
        plan = x.matrix()
        packet = [dict(t, **x.expected(t), cleanup='clean') for t in plan]
        x.check_packet(plan, packet)
        x.controls(plan, packet)

    def test_unverified_ledger(self):
        from replay_remote import check_provider
        draft = dict(seq=1, action="draft", digest="pin", remote="remote-1")
        events = [dict(draft, kind=k) for k in ("write", "unavailable", "unavailable")]
        events.append(dict(seq=0, action="", digest="", remote="", kind="retire"))
        check_provider("R06", [draft], events)
        for bad in (events[1:], events[:1] + events, [events[0], dict(draft, kind="read")] + events[2:]):
            with self.assertRaises(RuntimeError):
                check_provider("R06", [draft], bad)

    def test_pin_drift(self):
        with self.assertRaises(RuntimeError):
            x.pinned(x.VARIANTS, x.SCOPE_PIN)
