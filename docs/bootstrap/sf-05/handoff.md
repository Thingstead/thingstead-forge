# SF-05 · Four STEAD implementation handoffs

[Contract](README.md) · [Cases](cases.json) · [D17](../../decisions/D17-discovery.md) · [Method](../../METHOD.md) · [Issue #5](https://github.com/Thingstead/thingstead-forge/issues/5)

The specification baseline is `13a036a5b807ab1fc5354ea4c2005be4b6cf6430`. Start A from a reviewed main revision containing this specification. Start each subsequent increment from the accepted preceding merge. One focused implementation PR per increment. Keep #5 open through D. This handoff grants no permissions.

## Shared gates for every assignment

- **Specify (01–03)** — Maintainer confirms the outcome, live issue, allowed scope and acceptance cases. Reject scope inferred solely from a status or scanned file.
- **Translate (04–06)** — Record the selected base SHA, OS, toolchain, authorized paths and SHA-256 of D17 and every file in this directory. Work in an isolated branch. Freeze these inputs outside the candidate. Each assignment may add tests in its own package and disposable synthetic fixtures. Use the standard library. Stop for a new dependency, broader read authority, policy change, new contract or CI edit.
- **Execute (07–08)** — Start with a failing targeted test. Record the failure and the smallest passing change. No live repositories as fixtures, network during discovery, secret access, repository tools, tasks, writes into selected roots or publication. Do not revise acceptance inputs to fit implementation.
- **Assess (09–10)** — A separate verifier checks digests and reruns the cases through the current boundary on a fresh checkout. Use native Linux and macOS checks. Repeat previous increments and the SF-04 suite. Return changed files, candidate SHA, exact commands, red and green evidence, limits and rollback. A revised candidate needs new evidence.
- **Deliver (11–12)** — Maintainer decides each merge after reviewing its independent evidence. Recheck merged main and record acceptance before unblocking the next increment. Revert the focused merge to back out the increment, reversing dependents first. No release is implied.
- **Retrospective (13, optional)** — Record one unexpected ambiguity, missed boundary or unnecessary manual step. Propose a regression case without weakening the controls.

## A · Bounded traversal

**Specify.** Read only approved paths within explicitly selected, disjoint roots. Keep the existing explanation command intact.

**Translate.** Own `internal/workspace` and its tests. Separate root binding, enumerating names and bounded reads. Define an internal diagnostic and distinguish incomplete inventory from unsafe access. No ecosystem readers or CLI flags yet.

**Execute.** Start with A01 and A09. Enforce containment at open time, reject links and special files, sort bounded listings and count entries and bytes. Exercise depth, file and aggregate limits with a synthetic reader.

**Assess.** Run A01–A10 plus exact-boundary controls. Simulate a path replacement between listing and opening using deterministic test synchronization. Confirm outside bytes are never consumed. Verify overflow cannot leave a successful partial inventory.

**Deliver.** Return the traversal boundary, counter semantics and per-platform evidence. B may consume only this authorized data path.

## B · Node and .NET observations

**Specify.** Recognize package and project boundaries while preserving independent ecosystems, lock paths and tooling markers.

**Translate.** Own `internal/discovery` and its Node and .NET readers. Consume A's bounded data. Return portable manifest IDs, raw-byte digests, observations, marker paths and diagnostics. Defer selection to C.

**Execute.** Start with B04 and B05. Add data-only JSON and XML parsing, presence-only lock and environment detection, and malformed input handling. Never expand imports, entities or task expressions.

**Assess.** Run B01–B09, A regressions and the observations in C01 and C05. At this stage assert only facts and boundaries. Check sibling independence, digest changes, duplicate manager evidence and trap markers. No choice of a winner is permitted.

**Deliver.** Return a deterministic observation collection with reader limitations. C consumes immutable facts without reopening files.

## C · Resolve practices

**Specify.** Select a permitted practice per component and convention. Show when and why selection remains impossible.

**Translate.** Own `internal/conventions` and the discovery query adapter. Consume B's observations plus supplied, reviewed profile data. Use in-memory profile bytes for this stage. Keep filesystem and CLI concerns outside the resolver.

**Execute.** Start with C01 and C02 against the same observations. Add allowlist intersection, selection precedence, exact scope, conflicting rules, defaults and rule provenance. Keep the profile read-only and reject unsupported configuration.

**Assess.** Run C01–C09 and compare C02 to [resolved.json](resolved.json). Remove the override, then remove the profile. Prove the original observations and ambiguity survive. Independently verify digest and JSON pointer targets. Test an empty intersection and multiple permitted test frameworks.

**Deliver.** Return the pure decision function, structured result and proof of locality. D can render this query without duplicating resolution.

## D · CLI and end-to-end acceptance

**Specify.** Make discovery usable offline through one query with equivalent text and JSON. Keep the SF-04 CLI stable.

**Translate.** Own `cmd/thingstead-forge`, `internal/cli`, discovery orchestration, the bounded profile input in `internal/workspace`, integration tests and contributor instructions. No MCP transport, persistent store, global profile lookup or automatic enumeration.

**Execute.** Start with D01 and D03. Bind explicit repositories, validate the supplied profile, wire the query, render both formats and implement all four exit codes.

**Assess.** Run all 32 cases through the compiled binary. Use the [result schema](result.schema.json), digest checks and independent semantic assertions. Compare stable output across differing binding order, creation order and relocation. Compare streams and exit codes. Check the CLI leaks no hidden sibling, secret, tool invocation or partial decision.

**Deliver.** Attach the complete acceptance matrix to the PR. After merge, rerun it on main and seek maintainer acceptance for #5. Record remaining SF-01 acceptance separately. SF-06 can then reuse the query.

## Reproduction baseline

From the repository root, with previously installed toolchains and a frozen Python environment, record the following alongside each increment's focused test commands.

```sh
set -eu
export GOTOOLCHAIN=local GOPROXY=off GOWORK=off
git rev-parse HEAD
shasum -a 256 docs/decisions/D17-discovery.md docs/bootstrap/sf-05/*
go version
files=$(gofmt -l cmd internal)
test -z "$files"
go vet ./...
go test -count=1 ./...
go test -race -count=1 ./...
out=$(mktemp -d)
go build -o "$out/thingstead-forge" ./cmd/thingstead-forge
uv run --frozen python tools/check.py
```

Disable network access independently of Go environment settings. Report unsupported runner capabilities as gaps. CI and a green local run cannot authorize merge.
