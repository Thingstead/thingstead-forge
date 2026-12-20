# Tooling assessment for SF-08 and SF-17

Use existing pinned tools for the first experiment. No new runtime dependency,
Action, service, signing identity or publisher is approved by this assessment.

| Need | Selected approach and evidence | Limit or alternative |
|---|---|---|
| Revision and native build | Follow [SF-09E](../../../spikes/sf09e/README.md) with Go 1.26.12, two independent clean full Git clones, native builds, `-trimpath -mod=readonly`, CGO disabled on Linux and enabled on macOS. Inspect `go version -m` for the full revision and `vcs.modified=false`. | A source export loses Git identity. Worktree pointers can lose build stamps. Fail on missing provenance. |
| Archive generation | Adapt the [spike packager](../../../spikes/sf09e/package.py) with pinned Python, tar format, gzip level and zlib. Compare independent outputs on the same image. | The spike checks one executable. The new four-file distribution needs an independent member, mode and digest verifier. A release suite such as GoReleaser adds a separate tool and recipe review. |
| Disconnected rebuild | Extend [offline source generation](../../../tools/offline-source.sh) with normalized archive metadata. Verify modules before vendoring, check module inventory, licenses and notices. | Ordinary source alone needs a cache or registry. Vendor stays in generated output. |
| Manifest | Use the existing frozen Python environment and Draft 2020-12 validator for examples. Add explicit filename and inventory checks. | JSON Schema cannot verify actual files, evidence or authorization. The eventual verifier must have independent expected hashes. |
| Runtime | Reuse the Linux scratch controls in [qualification CI](../../../.github/workflows/sf09c.yml). Test [macOS controls](../sf-17/README.md) separately. | A peer sandbox or empty PATH cannot establish CLI isolation. A new VM, privileged observer or additional runner requires review. |
| Promotion | Carry forward read-only pinned actions for build and assessment. Simulate a separate protected publisher locally. | Automatic tag-triggered release would bypass the decision. Review publisher credentials, action runtime upgrades and retention before live use. |

After controlled dependency preparation set `GOWORK=off`, `GOTOOLCHAIN=local`,
`GOPROXY=off` and `GONOPROXY=none`. Use `-mod=vendor` for disconnected
source tests. Deny network independently. Preserve tool and image identities,
commands, module checks and reproducibility results in the recipe evidence.

PR jobs receive no publishing secrets. Candidate code never runs with write
authority. A future publisher must use trusted code and narrowly scoped,
short-lived credentials. Signing, notarization, formal supply-chain attestations
and SBOM generation each need a separate decision on tools, identities and
verification. Adjacent checksums alone provide no publisher authentication.
