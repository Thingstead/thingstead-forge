# D29 · Portable execution readiness

**Proposed · 22 December 2026 · Thingstead Forge maintainers**

[Proposal and feedback](https://github.com/Thingstead/thingstead-forge/issues/79#issuecomment-7961780049)
· [SF-26](../bootstrap/sf-26/README.md) · [D26](D26-workspace-adoption.md)
· [Governance](../../GOVERNANCE.md)

Allow feedback through at least 2026-12-29 17:57:42 UTC. Record the
lead decision and dissent separately after considering D26. Neither a
specification merge nor elapsed time adopts this proposal.

## Problem

A worker advertising a tool or sandbox gives a maintainer too little information to determine whether a workload is safe. A developer should still be able to plan locally when deployment is unavailable.

## Options and trade-offs

A binary presence check misses policy and custody. Requiring one specific hypervisor excludes otherwise eligible workers. A single global ready flag conflates onboarding and deployment.

## Proposed decision

Evaluate supplied synthetic worker inventories and workload requirements offline. Separate agent provider from placement, advertised controls from independent proof, and eligibility from capacity. Check verifier trust, scope, versions, expiry and revocation. Pause on uncertainty without fallback. Never enroll, probe secrets, contact workers or dispatch.

## Compatibility and migration

Reuse existing Worker, Provider and Execution concepts without editing those schemas. Preserve D26 local and deployment summaries. Synthetic eligibility can never grant deployment. No machine reconfiguration or automatic enrollment.

## Verification and review trigger

Expire one route’s proof while keeping local planning available. Reopen before live checks, enrollment or routing changes.
Use the [acceptance cases](../bootstrap/sf-26/cases.json) and
[independent handoffs](../bootstrap/sf-26/handoff.md).

Which controls require independent proof for each workload, and how should a client explain missing evidence?
