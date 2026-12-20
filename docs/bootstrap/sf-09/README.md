# SF-09 · Qualify native Forge and SteadKit

**M1 spike · Specification only · No platform qualified yet**

[Issue #9](https://github.com/Thingstead/thingstead-forge/issues/9) · [D21](../../decisions/D21-qualification.md) · [SQLite review](dependencies.md) · [Wire contract](protocol.md) · [40 fixtures](cases.json) · [STEAD handoffs](handoff.md)

Can someone unpack Forge on a clean machine, inspect a workspace offline and know which extensions can run safely? Measure the core, catalog and extension separately. Keep experiments outside the shipped command. SF-08 owns distribution, checksums, release approval and download verification. Keel scheduling belongs to Spike 2.

## Frozen setup

Use a new unprivileged temporary workspace and an empty home for each case. Reproduce the [SF-04 matching formula](../sf-04/cases.json) verbatim in homebrew-tap/Formula/git-shelf.rb, with git-shelf as producer and Thingstead/git-shelf as source. Compare against the [existing observation](../sf-04/matched.json) using the [CLI and MCP launches](../sf-06/README.md). For discovery bind demo/git-shelf and demo/homebrew-tap to those roots. Add a synthetic startup hook that would create a marker outside the trees. Hash both prepared trees before and after each query. Require unchanged trees and no marker. No real credentials, external endpoints, publication, model calls or package acquisition during tests.

| Input | Exact synthetic archive bytes (UTF-8 with final LF) | Expected SHA-256 supplied by the fixture | Peer observation |
|---|---|---|---|
| A | `git-shelf v1.0.0\n` | 8684cece55e6bf65f995adcf1dbfb8ce97f29fd03696ab779c116da1a2f0a4cc | match |
| B | `git-shelf v1.0.1\n` | Same as A | mismatch |

The expected digest is a sidecar for the synthetic release, preserving the SF-04 formula bytes. Keep the tag v1.0.0 and archive name git-shelf.tar.gz fixed. Treat the payload as opaque bytes. Both inputs retain the same formula reference. Installation and publication stay unknown. Never infer checksum verification from a URL.

For catalog tests use a separate file per driver, schema version 1, rollback journal, full synchronous writes and a 250 ms busy timeout. Store one transaction containing the normalized relationship, formula digest, producer payload digest and generation 1. B replaces the payload digest and advances generation to 2. Compare persisted revisions against independently hashed fixtures. Compare CLI and MCP relationship and evidence fields separately, excluding transport wrappers. Source digests absent from the public response stay in the harness. No migration of user state.

## Qualification matrix to publish

| Native target | Archive | Core | Pure Go / CGO catalog | Go peer / Python peer | Backend and denial evidence |
|---|---|---|---|---|---|
| macOS ARM64 | tar.gz | Pending | Pending / Pending | Pending / Pending | Pending |
| Linux x64 | tar.gz | Pending | Pending / Pending | Pending / Pending | Pending |
| Windows x64 | zip | Pending | Pending / Pending | Pending / Pending | Pending |

Build CLI and Go peer separately from one revision on Go 1.26.12. Run the core on clean native hosts without Go, Python, Node, mise or plugins. Add a recorded Python 3.11+ interpreter only for its peer row. Use native OS containment candidates (Linux namespaces and Landlock, macOS sandboxed execution, Windows AppContainer and Job Objects). Evaluate restrictions and tree ownership independently. A process group alone proves no access restrictions.

Run A on each target, B for each driver, C–E for each applicable peer/backend combination. Repeat E07 and E08 on every host including hosts without a working backend. Keep failed and missing rows visible. Use synthetic peers on disposable runners with an outer safety boundary. If inner enforcement is absent, exercise only preflight denial and core fallback. Never run an unconfined peer to complete a row.

## Evidence and exit

Record revision, artifact SHA-256, OS build, CPU, toolchain, compiler flags, runtime and backend versions, prerequisites, case ID, expected and observed result, duration, cleanup and sanitized evidence links per row. Measure raw and compressed bytes, linked libraries, peak resident bytes and elapsed milliseconds. Use ten fresh processes per measurement on the same idle host, record first launch and median of the remaining nine, disclose filesystem cache state. Compare CLI alone and each catalog candidate. No invented performance threshold.

Use qualified only for native passes with complete evidence, unsupported for a documented missing prerequisite with verified refusal, failed for a broken guarantee and pending for missing observations. Never count skipped probes as passes. Require matching Go/Python transcripts on at least one qualified common target to claim interoperability. Any unauthorized read, connection, surviving descendant or forged evidence blocks that mode. Missing observations block qualification. Record negative results even if no backend qualifies.

Publish the completed table, driver comparison, supervisor decision, redacted transcripts, independent denial logs and limitations in a reviewed report linked from #9. Hand only qualified core targets to [SF-08](https://github.com/Thingstead/thingstead-forge/issues/8). A report grants no release authority.

Validate the specification from the repository root with `uv run --frozen python docs/bootstrap/sf-09/check.py`. This checks contract data only. Runtime acceptance requires the four experiments.
