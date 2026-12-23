# D34 · Approval-bound workspace transactions and recovery

**Accepted for specification · 23 December 2026 · @jwill824**

[Proposal and feedback](https://github.com/Thingstead/thingstead-forge/issues/81#issuecomment-7964956799)
· [SF-28](../bootstrap/sf-28/README.md) · [Governance](../../GOVERNANCE.md)

[Solo review and evidence](README.md#m15-solo-review) · Proposed 22 December.
Feedback remains open through at least 2026-12-29 19:37:34 UTC.
New evidence can reopen this decision.

Implementation requires accepted SF-27
and applicable governing decisions.

## Problem and decision

An interrupted multi-file update can strand a workspace. Bind one-use local approval to exact bytes, actor, roots, policy and plan. Require a protected single writer, revalidation, durable recovery intent before publication, verified output and baseline commit. Preserve later edits and block ambiguous recovery.

## Alternatives, compatibility and migration

Direct overwrites lose preimages. A whole-directory swap risks unrelated files. Keep the three existing SF-20 targets, store bindings, pins and journal privately outside the workspace, and require separate adoption of unowned files. Unsupported filesystems remain preview-only where safe. No unattended writes. Platforms without enforceable guards cannot write.

## Validation and reopening

Require independent replay of the [48 cases](../bootstrap/sf-28/cases.json)
and [handoffs](../bootstrap/sf-28/handoff.md) with common controls.
Reopen for new stores, filesystem guarantees or approval delegation.
