# D33 · Guided review and persistent workspace dashboard

**Proposed · 22 December 2026 · Thingstead Forge maintainers**

[Proposal and feedback](https://github.com/Thingstead/thingstead-forge/issues/80#issuecomment-7964956347)
· [SF-27](../bootstrap/sf-27/README.md) · [Governance](../../GOVERNANCE.md)

Keep feedback open through at least 2026-12-29 19:37:34 UTC.
Record lead disposition and dissent separately. Neither merge nor elapsed
time adopts this proposal. Implementation requires accepted SF-22 through SF-26
and applicable governing decisions.

## Problem and proposed decision

Users need a concise first run and a way to revisit the same decisions. Use a presentation-independent review session across keyboard-first guided setup, a returning dashboard and accessible plain text. Keep the SF-20 JSON plan deterministic and preview-only. Separate inspection consent from explicit default-decline write approval.

## Alternatives, compatibility and migration

A wizard alone obscures later changes. Independent UI planners risk divergent decisions. Preserve current CLI and schemas. Existing workspaces need explicit binding and ownership checks before adoption. No browser state or displayed command conveys authority. Maintaining two accessible renderers requires parity tests.

## Validation and reopening

Require independent replay of the [40 cases](../bootstrap/sf-27/cases.json)
and [handoffs](../bootstrap/sf-27/handoff.md) with common controls.
Reopen for new clients, unattended commands or changed consent semantics.
