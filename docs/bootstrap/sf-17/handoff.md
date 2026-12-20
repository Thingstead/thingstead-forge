# SF-17 · macOS handoffs

[Contract](README.md) · [D24](../../decisions/D24-macos-qualification.md) · [#41](https://github.com/Thingstead/thingstead-forge/issues/41)

Follow [AGENTS](../../../AGENTS.md) and the [STEAD Method](../../METHOD.md).
Require explicit implementation authorization and the preceding reviewed
checkpoint. Pin the merged base, use an isolated branch per increment and
write failing tests first. Preserve the frozen contracts. Stop for review on
new privileges, runners, dependencies or contract changes. An independent
verifier repeats assigned [cases](cases.json) on the exact candidate SHA,
runs the frozen documentation checks and backlog preview, and repeats Go
tests for affected builds. Record commands, hashes, controls, cleanup and
unverified cases in the PR. On failure withdraw the candidate and retain
sanitized evidence. Optional retrospectives may propose changes.

## SF-17A · Clean runtime

- **Specify** — Start from D22 on native ARM64 in parallel with SF-08A. Own M01–M04.
- **Translate** — Separate build and runtime identities. Inventory allowed libraries, mounts, handles and synthetic sentinels.
- **Execute** — Reproduce and verify both builds, then probe the disposable runtime with fixed controls before admitting Forge.
- **Assess** — Confirm absolute tool and private resource denial, clean launch inputs and teardown. Stop if prerequisites are missing.
- **Deliver** — Pass exact pins and the reviewed runtime policy to B or document the missing capability and VM proposal.

## SF-17B · Independent observation

- **Specify** — Consume A’s runtime contract. Own M05–M08. Keep observers outside the tested process.
- **Translate** — Correlate matched siblings, policy activation, listener events and filesystem controls over the entire process lifetime.
- **Execute** — Demonstrate allowed and denied probes, delayed activation and missing-event detection using disposable resources.
- **Assess** — Require positive evidence for each control and rejection of silent monitors. Confirm listener and process cleanup.
- **Deliver** — Supply control transcripts and capability limits to C. Withhold qualification when coverage is incomplete.

## SF-17C · Review the native row

- **Specify** — Require A and B on the same revision and policy. Own M09–M16.
- **Translate** — Map each session to Q04–Q09, measurements to Q10 and the frozen matrix and eligibility decision to Q11–Q12.
- **Execute** — Replay all commands and refusal controls, capture measurements and reconcile all 40 case dispositions.
- **Assess** — Independently verify Q01–Q12 on main, including negative eligibility tests and cleanup. Quarantine survivors.
- **Deliver** — Record the reviewed result on #41. Offer only a qualified row to [SF-08B](../sf-08/handoff.md) before freeze. Defer late evidence.
