# D18 · Share one authorized dependency query across CLI and MCP

**Accepted · 19 December 2026 · Thingstead Forge maintainers**

[SF-06](https://github.com/Thingstead/thingstead-forge/issues/6) implements [M1-E1](../bootstrap/Initiative.explain.yaml) under [SF-02](https://github.com/Thingstead/thingstead-forge/issues/2). An agent must see the same facts as a maintainer with equivalent access. Neither an unselected sibling nor its absence may change those facts.

## Decision

Keep [D16](D16-explain.md)'s explanation query and result authoritative. CLI and a local stdio MCP server call the same Go application code. The launcher fixes one subject, its asserted GitHub source and two disjoint checkout identities. Requests can select only that authorized subject. Recheck containment and identity on every read. Never derive authority from client roots, request metadata, discovered content or model instructions.

Expose one read-only tool, `forge_explain`. Use the [official Go SDK](../bootstrap/sf-06/dependencies.md) only at the transport boundary. Retain the current CLI syntax, limits and unknowns. Keep [D17](D17-discovery.md) discovery separate. No listener, daemon, persistence, repository enumeration or execution authority is introduced.

## Alternatives and costs

| Approach | Parity | Scope and operating cost |
|---|---|---|
| Shared in-process query over stdio | One evidence model and one reader | One process per launch and a reviewed SDK dependency |
| Spawn and parse CLI output per call | Adds argument and output translation | Requires subprocess authority and repeated startup |
| Shared HTTP service | Can reuse the query | Requires authenticated sessions, network exposure and lifecycle management |

Stdio ties access to a local process. Changing scope requires a trusted restart. A client with independent shell privileges can still read whatever its host permits. Deployment isolation remains a separate control.

## Validation and review

Require the [24 cases](../bootstrap/sf-06/cases.json), earlier suites and [independent handoffs](../bootstrap/sf-06/handoff.md). Compare successful data, observable errors and hidden-sibling variants. Revisit before multi-user or remote operation, new capabilities, session reauthorization or an incompatible SDK or schema change. This decision approves the [experimental contract](../bootstrap/sf-06/README.md). Implementation and dependency changes go through separate PR review.
