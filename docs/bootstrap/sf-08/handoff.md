# SF-08 · Release handoffs

[Contract](README.md) · [D23](../../decisions/D23-preview-integrity.md) · [#8](https://github.com/Thingstead/thingstead-forge/issues/8)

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

## SF-08A · Candidate assembly

- **Specify** — Select a clean revision, unused alpha and reviewed D22 rows. Own R01–R08, P01–P08 and S01–S04.
- **Translate** — Map selected targets, source trees, licenses and recipe to the manifest and checksum list.
- **Execute** — Build twice in separate clones, stage private archives and generate the provisional inventory without publishing.
- **Assess** — Compare bytes, mutate paths, metadata, evidence and module inputs. Reject stale or ambiguous rows and unsafe archives.
- **Deliver** — Pass the candidate, recipe, independent pins and reproduction log to B. Discard mismatched outputs.

## SF-08B · Independent offline acceptance

- **Specify** — Consume A and any reviewed SF-17C row before freeze. Own S05–S08 and V01–V08.
- **Translate** — Separate toolchain-free native runs from empty-cache contributor rebuilds. Plan the four M1 demonstrations.
- **Execute** — Verify before extraction, replay demos under monitored denial and test final transformed bytes on each target.
- **Assess** — Compare outputs and controls independently. Rebuild the inventory and repeat checks for any added target. Block an empty set.
- **Deliver** — Freeze the exact accepted files and evidence for C. Record excluded targets and reasons.

## SF-08C · Approval rehearsal

- **Specify** — Consume B’s frozen set. Own G01–G08 with no live release access.
- **Translate** — Define the protected policy, detached decision tuple, reservation and single-use transition.
- **Execute** — Use a local recording publisher with synthetic credentials. Exercise approval, revocation, race and replay paths.
- **Assess** — Require zero writes for untrusted or altered inputs and one exact promotion for a valid rehearsal. Prove no rebuild.
- **Deliver** — Supply the reviewed workflow design, rehearsal log and explicit stop before live authorization.

## SF-08D · Publish and observe

- **Specify** — Require C and separate maintainer authorization for the exact tuple before live work. Own O01–O08.
- **Translate** — Define draft reconciliation, download verification, public warning and corrected-version procedures.
- **Execute** — Simulate failures first. Only the protected publisher may stage, compare and promote approved bytes.
- **Assess** — Independently download all assets and repeat B. Reconcile uncertain responses before retry. Never overwrite released bytes.
- **Deliver** — Record release and observation separately on #8. Warn on failure, preserve evidence and require fresh approval for corrections.
