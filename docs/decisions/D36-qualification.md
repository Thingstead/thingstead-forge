# D36 · Independent workspace qualification and portable acceptance evidence

**Accepted for specification · 23 December 2026 · @jwill824**

[Feedback](https://github.com/Thingstead/thingstead-forge/issues/83#issuecomment-7966246455)
· [SF-30](../bootstrap/sf-30/README.md) · [Governance](../../GOVERNANCE.md)

[Solo review and evidence](README.md#m15-solo-review) · Proposed 22 December.
Feedback remains open through at least 2026-12-29 20:19:06 UTC.
New evidence can reopen this decision.

## Problem and decision

A successful preview cannot prove checkout preservation, rollback or isolation. Require independent replay from empty state in both supported layouts with pinned inputs, validated positive observer controls and separate results per platform and filesystem. Bind redacted case evidence to the reviewed binary and scenario. Prohibited attempts fail even when denied. Missing observations block qualification.

## Alternatives and compatibility

Self-reported logs cannot detect every attempt. A hosted-only harness would exclude offline maintainers. Reuse SF-20 through SF-29 unchanged, retain all 368 definitions and add 48 integration cases. Version the evidence separately. Existing runs need fresh evidence and confer no grants. No new runtime, public CLI or runner permissions are enabled.

## Cost, validation and reopening

Observer maintenance and isolated replay cost time per target. Require independent replay of the
[48 scenarios](../bootstrap/sf-30/cases.json) and predecessor evidence
under the [harness contract](../bootstrap/sf-30/harness.md).
Reopen for changes to observer semantics, evidence version or new target.
