# Product requirements · Thingstead Forge

**Status** · Draft for review. The agreed principles in the [configuration reference](factory-spec/README.md) govern this proposal. Release sequence and evaluation criteria below are proposed.

## Product identity

Thingstead publishes **Thingstead Forge**, the local-first software factory in the **Stead** family. The [STEAD Method](METHOD.md) defines its native lifecycle. **SteadKit** supplies the SDK for official, community and private extensions. See [product identity](IDENTITY.md) for accepted names.

## Problem and promise

An individual managing several repositories repeatedly reconstructs context, re-explains conventions and checks whether changes fit together. A maintainer of a public organization also needs to coordinate work across contributors without exposing private systems. Thingstead Forge should let both start from an intent, collaborate on important design decisions, delegate bounded work and see evidence of the outcome.

A new user should gain a useful map of an existing workspace before installing plugins or changing any repository. A maintainer should be able to answer why a release changed, what was verified, what still needs attention and which decisions survive a change of agent.

The [full factory must be open source and self-hostable](decisions/D13-open.md), including shared administration and security controls.

## Primary journeys

**Solo developer.** Point at a folder of unrelated Git repositories. Review detected tools and conflicting conventions. Select one component, approve a small fix, inspect the diff and verification evidence, then move to another computer without having to explain the product again.

**Thingstead maintainer.** Record a product objective, group initiatives under an optional milestone and approve the experience of one screen. Let workers build the other screens from the shared design system. Review a coordinated release and a proposed reusable lesson. Public contributors see only public evidence.

**Extension author.** Use SteadKit to publish a blueprint or private integration using documented interfaces, specify its capabilities and compatibility, test it against fixtures and upgrade consumers through a reviewable plan.

## Requirements and acceptance

| ID | User outcome | Evidence of success |
|---|---|---|
| P01 | Work locally without a hosted account | Discover two repos offline with no tracked changes or executed project scripts. Removing Thingstead Forge leaves the existing builds usable. |
| P02 | Preserve conventions in mixed projects | Correctly distinguish Node and .NET components, retain existing tools, explain an override and detect conflicting evidence. Optional mise support respects project trust. |
| P03 | Move from idea to an approved change | A direct bugfix bypasses product planning. A product initiative links vision, roadmap, milestone, requirements and acceptance evidence. |
| P04 | Choose collaboration per screen | Assemble a standard screen and revise a guided one. Recheck affected evidence when a design changes. |
| P05 | Delegate work across agents | A task resumes from a saved checkpoint with a different eligible runtime. Prohibited data or billing fallback pauses work. |
| P06 | Coordinate repositories and delivery | A change to a release format identifies distribution consumers, orders checks and reports partial rollout accurately. |
| P07 | Govern public and private work | An outside contribution cannot see private catalog entries, credentials or private review material. A stale approval cannot release a new artifact. |
| P08 | Recover decisions and work | Demonstrate both clone-only recovery and restore from backup. Show missing work and never repeat a completed external effect. |
| P09 | Improve deliberately | A retrospective proposes an evidenced change that can be declined, trialed or reverted. Disabling learning stops new learning runs. |
| P10 | Adopt selectively | A profile, blueprint, theme, workflow stage or provider can be replaced independently. Permission increases require review. |
| P11 | Operate continuously or interactively | CLI and MCP reach the same state. An organization job survives a client disconnect and resumes after authorization. |
| P12 | Provision through existing infrastructure | Propose a catalog change, verify the reviewed plan and observe the existing provisioner. Detect when merge itself triggers apply. |
| P13 | Learn the product through familiar actions | A new user can find workspace, verification and memory by function. The same names and STEAD phases appear in CLI help, Studio and conversational responses. |

## First usable release

A local user discovers existing repositories, reviews one inferred relationship, records one decision and completes one bounded change with evidence. A fresh client can explain the change. A restore drill demonstrates what survived. The first release can stop at a reviewed local patch.

## Measures

Track time to a useful catalog, time to first verified change, proportion of requirements with current evidence, human interruptions by reason, restore completeness, duplicate external effects and regressions after profile changes. Establish baselines before setting performance targets. Evaluate by change class. Keep measurement local unless sharing is authorized.

## Boundaries

No mandatory account, central marketplace, external methodology, specific conversational client, model vendor or repository restructuring. First release excludes autonomous production deployment, a full visual design editor and an unrestricted plugin marketplace. Real organizational configuration is separate from the public distribution.
