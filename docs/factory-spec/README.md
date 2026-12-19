# Thingstead Forge · Configuration and execution
Decision record and proposed factory/v1alpha1 contracts · 19 December 2026

The product principles below are agreed. Names, syntax, scheduling algorithms, vendors and file boundaries are draft design choices. This bundle contains specifications and fixtures. It does not install agents or run workflows.

## Stead terminology

Rune resolves these Thingstead Forge contracts. [SteadKit](../IDENTITY.md) provides the extension SDK. The [STEAD Method](../METHOD.md) groups the existing workflow stages. Product names do not change the factory/v1alpha1 protocol identifier or stage IDs.

## Locked principles
- Support single-command installation where available, local-first use without an account, optional background and shared operation, and independent use after uninstalling Thingstead Forge.
- Begin with scoped read-only discovery. Preserve existing repositories without mandatory edits. Separate observed conventions from adopted policy. Supply complete usable defaults, progressively disclose advanced choices, and explain each resolved setting.
- Keep profiles portable, inheritable and versioned. Make blueprints upgradeable throughout the lifecycle. Distribute design systems independently. Allow automatic composition and hands-on direction per screen.
- Ship a coherent native, replaceable SDLC with optional product management. Use human-led intake and design, bounded autonomous execution, evidence-based verification, configurable gates and configurable retrospectives. Keep knowledge scoped to its workspace.
- Support first-party, community and private extensions through the same language-independent contracts. Make permissions explicit and enforceable. Start with Git distribution and optional registries. Pin versions and immutable digests. Show update plans, compatibility, permissions and migrations before adoption.
- Support observe, advise, remediate and enforce modes for organizational adoption. Existing mandatory controls remain in force.
- Offer MCP from the beginning alongside the CLI and shared API. Hermes is one possible client. No client, agent subscription, hosting vendor or external methodology is required by the core.

## How to read the contracts
Each YAML document has apiVersion, kind, metadata.name, optional metadata.version and spec. Each schema is JSON Schema Draft 2020-12 for the JSON-compatible YAML data model. Reject duplicate keys, custom tags and unexpected fields at ingestion. References in this draft are workspace-relative names. Examples are independent fixtures, including synthetic packages and digests. They are not an installable profile. The minimal Workspace implies local operation, built-in defaults, discovery only until execution is configured, no paid fallback and no remote source access.

Run `python3 validate.py` with PyYAML and jsonschema 4 available to check the included fixtures. The script checks shape and selected rejection cases. Runtime checks below require a resolver, scheduler and policy engine. They are not implemented by this validator.

## Resolution rules
1. Resolve references against the lock, detect inheritance and task cycles, validate extension compatibility, unique identifiers, component paths and worker membership. Do not fetch or execute arbitrary manifest instructions during discovery.
2. Resolve tools per component and ecosystem within its package or solution boundary. Profiles may contain multiple practices. Union allowed alternatives only within an explicitly composed rule. Apply mandatory constraints by intersection. Empty intersections block with an explanation.
3. For existing projects prefer explicit valid component settings, then compatible observed tools. Use the closest applicable stack/path rule for defaults. Use defaults for new projects or absent evidence. If equally specific rules disagree or lockfiles conflict in one package root, report ambiguity. Do not silently migrate or infer that every supported framework must run. Distinct test projects may intentionally use different frameworks.
4. Native project metadata owns dependencies. The environment adapter supplies tool versions and named tasks. With auto, check for mise configuration as data. Invoke only approved tasks from trusted revisions in isolation. Never auto-trust a checkout. An explicitly required mise task that cannot run blocks its check. If no task was bound, use the detected native command. Record the chosen root, rule source, command, tool versions and reason.
5. New work resolves factory, organization, workspace, blueprint, repository and initiative preferences in that order. User grants, mandatory policies and runtime constraints always restrict the result. Recheck authorization at execution and before side effects. In-flight jobs retain pinned inputs unless explicitly replanned.

## Execution contract
A client submits intent and retrieves status by ID. An agent role defines duties. An adapter runs an existing coding harness or supplies a model to Thingstead Forge's own tool loop. A worker supplies compute and isolation. Provider and location are independent. A remote worker can use a model local to that worker. Local execution alone does not imply local inference.

The scheduler filters by current identity, tenant, repository scope, task capabilities, tool grants, data destinations, authentication mode, interactive availability, plan eligibility, available budget and concurrency. Only then does it select an ordered route. Default to pause on unavailable capacity. A next-approved fallback must independently pass every check. Never infer subscription rights from an installed binary. Never relay personal session credentials between workers. Only secret references appear in manifests. No implicit paid or cloud fallback. Zero monthlyApiCents forbids metered API work. Reserve estimated spend before dispatch, limit concurrent reservations and reconcile actual usage. Unknown usage stays unknown.

Each assignment carries initiative, task, attempt, lease generation, pinned source revisions, resolved profile digest, allowed paths and tools, acceptance criteria, output contract and deadline. Job states progress from queued to leased to running, then verifying and completed. Waiting for input, blocked, failed and cancelled are explicit outcomes. Emit structured progress, usage if available, artifact references and permission requests. Redact secrets and retain only necessary logs. Cancellation revokes leases and stops tool access. Expired attempts cannot publish. Reconcile externally visible actions by stable operation ID before retry. Checkpoint patches, commits and evidence separately from optional provider session IDs.

Use isolated worktrees for change separation and OS or container controls for security. Treat repository content as untrusted. Use separate authorization for publishing, infrastructure and deployment. Verify independently on the actual candidate revision. A changed revision invalidates affected evidence and approvals. Retrospectives can recommend routing changes, never grant themselves permissions or remove required checks.

