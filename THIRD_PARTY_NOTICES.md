# Third-party notices for the offline Go command

The MCP adapter uses the official Go SDK. The offline source archive includes the complete upstream licenses and copyright texts under `vendor/<module>/`. In a Git checkout, use the pinned modules below to locate the same texts in the prepared module cache.

| Module | Version | Terms |
|---|---|---|
| github.com/modelcontextprotocol/go-sdk | v1.9.1 | Apache-2.0 and remaining MIT contributions |
| github.com/google/jsonschema-go | v0.4.3 | MIT |
| github.com/segmentio/asm | v1.1.3 | MIT |
| github.com/segmentio/encoding | v0.5.4 | MIT |
| github.com/yosida95/uritemplate/v3 | v3.0.2 | BSD-3-Clause |
| golang.org/x/oauth2 | v0.35.0 | BSD-3-Clause |
| golang.org/x/sync | v0.20.0 | BSD-3-Clause · Patents |
| golang.org/x/sys | v0.41.0 | BSD-3-Clause · Patents |
| golang.org/x/time | v0.15.0 | BSD-3-Clause · Patents |

When distributing binaries, include this notice and the complete LICENSE and any PATENTS and NOTICE files from each listed module with their relative paths intact, together with the license and applicable notices from the Go toolchain used to build the binary. Retain the SDK's complete licensing transition text. Its non-specification documentation is covered by CC-BY-4.0.

The [offline packaging procedure](docs/bootstrap/ENGINEERING.md#offline-source-bundle) generates `vendor/modules.txt` from the [module pins](go.mod). Review version changes and notices together.
