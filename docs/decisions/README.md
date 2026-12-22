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
| [D26](D26-workspace-adoption.md) | Proposed | Reviewable workspace adoption in separate and parent directories |
| [D27](D27-passive-discovery.md) | Proposed | Bounded discovery for mixed repositories |
| [D28](D28-resolution.md) | Proposed | Deterministic configuration resolution with provenance |
| [D29](D29-readiness.md) | Proposed | Portable execution readiness |
| [D30](D30-practices.md) | Proposed | Adaptive engineering profile inference |
| [D31](D31-catalog.md) | Proposed | Portable workspace catalog and relationships |
| [D32](D32-presets.md) | Proposed | Built-in profiles and progressive configuration |
| [D33](D33-review.md) | Proposed | Guided review and persistent workspace dashboard |
| [D34](D34-transactions.md) | Proposed | Approval-bound workspace transactions and recovery |
| [D35](D35-reconciliation.md) | Proposed | Evidence-based workspace reconciliation |
| [D36](D36-qualification.md) | Proposed | Independent workspace qualification and portable acceptance evidence |
| [D37](D37-self-adoption.md) | Proposed | Public self-adoption and reproducible factory bootstrap |
| [D38](D38-go-boundaries.md) | Proposed | M1.5 Go application architecture and capability boundaries |

## Still open

Confirm the preferred SQLite candidate before production adoption. Evaluate isolation backends and the scheduler through the [two spikes](../SPIKES.md). Decide how to authenticate a shared installation, what role mappings to support, and which worker isolation guarantees are available on each OS. Determine recovery targets, retention periods and public package boundaries. Keep these choices provisional until evaluated.

## Template for new decisions

Record ID, date, status, owners, problem, options considered against the same criteria, decision, downside, validation, review trigger and links to affected requirements. Include a supersedes link for replacements.
