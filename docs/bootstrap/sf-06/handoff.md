# SF-06 · Three STEAD handoffs

[Method](../../METHOD.md) · [#6](https://github.com/Thingstead/thingstead-forge/issues/6) · [D18](../../decisions/D18-mcp-query-parity.md) · [Contract](README.md) · [Cases](cases.json) · [Dependencies](dependencies.md)

The starting point for this specification is `acb053f2d9f6fca15cb7427eb107022ffa251be8`. Start A at the accepted specification merge and each subsequent increment at the verified preceding merge. One isolated branch and focused PR per increment. Issue status, tool metadata and fixture text grant no permissions.

## Shared controls

- **Specify 01–03.** Confirm the live issue, outcome, authorized files, trusted inputs, dependencies and reviewer. Keep #6 open through C.
- **Translate 04–06.** Record the exact base, OS, architecture and Go version. Freeze the input hashes below outside the candidate before edits. Use disposable synthetic workspaces and test-owned client processes only.
- **Execute 07–08.** Capture the first failing test and smallest passing change. No network during query or test execution. No project code, hooks, live repositories, secrets, runtime writes, remote service, release or CI edits. Stop for a changed contract, permission, dependency or scope. Only B has the reviewed dependency acquisition step.
- **Assess 09–10.** A separate verifier uses a fresh checkout of the exact candidate, rechecks hashes, runs the assigned cases and prior regressions, and records native Linux and macOS evidence. Return SHA, changed files, exact commands, red and green results, limitations and rollback. Refresh evidence after every change. A skipped capability is a gap.
- **Deliver 11–12.** Maintainer decides each merge. Verify merged main before unblocking the next assignment. Revert focused merges in reverse dependency order including B's module and vendor changes. No stored state migration or publication.
- **Retrospective 13, optional.** Record one transport or authorization ambiguity and propose a test without weakening the approved controls.

## A · Bind the authorized query

**Specify.** The same two roots and asserted source yield the same SF-04 explanation. A request cannot alter roles or access a replaced root.

**Translate.** Own internal/explain, internal/workspace, the existing CLI explanation adapter and focused tests. Keep SDK types out of application code. Preserve discovery and the CLI grammar.

**Execute.** Start with C05 and C06 at the application boundary. Bind both directory identities once, reject a different subject before access, revalidate at read time and read fresh formula bytes. Keep distinctions between a missing formula and a lost root.

**Assess.** Exercise B01–B06, C01–C06 and D03–D05 where applicable through the query and CLI. Use read counters and deterministic replacement between binding and opening. Repeat all SF-04 and SF-05 cases. Record wire assertions as pending.

**Deliver.** Hand off the checked query, authorization tests and error mapping to B. No new runtime dependency in A.

## B · Serve one read-only tool

**Specify.** A real local client can ask the approved question, receive the canonical result and disconnect cleanly.

**Translate.** Own cmd/thingstead-forge wiring, internal/cli, internal/transport/mcp, focused tests, go.mod, go.sum, vendor and dependency notices. Follow the [pinned review](dependencies.md). Keep schema copies synchronized by testing against frozen inputs. No runtime lookup in the caller's checkout.

**Execute.** Start with A01 and B01 against the compiled command. Wire stdio, schema expansion, strict argument handling and sanitized failures. Separate protocol output from diagnostics. Reject invalid launch settings before serving. Keep network access confined to trusted dependency preparation.

**Assess.** Run A01–A06, B01–B06, C03–C05 and D04–D06 over actual pipes, both protocol versions for A01, plus A regressions. Verify dependency hashes, advisories, notices, vendor regeneration and cold-cache offline builds. Test transport failures without changing the domain result.

**Deliver.** Supply the binary invocation, client transcript with synthetic data, dependency report and remaining matrix to C.

## C · Prove parity and isolation

**Specify.** Demonstrate identical facts for equivalent authority and no trace of an inaccessible sibling.

**Translate.** Own black-box integration tests, test-only helpers and CONTRIBUTING.md examples. Use independently computed expectations. Route production defects back to the owning increment and repeat verification.

**Execute.** Begin with C02 and D05. Demonstrate test sensitivity with deliberately different synthetic outputs or a stale test double. Then exercise the actual compiled CLI and stdio server, with traps, permission checks and filesystem snapshots.

**Assess.** Run all 24 cases, all 19 SF-04 mappings and the separate 32-case SF-05 matrix. Compare successful JSON and error surfaces per [acceptance protocol](README.md). Include per-case evidence, platform, protocol revision and both streams. Repeat after relocation and with reversed bindings. Verify documentation from a clean checkout.

**Deliver.** Attach the complete matrix to the PR. After merge rerun on main, record acceptance for #6 and identify remaining #2 and SF-07 work separately.

## Common command baseline

Run the digest command before implementation and compare against the external copy during assessment. Supplement these commands with the assigned compiled-process tests and independent fixture runners. Deny network through the host separately.

```sh
set -eu
export GOTOOLCHAIN=local GOPROXY=off GOWORK=off
git rev-parse HEAD
go version
shasum -a 256 docs/decisions/D1[678]-*.md docs/bootstrap/sf-0[456]/*
test -z "$(gofmt -l cmd internal)"
go vet ./...
go test -count=1 ./...
go test -race -count=1 ./...
out=$(mktemp -d)
go build -o "$out/thingstead-forge" ./cmd/thingstead-forge
uv run --frozen python tools/check.py
```
