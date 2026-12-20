# D21 · Native runtime and SteadKit qualification

**Accepted for the spike specification · 19 December 2026 · Thingstead Forge maintainers**

[SF-09 proposal](https://github.com/Thingstead/thingstead-forge/issues/9#issuecomment-7880054297) · [Spike 1](../SPIKES.md) · [Qualification contract](../bootstrap/sf-09/README.md)

## Decision

Qualify the standalone Go CLI separately from each SQLite candidate and each combination of operating system, architecture, plugin runtime and isolation backend. A cross-build establishes compilation only. Require native execution on clean hosts and independent observations of denied access and process cleanup. An unavailable guarantee blocks that mode before launch. Built-in discovery remains available.

Use the [D10](D10-plugins.md) worker-owned process boundary. Compare Go and Python peers using the same bounded [SteadKit transcript](../bootstrap/sf-09/protocol.md). Keep the experiment separate from MCP and production commands. Compare both [SQLite candidates](../bootstrap/sf-09/dependencies.md) with identical workloads under [D19](D19-hybrid-dependencies.md). Defer driver, supervisor and backend selection until assessment.

## Tradeoffs and review

Requiring every extension on every OS would couple the standalone preview to the least portable sandbox. Treating any child process as isolated would leave filesystem and network access unproven. Separate qualification adds a matrix to maintain and lets users see exactly which combinations were tested.

Require [40 cases](../bootstrap/sf-09/cases.json) and the [four handoffs](../bootstrap/sf-09/handoff.md). Requalify affected rows after changes to the protocol, driver, compiler, OS, backend or permissions. No migration, SDK stability promise, deployment or release authorization. Reversal removes the experiment and disposable catalogs. Existing files and commands remain usable.

The maintainer approved this evaluation scope. The [governance](../../GOVERNANCE.md) feedback window is open. Record dissent and the lead's disposition here before adopting a public contract.
