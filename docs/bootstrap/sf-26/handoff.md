# SF-26 · STEAD implementation handoffs

[Specification](README.md) · [Cases](cases.json) · [Shared gates](../m15-shared/README.md#handoff-rules)
· [Method](../../METHOD.md)

Begin with the shared gate and accepted predecessor. Each increment owns
one focused PR. The independent verifier repeats the assigned range and
any affected [SF-20](../sf-20/cases.json) controls. The final increment
replays this entire suite. Case outcomes refer to the specified component
or workload. A diagnostic preserves supported facts. Unknown means no safe
selection. Incomplete and unsafe results prevent an actionable plan.

## SF-26A · Workload and inventory boundary

Owner · Ravn · SF-26-01 through SF-26-08 · SF-20 I13–I18

- **Specify** — Keep workload requirements separate from worker advertisements.
- **Translate** — Define typed versions and permitted worker and provider associations.
- **Execute** — Build offline inventory checks with a local preview route.
- **Assess** — Compare placement changes and assert zero enrollment.
- **Deliver** — Supply validated snapshots to B. Reject incompatible adapters.

## SF-26B · Proof scope and freshness

Owner · Ravn · SF-26-09 through SF-26-16 · SF-20 I13–I18

- **Specify** — Bound proof to a particular workload and worker.
- **Translate** — Model synthetic trusted observations, tuple pins and expiry boundaries.
- **Execute** — Evaluate current proof using an injected clock and revocation snapshot.
- **Assess** — Substitute each pin and compare the exact expiry boundary.
- **Deliver** — Supply coverage and denial reasons to C. Withdraw stale proof.

## SF-26C · Eligibility and policy

Owner · Ravn · SF-26-17 through SF-26-24 · SF-20 I13–I18

- **Specify** — Separate route eligibility, billing constraints and capacity.
- **Translate** — Define denials and unknowns independently of the model provider.
- **Execute** — Apply all requirements to each route without dispatch.
- **Assess** — Exercise a valid but busy worker and independently invalid alternatives.
- **Deliver** — Hand findings to D. Pause affected routes on inconsistent evidence.

## SF-26D · Redacted reporting and integration

Owner · Ravn · SF-26-25 through SF-26-32 · SF-20 I13–I18

- **Specify** — Give a safe summary without granting execution.
- **Translate** — Project redacted findings onto SF-20 local and deployment fields.
- **Execute** — Integrate deterministic reporting and evidence invalidation.
- **Assess** — Compare changed clock, location and capacity while monitoring for side effects.
- **Deliver** — Deliver readiness vectors to SF-27. Invalidate stale summaries on rollback.
