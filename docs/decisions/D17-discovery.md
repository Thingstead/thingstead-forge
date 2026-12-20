# D17 · Preserve practice evidence during workspace discovery

**Accepted · 19 December 2026 · Thingstead Forge maintainers**

[SF-05](https://github.com/Thingstead/thingstead-forge/issues/5) extends [D16](D16-explain.md) for [P01 and P02](../PRD.md). A maintainer needs to distinguish legitimate variation across components from competing declarations within one component.

## Decision

A caller selects the repositories. Havn bounds access. Readers emit immutable observations from passive files. A deterministic resolver combines those observations with reviewed configuration and applicable constraints. The query returns the observed, configured and effective values separately, with evidence, reason and conflict state. Clients render that one result. Resolution never authorizes execution or migration.

A repository-wide winner would discard valid differences between sibling packages. Picking the first lockfile would make traversal order influence policy. A three-layer result costs more space and requires provenance, but a maintainer can withdraw an override and reproduce the original conflict without touching a checkout.

## Consequences and review

Use the [discovery contract](../bootstrap/sf-05/README.md) and [four handoffs](../bootstrap/sf-05/handoff.md). Compare identical inputs before and after a scoped selection. Require unchanged evidence, unchanged siblings and portable results after relocation. Revisit if workspace-wide lock ownership, imported profiles or another ecosystem cannot be represented without guessing. Preserve SF-04 behavior. The experimental transport remains subject to review under [governance](../../GOVERNANCE.md).
