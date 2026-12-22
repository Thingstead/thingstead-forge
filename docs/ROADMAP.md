# Thingstead Forge · Proposed delivery roadmap

Each milestone ends with user-visible evidence. Sequence denotes dependencies, not promised release dates.

| Milestone | Initiatives | Exit demonstration | PRD |
|---|---|---|---|
| 1 · Understand and recover | CLI and MCP discovery, catalog, conventions, portable decisions | Discover two repositories without executing code. Clone the knowledge on a fresh machine and explain a dependency. | P01, P02, P08 |
| [1.5 · Configure Your Factory](bootstrap/M1.5.md) | Guided onboarding, catalog, profiles, readiness, review and reconciliation | Configure existing repositories offline, repeat with no changes, reconcile drift and reverse the approved changes. Demonstrate it on Forge. | P01, P02, P07, P10 |
| 2 · Complete one change | STEAD Method workflow, local adapter, verification, approvals, checkpointing | Interrupt a task, recover its patch, verify the candidate and show acceptance evidence. | P03, P05, P07, P08 |
| 3 · Plan a product | Optional roadmap and milestones, design profiles, guided screens, retrospective proposals | Revise one screen and show exactly which tasks and approvals need renewal. | P03, P04, P09 |
| 4 · Coordinate delivery | Infrastructure adapter, blueprints, versioned extensions and multi-repo planning | Demonstrate a reviewed provisioning plan and a staged release with a downstream distribution check. | P06, P10, P12 |
| 5 · Operate Thingstead | Shared coordinator, scoped catalogs, isolated worker pools, event recovery and backups | Simulate public contribution, denied private access, worker loss and restored service without duplicate effects. | P05, P07, P08, P11 |
| 6 · Expand adoption | SteadKit publication, migration tooling, more clients and providers | An independent author replaces a stage without modifying core or bypassing controls. | P10, P11, P13 |

## M1.5 delivery boundary

[Configure Your Factory](https://github.com/Thingstead/thingstead-forge/milestone/2)
is committed scope between M1 and M2. Start from merged discovery and
recovery while M1 packaging and launch continue. Each milestone retains its
own acceptance gates. M1.5 ends with reviewed configuration and a readiness
report. M2 consumes that configuration for one governed change. Provisioning
and coordinated releases remain in M4.

## Decision checkpoints

Follow the [two spike plans](SPIKES.md). Use milestone 1 to compare portable packaging and the SteadKit discovery protocol. Before milestone 2, run the [Keel recovery comparison](TECHNICAL.md) with a fake publisher. Keep both storage dialects in the contract tests before enabling shared execution. Follow the [repository split criteria](REPOSITORIES.md) when SDK consumers need independent releases.

## First vertical slice

See the [M1 build order and acceptance demo](bootstrap/M1.md).

Use a read-only snapshot of Git Shelf and its Homebrew tap. Detect the distribution relationship, show its evidence, let a maintainer accept a portable decision and restore it in a separate empty workspace. Remove a source file and confirm the relationship becomes stale. A CLI and an MCP request should display the same result to the same identity. This test needs no release credentials or real deployment.

Before calling this production-ready, run the [security acceptance cases](factory-spec/SECURITY.md) and [recovery drills](STATE.md). Alpha schema validation alone cannot establish those outcomes.
