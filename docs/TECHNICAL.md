# Thingstead Forge · Technical architecture

**Handbook 0.10 · 19 December 2026 · Accepted architecture**

This design implements the [product requirements](PRD.md) and [STEAD Method](METHOD.md). See [D07](decisions/D07-identity.md) for the Stead family and [D15](decisions/D15-identity.md) for the current product name. See the [Aspire development topology and two spikes](SPIKES.md) for open implementation choices. No implementation spike has run.

## 1 · One application core, several hosts

Use a modular Go application. The optional `tforge` entry point calls the same command tree as `thingstead-forge`. Test equivalent output, authorization and exit codes. Read workspace settings from `.tforge/` regardless of the command spelling. Test opt-in alias setup with an existing `tforge` command on PATH and leave that command untouched. Keep one compiler and one release train for the CLI, daemon, server and worker initially. Distribute a binary per supported OS and architecture. A single installation can run several separately permissioned processes. Only a deployment broker can obtain release credentials.

| Mode | Entry point | Authority | Execution |
|---|---|---|---|
| Standalone | thingstead-forge init, run, resume | Embedded coordinator and SQLite | Local worker. Exit at a durable wait and resume on demand. |
| Local service | thingstead-forge daemon | Daemon holds the workspace writer lock | CLI and MCP connect through a local authenticated endpoint. |
| Shared | thingstead-forge server, thingstead-forge worker | Server with PostgreSQL | Workers claim jobs over outbound authenticated HTTPS. |

If the daemon owns a workspace, a second process connects to it or reports it unavailable. A CLI cannot start a competing local writer. For shared mode, authorize every query, subscription and artifact download before resolving private resources.

```mermaid
flowchart TD
  C[CLI / MCP / Studio] --> A[Application commands and queries]
  A --> P[Policy and identity]
  P --> K[Keel · transitions and scheduling]
  H[Havn / Fjord / Rune] --> K
  K <--> D[(Run state and outbox)]
  D --> W[Worker · Ravn]
  W --> X[Isolated SteadKit plugin]
  W --> V[Varde · independent checks]
  V --> A
  D --> B[Authorized effect broker]
  B --> G[GitHub / CI / infrastructure]
  G --> A
```

