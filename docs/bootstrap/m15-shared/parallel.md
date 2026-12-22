# M1.5 · Parallel Go implementation and architectural verification

[Proposed D38](../../decisions/D38-go-boundaries.md) · [Method](../../METHOD.md)
· [Shared inputs and gates](README.md) · [Issue dependencies](../M1.5.md#delivery-and-dependencies)

This is a coordination plan for three existing increments. It adds no fixtures
or implementation increments. No agent starts under this plan until D38,
D26, SF-20, the lane decision and all applicable prerequisites are accepted.
Record the protected main SHA, Go version, reviewed pins, fixture digests,
allowed files and reversal point before each handoff.

## Ownership and integration

The coordinator owns shared domain types, adapters between capabilities,
common fixture loaders, dependency pins and application wiring. Agree on
the minimal shared types before concurrent consumers import them. Land
shared changes once on reviewed main before use. A lane can develop against
the checked-in vectors without importing another lane's branch. Pause a
conflicting change and return it to the coordinator. Never change expected
results to fit the implementation.

Use separate worktrees and focused PRs. No branch may change another lane,
add a dependency or broaden access without review. Rebase on accepted main
and repeat affected checks before merge. Within each lane accept the preceding
increment before starting the next. The last increment repeats the full suite.
Retain [SF-20](../sf-20/handoff.md) as separate integration gates.

## Havn · D27 · [SF-21A](../sf-21/handoff.md)

- **Specify** — SF-21-01 through SF-21-08 and applicable I01–I12. Own workspace selection and containment tests.
- **Translate** — Map the parent and independent layouts to explicit verified roots. Keep host identity local.
- **Execute** — Validate scope before reader selection. Use fresh inert checkouts with an unselected sibling.
- **Assess** — Independently compare allowed access traces in both layouts. Reject aliases and prove no sibling listing, task, write or network access.
- **Deliver** — Supply verified bindings to SF-21B. Revert the scope change if containment fails.

## Rune · D28 · [SF-24A](../sf-24/handoff.md)

- **Specify** — SF-24-01 through SF-24-10 and applicable I13–I18. Own rune graph validation and its tests.
- **Translate** — Map reviewed input IDs to local document bytes, pins and source pointers. Keep loading outside the evaluator.
- **Execute** — Validate versions, keys and digests before deterministic base-first expansion.
- **Assess** — Independently vary order, missing references, mismatched pins and cycles. Require deterministic rejection and zero fetches.
- **Deliver** — Supply the verified graph to SF-24B. Revert expansion if invalid inputs can participate in resolution.

## Ravn · D29 · [SF-26A](../sf-26/handoff.md)

- **Specify** — SF-26-01 through SF-26-08 and applicable I13–I18. Own ravn/readiness inputs and tests.
- **Translate** — Separate workload requirements, worker advertisements, provider identity and allowed routes.
- **Execute** — Validate supplied snapshots offline and preserve local preview without an agent route.
- **Assess** — Independently vary placement and versions. Confirm no probe, enrollment, host detection, worker start or fallback.
- **Deliver** — Supply the validated snapshot to SF-26B. Revert acceptance of incompatible associations.

## Architectural verification contract

These are future implementation checks. Static document validation cannot
establish runtime safety. An assessor independent of the implementing agent
records each applicable check, expected and observed outcome, exact command,
revision, target, sanitized evidence and limits. Block acceptance when a
required observation or control is unavailable.

| Check | Procedure and rejection control | Required result |
| --- | --- | --- |
| Import direction | From the trusted core with a prepared offline cache, capture production Imports and Deps using the command below for each supported target. Traverse project imports and inspect external edges. Exercise the checker on isolated graphs containing a direct client import and a forbidden transit through a helper. | Reject both controls with a path. No upward dependency, evaluator access to I/O adapters or pure reader dependency on the discovery facade. Review new external edges separately. |
| Value ownership | Mutate caller-owned slices after evaluation, relocate roots and reverse binding order. Compare canonical inventory, policy pins and source references. | No mutation leaks. Logical values remain stable. Local grants never transfer. A changed policy pin changes plan identity. |
| Authority | Use the shared independent observer controls with fixed time, fresh roots, denied network and before/after trees. Include positive controls for each observed channel. | Detect controls. No forbidden reads, processes, network activity or preview writes. An import audit alone cannot pass this check. |
| Integration | Replace the pinned inventory with SF-21 producer output, then compare Rune and Ravn results to reviewed vectors. Change only the web choice, then independently expire proof. | Four components, zero baseline edges. Exit 5 becomes 0 for the reviewed empty destination. Both locks remain observed. Deployment remains blocked. Expiry cannot change practices. |
| Compatibility | Replay M1 discover, explain, recall and MCP tests plus affected SF-20 controls. Compare equivalent interactive and JSON inputs when SF-27 lands. | Preserve legacy outputs, redaction and exit behavior. Cancel leaves no writes. Approval never transfers between plans. |

```sh
GOWORK=off GOTOOLCHAIN=local GOPROXY=off go list -mod=readonly -deps -json ./cmd/... ./internal/...
```

Run the import check for each lane as its packages land. Keep test-only
helpers outside the production graph and audit their effects separately.
Record deferred integration checks by owning increment. Before SF-27
integration require accepted SF-22, SF-23, SF-25 and SF-26. Preserve the
independent [SF-30](../sf-30/README.md) replay and [SF-31](../sf-31/README.md)
fresh adoption gates. Shared I13–I18 coverage counts once.
