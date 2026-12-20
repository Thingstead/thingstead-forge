# Third-party notices for the offline Go command

The MCP adapter uses the official Go SDK. The knowledge loader uses go-yaml. The offline source archive includes the complete upstream licenses and copyright texts under `vendor/<module>/`. In a Git checkout, use the pinned modules below to locate the same texts in the prepared module cache.

| Module | Version | Terms |
|---|---|---|
| github.com/modelcontextprotocol/go-sdk | v1.9.1 | Apache-2.0 and remaining MIT contributions |
| github.com/google/jsonschema-go | v0.4.3 | MIT |
| github.com/segmentio/asm | v1.1.3 | MIT |
| github.com/segmentio/encoding | v0.5.4 | MIT |
| github.com/yosida95/uritemplate/v3 | v3.0.2 | BSD-3-Clause |
| go.yaml.in/yaml/v4 | v4.0.0 | Apache-2.0 and MIT for the libyaml ports |
| golang.org/x/oauth2 | v0.35.0 | BSD-3-Clause |
| golang.org/x/sync | v0.20.0 | BSD-3-Clause · Patents |
| golang.org/x/sys | v0.41.0 | BSD-3-Clause · Patents |
| golang.org/x/time | v0.15.0 | BSD-3-Clause · Patents |

When distributing binaries, include this notice and the complete LICENSE and any PATENTS and NOTICE files from each listed module with their relative paths intact, together with the license and applicable notices from the Go toolchain used to build the binary. Retain the SDK's complete licensing transition text. Its non-specification documentation is covered by CC-BY-4.0.

The [offline packaging procedure](docs/bootstrap/ENGINEERING.md#offline-source-bundle) generates `vendor/modules.txt` from the [module pins](go.mod). Review version changes and notices together.

## go-yaml and libyaml

Keep the [upstream license](https://github.com/yaml/go-yaml/blob/v4.0.0/LICENSE) and [NOTICE](https://github.com/yaml/go-yaml/blob/v4.0.0/NOTICE) with distributions. The notice below identifies the MIT-covered ports. Their permission and disclaimer follow.

```text
The following files were ported to Go from C files of libyaml, and thus are
still covered by their original MIT license, with the additional copyright
starting in 2011 when the project was ported over:

- internal/libyaml/api.go
- internal/libyaml/emitter.go
- internal/libyaml/parser.go
- internal/libyaml/reader.go
- internal/libyaml/scanner.go
- internal/libyaml/writer.go
- internal/libyaml/yaml.go
- internal/libyaml/yamlprivate.go

Copyright 2006-2010 Kirill Simonov
https://opensource.org/license/mit

All the remaining project files are covered by the Apache license:

Copyright 2011-2019 Canonical Ltd
Copyright 2025 The go-yaml Project Contributors
http://www.apache.org/licenses/LICENSE-2.0

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
```
