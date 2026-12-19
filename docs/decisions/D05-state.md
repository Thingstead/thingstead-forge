# D05 · Separate authored knowledge from active execution

Accepted · 19 December 2026 · P01, P08, P09

**Context.** Readers need durable history without installing Thingstead Forge. Workers need concurrent updates, restart safety and controlled access.

**Options.** Git alone makes changes reviewable but handles high-frequency leases and transactional budgets poorly. A database alone provides transactions but makes independent inspection and exit harder. Separate stores fit both needs with additional recovery coordination.

**Decision.** Assign one authority per fact as described in [State](../STATE.md). Use Markdown and YAML for reviewed records, SQLite or PostgreSQL for execution, immutable files or objects for evidence and disposable indexes for retrieval.

**Cost and validation.** References can break across stores. Require revision links, export manifests, gap reporting and restore drills. Revisit if a required external tracker owns a class of records or recovery drills fail.
