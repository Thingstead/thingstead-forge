"""No observation or mock review here is a real release decision."""
from copy import deepcopy
import unittest

from spikes.sf09e.matrix import eligible

SHA = "a"*40
TARGET = "linux/amd64"
REVIEW = {TARGET: ("b"*64, "c"*64)}
ROW = dict(revision=SHA, target=TARGET, cliSHA256="b"*64, archiveSHA256="c"*64,
           mode="standalone", evidence="native", observer=True, control=True,
           reviewed=True, status="qualified", event="push",
           gates={f"Q{i:02}": "pass" for i in range(1, 13)})


class FilterTests(unittest.TestCase):
    def test_allowlist(self):
        self.assertEqual(eligible([ROW], SHA, REVIEW), [TARGET])
        self.assertFalse(eligible([], SHA, REVIEW))
        self.assertFalse(eligible([ROW], SHA, {}))
        self.assertFalse(eligible([ROW, ROW], SHA, REVIEW))
        self.assertEqual(eligible([ROW, dict(ROW, mode="peer", status="failed")],
                                  SHA, REVIEW), [TARGET])

    def test_mutations(self):
        for key in ROW:
            row = ROW.copy()
            del row[key]
            self.assertFalse(eligible([row], SHA, REVIEW), key)
        for gate in ROW["gates"]:
            row = deepcopy(ROW)
            del row["gates"][gate]
            self.assertFalse(eligible([row], SHA, REVIEW))
        for key, value in (("observer", False), ("control", 1), ("revision", "d"*40),
                           ("event", "pull_request"), ("reviewed", False), ("mode", "peer"),
                           ("evidence", "simulated"), ("archiveSHA256", "e"*64),
                           ("cliSHA256", "f"*64), ("status", "unsupported"),
                           ("status", "failed"), ("status", "pending")):
            self.assertFalse(eligible([dict(ROW, **{key: value})], SHA, REVIEW), key)
