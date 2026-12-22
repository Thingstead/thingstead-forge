# D32 · Built-in profiles and progressive configuration

**Proposed · 22 December 2026 · Thingstead Forge maintainers**

[Proposal and feedback](https://github.com/Thingstead/thingstead-forge/issues/78#issuecomment-7963056777)
· [SF-25](../bootstrap/sf-25/README.md) · [Governance](../../GOVERNANCE.md)

Keep feedback open through at least 2026-12-29 18:37:28 UTC.
Consider D28 and D26 before disposition. The lead records outcome and dissent.
Elapsed time and specification merge grant no approval.

## Problem and proposed decision

First use should work offline without sacrificing reproducibility. Offer Personal, Open Source, Team and Organization as composable presets. Explain every value. Pin accepted versions and digests in the reviewed adoption baseline. Mandatory restrictions survive every switch.

## Alternatives and cost

A required questionnaire adds friction. Floating defaults change accepted behavior after upgrades. Retaining historic bundles costs space. Missing pins can delay upgrades.

## Compatibility and validation

Retain minimal Workspace and existing schemas. Review initial binding for older workspaces and diff upgrades explicitly. No preset grants access.
Require independent replay of [32 cases](../bootstrap/sf-25/cases.json)
and the shared onboarding examples. Reopen for a new preset, persistence format or policy source.
