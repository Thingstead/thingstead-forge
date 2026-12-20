# SF-06 · Go MCP dependency review

**19 December 2026 · Selected for SF-06B · No runtime dependency added by this specification**

Use [github.com/modelcontextprotocol/go-sdk/mcp v1.9.1](https://github.com/modelcontextprotocol/go-sdk/releases/tag/v1.9.1) for client and server interoperability. The official Go SDK provides stdio, typed protocol messages and a real test client. A handwritten JSON-RPC server avoids dependencies but transfers version negotiation, cancellation, framing and error handling to Forge. A separate runtime would add another installation and process boundary. Keep the SDK confined to transport and test code.

## Reviewed inputs

The [tagged module](https://github.com/modelcontextprotocol/go-sdk/blob/v1.9.1/go.mod) requires Go 1.25.0. The review used Forge's Go 1.26.4 with automatic toolchain switching disabled. The [SDK compatibility table](https://github.com/modelcontextprotocol/go-sdk/blob/v1.9.1/README.md) covers the modern and legacy versions used by [A01](cases.json). Exercise both flows against the [versioning rules](https://modelcontextprotocol.io/specification/2026-07-28/basic/versioning) and [tool contract](https://modelcontextprotocol.io/specification/2026-07-28/server/tools). SDK schema inference, validation errors and logging defaults require adapter tests. Register the approved schemas explicitly. Never pass raw SDK errors to users.

Verified against the public Go module proxy and checksum database in a disposable module:

```text
github.com/modelcontextprotocol/go-sdk v1.9.1 h1:rNIV7/c0NLIZpknHmxmdQsl8APoJOUpH/L+vf0NChvI=
github.com/modelcontextprotocol/go-sdk v1.9.1/go.mod h1:dL7u98E/zjJTGzEq+j30jQ8K2k1mb6LeAH4inEcSGts=
```

The production import probe selected these nine modules. Test-only and tooling requirements in the upstream module can differ. Compare the actual Forge graph during B.

| Module | Version | License evidence from downloaded source |
|---|---|---|
| github.com/modelcontextprotocol/go-sdk | v1.9.1 | Apache-2.0 and remaining MIT contributions |
| github.com/google/jsonschema-go | v0.4.3 | MIT |
| github.com/segmentio/asm | v1.1.3 | MIT |
| github.com/segmentio/encoding | v0.5.4 | MIT |
| github.com/yosida95/uritemplate/v3 | v3.0.2 | BSD-3-Clause |
| golang.org/x/oauth2 | v0.35.0 | BSD-3-Clause |
| golang.org/x/sync | v0.20.0 | BSD-3-Clause |
| golang.org/x/sys | v0.41.0 | BSD-3-Clause |
| golang.org/x/time | v0.15.0 | BSD-3-Clause |

Preserve the [complete SDK license](https://github.com/modelcontextprotocol/go-sdk/blob/v1.9.1/LICENSE), including the MIT transition text. Upstream non-specification documentation carries CC-BY-4.0 terms. Avoid copying it into product docs. Retain all copyright, license, disclaimer and applicable notice files and include third-party notices with binary distributions. Review modified files and notice coverage before packaging. The OAuth dependency does not enable authentication or authorize network calls.

## Build experiment and adoption

[Go CI](../../../.github/workflows/go.yml) sets GOPROXY=off and disables the setup cache. A lockfile alone cannot supply source on a clean runner. Prefer a reviewed, reproducible vendor tree in B so an offline clone can build. The probe produced about 3.3 MiB of vendored source with nine LICENSE files. This increases review size and requires a refresh on upgrades. Keep retrieval separate from offline builds.

Reproduce in an empty disposable directory, with network access only for dependency acquisition:

```sh
set -eu
export GOTOOLCHAIN=local GOWORK=off GOMODCACHE="$PWD/modcache"
export GOPROXY=https://proxy.golang.org GOSUMDB=sum.golang.org
go mod init example.invalid/forge-review
go get github.com/modelcontextprotocol/go-sdk/mcp@v1.9.1
go mod verify
export GOPROXY=off
cat > main.go <<'GO'
package main
import "github.com/modelcontextprotocol/go-sdk/mcp"
func main() {
    _ = mcp.NewServer(&mcp.Implementation{Name:"review", Version:"0"}, nil)
    _ = &mcp.StdioTransport{}
}
GO
go list -deps -f '{{with .Module}}{{.Path}} {{.Version}}{{end}}' github.com/modelcontextprotocol/go-sdk/mcp | sort -u
go mod vendor
export GOMODCACHE="$PWD/empty" CGO_ENABLED=0
GOOS=darwin GOARCH=arm64 go build -mod=vendor -o probe-darwin .
GOOS=linux GOARCH=amd64 go build -mod=vendor -o probe-linux .
```

Module verification and both offline compilations passed on macOS ARM64. Linux was cross-compiled. This probe did not exercise a live server or perform a vulnerability scan. Before merging B, review current advisories with an up-to-date Go vulnerability database, document reachability and any remediation, regenerate vendor from verified inputs, compare the tree and notices, and run clean-cache native Linux and macOS builds. Record actual versions and checksums in go.mod and go.sum. Pause for changed pins, unreviewed dependencies, unresolved applicable advisories or license uncertainty. No CI network exception is granted.
