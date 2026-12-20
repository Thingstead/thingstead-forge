# SteadKit 0.1 · Spike wire profile

[Decision](../../decisions/D10-plugins.md) · [Frame schema](frame.schema.json) · [Golden conversation](transcript.jsonl) · [Cases](cases.json)

This private experiment constrains [JSON-RPC 2.0](https://www.jsonrpc.org/specification) to one host and one peer. It grants no public SDK compatibility. MCP remains the client-facing adapter. Existing factory manifests stay unchanged.

## Admission and input

The trusted harness pins the executable digest (including interpreter and script for Python), exact version `steadkit/0.1` and sole capability `release.inspect` in a host-owned test descriptor. Verify identity, permission subset and backend availability before starting any plugin code. Bind the verified bytes to the launched image. Reject replacement, extra permissions or an unavailable guarantee before launch. Never use a shell, inherit secrets or execute discovered code.

Give the child only its runtime dependencies, private scratch, protocol pipes and an immutable read-only input view. Strip ambient handles and environment credentials. The host stages synthetic inputs at fixed names under the isolated working directory's inputs directory. Each name maps to a directory containing only archive and expected.sha256 (lowercase hex plus LF). No host path appears on the wire. The child computes SHA-256 over archive bytes. There is no network, package installation or extraction. C tests use only disposable synthetic peers and inputs under test containment. Production admission remains disabled.

The [fixture recipe](README.md) binds input-2 to A, input-3 to B and input-4 to A with the test peer held before responding. Resolve only exact prebound IDs for this session. A handle never names an arbitrary path. Scope each invocation to its requested input and attempt. For the shared transcript all three synthetic inputs are approved for the same peer. Unknown or expired IDs return -32001 without file access. Revoke the view on exit.

## Framing and state

Each line of the transcript is a frame. The host sends method frames on stdin. The peer returns results or errors on stdout. Use UTF-8 without BOM and one LF terminator, at most 65,536 bytes excluding LF. Reject invalid encoding, duplicate keys, batches, notifications, nonfinite numbers, unknown fields and incomplete lines. Bound buffering before decoding. Validate the [schema](frame.schema.json), then enforce direction, sequence and correlations below. Never mix diagnostics with stdout. Drain stderr independently, retain only a redacted count and reason, terminate above 8,192 cumulative bytes. Discard raw output on failure.

| State | Host request | Required reply and transition |
|---|---|---|
| New | initialize exactly once | Echo exact protocol and capability, then idle. A negotiation refusal (-32002) ends the session. |
| Idle | invoke with a fresh attempt | Enter busy. Return evidence echoing the attempt or input unavailable (-32001), then idle. Verify checksum independently before accepting evidence. |
| Busy | cancel targeting the pending invoke | Invalidate that attempt immediately. Require -32800 on the original ID then cancelled=true on the cancel ID. Return to idle. Discard late success and terminate on a race. |
| Idle | shutdown | Require stopped=true, stdout EOF and clean exit with no descendants. Revoke handles. |

Use unique ASCII IDs per session. Allow one outstanding invoke and only its cancellation concurrently. Reject wrong IDs, result shapes for another method, stale attempts, extra messages and replies after termination. A successful reply can supply evidence only. The host alone decides trust, approval and effects. No retries inside a session.

## Bounds and failures

Use a monotonic clock. Allow 2 seconds for initialization and 5 seconds per invocation from dispatch, including blocked writes. On timeout invalidate the result and request cancellation. Allow 1 second for both cancellation replies and 1 second for shutdown including exit. On malformed output, crash or missed grace terminate the contained tree immediately and verify cleanup within 2 seconds. Cap total session time at 30 seconds plus cleanup. No peer output resets deadlines. A surviving child fails qualification and quarantines that runner.

Host classifications are local diagnostics, separate from wire errors. Use incompatible for version mismatch, denied for policy or identity refusal, backend-unavailable for missing enforcement, protocol for invalid data, limit for excess output, timeout for deadline expiry, exit for premature death and cleanup for survivors. Preserve the first failure and record cleanup independently. Close pipes, discard partial evidence and require a fresh session after fatal errors. Reopen the last committed catalog and rerun built-in discovery after each fault.
