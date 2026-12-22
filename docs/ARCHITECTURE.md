# Thingstead Forge · System architecture

**Status** · Accepted reference architecture. [Component names](IDENTITY.md) are accepted. [Aspire](decisions/D12-aspire.md) coordinates distributed development. Multiple boxes can run inside one process.

See [technical design and runtime tests](TECHNICAL.md) and [repository structure](REPOSITORIES.md) for the implementation plan.

## Context and containers

```mermaid
flowchart TD
  Person[Developer or maintainer] --> Client[CLI, MCP clients, Thingstead Forge Studio]
  Client --> API[Workspace API and identity]
  Sources[Git, CI, infrastructure, monitoring] --> Intake[Authenticated event intake]
  Intake --> Engine
  API --> Engine[Keel · Workflow and scheduling]
  Engine <--> Catalog[Fjord · Software catalog]
  API --> Havn[Havn · Workspace]
  Havn --> Catalog
  API --> North[North · Strategy]
  North --> Saga[Saga · Product planning]
  Saga --> Engine
  Rune[Rune · Configuration] --> Engine
  Stave[Stave · Design system] --> Engine
  Engine <--> Edda[Edda · Scoped knowledge]
  Edda --> Docs
  Catalog --> Docs[Versioned knowledge and configuration]
  Engine <--> DB[(Operational database)]
  Engine --> Worker[Ravn · Isolated agent execution]
  Worker --> Evidence[Varde · Verification evidence]
  Evidence --> Engine
  Engine --> Broker[Authorized publisher and provisioner]
  Broker --> Sources
```

All clients operate on stable workspace and initiative IDs. A conversational client can make a request, receive a job ID, disconnect, and retrieve results later. The same tool may serve as a client or a worker. Track parent execution IDs to prevent recursive submissions.

## Deployment

| Responsibility | Personal | Thingstead |
|---|---|---|
| Coordinator | In-process CLI or optional daemon | Authenticated always-on service |
| Operational writer | Single local coordinator with SQLite | Shared coordinator using PostgreSQL transactions |
| Knowledge | Local Markdown/YAML, optional private Git remote | Protected workspace records and scoped product repositories |
| Worker | Restricted local process or isolated VM | Separate untrusted, approved and deployment pools |
| Evidence | Local content-addressed files | Private object storage with access checks |
| Recovery | Explicit export and off-device snapshot | Database recovery, artifact versions, Git mirrors and periodic logical export |

One workspace has one active authority for writes. A connected laptop caches authorized views. It can draft an offline proposal, then submit it against the last seen revision. A conflict requires reconciliation. Offline actions cannot grant shared approvals or publish on behalf of the organization.

## Automatic workspace configuration

[Proposed D38](decisions/D38-go-boundaries.md) defines the Go package boundaries, shared values and verification plan for this workflow.

[M1.5](bootstrap/M1.5.md) adds a planning step before any work runs.
Under [proposed D26](decisions/D26-workspace-adoption.md), Havn accepts
explicit roots in both independent and parent-directory layouts. A parent
destination permits no sibling discovery. Only its own disjoint, reviewed
configuration files can change. See [SF-20](bootstrap/sf-20/README.md). Fjord proposes
components and evidenced relationships. Rune resolves practices against
reviewed policy. A readiness check explains eligible workers independently
of model selection. The CLI and future conversational clients show the same
plan and reasons. Edda preserves reviewed rationale where requested.

```mermaid
flowchart LR
  Roots[Selected roots] --> Facts[Bounded observations]
  Facts --> Proposal[Catalog and practice proposals]
  Policy[Reviewed profiles and constraints] --> Proposal
  Proposal --> Plan[Diff and readiness]
  Plan --> Review{Human review}
  Review -->|revise| Proposal
  Review -->|decline| Stop[Leave files unchanged]
  Review -->|approve| Check{Baseline current?}
  Check -->|no| PlanAgain[Recompute and review]
  Check -->|yes| Apply[Write owned workspace files]
  Apply --> Verify[Verify and record baseline]
  Verify -->|new evidence| Facts
```

A single coordinator owns the write. Bind approval to the exact selected
identities, source evidence, destination baseline, policy, versions and
proposed bytes. Revalidate each before writing. Rebinding a workspace can
reproduce the same logical plan while requiring fresh authorization.
An accepted configuration grants no ability to run a task or provision a
resource. The [configuration rules](factory-spec/README.md#resolution-rules)
and [single-coordinator decision](decisions/D06-execution.md) still apply.

## Domain and planning

Workspace membership and graph relationships are separate. A product can span repositories, an application can have multiple targets, and several products can consume one library. A component points to its source root and revision. Typed relationships reference APIs, dependencies, resources, distribution, design, ownership, policies and deployments. Preserve provenance and validity time. Filter before traversal or aggregation.

Optional product management links vision → objectives → roadmap → milestones → initiatives. An initiative may enter directly. Workstreams group tasks, each with one or more execution attempts. Evidence ties a requirement to the exact source, design, configuration and artifact it verifies.

## STEAD Method and SteadKit

The [STEAD Method](METHOD.md) maps thirteen native stages to Specify, Translate, Execute, Assess and Deliver, with the retrospective as a configurable feedback loop. Keel owns transitions and scheduling. Ravn invokes the selected agent runtime. Varde evaluates evidence. Edda retains reviewed knowledge. The policy engine and brokers enforce authorization across all four.

SteadKit exposes extension contracts for providers, stages, blueprints and integrations. It is an SDK boundary. Each implementation must declare compatibility, required capabilities, outputs and permissions. Official, private and community implementations face the same checks.

A bugfix can reduce discovery to reproduction and a regression test. Independently replaceable stages declare inputs, outputs and evidence. A skipped stage records its reason. Replacement cannot remove mandatory checks. A revised requirement invalidates dependent evidence and authorization. Work with independent dependencies may continue.

## How an action moves through the system

1. Verify identity or webhook signature, deduplicate delivery and persist the request. Imported issue text has no authority.
2. Resolve the approved workspace policy, profile lock, repository revisions and per-component practices. Load the smallest authorized context. Separate asserted relationships from detected, inferred and observed ones.
3. Persist a task and its pending dispatch in one transaction. Lease to a worker by identity, trust, environment, model destination, billing and capacity. A new lease generation fences expired attempts.
4. Execute with an installed authorized coding tool, API runtime, local model or remote agent. Worker location and model destination are independent. Control secrets through the broker. Checkpoint patch, source references and evidence outside provider sessions.
5. Verify the actual candidate independently. Bind decisions to the revision, environment, policy, operation and expiry. Recheck access immediately before use.
6. Reserve a stable operation ID before publishing. After a timeout, inspect the external provider before retrying. Surface unknown outcomes. A GitHub merge that triggers infrastructure apply is a privileged action.
7. Reconcile current deployments, publish scoped summaries and run the selected retrospective. Keep historical observations separate from current state.

## Extension and failure boundaries

Profiles compose practices, blueprints, design systems and workflow choices. Agents define duties, skills supply guidance, and plugins implement capabilities. Built-in, community and private code obey the same permissions. Pin content, inspect migrations, isolate execution and support reverting profile versions. See the [security model](factory-spec/SECURITY.md) for explicit trust controls.

An unavailable model pauses or selects an independently authorized route. An unavailable database stops new privileged dispatch. A missing artifact invalidates the evidence claim until recovered or rerun. An untrusted worker never supplies a release artifact directly. A disconnected client does not invalidate a healthy worker lease. See [state and recovery](STATE.md).
