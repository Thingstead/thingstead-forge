# Contributing to Thingstead Forge

Start with a reproducible example or a user outcome. For a public contract or permission change, open a proposal first. Agree on scope, examples and acceptance evidence with a maintainer. A documentation correction can go directly to a pull request.

Use Python 3.11+ and uv for the bootstrap tools. Run these commands from the root of a trusted checkout.

```sh
uv run --frozen python tools/check.py
uv run --frozen python tools/preview.py
```

The optional mise aliases are `mise run check` and `mise run preview`. These bootstrap checks work without Go, an agent account or a GitHub token.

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
