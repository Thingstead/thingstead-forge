# SF-28 · STEAD handoffs

[Contract](README.md) · [Cases](cases.json) · [Mandatory controls](../m15-shared/lifecycle.md)

Wait for accepted D34, SF-27 and governing predecessors. Start each
increment from the prior accepted revision. Each owner works only on the
named slice and its tests. Require a separate independent assessor and
reviewed PR with evidence, limitations and reversal before proceeding.

## SF-28A · Writer admission

Owner · SF-28A implementation agent · SF-28-01 through SF-28-10

- **Specify** — Confirm scope to restrict every write to fresh authority.
- **Translate** — Map approval fields to writer and path guards.
- **Execute** — On the pinned revision, implement exclusivity and one-use checks with test doubles.
- **Assess** — Independently interleave competing writers and root swaps. Repeat every assigned case.
- **Deliver** — Hand admission evidence to B with the redacted results and reversal plan.

## SF-28B · Protected staging

Owner · SF-28B implementation agent · SF-28-11 through SF-28-20

- **Specify** — Confirm scope to retain exact preimages before mutation.
- **Translate** — Map approved targets to journal records.
- **Execute** — On the pinned revision, stage privately and persist intent under tested durability guarantees.
- **Assess** — Independently inject storage failures and unsafe target types. Repeat every assigned case.
- **Deliver** — Hand a durable intent to C with the redacted results and reversal plan.

## SF-28C · Publication

Owner · SF-28C implementation agent · SF-28-21 through SF-28-30

- **Specify** — Confirm scope to verify the complete output before success.
- **Translate** — Map ordered changes to conditional replacements.
- **Execute** — On the pinned revision, publish under guards and reload the documents.
- **Assess** — Independently compare exact trees and baseline transitions. Repeat every assigned case.
- **Deliver** — Hand the verified receipt to D with the redacted results and reversal plan.

## SF-28D · Crash recovery

Owner · SF-28D implementation agent · SF-28-31 through SF-28-40

- **Specify** — Confirm scope to restore consistency without losing later edits.
- **Translate** — Map journal phases to deterministic restart actions.
- **Execute** — On the pinned revision, implement idempotent recovery under the same authority.
- **Assess** — Independently interrupt each publish and recovery boundary. Repeat every assigned case.
- **Deliver** — Hand the fault matrix to E with the redacted results and reversal plan.

## SF-28E · Inverse review

Owner · SF-28E implementation agent · SF-28-41 through SF-28-48

- **Specify** — Confirm scope to reverse only unchanged owned effects.
- **Translate** — Map retained preimages to a fresh inverse preview.
- **Execute** — On the pinned revision, reuse admission and recovery for the separately approved inverse.
- **Assess** — Independently inject edits and permission loss on rollback. Repeat every assigned case.
- **Deliver** — Hand the baseline contract to SF-29 with the redacted results and reversal plan.
