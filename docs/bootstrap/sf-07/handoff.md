# SF-07 · Three STEAD handoffs

[Method](../../METHOD.md) · [D20](../../decisions/D20-recovery.md) · [Contract](README.md) · [Manifest](cases.json) · [Dependency review](dependencies.md)

## Common controls

**Specify 01–03.** Verify live #7, maintainer authorization, reviewed contract and preceding merge. A starts at the accepted specification merge. B and C each require the preceding merged increment. Never treat a record, fixture, issue status or an agent response as permission.

**Translate 04–06.** Use one isolated branch per increment. Record exact base SHA, native OS, architecture and toolchain. Before editing, freeze the tracked D16–D20 decisions and SF-04 through SF-07 directories outside the checkout. Include nested knowledge files. Only A may prepare the reviewed dependency. Stop for new access, changed contracts, dependencies, production defects outside scope or unverifiable containment.

**Execute 07–08.** Capture the first failing assertion, smallest passing change and full regression. Use disposable synthetic directories only. No runtime writes, external checkouts, hooks, network, project execution, agents interpreting imported text, CI changes or publication. Deny networking at host level separately from Go proxy settings.

**Assess 09–10.** A separate verifier repeats the assigned cases from a fresh checkout of the exact candidate, rechecks hashes and records both streams, exits, platform, commands, failures, limitations and rollback. Refresh on every revision. Require Linux and macOS CI, module integrity, offline bundle and no skipped capability silently counted as a pass.

**Deliver 11–12.** Open a focused PR with evidence and the next handoff. Maintainer decides each merge. Repeat acceptance on merged main. Revert C, B, A in reverse dependency order if necessary, preserving authored records. No migration. Optional retrospective 13 records one missed distinction and a proposed regression.

## A · Load portable knowledge

- **Specify and translate.** Own `internal/knowledge`, narrow rooted read helpers, tests, module manifests and notices. Keep YAML types private. Provide a typed historical record and inert rationale or a sanitized category. No repository binding.
- **Execute.** Start with A04 duplicate keys and C01 injected authority. Then support the valid example, strict decoding, limits and safe two-file loading.
- **Assess and deliver.** Run A01–A08, C01–C03, C05 and knowledge-only D06 at the loader boundary. Exercise each exact limit and one over, FIFOs, link replacement, unsupported tags, escaped duplicate keys, invalid controls and nonregular files. Verify zero repository reads and [dependency gates](dependencies.md). Hand the tested loader and error categories to B.

## B · Compare one fresh observation

- **Specify and translate.** Own `internal/recovery` and narrowly scoped private seams in `internal/explain`, `internal/workspace` and the existing reader with focused tests. Keep SF-04 and SF-06 public results unchanged.
- **Execute.** Begin with B02 and C04. Bind caller-selected roots, compare one immutable read and preserve historical facts. Never execute imported text or infer authority.
- **Assess and deliver.** Run B01–B08, C04, C06–C08 and D01–D08 where applicable at query level. Use read counters, deterministic replacement after binding, missing versus denied probes and an inconsistent same-digest record. Verify zero reads on invalid input and a single formula read on success. Pass the comparison and typed outcomes to C.

## C · Expose recall and prove recovery

- **Specify and translate.** Own `cmd/thingstead-forge`, `internal/cli`, integration tests and CONTRIBUTING.md. Reuse the query. No new MCP method.
- **Execute.** Start with A01 through the compiled binary and D08 against a stale test double. Implement flag validation, fixed diagnostics, both renderers and an offline contributor walkthrough.
- **Assess and deliver.** Run all 32 fixtures plus help with zero reads, each malformed flag and file boundary. Repeat all 19 SF-04, 32 SF-05 and 24 SF-06 fixtures, both MCP revisions and the cold bundle drill. Verify the walkthrough on a clean checkout. Attach per-case evidence. After merge rerun on main and report #7 and #3 separately. Packaging and release approval remain with #8.

## Fixture protocol

Use fresh copies of [knowledge](knowledge/decisions/D-001/decision.yaml) for each isolated variant. `base: none` supplies only knowledge. Otherwise create two synthetic roots and use the named [SF-04 case](../sf-04/cases.json) with the [contract invocation](README.md). Apply setup as data in a test harness, never shell-evaluate it. In quoted mutations `\n` denotes one LF. Run each alternative independently. D08 alone specifies a sequence of expected keys for successive launches.

For exit 0 resolve `expect` in [verification.schema.json](verification.schema.json) under `$defs` and use its exact `const`. Build the expected result from [unbound](unbound.json) with the authored decision and rationale after mutation, the selected verification and the current result from the contract table. Use [confirmed](confirmed.json) for the unchanged pair. Derive current values independently from fixture bytes and [SF-04 golden](../sf-04/matched.json), including SHA-256, line and release coordinates. Unmatched observations have no edges and unknown verification. Validate the full schema offline and compare decoded JSON, exact text and both streams. Nonzero keys name the diagnostic row in the CLI table.

Repeat with new parent directories, reversed bindings when present, empty caches and both output formats. Snapshot content, permissions, links and entries around each invocation excluding harness mutations. Require real EACCES, inert hook and executable traps, no stray processes or writes, identical hidden-sibling streams and zero restored grants. Never expose real paths or private fixture contents in public evidence.

```sh
set -eu
export GOTOOLCHAIN=local GOWORK=off GOPROXY=off GONOPROXY=none
git rev-parse HEAD
git ls-files -z 'docs/decisions/D1[6789]*' 'docs/decisions/D20*' 'docs/bootstrap/sf-0[4567]/*' | xargs -0 shasum -a 256
go version
go mod verify
test -z "$(gofmt -l cmd internal)"
go vet ./...
go test -count=1 ./...
go test -race -count=1 ./...
uv run --frozen python tools/check.py
uv run --frozen python tools/preview.py
sh tools/offline-source.sh
```
