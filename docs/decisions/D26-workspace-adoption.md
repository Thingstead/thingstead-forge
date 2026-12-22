# D26 · Reviewable workspace adoption

**Proposed · 22 December 2026 · Thingstead Forge maintainers**

[Proposal and feedback](https://github.com/Thingstead/thingstead-forge/issues/73#issuecomment-7958114542)
· [SF-20](../bootstrap/sf-20/README.md) · [Governance](../../GOVERNANCE.md)

Allow feedback until at least 2026-12-29 16:08:39 UTC, seven days after
posting. The lead records the outcome, independent review and dissent here.
Merging the specification or reaching the deadline confers no authority.

## Problem and options

Someone with several checkouts in one directory wants to adopt Forge without
opening unrelated projects, losing existing settings or trusting checkout code.

| Approach | User benefit | Cost or risk |
| --- | --- | --- |
| Separate workspace only | Simple disjoint roots | Forces a different layout |
| Enumerate the parent and configure automatically | Few initial prompts | Reveals unrelated projects and can persist wrong choices |
| Explicit roots, independent or parent destination, reviewed plan | Fits both layouts with bounded reads | Requires identity checks and a review step |

## Proposed decision

Support both layouts in the first implementation. Havn separates authority
over selected inputs from ownership of a narrow output directory. The only
overlap exception lets the workspace be a strict ancestor of explicitly
selected roots. Its own .tforge tree must remain disjoint from every input.
Preserve [D17](D17-discovery.md) between repository roots. No recursive
workspace search or automatic sibling selection.

Keep initialization useful without writes. Persist portable IDs, keep physical
bindings local, preserve existing practices, and explain conflicting evidence.
Require no model, hosted service, dedicated account or specific hypervisor.
Optional agent explanations may consume a reviewed redacted plan separately.
A plan, a readiness finding and a grant serve different purposes. Only an
authorized coordinator may commit exact reviewed changes under
[D06](D06-execution.md). No task execution follows adoption.

## Compatibility, migration and validation

Existing Workspace documents, discovery JSON profiles, MCP and CLI queries
retain their current meanings. Version the onboarding plan independently.
Preserve unmanaged resources, refuse unknown versions and review migrations
as separate reversible changes. See [ownership and migration](../bootstrap/sf-20/ownership.md).
The additional review and local rebinding cost protects portable plans from
becoming transferable grants.

Require [32 cases](../bootstrap/sf-20/cases.json) and independent evidence
per [handoff](../bootstrap/sf-20/handoff.md). Reopen for implicit root discovery,
nested authorities, automated writes, changed trust boundaries or an unsafe
platform. No runtime change or permission is part of this proposal.
