# D28 · Deterministic configuration resolution with provenance

**Proposed · 22 December 2026 · Thingstead Forge maintainers**

[Proposal and feedback](https://github.com/Thingstead/thingstead-forge/issues/77#issuecomment-7961779507)
· [SF-24](../bootstrap/sf-24/README.md) · [D26](D26-workspace-adoption.md)
· [Governance](../../GOVERNANCE.md)

Allow feedback through at least 2026-12-29 17:57:41 UTC. Record the
lead decision and dissent separately after considering D26. Neither a
specification merge nor elapsed time adopts this proposal.

## Problem

Conflicting lockfiles, overrides and organization restrictions can produce different answers depending on traversal order. Maintainers need a reproducible explanation of every selection.

## Options and trade-offs

Last-file-wins hides conflicts. Choosing a default for every ambiguity could migrate an existing project without review. A mandatory policy can veto a selection but cannot silently choose a substitute.

## Proposed decision

Resolve pinned local profiles per repository, component and practice. Intersect mandatory rules before selecting preferences. Retain observed, configured and effective values with rule and evidence references. Preserve conflicts even after an exact override. Reject cycles and pause on competing equally specific choices.

## Compatibility and migration

Preserve D17 behavior and the existing public profile and SF-20 plan shapes. Project only supported manager choices. Keep detailed traces internal. No implicit migration, policy grant or checkout edits.

## Verification and review trigger

Compare reordered profiles and changed policy pins. Reopen if equal-ranked candidates produce different results or provenance cannot reconstruct a choice.
Use the [acceptance cases](../bootstrap/sf-24/cases.json) and
[independent handoffs](../bootstrap/sf-24/handoff.md).

Are the precedence and tie rules predictable for mixed workspaces and inherited policies?
