# SF-08A · Private preview assembly

[Contract](../../docs/bootstrap/sf-08/README.md) · [Cases](../../docs/bootstrap/sf-08/cases.json) · [Handoff](../../docs/bootstrap/sf-08/handoff.md)

Use a trusted clean checkout, a prepared [Go module cache](../../CONTRIBUTING.md)
and the locked Python environment. Keep the runtime externally offline during
assembly. No command here reserves a tag, authorizes promotion or publishes.

## Rehearse one target

Use Linux x64 with `CGO_ENABLED=0` or native macOS ARM64 with `CGO_ENABLED=1`.
Use a fresh private output directory outside the checkout. The target named
on the command line must be an unused alpha tag in the local tag snapshot.

```sh
export GOWORK=off GOTOOLCHAIN=local GOPROXY=off GONOPROXY=none
export CGO_ENABLED=0  # Linux x64
uv run --frozen python -m unittest -v tools.sf08.test_candidate
work=$(mktemp -d)
sha=$(git rev-parse HEAD)
uv run --frozen python -m tools.sf08.candidate rehearse "$sha" v0.1.0-alpha.1 "$work/linux"
(cd "$work/linux/assets" && sha256sum --check --strict SHA256SUMS)
```

On macOS use `shasum -a 256 -c SHA256SUMS`. The rehearsal runs two independent
local full clones, checks native headers and clean Go stamps, verifies modules,
vendors outside the clones and compares both generations. Git blobs and modes
supply ordinary source. Only the generated vendor tree extends offline source.
Sorted regular members use POSIX PAX for long paths. Directory prefixes are
implicit. Native notices embed the complete license, patent and notice texts
under their relative path headings. Review redistribution terms before release.

Inspect `build.json` for the recipe, both generations and the distinction
between the single-file D22 archive hash and the four-file distribution hash.
The sample manifest in `assets/` points to **simulated** qualification evidence.
Its checksums demonstrate consistency only. Never promote this demonstration.

## Assemble reviewed inputs

Refresh the trusted main and tag snapshots separately. For each eligible
target use a private copy of its rehearsal directory. Replace the synthetic
`qualification.json` in the copy with the independent D22 decision from the
maintainer. Keep the original copy. The reviewed JSON must be UTF-8 with sorted
keys, compact separators, JSON ASCII escapes and one LF. It contains these fields.

- `target`, `revision`, `cliSHA256`, `archiveSHA256` and `prerequisites` match the build exactly.
- `mode=standalone`, `event=push`, `evidence=native`, `status=qualified`, `cleanup=ok`.
- `reviewed`, `control` and `observer` are true. `gates` maps Q01 through Q12 to `pass`.

Obtain the digest of the following review file from the independent reviewer
over a trusted channel. Placeholder values below deliberately fail validation.
The reviewer pins the entire build record including the tool recipe and both
generations. `usedTags` includes existing releases and reservations. The
review must precede freeze. Never derive authority from candidate files.

```json
{
  "main": "<full main SHA>",
  "tag": "v0.1.0-alpha.1",
  "frozen": false,
  "usedTags": [],
  "targets": {
    "linux/amd64": {
      "qualification": "<SHA-256 of reviewed qualification.json>",
      "build": "<SHA-256 of build.json>",
      "cli": "<independent executable SHA-256>",
      "archive": "<independent D22 archive SHA-256>"
    }
  }
}
```

```sh
uv run --frozen python -m tools.sf08.candidate assemble "$sha" v0.1.0-alpha.1 \
  "$work/candidate" --pins "$review_file" --sha256 "$trusted_digest" --input "$reviewed_linux"
```

For two targets add the reviewed `darwin/arm64` pin set and a second `--input`.
Use identical source compression environments. Conflicting source archives
block assembly. The input snapshots must remain immutable throughout the run.
Retain the independent pins and pass `recipe.json`, target records, both
generation results and `assets/` to SF-08B. B must independently inspect the
bytes, rerun the demos and verify the live authority before freeze. A failed
run or a stale review invalidates the entire output. Discard it and restart
in a new directory. To reverse this tooling change, revert the PR and discard
private rehearsals. No repository, tag or publishing state requires migration.
