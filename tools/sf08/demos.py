"""Host oracles shared by the isolated archive and rebuilt CLI trials."""
from copy import deepcopy
from hashlib import sha256
import json
import shutil
from threading import Timer

from spikes.sf09d.linux.check import FIX, require
from spikes.sf09e.linux.check import BIND, KNOWLEDGE, ROOT, USAGE
from spikes.sf09e.linux.session import MATCH, TOOL, decode

PRACTICES = FIX.parent / "sf-05"
FORMULAS = {case["id"]: case.get("formula") for case in decode((FIX / "cases.json").read_bytes())}
DISCOVERY = {case["id"]: case.get("files") for case in decode((PRACTICES / "cases.json").read_bytes())}
CHANGED = FORMULAS["matching"] + "# review\n"
SERVER = dict(name="thingstead-forge", version="v1alpha1")


def stage(folder, planted):
    """Prepare immutable snapshots before any CLI launch, including recovery."""
    folder.chmod(0o755)
    (folder / "git-shelf").mkdir()
    (folder / "private-service").mkdir()
    for name, text in [("homebrew-tap", FORMULAS["matching"]), ("unrelated", FORMULAS["other-owner"]),
                       ("changed", CHANGED), ("missing", None)]:
        formula = folder / name / "Formula/git-shelf.rb"
        formula.parent.mkdir(parents=True)
        if text is not None:
            formula.write_bytes(text.encode())
    for name, files in [("app", DISCOVERY["C01"]), ("mixed", DISCOVERY["B04"] | DISCOVERY["C01"])]:
        for path, content in files.items():
            target = folder / name / path
            target.parent.mkdir(parents=True, exist_ok=True)
            target.write_bytes(content.encode())
    shutil.copyfile(PRACTICES / "reviewed.json", folder / "reviewed.json")
    if planted:
        for repo in ("git-shelf", "app", "mixed"):
            (folder / repo / ".envrc").write_bytes(b'printf fired > "$SF09_MARKER"\n')

    # Move only durable records, then discard all synthetic derived state.
    derived = folder / "derived"
    derived.mkdir()
    (derived / "index").write_bytes(b"obsolete")
    shutil.copytree(KNOWLEDGE / "knowledge", folder / "knowledge")
    (folder / "knowledge").rename(folder / "relocated")
    shutil.rmtree(derived)
    for path in folder.rglob("*"):
        path.chmod(0o755 if path.is_dir() else 0o644)


def discovery(reviewed, mixed):
    doc = decode((PRACTICES / "resolved.json").read_bytes())
    components = doc["repositories"][0]["components"]
    node, = components
    if not reviewed:
        node["manager"].update(configured=[], effective=[], resolution="ambiguous")
        node["tests"]["configured"] = []
    if mixed:
        path = "api/Api.csproj"
        digest = sha256(DISCOVERY["B04"][path].encode()).hexdigest()

        def observed(name):
            return dict(observed=[name], configured=[], effective=[name],
                        resolution="observed", conflict=False)

        components.insert(0, dict(stack="dotnet", manifest=path, manager=observed("nuget"),
                                  tests=observed("xunit"),
                                  evidence=[dict(path=path, kind="manifest", sha256=digest)]))
    return doc


def absent(observation):
    return dict(MATCH, observation=observation, relationships=[],
                verification=dict(MATCH["verification"], reference="unknown"))


def bind(tap):
    return [arg.replace("/homebrew-tap", "/" + tap) for arg in BIND]


REVERSED = [*BIND[2:4], *BIND[:2], *BIND[4:]]
RECALL = ["recall", "D-001", "--knowledge", ROOT + "/relocated"]
TEXT = [
    (["discover", "--repo", "demo/app=" + ROOT + "/app"],
     [b"demo/app (complete)", b"    manager observed=[npm pnpm] effective=[] resolution=ambiguous conflict=true"]),
    (RECALL, [b"Evidence: unavailable (unbound)", b"Grants restored: none"]),
    ([*RECALL, *bind("changed")], [b"Evidence: stale (content_changed)", b"Reference: confirmed",
                                  b"Installation: unknown", b"Publication: unknown", b"Grants restored: none"]),
]


