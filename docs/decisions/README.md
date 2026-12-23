# Architecture decision register

Status applies to the decision, not to an implemented feature. The agreed principles are recorded in the [configuration guide](../factory-spec/README.md). Validation and implementation choices are tracked separately.

| ID | Status | Decision and consequence |
|---|---|---|
| D01 | Agreed | Local-first with optional shared operation. Keep core user journeys independent of a hosted account. |
| D02 | Agreed | Native replaceable SDLC and optional product planning. Every replacement must still supply required evidence. |
| D03 | Agreed | Provider-independent clients and execution. MCP is an early interface and Hermes is an example client. |
| D04 | Agreed | Portable human-readable knowledge. Users can inspect their engineering history after uninstalling Thingstead Forge. |
| [D05](D05-state.md) | Accepted | Separate authored knowledge, active state and reconstructible indexes. |
| [D06](D06-execution.md) | Accepted | One active coordinator per workspace with lease-based workers and brokered side effects. |
| [D07](D07-identity.md) | Accepted | Stead, Thingstead Forge, SteadKit, the STEAD Method and the Nordic component directory. |
| [D08](D08-language.md) | Accepted | Go for the shared runtime |
| [D09](D09-keel.md) | Accepted | Embedded workflow execution |
| [D10](D10-plugins.md) | Accepted | SteadKit process protocol |
| [D11](D11-repositories.md) | Accepted | Product repository and private operations |
| [D12](D12-aspire.md) | Accepted | Optional Aspire environment for distributed development |
| [D13](D13-open.md) | Accepted | Complete open-source and independently self-hostable factory |
| [D14](D14-stewardship.md) | Accepted | Apache-2.0, Thingstead stewardship, DCO, decentralized extensions, Thingstead Forge Cloud and GitHub tracking |
| [D15](D15-identity.md) | Accepted | Thingstead Forge, optional `tforge` shorthand and `forge.thingstead.io` |
| [D16](D16-explain.md) | Accepted | Stateless Go explanation query, explicit roots and a built-in literal reader |
| [D17](D17-discovery.md) | Accepted | Bounded discovery and observed, configured and effective practices |
| [D18](D18-mcp-query-parity.md) | Accepted | One scoped dependency query for CLI and read-only MCP |
| [D19](D19-hybrid-dependencies.md) | Accepted | Verified module preparation and offline source bundles |
| [D20](D20-recovery.md) | Accepted for specification | Portable decision recovery and evidence revalidation |
| [D21](D21-qualification.md) | Accepted for specification | Native runtime and SteadKit qualification |
| [D22](D22-native-preview.md) | Accepted | Native preview support, qualification and packaging policy |
| [D23](D23-preview-integrity.md) | Accepted for specification | Preview packaging and release integrity |
| [D24](D24-macos-qualification.md) | Accepted for specification | macOS ARM64 standalone qualification |
| [D25](D25-approval-store.md) | Proposed | Protected approval store and individual and organization release policies |
| [D26](D26-workspace-adoption.md) | Accepted for specification | Reviewable workspace adoption in separate and parent directories |
| [D27](D27-passive-discovery.md) | Accepted for specification | Bounded discovery for mixed repositories |
| [D28](D28-resolution.md) | Accepted for specification | Deterministic configuration resolution with provenance |
| [D29](D29-readiness.md) | Accepted for specification | Portable execution readiness |
| [D30](D30-practices.md) | Accepted for specification | Adaptive engineering profile inference |
| [D31](D31-catalog.md) | Accepted for specification | Portable workspace catalog and relationships |
| [D32](D32-presets.md) | Accepted for specification | Built-in profiles and progressive configuration |
| [D33](D33-review.md) | Accepted for specification | Guided review and persistent workspace dashboard |
| [D34](D34-transactions.md) | Accepted for specification | Approval-bound workspace transactions and recovery |
| [D35](D35-reconciliation.md) | Accepted for specification | Evidence-based workspace reconciliation |
| [D36](D36-qualification.md) | Accepted for specification | Independent workspace qualification and portable acceptance evidence |
| [D37](D37-self-adoption.md) | Accepted for specification | Public self-adoption and reproducible factory bootstrap |
| [D38](D38-go-boundaries.md) | Accepted for specification | M1.5 Go application architecture and capability boundaries |

