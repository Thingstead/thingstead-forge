# D29 · Portable execution readiness

**Accepted for specification · 23 December 2026 · @jwill824**

[Proposal and feedback](https://github.com/Thingstead/thingstead-forge/issues/79#issuecomment-7961780049)
· [SF-26](../bootstrap/sf-26/README.md) · [D26](D26-workspace-adoption.md)
· [Governance](../../GOVERNANCE.md)

[Solo review and evidence](README.md#m15-solo-review) · Proposed 22 December.
Feedback remains open through at least 2026-12-29 17:57:42 UTC.
New evidence can reopen this decision.

## Problem

A worker advertising a tool or sandbox gives a maintainer too little information to determine whether a workload is safe. A developer should still be able to plan locally when deployment is unavailable.

## Options and trade-offs

A binary presence check misses policy and custody. Requiring one specific hypervisor excludes otherwise eligible workers. A single global ready flag conflates onboarding and deployment.

## Decision

Evaluate supplied synthetic worker inventories and workload requirements offline. Separate agent provider from placement, advertised controls from independent proof, and eligibility from capacity. Check verifier trust, scope, versions, expiry and revocation. Pause on uncertainty without fallback. Never enroll, probe secrets, contact workers or dispatch.

## Compatibility and migration

Reuse existing Worker, Provider and Execution concepts without editing those schemas. Preserve D26 local and deployment summaries. Synthetic eligibility can never grant deployment. No machine reconfiguration or automatic enrollment.

## Verification and review trigger

Expire one route’s proof while keeping local planning available. Reopen before live checks, enrollment or routing changes.
Use the [acceptance cases](../bootstrap/sf-26/cases.json) and
[independent handoffs](../bootstrap/sf-26/handoff.md).

Which controls require independent proof for each workload, and how should a client explain missing evidence?