Local calls can be in-process. Shared clients use versioned HTTP requests, cursor-based event reads and optional server-sent events. An MCP server exposes the same commands through the [official Go SDK](https://github.com/modelcontextprotocol/go-sdk). Every long operation returns a run ID. Clients can disconnect without owning workflow state. Accept an idempotency key for mutating requests. Duplicate submissions return the original result or reject a mismatched payload.

## 2 · Language and tooling

| Option | Deciding advantage | Cost to test |
|---|---|---|
| Go | Shared CLI, worker and server code, package visibility rules and process control | SQLite driver portability, Windows child-process cancellation and external agent SDK access |
| TypeScript / Node | Reuse web types and JavaScript provider libraries | Single-executable packaging and loading external dependencies across target platforms |
| C# / .NET | Familiar to Thingstead contributors, strong service tooling and explicit contracts | Self-contained package size, runtime distribution and Native AOT compatibility of chosen dependencies |

Use Go for the core, TypeScript for the later Studio application and language-specific SDK bridges as needed. Leave the plugin author's language open. The supported Go layout uses [cmd and internal](https://go.dev/doc/modules/layout). Compare [Node single executable applications](https://nodejs.org/api/single-executable-applications.html) and [.NET Native AOT limitations](https://learn.microsoft.com/en-us/dotnet/core/deploying/native-aot/). There are no benchmark results behind the choice yet.

Begin with Go standard library HTTP, context, process and SQL interfaces. Use a maintained YAML parser with strict input bounds, JSON Schema 2020-12 validation and checked-in SQL migrations. Choose the SQLite driver after packaging on macOS ARM64, Linux x64 and Windows x64. Prefer a working pure-Go driver if performance, correctness and licensing meet requirements. Use mise for contributor tasks where available. A user installing the release should not need mise, Go or Node for basic discovery.

## 3 · Keel semantics

A **definition** names the stages, dependencies and gates. A **run** pins a resolved definition, source revisions, profile and plugin digests. A **task** identifies one unit of work. An **attempt** records a worker lease and its results. An **effect** identifies one externally visible operation regardless of how many attempts occur.

1. Rune validates the YAML and resolves defaults. Reject duplicate IDs, missing handlers, cycles, invalid inputs, incompatible schemas and unknown gates. Compile a directed acyclic graph of dependencies. Represent retries as new attempts and scope revisions as new plan revisions.
2. Keel uses a small deterministic transition function. Given current revision, event and recorded inputs, it returns state changes and effect requests. Record time, random IDs and observations as inputs. Never call a model or provider inside a database transaction.
3. In one short transaction, check expected revision, deduplicate the event, persist current state, append history and enqueue runnable work in an outbox. Maintain uniqueness on workspace plus event ID, run plus task plus attempt number, and workspace plus operation key. Use ordinary state tables with audit history. Restoring a run must not require replaying every old event.
4. Workers lease jobs with an expiry and increasing generation. Apply concurrency and spend limits before dispatch. An expired attempt loses publication rights. Reconcile unknown effects before starting a replacement.
5. A gate persists as a waiting record. No worker is held while a user considers a design. Approval includes source and artifact digest, environment, operation, current policy, approver and expiry. Re-evaluate authorization at effect time. An input change invalidates dependent approvals and evidence.
6. On cancellation, stop dispatch and revoke leases. Keep partial evidence. Reconcile external changes before proposing rollback. Never promise exactly-once effects across GitHub and the local database.

Typical task states are pending, ready, leased, running, waiting, verifying, succeeded, blocked, failed and cancelled. Quota exhaustion, missing credentials and an unanswered design question each produce a distinct wait reason. A failed test may trigger bounded remediation. A policy denial requires a changed authorized input. A lost response from a publisher requires reconciliation.

**Build-versus-adopt gate.** Keep the domain state machine in Keel. Test a SQL implementation against [go-workflows](https://github.com/cschleiden/go-workflows), which supports SQLite and PostgreSQL with deterministic Go workflows. Evaluate timer recovery, upgrade of paused definitions, authorization after revocation, activity deduplication, license and operational ownership. Prefer the library if it eliminates scheduler code without a competing source of truth or restart incompatibility. [Temporal](https://docs.temporal.io/temporal-service) becomes relevant if independent services and operational requirements justify its deployment. Do not maintain two production schedulers at launch.

## 4 · SteadKit extension contracts

Profiles, blueprints, design tokens, agent roles and workflow definitions are data until they request executable behavior. A command, hook, model tool or installer always crosses an execution boundary. Apply the same rules to first-party, private and community integrations.

- Start with a versioned JSON-RPC 2.0 protocol over a worker-owned process. One UTF-8 JSON object per line, stdout for protocol, bounded redacted stderr for diagnostics. Set message size, deadline and concurrency limits. Use artifact references for large results. [JSON-RPC](https://www.jsonrpc.org/specification) defines request and response semantics. Framing, permissions and cancellation are SteadKit conventions.
- Resolve the plugin by verified digest. Validate its manifest and compatible protocol range before invoking it. Start it under enforced filesystem, credential and network restrictions. Reject incompatible or unavailable isolation. A subprocess alone is insufficient.
- Negotiate protocol and capabilities with initialize. Invoke one named capability against an explicit immutable input reference. Progress messages are advisory. Validate the final result against a capability-specific schema. On cancellation request graceful stop, then terminate the process tree after a bounded grace period.
- The runtime can request a patch, evidence, a structured failure or a proposed effect. A plugin cannot mark a gate approved or publish directly. A trusted broker checks current authorization before performing an effect. Runtime entry points remain explicit even when a coding agent uses MCP.
- Begin with one reference plugin and a language-neutral conformance suite. Publish SDK helpers only after two independent implementations interoperate. Test malformed input, unknown versions, excessive output, crash mid-message, cancellation, denied network, spoofed results and stale leases.

Illustrative request after negotiation, using the existing [mise manifest](factory-spec/examples/Plugin.yaml). The narrow operation reads data through scoped handles. It must never execute project tasks during discovery.

```json
{"jsonrpc":"2.0","id":"r17","method":"invoke","params":{"capability":"environment","operation":"inspect","inputRef":"input-17","attempt":"a1"}}
```

```json
{"jsonrpc":"2.0","id":"r17","result":{"status":"ok","evidenceRef":"report-17","tasks":["test:web","test:api"]}}
```

The host resolves opaque handles only within the current lease. A separate task invocation requires separate permission. Keep [MCP](https://github.com/modelcontextprotocol/go-sdk) for agent-facing tools. Native Go plugin binaries have [platform and build constraints](https://pkg.go.dev/plugin) that conflict with our portability goals.

## 5 · End-to-end pilot at Thingstead

The existing [Homebrew sync workflow](https://github.com/Thingstead/homebrew-tap/blob/main/.github/workflows/sync-git-shelf.yml) checks the latest [Git Shelf release](https://github.com/Thingstead/git-shelf/releases), calculates a checksum, runs brew install and brew test, and can push to main. It owns that update today. Keep the pilot read-only. Manual dispatch and scheduled invocation can cause writes.

| Phase | Concrete operation | Evidence |
|---|---|---|
| Specify | Ask whether the tap distributes a specific release | Target tag, repository IDs, formula path |
| Translate | Havn binds roots, Fjord finds the distribution edge, Rune resolves allowed operations | Workflow and formula revisions, expected version and checksum |
| Execute | Compare saved fixture revisions locally. In connected mode observe existing CI with read access. | Tag, archive digest, formula commit and CI run ID if available |
| Assess | Varde separates matching formula, passing install test and confirmed publication | Report each as passed, failed or unknown. Do not infer installation from a checksum. |
| Deliver | Report observed status and any pending gap. No workflow dispatch or push. | A scoped result through CLI and MCP |
| Retrospective | Edda proposes a reusable release-consumer check | A linked, reviewable record |

If CI tested a newer tag while this run was waiting, its green result cannot satisfy the older tag. If the push occurred before the coordinator crashed, query the remote formula and commit history before acting. As a second fixture, change the producer's archive format and demonstrate a failed downstream check. A later write-enabled pilot requires its own decision about who owns the push.

## 6 · Implementation validation

- Build release artifacts for the three target platforms and run discovery on a clean machine. Measure size, cold start and peak memory. Verify child-process cleanup and paths containing spaces.
- Run the same workflow fixtures against SQLite and PostgreSQL. Inject crashes before commit, after commit, during lease renewal and after a simulated remote effect. Assert one committed transition per revision, no duplicated publication and no resurrected approval.
- Pause a run, update its workflow, then resume. Original pins remain available or the run blocks with a named migration requirement. Never silently reinterpret a paused stage.
- Run Go and non-Go fixture plugins against the same transcripts. Check permission denial in the sandbox, independently of what the plugin reports.
- Verify no private data, credential or hidden catalog node leaks through the MCP response or the exported public report.

See the [accepted repository structure](REPOSITORIES.md) and [decision records](decisions/README.md). These are acceptance tests to run during implementation.
