# SF-30 · Independent workspace qualification and portable acceptance evidence

[Issue #83](https://github.com/Thingstead/thingstead-forge/issues/83) ·
[D36](../../decisions/D36-qualification.md) · [Cases](cases.json) · [STEAD handoffs](handoff.md)
· [Harness contract](../sf-30/harness.md)

## Qualification boundary

After SF-29 acceptance, replay the [shared mixed workspace](../m15-shared/README.md)
and [lifecycle trials](../m15-shared/lifecycle.md) from clean state. The
48 cases add integration coverage to 368 existing definitions. A complete
target assessment needs 416 distinct IDs per independent run, including
I01–I32. Never substitute scenario count or CI status for observed results.

| Increment | Obligation |
| --- | --- |
| A | Separate candidate, trusted controller and independent observer. Calibrate positive and refusal controls. |
| B | Compare TTY, redirected text and JSON at equivalent inputs in both layouts. Preserve cancellation and disclosure boundaries. |
| C | Apply reviewed bytes, verify no-op repeat and exercise each interruption phase. |
| D | Rebind, reconcile, converge and reverse under current authority. |
| E | Validate coverage and independent repeat before handing a qualified target to SF-31. |

Use the [run schema](run.schema.json) and [case record schema](record.schema.json).
The [sample run](sample-run.json) and [one record](sample-record.json)
are deliberately incomplete synthetic examples. They grant no qualification.
The static checker exercises document shape and cross-record controls with
fabricated data. It counts raw UTF-8 bytes, including whitespace, before
decoding each run and record. A 65,536-byte document is within the limit.
One more byte fails validation. Real acceptance needs external observations.

Use the existing Python validation environment for definitions. Evaluate
native observation adapters separately under review. No runtime dependency,
runner, network, publication or filesystem permission is added here.
