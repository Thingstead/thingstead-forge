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

    def test_missing_observations(self):
        from spikes.sf09e.matrix import correlate
        build = dict(ROW, secondCLI=ROW["cliSHA256"], secondArchive=ROW["archiveSHA256"],
                     Q01="pass", Q02="pass", Q03="pass")
        runtime = dict(ROW["gates"], target=TARGET, cliSHA256=ROW["cliSHA256"],
                       controls={"socket": "SIGSYS", "connect": "SIGSYS"},
                       networkAttempts=0, fixtureChanges=0, hookFired=False, cleanup="ok",
                       refusedLaunchCount=0, mcp="parity", helpForms=6, hookVariants=2,
                       recall=["unbound", "confirmed"], E01="denied", E08="byte-identical",
                       E07=["backend-unavailable backend", "backend-unavailable network"],
                       invocationMs={"clean": [1]*19, "planted": [2]*19})
        cli = dict(sha256=ROW["cliSHA256"], elapsedMs=[1]*10, firstMs=1,
                   medianNextNineMs=1, directLibraries=[], peakRSSBytes=123)
        pack = dict(revision=SHA, target=TARGET.split("/"), cli=cli, offlineSHA256="d"*64)
        self.assertEqual(correlate(build, runtime, pack)["Q10"], "pass")
        for stale in (dict(helpForms=5), dict(invocationMs={"clean": [1]*18, "planted": [2]*19})):
            with self.assertRaises(RuntimeError):
                correlate(build, dict(runtime, **stale), pack)
        for field in ("controls", "E01", "E07", "E08", "invocationMs"):
            with self.subTest(field=field), self.assertRaises((KeyError, RuntimeError)):
                correlate(build, {k: v for k, v in runtime.items() if k != field}, pack)
        with self.assertRaisesRegex(RuntimeError, "unrelated"):
            correlate(build, runtime, dict(pack, cli=dict(cli, sha256="e"*64)))
