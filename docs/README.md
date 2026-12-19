# Thingstead Forge · Product and architecture handbook

**Handbook 0.10 · 19 December 2026**

**Thingstead Forge** is the software factory in the Stead family. It implements the [STEAD Method](METHOD.md) and supports extensions through SteadKit. The [product names and component directory](IDENTITY.md) are approved. This handbook records the design of an open-source project. Nothing in this package provisions infrastructure, changes a repository or establishes a production policy.

## Start here

1. [Product requirements](PRD.md) defines the audience, outcomes, boundaries and acceptance tests.
2. [System architecture](ARCHITECTURE.md) explains the components, deployment modes, trust boundaries and delivery sequence.
3. [State and institutional memory](STATE.md) assigns authority, defines export and recovery, and works through a concrete example.
4. [Decision register](decisions/README.md) distinguishes settled principles from proposed implementation choices.
5. [Roadmap and acceptance](ROADMAP.md) turns the design into testable milestones.
6. [Configuration reference](factory-spec/README.md) and [security model](factory-spec/SECURITY.md) contain the earlier alpha contracts and examples. Examples are independent fixtures, not deployment settings.

## Open source and operations

The [self-hosting commitment](decisions/D13-open.md) is accepted. Review the [licensing, governance and services model](ECOSYSTEM.md), [tracking model](bootstrap/TRACKING.md) and [seed backlog](bootstrap/BACKLOG.csv).

## First implementation milestone

Review the [bootstrap strategy](bootstrap/README.md), [engineering conventions](bootstrap/ENGINEERING.md), [M1 demo](bootstrap/M1.md) and [first handoff](bootstrap/handoff.md). These are proposals for review.

## Engineering review

Read the [technical architecture](TECHNICAL.md) for the runtime, execution protocol and Git Shelf pilot. The [repository map](REPOSITORIES.md) defines initial ownership and when to split packages. D05–D15 are accepted. The [two technical spikes](SPIKES.md) describe the Aspire development environment, open implementation choices and required evidence.

## How to maintain this set

Keep one canonical copy of each fact. Product behavior belongs in the PRD. System boundaries belong in architecture. Consequential choices and alternatives belong in decision records. A schema owns its field types. An example illustrates usage. A roadmap may change without changing the product contract.

For each material change, link a requirement, amend the affected design section, record the decision if consequential, and attach acceptance evidence. Supersede an accepted decision with a new record. Keep user-specific settings, provider credentials, private product maps and real incident reports outside the public handbook. A public release can include this documentation after review of the bundled examples and links.

[Landing page copy and documentation release plan](LAUNCH.md) · [Project provisioning blueprint](../blueprints/open-source-product/README.md)
