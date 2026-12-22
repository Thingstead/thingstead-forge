# SF-21 · STEAD implementation handoffs

[Specification](README.md) · [Cases](cases.json) · [Shared gates](../m15-shared/README.md#handoff-rules)
· [Method](../../METHOD.md)

Begin with the shared gate and accepted predecessor. Each increment owns
one focused PR. The independent verifier repeats the assigned range and
any affected [SF-20](../sf-20/cases.json) controls. The final increment
replays this entire suite. Case outcomes refer to the specified component
or workload. A diagnostic preserves supported facts. Unknown means no safe
selection. Incomplete and unsafe results prevent an actionable plan.

## SF-21A · Scope and containment

Owner · Havn · SF-21-01 through SF-21-08 · SF-20 I01–I12

- **Specify** — Prove read boundaries for both layouts.
- **Translate** — Map explicit identities, excluded paths and independent access traces.
- **Execute** — Add scope checks ahead of reader selection.
- **Assess** — Verify zero sibling enumeration and no task execution in either layout.
- **Deliver** — Supply bound roots to B. Revert scope changes if isolation fails.

## SF-21B · Reader coordination and budgets

Owner · Discovery · SF-21-09 through SF-21-16 · SF-20 I01–I12

- **Specify** — Supply bounded, repeatable bytes to built-in readers.
- **Translate** — Define presence markers, partial scans and per-root accounting.
- **Execute** — Implement coordinator budgets and stable merge ordering.
- **Assess** — Compare permutations and instrument oversized input denial.
- **Deliver** — Supply reader vectors to C and D. Withdraw partial results on regression.

## SF-21C · Go module and workspace evidence

Owner · Discovery · SF-21-17 through SF-21-24 · SF-20 I13 and I14

- **Specify** — Identify modules without following dependency paths.
- **Translate** — Review the module parser, grammar limits and dependency evidence.
- **Execute** — Read approved go.mod bytes and record workspace markers.
- **Assess** — Compare nested roots and observe zero dependency resolution.
- **Deliver** — Deliver module inventory and parser notices. Disable the reader on failure.

## SF-21D · Literal mise evidence

Owner · Discovery · SF-21-25 through SF-21-32 · SF-20 I13 and I18

- **Specify** — Expose safe tool preferences separately from native requirements.
- **Translate** — Review literal TOML projection, bounds and conflict handling.
- **Execute** — Add the passive mise reader after dependency review.
- **Assess** — Use synthetic task, include and environment canaries to verify silence.
- **Deliver** — Deliver hints to E. Revert to marker-only handling on regression.

## SF-21E · Offline integration and compatibility

Owner · Discovery · SF-21-33 through SF-21-40 · SF-20 I01–I18

- **Specify** — Preserve D17 and feed onboarding from one bounded snapshot.
- **Translate** — Map mixed component tuples and redacted diagnostics to the inventory.
- **Execute** — Integrate the new readers behind the internal boundary.
- **Assess** — Repeat A–D and compare SF-05 outputs against the legacy suite.
- **Deliver** — Hand inventory to SF-22 and SF-23. Withdraw the new adapter on incompatibility.
