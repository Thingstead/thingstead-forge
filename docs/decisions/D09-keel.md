# D09 · Embedded workflow execution

**Accepted · 19 December 2026**

Keep STEAD semantics in Keel and compile workflow data to pinned dependency graphs. Compare SQL-backed scheduling against go-workflows before committing.

## Tradeoffs

Local users need durable waits without another service. Raw SQL assigns timer, retry and upgrade correctness to maintainers. A replay library adds determinism and migration constraints. Temporal requires a service.

## Acceptance test

Run identical fault and upgrade fixtures on SQLite and PostgreSQL. Adopt a library if it passes and reduces owned scheduling behavior.

[Technical review](../TECHNICAL.md) · [Repository strategy](../REPOSITORIES.md)
