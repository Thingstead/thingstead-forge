# D30 · Adaptive engineering profile inference

**Proposed · 22 December 2026 · Thingstead Forge maintainers**

[Proposal and feedback](https://github.com/Thingstead/thingstead-forge/issues/75#issuecomment-7963055914)
· [SF-22](../bootstrap/sf-22/README.md) · [Governance](../../GOVERNANCE.md)

Keep feedback open through at least 2026-12-29 18:37:28 UTC.
Consider D27 and D28 before disposition. The lead records outcome and dissent.
Elapsed time and specification merge grant no approval.

## Problem and proposed decision

A single workspace preference can override unrelated components. Preserve SF-21 observations and send only deliberate, unambiguous scoped choices through Rune. Keep both conflicting locks visible. Never infer permission to install, migrate or execute.

## Alternatives and cost

A global manager breaks mixed repositories. Saving every observation would mask future drift. Ambiguous projects may require manual configuration.

## Compatibility and validation

Keep existing Profile files and D17 inputs intact. Preview minimal reviewed changes only.
Require independent replay of [32 cases](../bootstrap/sf-22/cases.json)
and the shared onboarding examples. Reopen for a new practice or override selector.
