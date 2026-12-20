# SF-07 · YAML dependency review

**19 December 2026 · Selected for SF-07A only · No module change in this PR**

Use [go.yaml.in/yaml/v4 v4.0.0](https://pkg.go.dev/go.yaml.in/yaml/v4@v4.0.0) inside the knowledge loader. The [upstream comparison](https://github.com/yaml/go-yaml/blob/v4.0.0/README.md) identifies v4 as the actively developed stable line. The frozen v3.0.6 line also exposes nodes but lacks the same configurable loader limits. JSON alone avoids a dependency but drops the agreed YAML authoring format. Converting directly to JSON or a struct could erase duplicate keys, merge behavior and scalar spelling before inspection.

## Evidence

A disposable Go 1.26.12 module on macOS arm64 used the public proxy and checksum database. The [module](https://github.com/yaml/go-yaml/blob/v4.0.0/go.mod) declares Go 1.18. Importing the root and its bundled loaderlimits package added only this module to the probe graph. The [Go advisory index](https://vuln.go.dev/index/modules.json) contained no exact module entry at review time (index SHA-256 `f642f3ab40aa590da6a2013f0e97766ae62e7d6b7fcf54db515817e91fb4cb2b`). This snapshot cannot establish application reachability or future safety.

```text
revision f2f9563503f11b7a60da0c532175dcc693ce8d5a
go.yaml.in/yaml/v4 v4.0.0 h1:/LG1pNO84Z4l603j/xMn69CcS5OYhMQ/f7l2LoQUGuw=
go.yaml.in/yaml/v4 v4.0.0/go.mod h1:aZqd9kCMsGL7AuUv/m/PvWLdg5sjJsZ4oHDEnfPPfY0=
```

Reproduce acquisition only in a trusted disposable directory with an isolated module cache and no private module patterns.

```sh
export GOWORK=off GOTOOLCHAIN=local GOPROXY=https://proxy.golang.org GOSUMDB=sum.golang.org
go mod init example.org/review
go mod download -json go.yaml.in/yaml/v4@v4.0.0
go mod edit -require=go.yaml.in/yaml/v4@v4.0.0
go mod download go.yaml.in/yaml/v4
GOPROXY=off go mod verify
GOPROXY=off go list -m all
```

Preserve [LICENSE](https://github.com/yaml/go-yaml/blob/v4.0.0/LICENSE) (Apache-2.0) and [NOTICE](https://github.com/yaml/go-yaml/blob/v4.0.0/NOTICE), including the MIT-covered libyaml ports, copyright and full applicable permission and disclaimer text. Check distribution notices for both source and binary artifacts. Before A lands, review the actual graph, checksum diff and notices, repeat advisory checks with govulncheck on both native targets and verify [D19](../../decisions/D19-hybrid-dependencies.md) cold offline builds. Stop for drift, unresolved findings or missing notices. Keep generated vendor sources outside Git.

## Required parser boundary

The compiled probe used `yaml.Load(data, &node, yaml.WithUniqueKeys(), yaml.WithPlugin(loaderlimits.New(loaderlimits.DepthValue(16))))` with a `yaml.Node` destination. It accepted the example and rejected a second document and 32 nested flow sequences. It also **accepted** duplicate mapping keys, an anchor with alias, and a custom tag. Loading a syntax tree alone does not validate a decision.

1. Enforce the [file limits](README.md) before parsing. Retain the parser depth guard. Accept one nonempty document, maximum 16 nested collections and 256 nodes including keys and document. Reject directives, explicit tags including built-ins, anchors, aliases and merge keys. Do not expand or invoke custom decoding hooks. Test parser metadata loss, including non-specific tags, and add a lexical guard where necessary.
2. Walk raw nodes before conversion. Require scalar string keys, exact case, unique decoded names per mapping and only schema fields. No normalization, implicit merges or last-wins behavior. Permit only mappings, sequences, strings and plain positive decimal integer tokens for version and line. Reject signed, quoted, leading-zero and alternate-base numbers there. No floats, timestamps, booleans or null. Quote ambiguous string values.
3. Apply the closed schema and cross-field rules. Escape inert text for JSON. Reject unsafe controls in rendered fields. Map parser failures to the fixed invalid diagnostic without source snippets. Do not install third-party plugins, fetch schema references or accept search paths from knowledge.