## Reading paths
- Individual use begins with [minimal workspace](examples/Workspace.minimal.yaml), [mixed stack](examples/Profile.yaml), [catalog](examples/Catalog.yaml) and [optional mise mapping](examples/Profile.with-mise.yaml).
- Local interactive work uses [role](examples/Agent.yaml), [CLI binding](examples/Provider.yaml), [worker](examples/Worker.yaml) and [routing](examples/Execution.yaml).
- For local inference, register [private-model](examples/Provider.private-model.yaml) on the selected worker and route to it. Verify model tool support, actual endpoint locality and network restrictions.
- To explore organization mode, change Workspace mode to shared and select execution and policy named organization. Review [policy](examples/Policy.organization.yaml), [routing](examples/Execution.organization.yaml), [worker](examples/Worker.linux.yaml) and [API provider](examples/Provider.org-api.yaml). These examples intentionally use synthetic credentials and model names. The proposed monthly allowance is illustrative.
- The feature workflow orders 13 stages. Construction approval follows planning. Acceptance requires review of evidence. Production approval precedes release side effects. Disabled or irrelevant stages record why they were skipped. Gate names are policy references. A stage replacement cannot skip mandatory gates.

## Contract index
- [Agent](schemas/Agent.schema.json) · [YAML](examples/Agent.yaml) — The role requests permissions. The worker enforces the effective intersection.
- [Architecture](schemas/Architecture.schema.json) · [YAML](examples/Architecture.yaml) — Architecture rules are checked by the named verifier.
- [Blueprint](schemas/Blueprint.schema.json) · [YAML](examples/Blueprint.yaml) — Lifecycle defaults for new applications.
- [Catalog](schemas/Catalog.schema.json) · [YAML](examples/Catalog.yaml) — Workspace-relative component roots. Edges point from consumer to provider.
- [DesignSystem](schemas/DesignSystem.schema.json) · [YAML](examples/DesignSystem.yaml) — Select reusable themes, packages and behavior guidance.
- [Execution](schemas/Execution.schema.json) · [YAML](examples/Execution.yaml) — Eligible routes are ordered. Never widen data access or billing on failure.
- [ExtensionLock](schemas/ExtensionLock.schema.json) · [YAML](examples/ExtensionLock.yaml) — Illustrative immutable resolutions. Never treat example digests as published artifacts.
- [Infrastructure](schemas/Infrastructure.schema.json) · [YAML](examples/Infrastructure.yaml) — Use the configured infrastructure authority for desired-state changes.
- [Initiative](schemas/Initiative.schema.json) · [YAML](examples/Initiative.yaml) — Direct entry point with optional product linkage.
- [Milestone](schemas/Milestone.schema.json) · [YAML](examples/Milestone.yaml) — Independently accepted product outcome.
- [Notifications](schemas/Notifications.schema.json) · [YAML](examples/Notifications.yaml) — Only authorized recipients may see the linked decision.
- [Plugin](schemas/Plugin.schema.json) · [YAML](examples/Plugin.yaml) — Executable extension manifest. Grants are separate.
- [Policy](schemas/Policy.schema.json) · [YAML](examples/Policy.yaml) — Deny wins. Human decisions bind the action, revision and environment.
- [Product](schemas/Product.schema.json) · [YAML](examples/Product.yaml) — Optional strategic layer.
- [Profile](schemas/Profile.schema.json) · [YAML](examples/Profile.yaml) — Per-component conventions. Existing supported tools take precedence over defaults.
- [Provider](schemas/Provider.schema.json) · [YAML](examples/Provider.yaml) — Binding to a supported coding tool or model endpoint. Credentials remain with the worker.
- [Release](schemas/Release.schema.json) · [YAML](examples/Release.yaml) — Promotion requires evidence for the same artifact.
- [Retrospective](schemas/Retrospective.schema.json) · [YAML](examples/Retrospective.yaml) — Workspace-only by default. Improvements require measured comparisons.
- [Skill](schemas/Skill.schema.json) · [YAML](examples/Skill.yaml) — Guidance confers no authority.
- [Task](schemas/Task.schema.json) · [YAML](examples/Task.yaml) — One bounded unit of work.
- [Theme](schemas/Theme.schema.json) · [YAML](examples/Theme.yaml) — Semantic token values or aliases, resolved after inheritance.
- [Trigger](schemas/Trigger.schema.json) · [YAML](examples/Trigger.yaml) — A verified event can request work under current policy.
- [Verification](schemas/Verification.schema.json) · [YAML](examples/Verification.yaml) — Commands are argv arrays. Checks run separately from the coding agent.
- [Worker](schemas/Worker.schema.json) · [YAML](examples/Worker.yaml) — Worker registration is a claim until confirmed by a capability probe.
- [Workflow](schemas/Workflow.schema.json) · [YAML](examples/Workflow.yaml) — Ordered stages replace native implementations by stable stage ID.
- [Workspace](schemas/Workspace.schema.json) · [YAML](examples/Workspace.yaml) — Local by default. Optional bindings are resolved by name.

- [SecurityPolicy](schemas/SecurityPolicy.schema.json) · [Personal](examples/SecurityPolicy.personal.yaml) · [Organization](examples/SecurityPolicy.thingstead.yaml) · [Security model and acceptance scenarios](SECURITY.md)

## Selecting a dark theme

The optional `DesignSystem.spec.defaultDarkTheme` names the dark-mode fallback. Resolve it only when no explicit selection applies. Validate that the name occurs in `spec.themes` and resolves to an available Theme record. A missing reference is a configuration error. Omitting this field preserves the existing host default. See the [Forge design](../../.tforge/design.yaml) and its [Nidavellir tokens](../../.tforge/nidavellir.yaml).
