# SF-17 · macOS ARM64 standalone qualification

[Issue #41](https://github.com/Thingstead/thingstead-forge/issues/41) · [D24](../../decisions/D24-macos-qualification.md) · [16 cases](cases.json) · [STEAD handoffs](handoff.md) · [Tooling](../sf-08/tooling.md)

The [SF-09 assessment](https://github.com/Thingstead/thingstead-forge/issues/9#issuecomment-7890943147)
at `2fb64f321b788df67b85c08fa35c467b5663b264` established Q01–Q03 and
Q09 for this target. macOS remains pending. Repeat the full
[D22 gates](../sf-09e/README.md#acceptance-gates) against one selected
main revision. Scope is the extracted standalone CLI on native Apple Silicon.
No Intel, translated execution, third-party plugins or distribution approval.

## Runtime and controls

1. **M01–M04 · Q01–Q03 and prerequisites.** Build twice outside the runtime.
   Pin the exact OS build, CPU, runner image, dynamic libraries, policy,
   recipe, archive and executable. Verify before extraction and launch.
   Use a fresh disposable unprivileged identity with a private home and
   scratch, read-only synthetic repositories and a minimal environment.
   Allow system runtime libraries. Exclude developer tools, inherited handles,
   agent sockets, credentials and startup files. Probe absolute tool locations
   as well as PATH. Use synthetic sentinels and an unrelated descriptor.
2. **M05–M08 · control validity for Q08.** Establish enforcement and independent
   observation before launch through descendant teardown. Use a disposable
   local listener. Demonstrate reachability from an allowed control, then
   show a matched sibling under the CLI policy is denied and the observer
   records its attempt. Correlate timestamps, process ancestry and policy
   identity. Cover name resolution, outbound connections and datagrams.
   Prove permitted fixture reads and scratch writes alongside denied private
   reads and fixture writes. Separate control events from Forge events.
   Record observer health and event loss before and after each run.
3. **M09–M14 · Q04–Q09.** Replay the pinned help, discovery, explanation,
   recall and MCP expectations from D22. Preserve exit codes, output bytes,
   fixture digests and monitor counts. Use the fixed test gate for refusal
   and fallback. Prove zero Forge network attempts, no unauthorized access,
   no launch markers and no survivors. Reap the entire process group and
   check scratch removal from outside the runtime.
4. **M15–M16 · Q10–Q12.** Attach first launch, median of nine subsequent
   launches, peak memory, linked libraries, offline build and removal results.
   Reconcile all 40 prior dispositions by target and mode. An independent
   reviewer checks the main SHA, evidence hashes and applicable gates,
   records the decision and passes the immutable row to [SF-08B](../sf-08/handoff.md).

Missing capabilities, incomplete observation or unavailable controls keep
the row pending. A demonstrated violation fails the row even if blocked.
Stop, preserve sanitized evidence and quarantine any contaminated runtime
or survivor. A replacement VM requires separate authorization. Repeat all
affected checks after a change. Keep Linux independent. After the
[freeze](../sf-08/README.md#candidate-selection-and-freeze), defer inclusion
to a later candidate unless the current candidate is explicitly withdrawn.