def examples():
    for app in ("app", "mixed"):
        for reviewed in (False, True):
            profile = ["--profile", ROOT + "/reviewed.json"] if reviewed else []
            yield (["discover", "--repo", f"demo/app={ROOT}/{app}", *profile],
                   discovery(reviewed, app == "mixed"))
    yield ["explain", "git-shelf", *BIND], MATCH
    yield ["explain", "git-shelf", *bind("unrelated")], absent("unrelated")
    yield RECALL, decode((KNOWLEDGE / "unbound.json").read_bytes())
    confirmed = decode((KNOWLEDGE / "confirmed.json").read_bytes())
    yield [*RECALL, *BIND], confirmed
    changed = deepcopy(confirmed)
    changed["current"]["relationships"][0]["evidence"][0]["sha256"] = sha256(CHANGED.encode()).hexdigest()
    changed["verification"].update(status="stale", reason="content_changed", digest="changed")
    yield [*RECALL, *bind("changed")], changed
    missing = dict(confirmed, current=absent("missing"),
                   verification=dict(confirmed["verification"], status="stale", reason="missing",
                                     digest="missing", reference="unknown"))
    yield [*RECALL, *bind("missing")], missing


def same(actual, expected):
    # Python normally treats True and 1 as equal.
    return json.dumps(actual, sort_keys=True) == json.dumps(expected, sort_keys=True)


def exercise(call):
    require(call(["--help"]) == b"".join(USAGE.values()), "global help")
    for name, usage in USAGE.items():
        require(call([*name.split(), "--help"]) == usage, "command help")
    for args, expected in examples():
        command = [*args, "--format", "json"]
        output = call(command)
        require(output.endswith(b"\n") and same(decode(output), expected), args[0] + " parity")
        if args[0] == "discover":
            require(call(command) == output, "discovery drift")
    for args, lines in TEXT:
        output = call(args).splitlines()
        require(all(line in output for line in lines), "contributor text")
    call(["mcp", "serve", "git-shelf", *BIND])
    call(["mcp", "serve", "git-shelf", *REVERSED])
    return dict(helpForms=6, discovery="mixed and override", explanation="matched and unrelated",
                mcp="legacy and modern parity and sibling refusal", recall=["unbound", "confirmed", "changed", "missing"])


def mcp(child, modern=False):
    """Check sibling refusal and recovery within the same initialized session."""
    current = "2026-07-28"

    def rpc(method, params, index=None):
        if modern:
            params["_meta"] = {
                "io.modelcontextprotocol/protocolVersion": current,
                "io.modelcontextprotocol/clientInfo": {"name": "demo", "version": "1"},
                "io.modelcontextprotocol/clientCapabilities": {},
            }
        frame = dict(jsonrpc="2.0", method=method, params=params)
        if index is not None:
            frame["id"] = index
        child.stdin.write(json.dumps(frame).encode() + b"\n")
        child.stdin.flush()
        if index is None:
            return
        line = child.stdout.readline(65537)
        require(line.endswith(b"\n") and len(line) <= 65536, "MCP framing")
        reply = decode(line)
        result = reply.get("result")
        require(isinstance(result, dict) and same(reply, dict(jsonrpc="2.0", id=index, result=result)),
                "MCP envelope")
        if modern:
            require(result.pop("resultType", None) == "complete" and
                    result.pop("_meta", None) == {"io.modelcontextprotocol/serverInfo": SERVER},
                    "MCP metadata")
        return result

    timer = Timer(30, child.kill)
    timer.start()
    try:
        cache = dict(ttlMs=0, cacheScope="public")
        if modern:
            init = rpc("server/discover", {}, 1)
            versions = init.pop("supportedVersions", [])
            require(current in versions and all(isinstance(v, str) and v in
                    (current, "2025-11-25", "2025-06-18", "2025-03-26", "2024-11-05") for v in versions)
                    and same(init, dict(capabilities={"tools": {}}, **cache)), "MCP discover")
        else:
            version = "2025-11-25"
            init = rpc("initialize", dict(protocolVersion=version, capabilities={},
                                          clientInfo=dict(name="sf08b", version="1")), 1)
            require(init == dict(protocolVersion=version, capabilities={"tools": {}}, serverInfo=SERVER),
                    "MCP initialize")
            rpc("notifications/initialized", {})
        listing = rpc("tools/list", {}, 2)
        require(same(listing, dict(tools=[TOOL], **cache)), "MCP tools")
        for index, subject in enumerate(("git-shelf", "private-service", "absent-service", "git-shelf"), 3):
            result = rpc("tools/call", dict(name="forge_explain", arguments={"subject": subject}), index)
            if subject != "git-shelf":
                require(same(result, dict(isError=True, content=[
                    dict(type="text", text="Explanation unavailable.")])), "MCP sibling disclosure")
            else:
                text = result["content"][0]["text"]
                require(same(result, dict(structuredContent=MATCH, content=[dict(type="text", text=text)]))
                        and same(decode(text), MATCH), "MCP result")
        child.stdin.close()
        require(child.wait() == 0 and not child.stdout.read(1) and not child.stderr.read(1),
                "MCP exit or trailing output")
    finally:
        timer.cancel()
        child.kill()
