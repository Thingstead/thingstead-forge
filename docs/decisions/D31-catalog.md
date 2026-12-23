# D31 · Portable workspace catalog and relationships

**Accepted for specification · 23 December 2026 · @jwill824**

[Proposal and feedback](https://github.com/Thingstead/thingstead-forge/issues/76#issuecomment-7963056342)
· [SF-23](../bootstrap/sf-23/README.md) · [Governance](../../GOVERNANCE.md)

[Solo review and evidence](README.md#m15-solo-review) · Proposed 22 December.
Feedback remains open through at least 2026-12-29 18:37:28 UTC.
New evidence can reopen this decision.

## Problem and decision

Host paths break relocation and speculative dependencies misdirect impact analysis. Use the SF-20 component digest, relative directories and consumer-to-provider edges with source evidence. Keep uncertain links in review.

## Alternatives and cost

Display names collide and directory proximity alone cannot establish a dependency. Sparse graphs leave some impact questions unanswered.

## Compatibility and validation

Preserve existing Catalog documents. Review identity mappings and removals separately. No automatic rewrite or expanded scanning.
Require independent replay of [32 cases](../bootstrap/sf-23/cases.json)
and the shared onboarding examples. Reopen for a new evidence reader or identity algorithm.
