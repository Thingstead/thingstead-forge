# Thingstead Forge · Two technical spikes

**Handbook 0.10 · Spike 1 assessed, standalone qualification pending**

Use the same synthetic Git Shelf release and Homebrew tap throughout. Fixture A contains a matching tag, archive and formula. Fixture B changes the archive without updating the formula. Keep installation evidence unknown unless a matching test record exists. All publication attempts go to a disposable recorder. No live GitHub write, agent subscription or model call is needed.

## Development environment

Run the standalone fixture directly against SQLite first. For the distributed run, start the C# AppHost from `dev/aspire/` with `aspire run` once implemented. Model two instances of [the same Go package](https://aspire.dev/integrations/frameworks/go/go-host/) with AddGoApp, package path `./cmd/thingstead-forge` relative to the module root, and WithAppArgs selecting server or worker.

| Resource | Wiring and readiness | What to inspect |
|---|---|---|
| PostgreSQL | Disposable development database with storage retained across process restarts. Only the server receives database access. | Migration version and persisted run revision |
| Server | Wait for the database, migrate, expose readiness on the assigned port, then accept commands. | Gate, lease generation, outbox and audit history |
| Worker A and optional B | Wait for server readiness. Connect with scoped development identities over the normal worker API. | Claimed attempt, cancellation and stale result rejection |
| Fake publisher | Separate service with a persistent operation ledger and a switch to drop replies after commit. Only the broker may call it. | Actual mutations per operation key |
| CLI or MCP | Connect as a development user to the running server. | Same authorized result after disconnect and reconnect |

Aspire owns process startup and diagnostics. Keel owns workflow prerequisites, waits, retries and recovery. Run plugins under the worker's isolation policy. Aspire provides no plugin sandbox. Instrument Go with OpenTelemetry and propagate trace context over API calls. Correlate by run, task, attempt and operation IDs. Exclude prompts, raw files and credentials. Use the dashboard for diagnosis and the database and recorder for assertions.

Keep a headless test entry point that accepts explicit endpoints. CI must be able to reproduce failures without dashboard interactions. Reset the database and recorder together between independent cases.

## Spike 1 · Can the released CLI safely use an external plugin?

Use the [SF-09 qualification contract](bootstrap/sf-09/README.md) and its frozen inputs. The [SF-09D assessment](https://github.com/Thingstead/thingstead-forge/issues/9#issuecomment-7889882496) covers 40 fixture IDs across complementary environments. Linux x64 demonstrated offline discovery and explanation without developer tools. Confined macOS ARM64 peers matched the 12-frame transcript. Windows x64 remains pending.

[D22](decisions/D22-native-preview.md) prefers modernc for future catalog work, assigns supervision to the worker and keeps external launch disabled. [SF-09E](bootstrap/sf-09e/README.md) defines the remaining standalone gates and [STEAD handoff](bootstrap/sf-09e/handoff.md). No platform has release approval.

**Decision** · Select the SQLite driver, process supervision approach and supported isolation backends. Establish the smallest interoperable SteadKit contract. Go and the process protocol are settled.

1. Build the CLI and a Go reference plugin for macOS ARM64, Linux x64 and Windows x64. Test on clean native runners, including a workspace path with spaces. Record artifact size, cold start, peak memory and required dependencies. Verify core discovery without the plugin or language toolchain.
2. Read the fixture as data. Persist a catalog entry, close SQLite and reopen it. Compare the relationship and source revisions returned by CLI and MCP for the same identity. A planted repository startup hook must never run.
3. Replay one initialize, inspect, cancel and shutdown transcript against the Go plugin and a Python implementation on a runner with Python. Pass immutable fixture handles. Compare normalized results, including the checksum mismatch and missing test evidence.
4. Try an incompatible version, oversized frame, partial response, hung child and surviving grandchild. Verify bounded rejection, process-tree cleanup and usable state on restart. Attempt to read a private canary and contact a blocked test endpoint. Verify denial independently through the host and endpoint logs.
5. Remove the isolation backend. Core discovery must still work. Execution requiring that backend must fail closed with a specific explanation.

**Exit** · Publish a platform matrix with measurements, driver and licensing notes, transcripts and denial evidence. Require matching results, zero unauthorized reads or connections and zero orphan processes for each supported execution mode. Mark unsupported combinations explicitly. A successful cross-build alone cannot qualify a platform. Carry the fixture and conformance tests into milestone 1.

## Spike 2 · Can Keel recover without repeating an external change?

**Decision** · Choose one scheduler behind Keel. Compare a small SQL scheduler with [go-workflows](https://github.com/cschleiden/go-workflows) on SQLite and PostgreSQL. Run all four combinations with the same domain transitions, clock controls, approval rules and broker. Pin dependency versions. For the library variant, document how scheduling requests cross the transaction boundary and how duplicate delivery is reconciled.

Use a pinned run that inspects the fixture, waits for approval, submits a simulated publication and verifies the receipt. Record every crash point before starting the run. Kill processes externally and resume from persisted data.

| Injected condition | Required observation |
|---|---|
| Crash before transaction commit, then after commit before dispatch | No partial transition. Resubmitting the event leaves one committed revision and one logical job. |
| Restart during a retry delay or approval wait | One timer fires when due. The gate consumes no worker and survives restart. |
| Worker A loses its lease and B takes over | Late evidence from A cannot advance the run or authorize a write. |
| Change candidate after approval or revoke access | Old approval cannot authorize the changed candidate. Current permission denial stops the broker. |
| Upgrade a paused workflow | Resume using the original pins or block with an explicit migration reason. |
| Publisher commits, drops the reply and coordinator dies | Recover the receipt by operation key. The independent ledger shows exactly one mutation. |
| Publisher cannot establish the outcome and lacks safe deduplication | Persist an unresolved wait for human reconciliation. Never retry blindly. |

**Exit** · Retain the event history, recorder ledger, recovery latency, migration steps and a list of scheduler responsibilities maintained by Thingstead. Any safety failure disqualifies that variant. Prefer the library if both pass and it removes meaningful timer, retry or recovery code while preserving one authoritative run state. Otherwise choose SQL if it passes. If neither qualifies, document the failing invariant and repeat before milestone 2. Record the outcome in a follow-up decision linked to [D09](decisions/D09-keel.md).

## Review demonstration

Start a run from the CLI, approve the exact candidate through another client, lose the publication reply, restart the server and inspect the recovered receipt through MCP. Show the ledger alongside the run history. Repeat with an unknowable outcome and show why Thingstead Forge paused. This demonstrates both safe autonomy and its limit.
