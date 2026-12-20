# D19 · Prepare verified modules and ship offline source bundles

**Accepted · 19 December 2026 · Thingstead Forge maintainers**

The [D18](D18-mcp-query-parity.md) adapter brings nine Go modules into the build. Committing their sources added 230 files to the first review. M1 also needs a build path for machines that cannot reach a registry.

## Decision

Keep go.mod and go.sum under review. Fetch pinned modules in a dedicated preparation step with the pinned toolchain, public Go proxy, no direct fallback and Go checksum verification. Fail on checksum or manifest drift. Disable module acquisition for formatting, compilation, tests and runtime examples. Keep workflow permissions read-only and caches disposable. This policy covers Forge's own build. Scanned projects never acquire dependencies through discovery.

Generate vendor from verified modules only in a disposable copy of the exact release commit. Ship the [offline source bundle](../bootstrap/ENGINEERING.md#offline-source-bundle) alongside normal source and native preview downloads. Retain licenses, applicable notices, checksums and provenance. Neither the toolchain nor its platform prerequisites are bundled.

| Option | Review cost | First build without registry access |
|---|---|---|
| Commit vendor | Dependency source dominates updates | Works directly from Git |
| Modules alone | Small manifest changes | Requires a prepared cache |
| Modules and offline bundle | Small changes plus archive verification | Works from the verified archive |

This supersedes the in-repository vendoring recommendation and cold Git checkout assumption in the [SF-06B dependency review](../bootstrap/sf-06/dependencies.md) and [handoff](../bootstrap/sf-06/handoff.md). Preserve their historical review evidence, version pins, advisory checks and wire fixtures. A fresh clone now needs preparation. The runtime remains offline.

## Verification and review

CI exercises both paths on macOS and Linux. GOPROXY=off prevents Go module acquisition in the build phase. It does not isolate arbitrary process networking. Require independent host network denial for [SF-08](https://github.com/Thingstead/thingstead-forge/issues/8) acceptance and compare the extracted vendor tree with a fresh generation. Revisit for private modules, new toolchains, license changes or targets that cannot consume the bundle. No publication authority is granted.
