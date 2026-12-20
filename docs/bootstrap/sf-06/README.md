# SF-06 · Explain the same dependency through CLI and MCP

**M1 · SF-02 · M1-E1 · Experimental v1alpha1 target**

[Issue #6](https://github.com/Thingstead/thingstead-forge/issues/6) · [D18](../../decisions/D18-mcp-query-parity.md) · [SDK review](dependencies.md) · [Cases](cases.json) · [STEAD handoffs](handoff.md)

A maintainer asks whether a tap references a release archive. An agent with the same access should return the same evidence. This specification describes a future command. The first command below already works with the [SF-04 synthetic example](../../../CONTRIBUTING.md).

## Equivalent launches

From the directory containing the two synthetic checkouts, run each command separately.

```sh
thingstead-forge explain git-shelf \
  --repo git-shelf=./git-shelf --repo homebrew-tap=./homebrew-tap \
  --source Thingstead/git-shelf --format json

thingstead-forge mcp serve git-shelf \
  --repo git-shelf=./git-shelf --repo homebrew-tap=./homebrew-tap \
  --source Thingstead/git-shelf
```

The client launches the second command over stdio. The positional subject fixes which repository produces the release even when bindings are reversed. The trusted launcher supplies both bindings and the asserted source. Use SF-04 ID, path and source rules. Exactly two bindings, exactly one source, no format or additional arguments. Help exits 0 without binding. Invalid invocation exits 2 and unsafe or unavailable roots exit 3, both before serving with empty stdout and a fixed sanitized stderr diagnostic. No startup formula read. Clean EOF exits 0 with no stray output.

Bind identities at launch. Retain only the authorized pair for the process lifetime. Require disjoint directories and enforce directory identity and containment at open time on every call, including concurrent replacement. A new directory at the old path requires a fresh trusted launch. Re-read the formula on each query. Never cache a claim across calls. Ignore client roots and metadata for authorization. Never enumerate siblings, read Git configuration, evaluate Ruby, launch subprocesses, access credentials, write files or use the network.

## Wire contract

Use the [2026-07-28 protocol](https://modelcontextprotocol.io/specification/2026-07-28/basic/versioning) over stdio. Exercise `server/discover` with a real client and the modern per-request metadata. For legacy 2025-11-25 sessions exercise `initialize` and `notifications/initialized` instead. Do not require a legacy handshake on modern calls. Allow SDK protocol housekeeping. Expose only the tools capability for application work, with no resources, prompts, sampling, logging feed or client-mediated filesystem access. Protocol frames alone go to stdout while serving. Keep diagnostics off the wire and disable raw payload logging.

List exactly [one tool](tool-definition.json). The two outer schema references are build-time instructions. Replace each with its complete local JSON document before serving, retaining internal fragment references. Supply self-contained schemas without runtime document reads, remote resolution or SDK-inferred changes. Tool annotations describe behavior. Enforce scope in the application independently of annotations.

The client supplies these `tools/call` application parameters alongside protocol metadata.

```json
{"name":"forge_explain","arguments":{"subject":"git-shelf"}}
```

Validate [arguments](tool-input.schema.json) before any query read. Reject duplicate argument keys, malformed IDs and additional properties. Never use a request value as a path. Compare a valid ID to the launched subject before consulting the filesystem. A client cannot swap roles, supply bindings, change source or request profiles.

### Results and errors

| Condition | Observable result |
|---|---|
| Completed query | Successful tool result with the [SF-04 object](../sf-04/result.schema.json) in `structuredContent` and one text block containing the same serialized JSON. Omit `isError` or set it false. |
| Missing formula, unrelated source or unsupported syntax | Successful SF-04 observation with empty relationships and unknown verification. |
| Unknown tool or malformed RPC envelope | Standard JSON-RPC protocol error with sanitized message, no tool result or echoed input. |
| Invalid arguments to the known tool | `isError: true`, one text block containing `Invalid arguments.` and no structured result. |
| Different valid subject, disappeared or replaced root, unsafe read, I/O failure or more than 65,536 bytes | `isError: true`, one text block containing `Explanation unavailable.` and no structured result. |

Preserve [SF-04](../sf-04/README.md) CLI exits and streams. RPC errors have no CLI process exit equivalent. Keep the session usable after a rejected call. No error or metadata may reveal host paths, raw payloads, secrets, filesystem errors or whether an unauthorized subject exists. Limit claims to literal archive references. Even the [matching result](../sf-04/matched.json) leaves installation and publication unknown.

## Independent acceptance protocol

Materialize each [case](cases.json) in a fresh temporary workspace with the two launch bindings above. The `base` names an [SF-04 case](../sf-04/cases.json). Copy the exact UTF-8 formula bytes with no extra newline or apply its missing, repeat or setup instructions. Treat setup text as data. Use the example call by default. Apply listed changes in order. Use fresh sessions for environment variants and reuse the same session for sequential calls. Bound all exchanges and shutdown by test timeouts.

For every successful explanation run the CLI against the same authorized snapshot. Require exit 0, empty stderr, strict schema validity and deep equality of parsed CLI JSON, structured output and decoded text. Reject duplicate keys. Preserve array order. Independently check observation, direction, line, original byte digest, source, tag, archive and unknowns against the fixture. Compare matched output to the golden object. Ignore only transport framing and correlation IDs. Check error classes, both streams and absence of partial claims separately.

Run with network denied, synthetic tool traps and planted non-executing canaries. Snapshot contents, modes and link targets before and after. Exclude only deliberate harness mutations. For hidden twins compare discovery metadata, tool list, results, errors and diagnostics using identical requests. Prove permission denial as a nonprivileged user and check access with an instrumented reader where available. A skipped permission test is a gap. No real checkouts or credentials as fixtures.

Replay all 19 SF-04 cases. Successful observations map to parity. Match escape and oversize to unavailable calls, missing-root and overlap to startup exit 3, and duplicate-id, missing-source and invalid-format to startup exit 2. Repeat the full SF-05 matrix separately. Discovery exposure, shared authentication, persistent knowledge and writes remain outside #6.
