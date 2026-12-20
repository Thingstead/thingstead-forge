# SF-09B · SteadKit 0.1 interoperability

[Wire profile](../../docs/bootstrap/sf-09/protocol.md) · [Frozen conversation](../../docs/bootstrap/sf-09/transcript.jsonl) · [Handoff](../../docs/bootstrap/sf-09/handoff.md) · [Cases](../../docs/bootstrap/sf-09/cases.json)

The Go and Python reference peers independently implement the release inspection exchange. Each reads a fixed synthetic archive and sidecar, computes SHA-256 and reports only checksum agreement. Installation and publication stay unknown. The host retains authority.

## Replay

Use a clean, trusted checkout with the prepared [SF-09A environment](../sf09a/README.md), Go 1.26.12, Python 3.12+ and the existing frozen bootstrap dependencies. Apply host network denial separately. Keep the report outside the checkout. Do not start the packaged peers.

```sh
export GOWORK=off GOTOOLCHAIN=local GOPROXY=off GONOPROXY=none UV_OFFLINE=1
uv run --frozen python tools/check.py
uv run --frozen python -m unittest spikes.sf09b.test_host spikes.sf09b.test_peer
(cd spikes/sf09b/gopeer && go vet ./... && go test -count=1 ./...)
uv run --frozen python -m spikes.sf09b.run
```

The final command prints a JSON report with revision, host, artifact and interpreter hashes, cases and normalized frames. An assertion or unexpected refusal fails the run. The runner builds the standalone Go peer and a separate Go test binary. Only the test binary handles requests through its TestReplay bridge. Python uses the repository test interpreter and byte streams. The runner compares replies to the fixed request sequence, so this verifies content and ordering without measuring interactive scheduling. The standalone Go image is extracted, inspected and removed before running core discovery.

## Compatibility report

Local development observations on macOS ARM64, Go 1.26.12 and CPython 3.14.9. Both test transports agreed on the following behavior. Rerun on each revision and retain the report with its PR.

| Case | Observed in simulation |
|---|---|
| A08 | The real Go peer archive preserved its image digest and native architecture. Discovery worked after removal. |
| C01 | Both produced the expected six replies to six requests. The held input-4 invocation received cancellation on its own ID before the cancel acknowledgement and clean shutdown. |
| C02–C03 | A matched and B mismatched. The host checked the expected checksum independently against the frozen payloads. |
| C04 | Wrong descriptor version refused before replay. A bad hello failed in a handshake-only exchange. An unsupported version sent to each peer returned -32002. |
| C05 | Extra publish capability refused before replay. Changed Go image, interpreter and script digest controls each failed admission. |
| C06 | Unknown input-99 and previously revoked input-1 returned -32001 in fresh sessions. Instrumented unit tests fail if either reaches the file reader. |
| C07 | Wrong response ID, stale attempt and duplicated terminal result each invalidated the exchange. |
| C08 | Added approval, invented installation success and false match for B were rejected. No partial evidence escapes a failed comparison. |

## Trust boundary and next handoff

This is a test-only descriptor model. Pins come from the local build and trusted interpreter. The Go image and Python script are measured for comparison only. The test bridge runs reviewed source and provides no binding between verified bytes and a launched plugin. External admission always refuses with backend-unavailable. Scratch inputs use read-only file modes and before/after hashes. Those checks cannot enforce immutability against a hostile peer. Temporary views are discarded after each session.

No platform or isolation backend qualifies from these results. Native process replay on macOS, Linux and Windows remains pending. SF-09C can replace the replay transport, inject faults at the frame decoder and response comparator, and measure deadlines, stderr limits, EOF and tree cleanup under approved containment. SF-09D must independently verify image identity at launch, filesystem and network denial and descendant restrictions before enabling any mode. No SDK, production command, dependency or configuration changes. Revert this directory to withdraw the experiment.
