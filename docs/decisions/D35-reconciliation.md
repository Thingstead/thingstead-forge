# D35 · Evidence-based workspace reconciliation

**Accepted for specification · 23 December 2026 · @jwill824**

[Proposal and feedback](https://github.com/Thingstead/thingstead-forge/issues/82#issuecomment-7964957222)
· [SF-29](../bootstrap/sf-29/README.md) · [Governance](../../GOVERNANCE.md)

[Solo review and evidence](README.md#m15-solo-review) · Proposed 22 December.
Feedback remains open through at least 2026-12-29 19:37:34 UTC.
New evidence can reopen this decision.

Implementation requires accepted SF-28
and applicable governing decisions.

## Problem and decision

Repository changes and human edits can disagree. Compare the last verified baseline, current configuration and fresh explicitly scoped observations. Explain minimal changes, retain overrides, flag missing evidence and route accepted proposals through fresh review and transaction checks.

## Alternatives, compatibility and migration

Automatic regeneration could erase intent. Comparing only two snapshots loses edit history. Preserve existing resources. Missing baselines need explicit binding review. No automatic deletion, monitoring, new CLI verbs or restoration of past grants. Conservative merging can require more manual decisions.

## Validation and reopening

Require independent replay of the [40 cases](../bootstrap/sf-29/cases.json)
and [handoffs](../bootstrap/sf-29/handoff.md) with common controls.
Reopen for automatic monitoring, new identity rules or destructive reconciliation.
