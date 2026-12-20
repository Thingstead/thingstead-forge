# Standalone qualification experiment

[SF-09E](../../docs/bootstrap/sf-09e/README.md) adds twelve gates to the
[original cases](../../docs/bootstrap/sf-09/cases.json). [D22](../../docs/decisions/D22-native-preview.md)
requires independent review per target. No script here grants support or publishes files.

## Reproduce

Use a clean full checkout of the intended SHA and the locked Go and Python
inputs from the [workflow](../../.github/workflows/sf09c.yml). Prepare the
catalog cache separately. Disable module access after preparation. Use Go
1.26.12 and the runner's native architecture, with CGO enabled only on macOS
for the CLI. The catalog comparison overrides that flag per driver.

```sh
export GOWORK=off GOTOOLCHAIN=local GOPROXY=off GONOPROXY=none
uv run --offline --frozen python -m unittest spikes.sf09e.test_package spikes.sf09e.test_matrix spikes.sf09e.test_platforms
uv run --offline --frozen python -m unittest spikes.sf09e.linux.test_session spikes.sf09e.linux.test_stage
uv run --offline --frozen python -m spikes.sf09e.linux.check --self-test
uv run --offline --frozen python -m spikes.sf09e.package "$EXPECTED_SHA" "$NEW_OUTPUT_DIRECTORY"
```

Supply a full trusted revision and a new absolute temporary directory outside
the checkout. The packaging command leaves only the verified CLI there.
The workflow runs the combined harness instead, removing its extraction.
Use the job log's attempt and revision to identify each observation.

## Evidence map

- **Q01–03** compare two detached local clones with independent Git directories. Verify the embedded Go revision and clean stamp. Both builds share the same
  prepared dependency and Go caches. The test archives contain a single
  normalized regular executable. Inspect with readelf, otool/lipo or dumpbin.
  The A-series archives have different metadata. Correlate executable digests
  and keep each archive digest with its own recipe.
- **Q04–09** use the [Linux observer](linux/README.md) on a disposable x64
  runner. Both hook variants run in fresh containers. On macOS the direct
  CLI checks establish functionality only. Tools remain installed and there
  is no CLI network observer. On Windows require medium integrity before
  runtime probes. An elevated runner leaves the probes pending. A verified
  workspace refusal is evidence of unsupported reads. It cannot qualify a ZIP.
- **Q10** binds ten launch samples and offline source and peer-removal checks
  from A to the extracted binary. The host and clean-runtime controls must
  both be available. Windows lacks a complete A replay.
- **Q11** indexes all 40 cases per job. Read each index with the preceding
  raw observations and [architecture assessment](../../docs/decisions/D22-native-preview.md).
  A failed job has no complete row. B compares both catalog drivers on Linux
  and macOS. Keep the [notice review](../../docs/bootstrap/sf-09/dependencies.md)
  open before driver adoption. C includes simulations. D uses a fixed responder
  and E02–06 use an audited Python probe on macOS. Retain worker-owned bounded
  supervision and keep external launch disabled. Never infer other modes.
- **Q12** remains pending in CI alongside the independent Q11 assessment.
  The reviewer reconciles all job logs, including failed and missing rows,
  and records the final gates on the exact main revision. Only then may
  the maintainer mark a row reviewed and qualified. Supply independent pins
  as a mapping from target to the ordered pair of CLI and archive SHA-256
  strings. Call `matrix.eligible(rows, revision, reviewed)` with those pins.
  This local consistency check assumes trusted review records. It does not
  authenticate reviewers. An empty result blocks handoff. A PR run cannot
  advance a target even with identical sources.

Record the reviewed matrix and exclusions on #9 after merge. SF-08 owns
release artifacts and published download verification. To reverse, revert
this increment and discard temporary outputs. Preserve historical evidence.
