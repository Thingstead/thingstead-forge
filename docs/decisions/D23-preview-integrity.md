# D23 · Preview packaging and release integrity

**Accepted for specification · 20 December 2026 · Thingstead Forge maintainers**

[Proposal on #8](https://github.com/Thingstead/thingstead-forge/issues/8#issuecomment-7891488328) · [Contract](../bootstrap/sf-08/README.md) · [Tooling](../bootstrap/sf-08/tooling.md)

## Problem and options

A disconnected user must verify the same bytes a maintainer reviewed. A
contributor must be able to rebuild without a registry. [D19](D19-hybrid-dependencies.md)
settles source delivery and [D22](D22-native-preview.md) settles runtime
eligibility. Neither authorizes publishing a particular set of files.

| Path | Identity across approval | Offline use and cost |
|---|---|---|
| Rebuild from a tag during publication | Source alone cannot identify the reviewed archive | Simple pipeline, second build and validation required |
| Publish binaries with ordinary source only | Binary pins can match | Leaves contributors dependent on registry access |
| Promote one immutable inventory including offline source | Reviewer and publisher compare every digest | Extra archive, retention and independent verification |

Choose the third path. Separate read-only build, independent verification
and a protected publisher. Validate reproducibility using independent test
generations, then select one byte set for promotion. Never rebuild in the
publisher. Keep the trusted release policy outside candidate control.

## Scope and consequences

The first alpha accepts only independently qualified standalone targets.
Linux x64 is the starting candidate. [D24](D24-macos-qualification.md)
defines an optional macOS input. Freeze the verified target set before
SF-08C. A missing optional row cannot delay a verified target. An empty set
blocks release. Windows, third-party plugins and automatic updates are out.

Adopt the experimental v1alpha1 manifest, separate checksums and a detached
maintainer decision. Treat signing as a byte-changing operation before final
verification. Never copy unsigned approval to signed bytes. Re-download and
retest the published set. A failed observation requires a public warning and
a new version for changed bytes. Retain failed evidence.

## Validation and review

Require [48 cases](../bootstrap/sf-08/cases.json) and [four handoffs](../bootstrap/sf-08/handoff.md).
Reopen on format, trust, target, toolchain, signing or publication changes.
Withdraw a candidate by invalidating its acceptance record. Supersede the
format explicitly for incompatible changes. There is no existing manifest
to migrate. The CLI and SDK are unchanged.

The [governance](../../GOVERNANCE.md) feedback window remains open for seven
days by default. The lead records the outcome, independent checks and any
dissent before public adoption. No release rights are granted here.
