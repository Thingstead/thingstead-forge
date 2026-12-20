"""Synthetic controls for the offline demonstration oracle."""
import io
import json
from pathlib import Path
from tempfile import TemporaryDirectory
from types import SimpleNamespace
import unittest

from tools.sf08 import demos as d


class DemoTests(unittest.TestCase):
    def test_stage(self):
        for planted in (False, True):
            with TemporaryDirectory(prefix="Forge Test ") as tmp:
                root = Path(tmp)
                d.stage(root, planted)
                self.assertEqual((root / "git-shelf/.envrc").exists(), planted)
                self.assertFalse((root / "derived").exists())
                self.assertTrue((root / "relocated/decisions/D-001/decision.yaml").is_file())
                self.assertTrue((root / "private-service").is_dir())
                self.assertFalse((root / "missing/Formula/git-shelf.rb").exists())
                self.assertNotEqual((root / "changed/Formula/git-shelf.rb").read_bytes(),
                                    (root / "homebrew-tap/Formula/git-shelf.rb").read_bytes())

    def test_help_and_demo_rejection(self):
        expected = {("--help",): b"".join(d.USAGE.values())}
        expected.update({(*key.split(), "--help"): value for key, value in d.USAGE.items()})
        for args, result in d.examples():
            expected[(*args, "--format", "json")] = json.dumps(result).encode() + b"\n"

        for args, lines in d.TEXT:
            expected[tuple(args)] = b"\n".join(lines) + b"\n"

        def exercise(corrupt=None):
            calls = []

            def invoke(args):
                calls.append(args)
                if args[:2] == ["mcp", "serve"] and "--help" not in args:
                    return None
                return b"{}\n" if tuple(args) == corrupt else expected[tuple(args)]

            d.exercise(invoke)
            self.assertIn(["mcp", "serve", "git-shelf", *d.BIND], calls)
            self.assertIn(["mcp", "serve", "git-shelf", *d.REVERSED], calls)

        exercise()
        for args in expected:
            with self.subTest(args=args), self.assertRaises(SystemExit):
                exercise(args)

    def test_mcp_scope_eof_and_parity(self):
        matched = dict(structuredContent=d.MATCH, content=[dict(type="text", text=json.dumps(d.MATCH))])
        denied = dict(isError=True, content=[dict(type="text", text="Explanation unavailable.")])
        results = [dict(protocolVersion="2025-11-25", capabilities={"tools": {}}, serverInfo=d.SERVER),
                   dict(tools=[d.TOOL], ttlMs=0, cacheScope="public"), matched, denied, denied, matched]

        def replay(frames, extra=b"", modern=False):
            raw = b"".join(json.dumps(dict(jsonrpc="2.0", id=i, result=result)).encode() + b"\n"
                           for i, result in enumerate(frames, 1))
            child = SimpleNamespace(stdin=io.BytesIO(), stdout=io.BytesIO(raw + extra),
                                    stderr=io.BytesIO(), wait=lambda: 0, kill=lambda: None)
            d.mcp(child, modern=modern)
            self.assertTrue(child.stdin.closed)

        replay(results)
        current = [dict(capabilities={"tools": {}}, supportedVersions=["2026-07-28"],
                        ttlMs=0, cacheScope="public"), *results[1:]]
        modern = [dict(r, resultType="complete", _meta={"io.modelcontextprotocol/serverInfo": d.SERVER})
                  for r in current]
        replay(modern, modern=True)
        with self.assertRaises(SystemExit):
            replay([dict(modern[0], _meta={}), *modern[1:]], modern=True)
        for index in range(len(results)):
            bad = results.copy()
            bad[index] = dict(results[index], disclosure="private-service")
            with self.subTest(index=index), self.assertRaises(SystemExit):
                replay(bad)
        with self.assertRaises(SystemExit):
            replay(results, b"extra")
