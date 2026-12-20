# SQLite candidate review · 19 December 2026

SF-09A compares two database/sql drivers in separate disposable modules. Keep the production module unchanged. The no-driver CLI is the packaging baseline. It cannot exercise the planned transactional catalog.

| Candidate | Build and portability | Redistribution and review |
|---|---|---|
| [modernc.org/sqlite v1.64.0](https://pkg.go.dev/modernc.org/sqlite@v1.64.0) | Go 1.26.0 directive. Test with CGO disabled. Preserve the module's modernc.org/libc v1.80.1 pairing. Measure generated code, dependency footprint and build cost. | BSD-3-Clause. Preserve LICENSE, LICENSE-3RD-PARTY.md, LICENSE-SQLITE and LICENSE-SQLITE_VEC. Reconcile embedded code and transitive notices against actual bundle contents. |
| [github.com/mattn/go-sqlite3 v1.14.55](https://github.com/mattn/go-sqlite3/tree/v1.14.55) | Go 1.21 directive. Use CGO_ENABLED=1 with a pinned native C compiler and bundled SQLite. Check linked libraries on each clean host. No system SQLite override. | MIT. Retain the license, inventory the amalgamation and any linked or redistributed runtime components. Record platform prerequisites separately. |

## Acquisition evidence

Go 1.26.12 on macOS ARM64 verified the two archives through the public proxy and checksum database. Values below are upstream revision, module sum and go.mod sum in table order.

```text
modernc.org/sqlite@v1.64.0
6a88625bbbb68b6e93f486ee2a6b04e00126e683
h1:xCoLcRc2g33gLkmaRrcsJLitr4TRMQGGb3H4HYs3mbM=
h1:Jzjh1mt4s0HuQ0KvtB1LIuHiGRmU2D5pgj8dUhW7/SE=

github.com/mattn/go-sqlite3@v1.14.55
b6d58bda59ecdf82b18cb99f23cdc8ddbf9e870f
h1:U2ipyCnQu8LPVzG8ukhA10DbSje3G/Dr9NOV4oGd31g=
h1:6JTjA44L93a0QCyJef5YvlPoKXntQPjzWv5gtm9sB6w=
```

Reproduce in an empty trusted scratch directory with the pinned toolchain.

```sh
export GOWORK=off GOTOOLCHAIN=local GOMODCACHE="$PWD/modules"
export GOPROXY=https://proxy.golang.org GOSUMDB=sum.golang.org
export GOPRIVATE='' GONOPROXY=none GONOSUMDB=none
go mod download -json modernc.org/sqlite@v1.64.0 github.com/mattn/go-sqlite3@v1.14.55
```

The [Go advisory module index](https://vuln.go.dev/index/modules.json) snapshot (SHA-256 f642f3ab40aa590da6a2013f0e97766ae62e7d6b7fcf54db515817e91fb4cb2b) had no exact entry for either driver. This direct metadata review leaves transitive dependencies, native libraries, embedded SQLite versions and vulnerability reachability open. Before native execution, record the resolved graph, SQLite source ID and compile options, review upstream advisories and licenses, and verify an offline rebuild with notices. Disable loadable extensions and external database attachments. Stop for unexpected access, dependency drift or missing rights.

## Decision rule

Exclude candidates failing correctness, native execution, offline builds or redistribution review. Compare catalog latency, binary and bundle growth, peak memory, maintenance and toolchain burden against the same baseline. Prefer pure Go when both satisfy requirements with acceptable measured costs. Document any exception and obtain review before selection. If neither qualifies, leave persistence experimental. No driver was compiled or selected by this review.
