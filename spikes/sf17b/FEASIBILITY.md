# SF-17B observer feasibility spike

**Proposed · no live trial authorized.** Related to [#41](https://github.com/Thingstead/thingstead-forge/issues/41).
Can an independent observer on stock Apple Silicon macOS identify attempted
operations even when confinement stops them before a packet or flow exists?
Decide this before investing in a [VM pool](VM.md). This spike cannot qualify
a platform, launch Forge or change [D24](../../docs/decisions/D24-macos-qualification.md).

## Specify

The [baseline](https://github.com/Thingstead/thingstead-forge/actions/runs/50665076140/job/156336285348)
showed allowed traffic and no confined deliveries. It lacked independent
network attempts, resolver coverage, readiness and loss accounting. Preserve
the [M05–M08 contract](../../docs/bootstrap/sf-17/cases.json). A control's
return code, its own log and an empty listener cannot establish coverage.

## Translate

First prepare a capability table on paper. For each source in [VM.md](VM.md)
record supported OS builds, required privileges, documented events, whether
each arrives before or after policy enforcement, process identity, start
barrier, loss signal and drain guarantee. Mark unknowns explicitly.

- Evaluate Endpoint Security for ancestry and file operations. Sequence
  counters cover only the subscribed stream.
- Evaluate flow metadata for attribution and loopback listeners for delivery.
  Neither can establish attempts that never reached the network stack.
- Require a separately reviewed, independent guest source for pre-denial
  operations and resolver entry and result, including cache hits. Reject
  self-instrumentation and weakening platform protections.

Stop if no candidate combination can meet the contract. Obtain separate
approval for the host, disposable guest, observer code, entitlements and any
privilege or probe changes before running anything. No general PR runner.

## Execute

Use one fresh, offline guest per trial under the [VM lifecycle](VM.md).
Pin revision, host and guest builds, image, probe, policy and observer hashes.
The host assigns a unique trial nonce and deadline. Arm each source with a
confirmed subscription and initial sequence before releasing either sibling.
Verify the live policy before the confined probe can act.

| Trial | Required independent evidence | Gate |
|---|---|---|
| Allowed sibling | One TCP connection and one UDP datagram received on guest loopback, both attributed to that instance | M06 |
| Confined sibling | Attribute socket creation, TCP connect and UDP send separately. Match each attempted operation with its outcome and zero deliveries | M05 |
| Local lookup | Observe resolver entry and result for a synthetic local name on cold and warm cache paths without external DNS | M05 |
| Files | Observe allowed fixture read and scratch round trip, denied private canary read and denied fixture write. Compare fixture hashes | M07 |
| Silent source | Disable one source per trial. Require blocked admission even if listeners remain quiet | M06 |
| Broken evidence | Separately delay policy or readiness, omit identity, drop or duplicate an event, replay a stale nonce, substitute a reused PID and omit the final watermark. Each must block admission | M08 |

Record an operation blocked upstream as unreached. It cannot satisfy the
downstream control. Request review for a new fixed probe if required.
Never relax the policy. Exercise corrupted transcripts offline first and
distinguish synthetic rejections from live controls.

## Assess

A separate reviewer reconstructs the timeline from host-held records.
For every event retain trial ID, source and sequence, monotonic interval,
process instance and parent instance, operation, result and policy identity.
Use an audit token with process generation or equivalent. Reject PID-only
joins. Account for descendants through reap and require a final watermark
and zero unexplained gaps per source. Include listener counts, control
outcomes, fixture digests and guest destruction receipt. Omit raw paths,
payloads, credentials and unrelated activity.

- **Feasible** requires complete coverage, every negative control rejected,
  zero escapes and verified teardown. Submit for independent B review.
- **Pending** covers missing authority, unknown coverage, unobserved calls,
  loss or incomplete evidence. Record the first missing capability.
- **Unsupported** requires evidence that the reviewed sources cannot meet a
  requirement on the pinned platform. Stop that approach.
- **Quarantine** on escape, unexpected mutation, surviving process or
  uncertain teardown. Isolate the host and invalidate the trial.

## Deliver

Return the capability table, trial records, limitations and reviewer decision
to [SF-17B](../../docs/bootstrap/sf-17/handoff.md). Even a feasible result
requires independent M05–M08 acceptance and a fresh same-revision A/B run
before C. Keep Linux inventory unchanged. To reverse, withdraw the proposal,
discard disposable media and revoke any separately approved trial access.

See the [hosted evidence and source assessment](ASSESSMENT.md) for the pending decision.
