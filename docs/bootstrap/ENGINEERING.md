# Proposed engineering conventions for Thingstead/thingstead-forge

These defaults apply to developing Thingstead Forge. Imported repositories keep their own engineering profiles.

## Source and review

- Start with one Go module. Keep command wiring in `cmd/thingstead-forge`. CLI and MCP call the same application query. Add internal packages as behavior appears. Keep filesystem and persistence behind small interfaces where tests or an alternate implementation need them.
- Use short-lived branches from main, one reviewable outcome per PR and squash merges. Use Conventional Commit titles such as `feat(fjord): explain a Homebrew consumer`. Link requirement IDs, test evidence, remaining unknowns and reversal instructions. Keep commit-by-commit work flexible.
- Keep one concise AGENTS.md with links to the method, local commands, trust boundaries and handoff. Humans and agents follow the same rules. Record durable architectural choices in the [decision register](../decisions/README.md).
- Keep reviewed fixtures synthetic and public. Treat scanned files as untrusted data. Bound traversal and input size, reject path escapes and avoid following external symlinks. Never evaluate a formula, source a shell file or invoke repository tooling during discovery.

## Contributor loop

Start with direct commands from a trusted checkout. Offer mise aliases for convenience. Pin the toolchain in the module and contributor configuration when implementation starts.

| Proposed alias | Equivalent check |
|---|---|
| mise run fmt | go fmt ./... |
| mise run check | go vet ./... followed by go test ./... |
| mise run race | go test -race ./... on a supported runner |
| mise run build | go build ./cmd/thingstead-forge |
| mise run dev:distributed | aspire run from the optional AppHost directory once it exists |

PR checks should verify formatting without silently rewriting the candidate, run vet and unit tests, validate contracts and run the offline integration fixture. Use table tests for parsers, golden files for the public JSON contract and a CLI/MCP parity test. Run race checks on supported CI hosts and native smoke tests on each advertised release platform. Compare macOS ARM64, Linux x64 and Windows x64 in [Spike 1](../SPIKES.md).

## Delivery

Use GitHub Actions with minimal read permissions for untrusted PRs, isolated disposable runners and no release secrets. Pin third-party actions by full commit SHA. Keep the release workflow under separate trusted review. Reassess changes to CI, permissions, plugin execution, release automation or the method itself before granting additional access.

Start with SemVer prereleases such as `v0.1.0-alpha.1`. Generate draft notes from merged changes and have a maintainer review compatibility and migration notes. Version YAML, plugin and output contracts independently. For each preview retain source revision, platform archives, checksums and smoke-test results. Approve the exact artifacts, publish those bytes, then download and repeat the offline smoke test. If verification fails, flag the preview, recommend the last verified version if one exists and issue a corrected version under a new tag. Keep Homebrew automation outside M1.

References include the [Go race detector](https://go.dev/doc/articles/race_detector), [GitHub Actions secure use guide](https://docs.github.com/en/actions/reference/security/secure-use) and [Semantic Versioning](https://semver.org/).

## Offline source bundle

See the [preview specification](sf-08/README.md) and [tooling assessment](sf-08/tooling.md) for proposed release packaging and independent verification.

[SF-08](https://github.com/Thingstead/thingstead-forge/issues/8) applies [D19](../decisions/D19-hybrid-dependencies.md). From a trusted checkout of the exact candidate, follow [dependency preparation](../../CONTRIBUTING.md#run-the-offline-go-slice). Generate a separate archive from HEAD with the following commands.

```sh
archive=$(sh tools/offline-source.sh)
shasum -a 256 "$archive"
```

The script prints a temporary archive path. It excludes uncommitted files and generates vendor from the prepared module cache. Compare the extracted tree with an independent generation and check the [license inventory](../../THIRD_PARTY_NOTICES.md). Record revision, toolchain, module inventory, checksums and test results. Include the archive beside ordinary source and native binaries in the release approval set.

On each advertised target, verify the checksum before extraction. Use a clean machine with the documented Go toolchain and platform prerequisites, no network, no shared cache and no Forge installation. From the extracted source directory run:

```sh
set -eu
tmp=$(mktemp -d)
export GOTOOLCHAIN=local GOWORK=off GOPROXY=off GONOPROXY=none
export GOCACHE="$tmp/build" GOMODCACHE="$tmp/modules"
go build -mod=vendor -o "$tmp/thingstead-forge" ./cmd/thingstead-forge
go test -mod=vendor -count=1 ./...
"$tmp/thingstead-forge" mcp serve --help
```

Run the contributor examples, retain evidence, and repeat on the published download. A changed checksum, missing notice or required download blocks acceptance. CI only creates disposable test archives.
