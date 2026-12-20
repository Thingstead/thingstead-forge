# SF-09A · Native packaging and catalog experiment

[Contract and matrix](../../docs/bootstrap/sf-09/README.md) · [Cases A01–B08](../../docs/bootstrap/sf-09/cases.json) · [Driver review](../../docs/bootstrap/sf-09/dependencies.md) · [Catalog probes](catalog/README.md)

This is a disposable comparison. The shipping CLI, root module and persistent user data are unchanged. The inert Go peer has no protocol implementation and must never be started. Use a trusted clean checkout on a disposable host, with only synthetic data. Never supply an existing database.

## Prepare once

Use Go 1.26.12, Python 3.12+ with sqlite3, a native C compiler, Git, sh and tar. Record the OS build, CPU, compiler and SDK versions. Inspect Mach-O with lipo and otool, ELF with readelf or PE with dumpbin. Windows requires a shell capable of running the D19 script with native paths. Prepare the root and nested modules separately from the repository root. The nested lock contains the union of both candidates.

```sh
export GOWORK=off GOTOOLCHAIN=local GOPROXY=https://proxy.golang.org
export GOSUMDB=sum.golang.org GOPRIVATE='' GONOPROXY=none GONOSUMDB=none
go mod download
go mod verify
export CATALOG_CACHE="$(mktemp -d)"
(
  cd spikes/sf09a/catalog
  export GOMODCACHE="$CATALOG_CACHE"
  go mod download
  go mod verify
)
git diff --exit-code HEAD -- go.mod go.sum spikes/sf09a/catalog
```

## Run with egress denied by the host

Keep the prepared cache paths, disconnect the runner from external services, and write the report outside the checkout. Use an unprivileged account. Registry settings alone cannot enforce network isolation.

```sh
export GOPROXY=off
report=$(mktemp)
python3 spikes/sf09a/run.py > "$report" && cat "$report"
```

The runner returns nonzero on assertion failure. It cleans temporary archives, vendor trees and databases. Delete the disposable catalog cache after review. Pin the report to the printed commit. Tar timestamps and local caches can affect measurements. Record first and median subsequent launches with normal OS caching, on an otherwise idle host. Repeat on a clean runtime image with independent connection telemetry before claiming qualification.

| Cases | Evidence and limits |
|---|---|
| A01–A05 | Extract the CLI under a path with spaces. Use an empty home and search path. Compare repeated commands, fixed SF-04 JSON, a real MCP stdio call, tree snapshots and a marker. A02 still requires a toolchain-free image. A04 still requires an external attempt counter. |
| A06–A08 | Record ten help launches, resident bytes, direct imports, archive sizes and hashes. Rebuild the exact D19 archive with empty caches. Inspect and remove the separately extracted inert image, then rediscover. Repeat A08 with the SF-09B peer. |
| B01–B07 | Exercise independent commits and reads, compare the reopened relationship to the same CLI/MCP oracle, replace A with B, kill before commit, contend for the writer lock and reject a newer schema. |
| B08 | Ten fresh create/reopen cycles per driver. Report standalone executable and compressed sizes, plus the incremental vendor tree bytes for each separate test module. These are extra artifacts alongside the CLI. They do not predict the size of linking a driver into Forge. |

## Dependency and notice assessment

Each build copies shared sources plus one adapter into its own temporary Go module. Verify the selected cache, generate vendor, inspect its notice inventory and use vendor mode with an empty module cache. Preserve every listed license and inherited notice if any artifact is ever redistributed. Archives here are private measurement inputs only.

| Graph | Review |
|---|---|
| modernc.org/sqlite v1.64.0 | CGO disabled, translated SQLite 3.54.1. BSD-3-Clause plus SQLite, sqlite-vec and bundled third-party notices. Retain libc's inherited notices and all memory license files. |
| modernc.org/libc, mathutil, memory, google/uuid, bigfft, x/sys | BSD-family texts and attribution. Check the shipped versions against the lock and generated notice hashes. |
| go-humanize, go-isatty, go-strftime | MIT texts. Include these alongside the driver notices. |
| mattn/go-sqlite3 v1.14.55 | MIT, bundled SQLite 3.55.0 amalgamation. CGO enabled with sqlite_omit_load_extension. No extra Go module. Check native runtime dependencies per host. |

The [Go advisory index](https://vuln.go.dev/index/modules.json) snapshot in the driver review listed GO-2022-0493 and GO-2026-5024 for x/sys. The pinned v0.49.0 is past both recorded fixes. No other module path in the eleven-module build set matched that snapshot. The [SQLite release history](https://sqlite.org/changes.html) includes later fixes than the translated engine. Follow [SQLite's advisory guidance](https://sqlite.org/cves.html) and reassess both actual source IDs before adoption. This review covers fixed SQL against harness-created files only. Connection tests reject attachments and extension loading. No general safety or distribution clearance is implied.

## Candidate observations

Initial macOS ARM64 development runs found roughly 141 MB of vendor files for modernc versus 11 MB for mattn. The pure Go build avoids a C toolchain. The CGO build had the smaller test binary and used the newer embedded engine. Consult the exact revision's PR evidence for measurements. Keep both candidates provisional.

| Target | CLI | Pure Go / CGO catalog | Outstanding |
|---|---|---|---|
| macOS ARM64 | Local smoke | Local probes / local probes | Clean image, external connection tracing and independent native qualification |
| Linux x64 | Pending | Pending / pending | Native spike replay |
| Windows x64 | Pending | Pending / pending | Native spike replay including host RSS instrumentation |

SF-09B can reuse the fixed payloads, formula and catalog read command. Do not select a driver or enable external execution from this report. Revert this directory and discard scratch data to withdraw the experiment.
