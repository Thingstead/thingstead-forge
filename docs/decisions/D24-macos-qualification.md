# D24 · macOS ARM64 standalone runtime qualification

**Accepted for specification · 20 December 2026 · Thingstead Forge maintainers**

[Proposal on #41](https://github.com/Thingstead/thingstead-forge/issues/41#issuecomment-7891489170) · [Contract](../bootstrap/sf-17/README.md) · [D22](D22-native-preview.md) · [D23](D23-preview-integrity.md)

## Problem and options

The [main assessment](https://github.com/Thingstead/thingstead-forge/issues/9#issuecomment-7890943147)
verified archive identity and fallback. The peer sandbox covered different
processes. An empty PATH leaves absolute tool paths available. Neither
establishes offline behavior of the extracted CLI.

| Environment | Evidence quality | Cost and prerequisite |
|---|---|---|
| Hosted runner with PATH cleared | Cannot prove tool denial or detect all attempts | Cheap functional regression only |
| Hosted runner with verified pre-launch controls and external observer | Sufficient only when every positive and negative control works | Reuse existing runner if possible |
| Disposable clean ARM64 VM with external observer | Can separate installed tools from runtime and test the same controls | Requires separate provisioning and trust review |

Evaluate the second option first. Require a disposable non-elevated runtime,
inaccessible development tools, egress denial and separate observation from
before the first instruction through final cleanup. If a prerequisite cannot
be demonstrated, keep the row pending and propose the VM separately. Never
relax a gate to accommodate the host. Any observed violation fails the row.

## Boundaries and exit

Qualify only the exact native Apple Silicon standalone executable and tested
prerequisites. The 16 [supplemental cases](../bootstrap/sf-17/cases.json) and
[three handoffs](../bootstrap/sf-17/handoff.md) extend Q01–Q12. Preserve all
original observations. No change to workspace access, plugin approval or
Linux eligibility. No new runner, entitlements, credentials or signing.

Send the reviewed row to SF-08 before target freeze. Distribution acceptance
must follow any byte transformation. A late result waits for another preview
unless the candidate is explicitly reopened and reverified.

Reassess OS image, architecture, binary, observer, policy or permission
changes. Withdraw an invalid row and restore pending status. No migration
of existing installations. The default seven-day [feedback window](../../GOVERNANCE.md)
is open. The lead records independent evidence, outcome and any dissent
before adopting a public support claim.
