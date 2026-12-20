# D16 · A stateless explanation query for the first Go slice

**Accepted · 19 December 2026 · Thingstead Forge maintainers**

[SF-04](https://github.com/Thingstead/thingstead-forge/issues/4) implements the first part of [M1-E1](../bootstrap/Initiative.explain.yaml). A maintainer needs to trace a consumer to a particular release reference without trusting checkout code. The same answer must eventually serve multiple clients.

## Decision

Use one module, `github.com/Thingstead/thingstead-forge`, in the [D08](D08-language.md) modular monolith. Organize internal packages by capability. Keep the application query independent of transport and filesystem details. Dependencies point inward. Use concrete functions until a second implementation or a test needs a narrow interface.

| Boundary | Owns | Must leave to the caller |
|---|---|---|
| `cmd/thingstead-forge` | Wire dependencies and return an exit code | Business rules |
| `internal/cli` | Parse flags, render text or JSON, map errors | Relationship decisions |
| `internal/workspace` | Bind explicitly selected roots and provide bounded reads | Interpreting Ruby |
| `internal/fjord/homebrew` | Inspect supplied bytes and classify a literal reference | File access, network and rendering |
| `internal/explain` | Coordinate the query and construct evidence-backed results | Transport, persistence and policy expansion |

Keep the reader built in. Supply a trusted source identity separately from the checkout. A path or basename cannot establish ownership. Return observations alongside explicit unknowns. Preserve the same query for SF-06. Store no state in SF-04.

## Dependencies and tradeoffs

Choose the Go standard library for this slice. Use a dedicated `flag.FlagSet`, `encoding/json`, `net/url`, `crypto/sha256`, rooted filesystem operations and `testing`. Keep the existing Python bootstrap checks. Pin a supported, reviewed Go patch in module/tooling configuration at construction. Record the actual toolchain. Keep mise optional.

Cobra offers command help and completion at the cost of a dependency tree. Revisit when multiple commands need shared behavior. A Ruby runtime would handle dynamic expressions but introduces execution authority. Keep unsupported forms explicit. Extract a SteadKit reader only after a second reader validates the boundary. Defer SQLite, remote workers, Aspire and model providers. The price is explicit inputs and limited syntax.

## Validation and review

Use the [SF-04 contract](../bootstrap/sf-04/README.md) and its synthetic cases. Revisit if a client has to duplicate matching logic, a second reader needs a different evidence shape or containment cannot be guaranteed. Preserve [D15](D15-identity.md) alias behavior. Public changes follow [governance](../../GOVERNANCE.md). This decision grants no execution authority.
