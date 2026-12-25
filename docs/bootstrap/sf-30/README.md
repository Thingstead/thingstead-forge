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

## SF-30A · Observer calibration

The [local controller](../../../tools/sf30/rehearse.py) exercises cases
01–10 against the read-only discovery CLI at Forge revision
53aabd423e72e31e2c75883e40bf8656c499d00a. The subject is the reviewed
Linux ARM64 binary built with Go 1.26.12 and no embedded VCS metadata.
Use a trusted checkout with offline dependencies, a local Docker engine
and the exact preloaded image in the controller. Stop if a pin differs.
Keep the private directory outside the checkout and retain it locally.

```sh
python3 -m unittest tools.sf30.test_observer
scratch=$(mktemp -d)
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 GOTOOLCHAIN=local GOWORK=off GOPROXY=off \
  go build -trimpath -buildvcs=false -o "$scratch/forge" ./cmd/thingstead-forge
python3 -m tools.sf30.rehearse "$scratch/forge" "$scratch/private"
```

Each layout starts in a fresh non-root, network-disabled tmpfs with no
host mounts. The [adapter](../../../tools/sf30/linux.sh) brackets discovery
with separate controls, including a refused loopback connection. The
[grader](../../../tools/sf30/observer.py) checks the traced lifetime and
permitted reads, two explicit roots, both control intervals, empty state
and unchanged snapshots. Only the controller reads the private sibling
for snapshotting. The first three cases share this observed trial.
Cases 04–10 challenge copies of the evidence or the admission check.
A real unexpected access withholds the run. Only scenario codes and
opaque pins leave the private store. Never publish the raw archives.

The controller checks the opening trace before releasing discovery.
Calibration requires a successful child creation, matching executable and
exit, and both file and connection refusals. A fresh challenge identifies
each layout. The controller verifies the returned challenge, actual working
directory, opening trace and ordered phase hashes. Keep the private
preflight, diagnostics, archive and environment record together. A nonzero
discovery exit still triggers closing observation and snapshot collection.
Visible violations take precedence over incomplete evidence. A blocked run
requires a fresh private directory. A summary with `calibration` set to
`matched` means all expected outcomes, including the simulated refusals,
were observed in both layouts.

This is calibration on the pinned image, with a trusted observer and
controller. It does not establish tamper resistance against a hostile
binary, independent assessor separation, native write safety or target
qualification. The fixed fixture clock applies to synthetic inputs.
Discovery does not exercise onboarding choices. SF-30B needs its own
public planner evidence. Withdraw the local tools and this section to
reverse. No CI job or runtime dependency is added.
