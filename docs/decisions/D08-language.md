# D08 · Go for the shared runtime

**Accepted · 19 December 2026**

Use one Go module and CLI binary for the coordinator and worker. Allow TypeScript for Studio and any conforming plugin language.

## Tradeoffs

Go fits local distribution and process supervision. Node offers direct JavaScript provider integration. .NET is credible if team familiarity and deployment tests outweigh Go tooling benefits.

## Acceptance test

Compare clean-machine packaging, SQLite and process cancellation across the three target platforms. Reconsider if a required SDK cannot be bridged safely.

[Technical review](../TECHNICAL.md) · [Repository strategy](../REPOSITORIES.md)
