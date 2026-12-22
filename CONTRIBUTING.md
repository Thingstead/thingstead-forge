# Contributing to Thingstead Forge

Start with a reproducible example or a user outcome. For a public contract or permission change, open a proposal first. Agree on scope, examples and acceptance evidence with a maintainer. A documentation correction can go directly to a pull request.

Use Python 3.11+ and uv for the bootstrap tools. Run these commands from the root of a trusted checkout.

```sh
uv run --frozen python tools/check.py
uv run --frozen python tools/preview.py
```

The optional mise aliases are `mise run check` and `mise run preview`. These bootstrap checks work without Go, an agent account or a GitHub token.

To repeat the documentation checks in a Git checkout, run `uv run --frozen python tools/check_docs.py`. It copies tracked files to a temporary directory, verifies that a broken Markdown link and an invalid workspace mode each fail validation, then reruns validation with both changes removed. Stage new documentation first so the copy includes it.

Use a focused branch and a Conventional Commit PR title. Include the user effect, evidence, limitations and reversal instructions. Explain any changed contract and update the docs and examples with it. Link the issue if one exists.

By signing off each commit with `git commit -s`, you certify the [Developer Certificate of Origin 1.1](https://developercertificate.org/). Only sign if you can make that certification. Check your Git author address before pushing. Contributors retain responsibility for agent-assisted work. Review the generated diff, verify redistribution rights and describe material assistance without sharing private prompts. Contributions use the [project license](LICENSE).

Follow the [code of conduct](CODE_OF_CONDUCT.md) and [private reporting guidance](SECURITY.md).

## Run the offline Go slice

Use Go 1.26.12 on macOS or Linux. For a Git checkout, prepare the module cache once and repeat after dependency changes. Only this step requires access to the public Go module proxy and checksum service.

```sh
export GOTOOLCHAIN=local GOWORK=off GONOPROXY=none
GOPROXY=https://proxy.golang.org GOSUMDB=sum.golang.org go mod download
GOPROXY=off go mod verify
git diff --exit-code HEAD -- go.mod go.sum
```

For an offline machine, verify the published checksum and unpack the offline source bundle. Skip dependency preparation. Its included vendor directory supplies the reviewed modules. Both paths use the commands below. See [D19](docs/decisions/D19-hybrid-dependencies.md) and the [third-party notices](THIRD_PARTY_NOTICES.md).

Other platforms fail closed on filesystem reads until their containment behavior is verified. Run from the checkout root in a disposable shell. The race detector needs a supported host and a C compiler.

```sh
set -eu
export GOTOOLCHAIN=local GOWORK=off GOPROXY=off GONOPROXY=none
test -z "$(gofmt -l cmd internal)"
go vet ./...
go test -count=1 ./...
go test -race -count=1 ./...
out=$(mktemp -d)
go build -o "$out/thingstead-forge" ./cmd/thingstead-forge
mkdir -p "$out/git-shelf" "$out/homebrew-tap/Formula"
cat > "$out/homebrew-tap/Formula/git-shelf.rb" <<'FORMULA'
class GitShelf < Formula
  url "https://github.com/Thingstead/git-shelf/releases/download/v1.0.0/git-shelf.tar.gz"
end
FORMULA
"$out/thingstead-forge" explain git-shelf \
  --repo "git-shelf=$out/git-shelf" --repo "homebrew-tap=$out/homebrew-tap" \
  --source Thingstead/git-shelf --format json
```

Compare the result with the [expected JSON](docs/bootstrap/sf-04/matched.json). The command checks a literal reference only. Installation and publication remain unknown. Omit `--format json` for text. The [SF-04 contract](docs/bootstrap/sf-04/README.md) describes the narrow grammar, explicit roots, exit codes and limits. The command never evaluates a formula or fetches its URL.

## Try offline discovery

Use the binary built above with two competing lockfiles. Run from the same checkout root.

```sh
mkdir -p "$out/app/web"
printf '{}' > "$out/app/web/package.json"
touch "$out/app/web/package-lock.json" "$out/app/web/pnpm-lock.yaml"
"$out/thingstead-forge" discover --repo "demo/app=$out/app"
"$out/thingstead-forge" discover --repo "demo/app=$out/app" \
  --profile docs/bootstrap/sf-05/reviewed.json --format json
```

The first run reports ambiguity. Compare the second with the [expected JSON](docs/bootstrap/sf-05/resolved.json). The reviewed override selects pnpm while preserving both observations and the conflict. Repeat `--repo ID=PATH` for separate checkouts. Supply only a trusted regular JSON profile outside every checkout, up to 1 MiB.

Exit 0 means observation completed, even if a decision is blocked or ambiguous. Exit 2 indicates invalid arguments or profile data. Exit 3 indicates unsafe access or I/O failure. Exit 4 includes partial results and diagnostics. No decision authorizes execution. See the [SF-05 contract](docs/bootstrap/sf-05/README.md) for bounds and the [handoff](docs/bootstrap/sf-05/handoff.md) for acceptance steps.

## Compare an explanation over stdio

Use the same binary, formula and directories from the offline Go example. Launch the server in a terminal.

```sh
"$out/thingstead-forge" mcp serve git-shelf \
  --repo "git-shelf=$out/git-shelf" --repo "homebrew-tap=$out/homebrew-tap" \
  --source Thingstead/git-shelf
```

The server waits silently for a client. Paste each JSON line separately, press Return and wait for its reply.

```jsonl
{"jsonrpc":"2.0","id":1,"method":"server/discover","params":{"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28","io.modelcontextprotocol/clientInfo":{"name":"demo","version":"1"},"io.modelcontextprotocol/clientCapabilities":{}}}}
{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28","io.modelcontextprotocol/clientInfo":{"name":"demo","version":"1"},"io.modelcontextprotocol/clientCapabilities":{}},"name":"forge_explain","arguments":{"subject":"git-shelf"}}}
```

Compare the second reply’s `result.structuredContent` and the JSON inside `result.content[0].text` with the [CLI result](docs/bootstrap/sf-04/matched.json). Only the literal reference is confirmed. Repeat the second request with ID 3 and change just the subject to `private-service`. Expect `Explanation unavailable.` whether that sibling exists or not. Press Ctrl-D on an empty line to close the session. To change the authorized pair, start a new server.

Run the [SF-06 cases](docs/bootstrap/sf-06/README.md) and SF-04 mappings as a nonprivileged user. The permission test requires a real access denial. For D06, independently deny and verify inbound and outbound networking on the host before running the tests. Disabling the module proxy alone only prevents module downloads.

```sh
go test -count=1 -v ./internal/transport/mcp -run '^(TestStdio|TestParity)$'
```

The SDK client and raw stdio tests exercise both protocol versions. The matrix repeats with new directories and reversed bindings. The [handoff](docs/bootstrap/sf-06/handoff.md) describes the separate discovery regression and acceptance evidence.

## Recover a decision offline

Use the disposable binary and directories from the offline Go example. Copy the [example knowledge tree](docs/bootstrap/sf-07/knowledge/decisions/D-001/decision.yaml) to a fresh directory. Run each command from the checkout root.

```sh
cp -R docs/bootstrap/sf-07/knowledge "$out/knowledge"
"$out/thingstead-forge" recall D-001 --knowledge "$out/knowledge"
```

You should see the recorded rationale and `Evidence: unavailable (unbound)`. The decision supplies no paths to checkouts and restores no grants. Treat the displayed rationale as untrusted prose. Add `--format json` to compare with [the unbound result](docs/bootstrap/sf-07/unbound.json).

Now rebind both repositories explicitly. Use separate directories for the producer, tap and knowledge tree.

```sh
"$out/thingstead-forge" recall D-001 --knowledge "$out/knowledge" \
  --repo "git-shelf=$out/git-shelf" --repo "homebrew-tap=$out/homebrew-tap" \
  --source Thingstead/git-shelf --format json
```

Compare the output with [the confirmed result](docs/bootstrap/sf-07/confirmed.json). Try appending a comment to a copy of the disposable formula and selecting the new tap directory.

```sh
cp -R "$out/homebrew-tap" "$out/changed-tap"
printf '# review\n' >> "$out/changed-tap/Formula/git-shelf.rb"
"$out/thingstead-forge" recall D-001 --knowledge "$out/knowledge" \
  --repo "homebrew-tap=$out/changed-tap" --repo "git-shelf=$out/git-shelf" \
  --source Thingstead/git-shelf
```

Expect `Evidence: stale (content_changed)` and `Reference: confirmed`. The digest changed while the same literal URL remains. Installation and publication are unknown. Exit 0 includes stale and unavailable results. Exit 2 indicates invalid arguments or a malformed or missing decision. Exit 3 covers unsafe or failed knowledge access.

Run `go test -count=1 -v ./internal/cli -run '^TestRecall'` as a nonprivileged user. For acceptance, enforce host network denial as described above and follow the [SF-07 handoff](docs/bootstrap/sf-07/handoff.md) for the independent checks and offline bundle. See the [contract](docs/bootstrap/sf-07/README.md) for all outcomes.
