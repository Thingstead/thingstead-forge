"""Synthetic transcript controls. No subprocess or live MCP server required."""
import io
import json
import unittest
from types import SimpleNamespace

from .session import mcp, MATCH, TOOL


class SessionTests(unittest.TestCase):
    def test_replies(self):
        frames = [dict(protocolVersion="2025-11-25", capabilities={"tools": {}}),
                  dict(tools=[TOOL]),
                  dict(structuredContent=MATCH, content=[dict(type="text", text=json.dumps(MATCH))])]
        replies = [json.dumps(dict(jsonrpc="2.0", id=i, result=r)).encode() + b"\n"
                   for i, r in enumerate(frames, 1)]

        def replay(lines, errors=b""):
            child = SimpleNamespace(stdout=io.BytesIO(b"".join(lines)), stderr=io.BytesIO(errors),
                                    stdin=io.BytesIO(), wait=lambda: 0, kill=lambda: None)
            mcp(child)
            self.assertTrue(child.stdin.closed)

        replay(replies)
        for bad in (replies + [b"extra"], replies[::-1],
                    [replies[0], replies[1].replace(b"forge_explain", b"publish"), replies[2]],
                    [*replies[:2], replies[2].replace(b"unknown", b"confirmed", 1)]):
            with self.assertRaises(SystemExit):
                replay(bad)
        with self.assertRaises(SystemExit):
            replay(replies, b"noise")
