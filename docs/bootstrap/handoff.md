# First STEAD handoff · SF-04

**Ready for construction review.** The maintainer authorizes a particular revision and scope in the live work record. This document alone cannot start a worker. [SF-04](https://github.com/Thingstead/thingstead-forge/issues/4) remains part of [SF-02](https://github.com/Thingstead/thingstead-forge/issues/2).

## Specify · 01–03 · Maintainer

Show why a Git Shelf release change could affect a tap using two explicit synthetic roots. Follow [M1-E1](Initiative.explain.yaml), [D16](../decisions/D16-explain.md) and the [SF-04 contract](sf-04/README.md). Only a matching literal supports a distribution claim. Installation and publication stay unknown. Review the CLI and experimental JSON surface under [governance](../../GOVERNANCE.md) before opening construction.

## Translate · 04–06 · Planner

The design baseline is `b29b8a837ef0a839d0c6bf1ef499f2e02fc07bf0`. Select the reviewed revision containing the specification as the construction base. Record its full SHA and the SHA-256 digests of the specification, schema, cases and golden result. Check the live issue for scope changes. Reconcile any discrepancy before starting.

Give the implementer an isolated branch and a disposable directory for synthetic inputs. Grant changes to the Go module, `cmd/thingstead-forge`, the four internal package areas in D16, Go tests, test helpers, contributor instructions and toolchain pins in mise. Preserve existing bootstrap checks. Keep the acceptance inputs read-only. Use a reviewed local toolchain with network and automatic toolchain downloads disabled during tests.

## Execute · 07–08 · Implementer

> Build the smallest offline explanation query specified in SF-04. Start with one failing matching case and one unrelated-host case. Record the failure. Implement the pure reader, bounded root access, shared query and CLI in that order. Exercise all cases, both renderers and the no-write guarantees. Return a reviewable diff and evidence. Stop before publishing.

No external checkout reads, Git subprocesses during discovery, hooks, repository code, network, secrets, database, plugins, model calls or release actions. Never weaken a fixture to pass. Stop for unresolved identity, unsupported containment, changed contracts, additional dependencies, permissions or files outside scope. Propose read-only CI changes separately. Leave discovery, MCP and recovery to SF-05 through SF-07.

## Assess · 09–10 · Independent verifier and maintainer

Reproduce from a fresh checkout of the candidate with the trusted baseline fixtures. Compare digests first. Use the [engineering conventions](ENGINEERING.md) and run the following from the repository root with an empty temporary output directory.

```sh
set -eu
export GOTOOLCHAIN=local GOPROXY=off
out=$(mktemp -d)
go version
test -z "$(gofmt -l cmd internal)"
go vet ./...
go test -count=1 ./...
go test -race -count=1 ./...
go build -o "$out/thingstead-forge" ./cmd/thingstead-forge
uv run --frozen python tools/check.py
```

Run race checks on a supported host. Record unavailable checks explicitly. Run the built binary against the [fixture manifest](sf-04/cases.json). Check exit codes, streams, digest and line accuracy, schema, direction, path isolation, absent hook marker, unchanged trees, repeatability and relocation. The schema checks shape. Independently check that edge endpoints equal the tap and subject, the evidence belongs to the tap and its path names the subject. Reject any unsupported positive claim. A changed candidate needs new verification.

## Deliver · 11–12 · Maintainer

Return the base and candidate IDs, input digests, changed files, toolchain and OS, exact commands, red and green results, fixture outcomes, unresolved gaps and smallest revert. Submit for review only with authorization. A maintainer reviews the exact candidate and decides merge and issue closure. Revert the focused change if necessary. Publishing a binary requires a separate release decision.

## Retrospective · 13 · Optional

Record unsupported claims, false negatives and any manual correction needed to reproduce the result. Suggest one regression case if a failure escaped. Preserve the current acceptance gate until a maintainer approves a change.