## M1.5 solo review

On 23 December 2026, @jwill824 chose early specification acceptance for
D26–D38 under the [solo-maintainer process](../../GOVERNANCE.md).
This disposition takes effect only after the policy is in force and these
records land on main. With one maintainer and no other contributors,
the lead chose to record the design now while keeping each original
December 29 feedback invitation open.

**Solo review and dissent.** The lead directed this disposition. At the
December 23 check, issues [#73](https://github.com/Thingstead/thingstead-forge/issues/73)
through [#84](https://github.com/Thingstead/thingstead-forge/issues/84)
each contained only the proposal comment. [#91](https://github.com/Thingstead/thingstead-forge/issues/91)
had no replies. No dissent was recorded. Reassess new objections, record the
response and reopen affected decisions when warranted.

**Scope and rationale.** Each linked decision retains its alternatives,
compatibility constraints and review triggers. D26 establishes explicit
selection in either layout. D27–D29 separate observation, policy and
readiness. D30 builds on D27 and D28, D31 on D27 and D26, and D32 on D28
and D26. D33–D35 keep review, mutation and reconciliation separate so
that a preview cannot authorize writes. D36 and D37 require independent
qualification and reproducible public adoption. D38 keeps local authority
out of shared Go values while allowing the three capabilities to evolve
independently.

**Specification checks.** Codex checked the design against
[main c463764](https://github.com/Thingstead/thingstead-forge/tree/c46376484e043ca1d2ed51036b0f186a50c775f7).
Run `uv run --offline --frozen python tools/check.py` and
`uv run --offline --frozen python tools/preview.py` to repeat the
bootstrap and preview checks. Both passed. The results below describe
static checks and separate synthetic probes.

| Decisions | Evidence and result |
| --- | --- |
| D26 | [#98](https://github.com/Thingstead/thingstead-forge/pull/98) corrected component identity validation. Four plans and 18 rejection checks passed across 32 case definitions. |
| D27–D29 | [#99](https://github.com/Thingstead/thingstead-forge/pull/99) bound the 112 discovery, resolution and readiness outcomes to case IDs. Both proof scope substitutions failed as expected. |
| D30–D32 | [#100](https://github.com/Thingstead/thingstead-forge/pull/100) covered 96 practice, catalog and preset definitions. Conflicting evidence and numeric policy flags failed. Multiple web frameworks were preserved. |
| D33–D35 | [#101](https://github.com/Thingstead/thingstead-forge/pull/101) covered 128 review, transaction and reconciliation definitions. All 1,859 incorrect outcome swaps failed, as did Boolean counts and empty principles. |
| D36–D37 | [#102](https://github.com/Thingstead/thingstead-forge/pull/102) covered 48 integration and 24 adoption definitions. All 1,197 incorrect swaps failed. Run and record samples passed at 65,536 bytes and failed at 65,537. |
| D38 | Compared [#92](https://github.com/Thingstead/thingstead-forge/pull/92) with [D16](D16-explain.md) and the [parallel plan](../bootstrap/m15-shared/parallel.md). The single module, inward dependencies and Havn, Rune and Ravn ownership agree. Import and authority checks still require implementation evidence. |

**Remaining gates.** This review covers 440 case definitions and 51
handoffs. No runtime qualification, separate reviewer approval, release
authority or issue closure follows. Assess SF-20 separately before starting
SF-21A, SF-24A or SF-26A. Preserve all predecessor and independent
assessment requirements. Specify exact proof issuance binding before a
proof-dependent operation. Keep the SF-31 fresh-maintainer trial pending
until someone independent can reproduce it.

## Still open

Confirm the preferred SQLite candidate before production adoption. Evaluate isolation backends and the scheduler through the [two spikes](../SPIKES.md). Decide how to authenticate a shared installation, what role mappings to support, and which worker isolation guarantees are available on each OS. Determine recovery targets, retention periods and public package boundaries. Keep these choices provisional until evaluated.

## Template for new decisions

Record ID, date, status, owners, problem, options considered against the same criteria, decision, downside, validation, review trigger and links to affected requirements. Include a supersedes link for replacements.
