"""Peer-level controls, with no executable or interpreter launch."""
import io
import json
from pathlib import Path
import unittest
from unittest.mock import patch

from spikes.sf09b import peer


GOLDEN = Path(__file__).resolve().parents[2] / "docs/bootstrap/sf-09/transcript.jsonl"
lines = GOLDEN.read_bytes().splitlines(True)


class PeerTest(unittest.TestCase):
    def test_malformed(self):
        initial = lines[0]
        for request in [
            initial[:-1], initial[:-1] + b"\r\n", b"\xff\n", b"[]\n",
            initial.replace(b'"params":{', b'"params":{"protocol":"steadkit/0.1",'),
            initial.replace(b'"id":', b'"id":"r1","id":'),
            initial.replace(b'"initialize"', b'"publish"'),
            initial.replace(b'"r1"', b'"r1\\n"'),
            b" " * 65537 + initial,
            lines[-2], initial + initial,
        ]:
            with self.subTest(size=len(request)), self.assertRaises(ValueError):
                peer.serve(io.BytesIO(request), io.BytesIO(), Path("."))

    def test_unavailable(self):
        for ref in (b"input-1", b"input-99"):
            requests = lines[0] + lines[2].replace(b"input-2", ref) + lines[-2]
            out = io.BytesIO()
            with patch.object(peer, "inspect", side_effect=AssertionError("unexpected file access")):
                peer.serve(io.BytesIO(requests), out, Path("."))
            replies = [json.loads(line) for line in out.getvalue().splitlines()]
            self.assertEqual(replies[1]["error"], {"code": -32001, "message": "input unavailable"})


if __name__ == "__main__":
    unittest.main()
