# D30 · Adaptive engineering profile inference

**Accepted for specification · 23 December 2026 · @jwill824**

[Proposal and feedback](https://github.com/Thingstead/thingstead-forge/issues/75#issuecomment-7963055914)
· [SF-22](../bootstrap/sf-22/README.md) · [Governance](../../GOVERNANCE.md)

[Solo review and evidence](README.md#m15-solo-review) · Proposed 22 December.
Feedback remains open through at least 2026-12-29 18:37:28 UTC.
New evidence can reopen this decision.

## Problem and decision

A single workspace preference can override unrelated components. Preserve SF-21 observations and send only deliberate, unambiguous scoped choices through Rune. Keep both conflicting locks visible. Never infer permission to install, migrate or execute.

## Alternatives and cost

A global manager breaks mixed repositories. Saving every observation would mask future drift. Ambiguous projects may require manual configuration.

## Compatibility and validation

Keep existing Profile files and D17 inputs intact. Preview minimal reviewed changes only.
Require independent replay of [32 cases](../bootstrap/sf-22/cases.json)
and the shared onboarding examples. Reopen for a new practice or override selector.
