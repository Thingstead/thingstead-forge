# SF-09E · Standalone qualification and architecture disposition

[Issue #9](https://github.com/Thingstead/thingstead-forge/issues/9) · [D22](../../decisions/D22-native-preview.md) · [STEAD handoff](handoff.md) · [SF-08](https://github.com/Thingstead/thingstead-forge/issues/8)

**Specification approved for implementation. No preview target is qualified yet.**

A maintainer must be able to answer which archive a user can unpack on an
offline machine, which commands work and which capabilities remain disabled.
Produce a reviewed support matrix and an explicit list of eligible standalone
targets. Keep the [40 original cases](../sf-09/cases.json) and [12 frames](../sf-09/transcript.jsonl)
unchanged. The gates below assess the evidence for those cases and add preview
requirements. They do not increase the original fixture count.

## Starting evidence

The [second run of #38](https://github.com/Thingstead/thingstead-forge/actions/runs/50646882794/attempts/2)
tested PR head `c3afeaa`. Its tree matches merge `fbd57f7`. The two revisions
are distinct. Both runs produced the same CLI hashes per target but different
archive hashes. Record both identities in future runs.

| Target | Observed | Missing before standalone qualification |
|---|---|---|
| Linux x64 · tar.gz | Clean discovery and explanation, monitored network controls, extracted CLI digest parity | Exercise the complete surface from the verified archive in the clean runtime |
| macOS ARM64 · tar.gz | Native CLI, both catalogs, confined peer parity, supervision and isolation probes | Clean standalone runtime with independent network observation for the CLI |
| Windows x64 · zip | No native run. [Workspace reads are disabled](../../../internal/workspace/flags_other.go) | Native build, extraction, refusal and fallback evidence. Supporting reads requires separate containment review |

Each target also needs the reproducibility and revision checks below. Keep
catalog, language, supervisor and backend results in separate rows. A Python
denial probe cannot certify the Go runtime. A fixed responder cannot certify
third-party execution.

## Test setup

Use the [original setup](../sf-09/README.md#frozen-setup) and Go 1.26.12.
Separate dependency preparation, native build and clean execution. Build from
a clean pinned checkout with locked dependencies. Record the build environment,
including CGO and link flags. Use the native architecture and inspect the
executable header and linked libraries. Cross-builds are informational only.

A trusted observer outside the runtime may provide input and capture output.
Inside, use a disposable unprivileged account, empty home, paths with spaces,
no installed Forge, Go, Python, Node, mise, plugins, credentials, provider or
hosted service. Allow only documented OS prerequisites. Clearing PATH alone is
insufficient. Use synthetic fixtures and no external endpoints. Observe network
attempts independently and deny egress before the CLI starts. Prove the monitor
using a separate controlled attempt inside the same boundary. Missing controls
leave the row pending. Never weaken the outer boundary to finish a test.

## Acceptance gates

Run Q01–Q10 per candidate target. Q11–Q12 govern the complete report.
For a blocked target record the first blocker and every unobserved gate.
Continue independent checks where safe.

| ID | Exercise | Required observation |
|---|---|---|
| Q01 | Select a revision and build natively | Checkout HEAD equals the intended full SHA. Record tree ID, runner image, OS, CPU, tools, flags, archive format and prerequisites. Reject a stale checkout. |
| Q02 | Package twice in independent clean directories under the same pinned recipe | Both executable and archive SHA-256 values agree. Sort members and normalize timestamps, ownership, modes, paths and compressor metadata. Record any mismatch as a failure. |
| Q03 | Verify the expected archive digest before extraction, then inspect the extracted CLI | Reject a deliberately changed archive before extraction and a changed executable before launch. Use only expected regular members with safe relative paths. The successful run uses the extracted binary with the build digest. |
| Q04 | Run help and the documented subcommand help forms in the clean runtime | Exit 0, correct usage, empty stderr, no dependency installation or loader error. |
| Q05 | Repeat discovery and explanation twice with the A fixture | Both repository identities and complete discovery, exact [SF-04 JSON](../sf-04/matched.json), byte-identical repeats, exit 0 and empty stderr. |
| Q06 | Run [SF-07 recall](../sf-07/README.md) for D-001 without bindings and again with matching bindings | Match [unbound](../sf-07/unbound.json) and [confirmed](../sf-07/confirmed.json) respectively. No restored authority or inferred publication. |
| Q07 | Run the [SF-06 stdio session](../sf-06/README.md) with the same bindings | Initialize, list and call the read-only tool, compare its observation to Q05, close stdin and verify clean exit, no stray frames or surviving process. |
| Q08 | Observe Q04–Q07 under the clean boundary | Positive control detected, zero monitored attempts by Forge, unchanged fixture trees and no startup marker. A blocked attempt by Forge still fails the row. |
| Q09 | Repeat E01, E07 and E08 using the test gate and the extracted CLI | Reject replacement and identify each missing guarantee before launch. Count zero launches. On supported hosts discovery and explanation retain Q05 bytes. No new plugin command. |
| Q10 | Correlate A01–A08 with this target and retain native measurements | Record first launch, median of the next nine, peak memory, libraries, offline build and peer-removal evidence. Keep build tools outside the clean runtime. |
| Q11 | Replay the frozen matrix and reconcile each architecture decision | Map every A–E ID to a mode, target, actual result and evidence. Compare both drivers and notices, supervisor, peer parity and isolation against D22. Preserve simulations, refusals and absent rows explicitly. |
| Q12 | Independently assess the final revision and test the handoff filter | Reject stale SHA, wrong digest, missing controls, simulated-only evidence and every nonqualified row. An empty eligible list must block handoff. |

For Q04 use `--help` alone and after `discover`, `explain`, `recall` and
`mcp serve`. For Q05 bind discovery to `demo/git-shelf` and
`demo/homebrew-tap`. For explanation, bound recall and MCP use `git-shelf`,
`homebrew-tap` and source `Thingstead/git-shelf`. Stage the complete
[knowledge fixture](../sf-07/knowledge/decisions/D-001/decision.yaml) with its
[rationale](../sf-07/knowledge/decisions/D-001/rationale.md) under the same
relative layout. Use JSON for the CLI observations. Compare complete decoded
values, preserving evidence and authority fields. Hash trees before and after
each query. Repeat with the hook planted. For Q09 the existing gate injects
missing controls. Distinguish this from an observed real backend failure.

## Platform execution

- **Linux.** Extend the [scratch experiment](../../../spikes/sf09d/linux/README.md).
  Stage the verified extraction. Retain the non-root, read-only, network-disabled
  boundary and the socket and connect controls. Drive MCP from the outside.
- **macOS.** Demonstrate a clean native runtime with a separate observer and
  controlled network denial. The existing peer sandbox does not confine Forge.
  If a hosted image cannot establish a prerequisite, record what is missing.
- **Windows.** Inspect the native ZIP and executable, exercise help and test each
  filesystem command with valid synthetic inputs. Confirm refusal without data
  disclosure, writes, startup hooks or unsafe fallback. Compare E08 to the
  baseline refusal and record Q05–Q07 as blocked for support. Never count
  expected refusal as working discovery. Exercise portable admission and
  independent catalog probes where available. Leave unavailable probes pending.
  Stop before changing shipping filesystem semantics.

## Evidence and exit

For future CI, preserve read-only permissions, pinned actions, unpersisted
credentials and disposable runners. Select the PR head for candidate checks and
the event commit for main after merge. Verify HEAD in both paths. Never substitute
a moving branch tip or PR rerun for merge evidence. Include changes to the CLI,
modules, spike harness, workflows and qualification inputs in trigger coverage.
Review the pinned setup-uv runtime warning separately before changing its pin.

Record full revision and tree, run attempt and job links, target and mode, gate
and fixture IDs, expected and actual outcomes, durations, controls, cleanup,
artifact hashes and sanitized diagnostics. Exclude credentials and host paths.
Keep failures and missing results visible even if the workflow itself succeeds.

| Status | Rule |
|---|---|
| Qualified | All applicable native requirements for this mode passed with complete evidence and review. Standalone requires Q01–Q10, plus Q11–Q12 for the report. |
| Unsupported | A documented missing prerequisite and independently verified safe refusal. |
| Failed | A required assertion or guarantee broke. Quarantine the affected mode. |
| Pending | Evidence, a control or review is missing. A skip never counts as success. |

Publish the reviewed matrix and rationale on #9. Hand only reviewed standalone
rows to #8 with prerequisites, recipe, checksums, exclusions and rerun triggers.
The maintainer decides closure. SF-08 builds ordinary and offline source
archives and native downloads from its exact release revision, verifies notices
and empty-cache offline tests, obtains approval for those bytes and repeats
checks on published downloads under the [packaging procedure](../ENGINEERING.md#offline-source-bundle).
This experiment publishes no artifacts.
