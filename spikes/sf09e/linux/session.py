"""Host-side SF-06 stdio oracle for the verified standalone CLI."""
import json
from threading import Timer

from spikes.sf09d.linux.check import FIX, require


def unique(pairs):
    result = dict(pairs)
    require(len(result) == len(pairs), "duplicate key")
    return result


def decode(data):
    return json.loads(data, object_pairs_hook=unique)


MATCH = decode((FIX / "matched.json").read_bytes())
MCP = FIX.parent / "sf-06"
TOOL = decode((MCP / "tool-definition.json").read_bytes())
TOOL.update(inputSchema=decode((MCP / "tool-input.schema.json").read_bytes()),
            outputSchema=decode((FIX / "result.schema.json").read_bytes()))


def mcp(child):
    """Use one legacy session so initialize and orderly EOF are both observed."""
    def rpc(method, params, index=None):
        request = dict(jsonrpc="2.0", method=method, params=params)
        if index is not None:
            request["id"] = index
        child.stdin.write(json.dumps(request).encode() + b"\n")
        child.stdin.flush()
        if index is None:
            return
        frame = child.stdout.readline(65537)
        require(frame.endswith(b"\n") and len(frame) <= 65536, "invalid MCP framing")
        response = decode(frame)
        require(response.get("jsonrpc") == "2.0" and response.get("id") == index
                and "error" not in response, "unexpected MCP response")
        return response["result"]

    timer = Timer(30, child.kill)
    timer.start()
    try:
        version = "2025-11-25"
        init = rpc("initialize", dict(protocolVersion=version, capabilities={},
                                      clientInfo=dict(name="sf09e", version="1")), 1)
        require(init["protocolVersion"] == version and set(init["capabilities"]) == {"tools"},
                "unexpected MCP initialization")
        rpc("notifications/initialized", {})
        listing = rpc("tools/list", {}, 2)
        require(listing["tools"] == [TOOL] and not listing.get("nextCursor"), "tool changed")
        result = rpc("tools/call", dict(name="forge_explain", arguments={"subject": "git-shelf"}), 3)
        content = result["content"]
        require(result.get("isError", False) is False and result["structuredContent"] == MATCH
                and len(content) == 1 and content[0]["type"] == "text"
                and decode(content[0]["text"]) == MATCH, "MCP parity")
        child.stdin.close()
        require(child.wait() == 0 and not child.stdout.read(1) and not child.stderr.read(1),
                "unexpected MCP exit or trailing data")
    finally:
        timer.cancel()
        child.kill()
