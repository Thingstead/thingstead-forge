# Third-party notices for the offline Go command

The MCP adapter uses the official Go SDK. The following dependency sources are vendored for offline builds. The complete upstream license and copyright texts are part of this notice.

| Module | Version | Terms |
|---|---|---|
| github.com/modelcontextprotocol/go-sdk | v1.9.1 | [Apache-2.0 and remaining MIT contributions](vendor/github.com/modelcontextprotocol/go-sdk/LICENSE) |
| github.com/google/jsonschema-go | v0.4.3 | [MIT](vendor/github.com/google/jsonschema-go/LICENSE) |
| github.com/segmentio/asm | v1.1.3 | [MIT](vendor/github.com/segmentio/asm/LICENSE) |
| github.com/segmentio/encoding | v0.5.4 | [MIT](vendor/github.com/segmentio/encoding/LICENSE) |
| github.com/yosida95/uritemplate/v3 | v3.0.2 | [BSD-3-Clause](vendor/github.com/yosida95/uritemplate/v3/LICENSE) |
| golang.org/x/oauth2 | v0.35.0 | [BSD-3-Clause](vendor/golang.org/x/oauth2/LICENSE) |
| golang.org/x/sync | v0.20.0 | [BSD-3-Clause](vendor/golang.org/x/sync/LICENSE) · [Patents](vendor/golang.org/x/sync/PATENTS) |
| golang.org/x/sys | v0.41.0 | [BSD-3-Clause](vendor/golang.org/x/sys/LICENSE) · [Patents](vendor/golang.org/x/sys/PATENTS) |
| golang.org/x/time | v0.15.0 | [BSD-3-Clause](vendor/golang.org/x/time/LICENSE) · [Patents](vendor/golang.org/x/time/PATENTS) |

When distributing binaries, include this notice and the linked files with their relative paths intact, together with the license and applicable notices from the Go toolchain used to build the binary. Retain the SDK's complete licensing transition text. Its non-specification documentation is covered by CC-BY-4.0.

The [module manifest](vendor/modules.txt) identifies the packages included by Go. Refresh the vendor tree with `go mod vendor` from verified modules. Review the dependency versions, file changes and notices together.
