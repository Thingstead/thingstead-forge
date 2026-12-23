# SF-24 · Rune resolution

[Issue #77](https://github.com/Thingstead/thingstead-forge/issues/77) ·
[D28](../../decisions/D28-resolution.md) · [Cases](cases.json) ·
[Handoffs](handoff.md) · [Shared vectors](../m15-shared/README.md)

## Inputs and ordering

Resolve a supplied inventory against reviewed local configuration only.
Apply [factory resolution](../../factory-spec/README.md#resolution-rules)
and [D17 practice rules](../sf-05/README.md). Use the trusted profile size
and source restrictions of SF-05. Never load profiles discovered in checkouts.
Validate all referenced documents and digest pins before resolution. Expand
pinned inheritance base first. Reject cycles, missing references, unexpected
versions, unsupported patterns and duplicate keys. No registry resolution.
Preserve the self-contained SF-05 JSON input contract.

For each component tuple and practice, gather applicable rules. Intersect
every mandatory allowlist regardless of preference. An absent restriction
is neutral. An empty intersection blocks. A forbidden explicit choice blocks
without substitution. A supported list alone does not require all tools.

1. Match reviewed overrides by exact repository and directory. Multiple
   matching projects need disambiguation. No prefix or cross-stack inference.
2. For competing preferences use increasing scope from factory, organization,
   workspace, blueprint, repository to initiative. Within a scope prefer exact
   directory over `**` and an explicit derived value over the inherited default
   at equal specificity. Coalesce identical candidates. Different top choices
   at the same rank are ambiguous only when policy permits them all. A veto
   of any tied choice blocks selection. Keep every tied choice and its
   distinct sources in either case. Never break a tie by filename or order.
3. For managers use a permitted exact override first, then compatible
   declarations and observations. Distinct names require a decision even
   when one is a default. For tests preserve multiple compatible observations.
   Empty override test lists select nothing explicitly. Preserve every
   observed source even after resolution.
4. Use defaults only for absent evidence. Unknown or unsupported explicit
   inputs stay visible. Never infer an installed version or invoke a task.

## Case defaults

For graph tests start from a valid pinned base and a reviewed derived
profile. For preference tests use one component with no evidence unless
specified. For component and integration tests start with the shared pair
of resolutions. Apply the overlay for resolved cases and omit it for the
initial conflict. The example policy applies to Node managers alone. The
policy digest and the review overlay digest identify separate documents.
Rule references use the document digest followed by a JSON Pointer fragment.

## Output and projection

Return observed values, matching configured candidates, effective values,
conflict, reason and source references per practice. Each evidence reference
resolves through the inventory. Each rule reference binds a pinned document
digest and pointer. Keep reasons for shadowed and denied choices. Hash
canonical input values and policy separately. Changes in policy invalidate
review even if a selection survives. Normalize unordered collections before
hashing. Preserve meaningful ordered lists. Never include local paths.

| Internal state | Meaning |
| --- | --- |
| resolved | Use the explained effective values. An observed conflict can persist. |
| ambiguous | Permitted choices tie or competing manager evidence requires review. |
| blocked | A mandatory constraint prevents selection. |
| unknown | Insufficient evidence. Only an optional unresolved practice may be omitted. |
| invalid | Reject a malformed input graph before emitting decisions. |

[Unresolved](../m15-shared/unresolved.json) and [reviewed](../m15-shared/reviewed.json)
are focused manager and test projections. Resolve the two lockfiles by
adding the reviewed scoped rule. Do not edit either lock. For SF-20 map
ambiguous managers to conflict and blocked managers to restricted with
null effective values. Project singleton choices to scalars and the selected
override to configured. Omit optional unknowns and test lists from that
envelope. Stop incomplete required input before plan construction. Never
discard provenance from the local review. SF-25 supplies defaults and SF-27
renders the decision. Neither may expand permission.

## SF-24A · Local graph check

Supply reviewed IDs, paths and raw SHA-256 pins to
`onboarding.LoadProfiles` with a bound checkout selection. It applies the
SF-05 file boundary before calling `rune.Expand`. Recheck every checkout
binding before and after each read and before returning the graph. If a
checkout is replaced or an ancestor redirects to a different directory,
discard the entire result even when the profile digest matches.

For example, a reviewed
profile with `spec.extends` set to `builtin/base` requires that exact ID in
the supplied set. Its verified parent appears first even if supplied last.
No profile can cause a lookup on disk or in a registry through its ID.

Run `go test -count=1 ./internal/rune ./internal/onboarding` for cases
01–10. Inspect each returned digest and rule pointer against the original
document. A failed graph yields no partial expansion. Constraint ranking
belongs to SF-24B. The SF-05 query still accepts self-contained inputs only.

## SF-24B · Scalar policy ranking

Pass applicable restrictions and candidates for one scalar practice to
`rune.Rank`. Omit absent restrictions. An explicit restriction with zero
values blocks selection. For example, intersecting an organization policy
allowing npm and pnpm with a repository policy allowing only pnpm leaves
pnpm available. A pnpm default resolves an evidence-free component. An
exact initiative override requesting npm instead blocks selection.

If npm and pnpm defaults tie under that pnpm-only policy, the result is
`blocked`. If policy permits both, the tie is `ambiguous`. Both outcomes
retain the two choices and their sources without selecting a value or
falling back to a lower-ranked default.

The caller supplies reviewed source references and retains all inputs.
Observations carry no preference scope. Exact overrides outrank observations,
which outrank defaults. Within each kind the six scopes, directory specificity
and inheritance determine precedence. The result lists all top choices and
their distinct sources in sorted order. Only a resolved choice has an
effective value. Component matching and multi-value tests belong to SF-24C.

Run `go test -count=1 ./internal/rune -run 'Rank|ScopePrecedence'` for cases
11–20, permutations, input validation and ownership checks.

## SF-24C · Practice decisions per component

Pass the complete reviewed inventory to `rune.Resolve` in canonical order.
Include projects without manager or test evidence so a directory override
cannot silently select one of several projects. Map normalized manager
and test observations to their inventory sources, a supported declaration
to `Declaration`, and an unsupported declaration to
`UnsupportedManagerSource`. Supply applicable restrictions per practice
and set `Required` for inputs needed by the plan.

For example, demo/app at web/package.json has npm and pnpm locks.
Without the overlay, the manager is ambiguous. An exact override for
demo/app at web selects pnpm and keeps both observations and the conflict.
It cannot affect web-old or demo/other. Supply defaults with a stack and
an exact directory or `**`. Supply overrides with an exact directory and
no stack selector. Use `.` for the repository root.

An unsupported manager declaration suppresses defaults. If policy permits
only pnpm and an npm lock is present, the result remains blocked even
with an unsupported declaration. Keep the lock sources and unsupported
declaration source. With only a forbidden npm default and the unsupported
declaration, the result is unknown. A permitted exact override can still
resolve the choice.

Compatible xunit and nunit observations select both. An empty tests override
makes no explicit choice, so observed xunit remains effective. A supported
list alone selects nothing. A required practice without a resolution is
incomplete. Preserve the pinned inputs alongside these decisions for
SF-24D rule references, digest binding and plan projection.

Run `go test -count=1 ./internal/rune -run TestResolve` for cases 21–30,
the two shared practice projections, policy ties and malformed targets.

## SF-24D · Review pins and manager projection

Call `rune.Review` with a complete portable inventory and a trusted rule
index. Each item pairs an SF-24C component with its SF-20 tuple digest
and same-directory evidence paths. Supply lowercase raw SHA-256 file pins.
An empty digest denotes a presence marker. A manifest always needs a pin.
Observation sources identify those relative paths. The caller maps the
validated graph, mandatory policy and reviewed overlay to their applicable
rules. Index each rule by its pinned document digest, `#` and JSON Pointer,
for example the policy digest followed by `#/allowed`. The mapper verifies
document trust and scope. Rune checks indexed values and tuple identities
before projecting any manager. It never opens a path or resolves a pointer
against an external service.

Retain the local traces, including test choices, shadowed sources and
denying rules. Two competing defaults suppressed by an unsupported
declaration retain a configuration conflict without selecting a manager.
For demo/app, removing the web overlay restores both lock observations
and the conflict. The manager projection has a null effective value and
exit 5. With the reviewed overlay both configured and effective are pnpm.
Required unknowns and blocking test decisions stop projection.

Compare both `InputPin` and `PolicyDigest` before reusing a review. A change
to either invalidates it. The local Rune pin covers the ordered component
tuples, evidence pins, applicable rule references, preferences and decisions.
The coordinator retains responsibility for the full SF-20 inputsDigest
over inventory, resolution and bundle pin, plus any relied-on proof references.
New local bindings still require consent even if the portable review matches.

Run `go test -count=1 ./internal/rune -run TestReview` for cases 31–40
and the shared review-plan decision comparison. On regression withhold
the projection and invalidate dependent reviews.
