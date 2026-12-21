import unittest
import verify_x5 as x


class RecoveryTests(unittest.TestCase):
    def test_scope(self):
        trials = x.matrix()
        self.assertEqual(len(trials), 52)
        self.assertEqual(len({tuple(t[k] for k in ("id", "mode", "backend", "launcher"))
                              for t in trials}), 52)
        for t in trials:
            self.assertIn(t["backend"], x.BACKENDS[int(t["id"][-1])])

    def test_positions(self):
        self.assertGreater(x.lsn("1/0"), x.lsn("0/FFFFFFFE"))
        for bad in ("", "-1/1", "0/100000000", "1/0;"):
            with self.assertRaises(RuntimeError):
                x.lsn(bad)

    def test_lag_or_fabricated_watermark(self):
        stream = dict(flush="0/100", replay="0/101")
        x.caught_up(stream, "0/102", "0/101")
        for flush, replay in (("0/FF", "0/101"), ("0/101", "0/FF")):
            with self.assertRaises(RuntimeError):
                x.caught_up(stream, flush, replay)
        with self.assertRaises(RuntimeError):
            x.caught_up(dict(flush="0/100", replay="0/FF"), "0/101", "0/101")

    def test_publisher_rejects_resend_or_changed_readback(self):
        draft = dict(seq=1, action="draft", remote="remote-1", digest="pin")
        write = dict(draft, kind="write")
        read = dict(draft, kind="read")
        retired = dict(kind="retire", seq=0, action="", digest="", remote="")
        for events in ([write, write, read, retired], [write, read | {"remote": "foreign"}, retired]):
            with self.assertRaises(RuntimeError):
                x.publisher(4, dict(provider=events), [draft], dict(provider=[write]))
