# D37 · Public self-adoption and reproducible factory bootstrap

**Accepted for specification · 23 December 2026 · @jwill824**

[Feedback](https://github.com/Thingstead/thingstead-forge/issues/84#issuecomment-7966246878)
· [SF-31](../bootstrap/sf-31/README.md) · [Governance](../../GOVERNANCE.md)

[Solo review and evidence](README.md#m15-solo-review) · Proposed 22 December.
Feedback remains open through at least 2026-12-29 20:19:06 UTC.
New evidence can reopen this decision.

## Problem and decision

Prove that a fresh maintainer can onboard a clean public Forge checkout into a separate empty workspace through ordinary interfaces. Require qualified SF-30 controls, byte preservation of the entire checkout including project seed and design assets, redacted review, verified no-op repeat, authorized reversal and independent reproduction from public inputs.

## Alternatives and compatibility

An in-place bootstrap risks overwriting project settings. Private templates or repository-specific shortcuts would hide portability gaps. Keep the current schemas and ownership rules. Pin the checkout and review baseline changes explicitly. No source migration, repository edits or implicit trust. Add 24 adoption cases. This decision authorizes no live operation.

## Cost, validation and reopening

A new source revision may require a reviewed reference update. Require independent replay of the
[24 scenarios](../bootstrap/sf-31/cases.json) and predecessor evidence
under the [harness contract](../bootstrap/sf-30/harness.md).
Reopen for changes to discovery scope, project ownership or a new bootstrap dependency.
