# SF-08D · Disposable end-to-end integration

**Proposed L1 specification** · [SF-08](https://github.com/Thingstead/thingstead-forge/issues/8) ·
[D25](../../../decisions/D25-approval-store.md) · [Feedback](https://github.com/Thingstead/thingstead-forge/issues/55)

Can a worker submit one immutable candidate, a human review it, and a
publisher recover after a crash without spending approval twice? The
[store](../README.md), [recovery trials](../recovery.md) and [synthetic
publisher](../publisher.md) give component evidence. X1–X5 require a single
trace through separate processes with durable state. Baseline 57a0b5b.

This plan enables no services. D25 remains proposed. Keep the existing
distinct-approver rule in force. After feedback the lead records the outcome,
dissent, independent checks and any solo review under [governance](../../../../GOVERNANCE.md).
Reconcile changes before relying on the results. Even a complete L1 pass
cannot adopt policy, freeze a candidate or authorize publication. X6 (real
App and private repository) and X7 (public rehearsal) require separate review.

## X1 · Aspire and headless topology

Follow [D12](../../../decisions/D12-aspire.md). A disposable, egress-denied
environment contains an optional C# AppHost under `dev/aspire/`. A headless
launcher consumes the same reviewed resource inventory, Go packages, arguments,
health probes and test vectors. Keep the standalone CLI and bootstrap checks
independent of .NET, containers and service credentials.

```text
outer supervisor  ->  AppHost OR headless launcher  ->  scoped resources
driver            ->  worker / human / verifier     ->  approval service
approval service  ->  database + immutable objects + independent audit sink
publisher         ->  approval service + fake broker -> fake signer
publisher         ->  fake release provider         <- read-only observer
assessor          ->  read-only evidence snapshots + provider request ledger
```

Arrows describe permitted calls. Only the supervisor may manage processes
and fault barriers. The launcher wires named endpoints and startup order.
Use [Go hosting](https://aspire.dev/integrations/frameworks/go/go-host/)
with AddGoApp for fixed, reviewed lab packages. Use WithReference only for
declared consumers and WaitFor with explicit [health checks](https://aspire.dev/fundamentals/health-checks/).
Start storage and sinks first, complete migrations once, then verify schema,
object readback, audit continuity and writer epoch. Start synthetic peers,
probe role and run identity, then admit the driver. A running process alone
is insufficient. Bound startup to 120 seconds and each trial to 300 seconds
of monotonic time. Use a separate logical policy clock. Timeouts fail the
trial. Keep retries and reconciliation in Go, outside Aspire restart logic.

Before implementation review exact SDK, Aspire, Go, database driver and image
pins, licenses, lockfiles, offline build inputs and rollback. Reuse the R
experiments as comparison data. They select no production adapter. Prepare
dependencies separately. Refuse downloads, unknown binaries and mutable tags.
Run only trusted lab code. Fixture input cannot select a command or endpoint.

The outer supervisor must verify isolation before launch. Deny external
routing and DNS, host mounts, inherited secrets, host runtime sockets in
children and elevated privileges. Use fresh run-scoped storage and isolated
internal endpoints with per-role access. Prove controls with a local denied
destination and canaries. Keep any dashboard authenticated and loopback-only
inside the lab. Export only allowlisted IDs, timing and status. No payloads,
credentials, private paths or external telemetry. On exit or interruption
stop children, invalidate capabilities, remove networks, volumes and transient
keys, then independently inventory leftovers within 60 seconds. Failed cleanup
fails the run. Preserve only sanitized evidence outside the disposable state.

## X2 · Persistent approval service

Use the [parent commands and transaction boundaries](../README.md) over
private, authenticated test RPC. Bind each request to run, caller, tenant,
repository, operation, expected revision and payload digest. Resolve identity
and time server-side. Reject mismatched scope or key reuse with different
bytes. Return the durable receipt for identical completed requests. Resolve
unknown commits by operation lookup before considering another attempt.

Only the service writes the database. Use single-host SQLite with exclusive
writer ownership and durable WAL on local disk, or PostgreSQL with serializable
transactions and tenant isolation. Stage and verify immutable versions before
linking the eight files, notes, freeze and observation. Atomically persist
the reservation, consumption, journal entry and audit outbox for a claim.
Require independent audit acknowledgement before dispatch. A missing tail
blocks recovery. Retain spent keys across policy changes and transfers.

## X3 · Synthetic publication and observation

Bind each broker grant to a current claim, epoch, repository, action and expiry.
Never give workers signing or writer access. Use only the [fake provider
contract](../publisher.md). Persist intent before each effect, then confirm
by exact readback. Order draft, five sorted uploads, tag and visibility.
Hold on uncertainty. Revocation stops new writes and preserves history.
After writer exit and capability invalidation, a separate reader downloads
from the fake provider without writer state. Compare bytes and metadata to
independent pins. Preserve warnings even when visibility succeeded.

## X4 · Replay across service boundaries

[Replay map](replay.json) pins the LF-normalized UTF-8 bytes of the [48 cases](../cases.json).
Inherit setup, action, result, claims, effects, proof and every alternative.
Use the parent identity defaults and logical times. Drive commands through
the process boundary. Fixture preload is allowed only before the trial and
must appear in the independent baseline. No direct in-memory shortcuts.

| Scope | Cases | Policy modes | Backends | Base cells |
|---|---:|---|---|---:|
| Personal | 3 | Individual | Both | 6 |
| Organization | 4 | Organization | Both | 8 |
| Local | 3 | Both | SQLite | 6 |
| Shared | 3 | Both | PostgreSQL | 6 |
| Both | 35 | Both | Both | 140 |

Freeze an explicit variation list before running. Require all 166 cells per
launcher before extra variations. Compare the same candidate across launchers.
Treat missing, skipped, duplicate or unexpected results as failures. Include
controls that remove a receipt, change a count and substitute a foreign run.
The assessor must reject each corrupted packet.

## X5 · Crash and failover qualification

Use acknowledged barriers before commit, after commit before reply, before
send and after remote effect before confirmation. Terminate only the named
disposable process abruptly. Prove exit and new process identity. Retain
database, objects, independent audit and remote ledger across restart.
Restore with dispatch disabled. Compare spent keys, open intents, object
versions and watermarks before resuming. Exercise actual isolated PostgreSQL
primary and standby processes. Record replication positions, promotion and
old-writer denial. A client reconnect or simulated checkpoint cannot prove
failover. Without fencing or complete history retain the hold.

## Acceptance evidence

[New cases](cases.csv) specify eight trials each for X1, X2, X3 and X5.
Run each on the listed backends under both launchers. X1 is policy-neutral.
Run X2, X3 and X5 in both modes. Split each alternative into a fresh trial.
This adds 102 base cells per launcher for a total of 536 across both paths
before variations. Expected labels describe the checkpoint, including intentional denials.
A required hold passes only with evidence of suppressed effects.

Extend the [conformance receipt](../README.md#conformance-receipt) with
candidate SHA, input and tool digests, launcher, run, fault barrier, epoch,
audit and remote ledger references and cleanup verdict. Use mode `none` for
X1. Capture pre/post counts independently, including prior effects. Compare
ordered proofs and exact outcomes, normalizing only opaque IDs and run times.
A second assessor checks coverage and raw sanitized evidence independently
of the driver. Record omissions and failures even after successful retries.

Run `uv run --frozen python tools/check.py` for catalog consistency only.
Follow the [five STEAD handoffs](handoff.md) for implementation and assessment.

Run the [X1 disposable launcher lab](../../../../dev/aspire/README.md) for the first integration gate.

Continue with the [X2 persistent service](../../../../dev/aspire/X2.md) and
[X3 synthetic publication lab](../../../../dev/aspire/X3.md).

Replay the [48 parent fixtures across both launchers](../../../../dev/aspire/X4.md) for X4.

Run the [X5 crash recovery and promotion lab](../../../../dev/aspire/X5.md) for the final disposable gate.

Continue to the [proposed X6 private rehearsal](../x6/README.md) only after separate review.
