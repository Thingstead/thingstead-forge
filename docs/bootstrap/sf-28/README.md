# SF-28 · Approval-bound workspace transactions and recovery

[Issue #81](https://github.com/Thingstead/thingstead-forge/issues/81) ·
[D34](../../decisions/D34-transactions.md) · [Fixtures](cases.json) ·
[Handoffs](handoff.md) · [Shared rehearsal](../m15-shared/lifecycle.md)

## Authority and storage

Honor [SF-20 ownership](../sf-20/ownership.md). Only the trusted coordinator
may write. An approval binds actor, workspace and repository identities,
ordered scope, action, plan digest, current grants, snapshot digests,
resource and policy pins, exact before and after bytes including absence,
destination identities, baseline revision and one-use nonce. Never accept
approval from a renderer payload, history, a copied file or JSON preview.

Store local bindings, consumed approvals, accepted snapshots, journal,
protected preimages and receipts outside W and all roots under an
access-controlled local authority. Portable documents contain no grants.
Minimize retained bytes to owned inputs needed for rollback. Stop when
storage protection, capacity, retention or durability cannot be verified.
Expire rollback eligibility when its preimages expire. Never prune pending
recovery data. Do not log private paths, credential material or raw bytes.

Compare a local durable journal and a transactional metadata database
during implementation. Neither alone makes filesystem effects atomic.
Require fault evidence per supported filesystem, OS, permissions and store.
No backend or runtime dependency is adopted here.

## Commit sequence

1. Admit only a reviewed, actionable candidate. Acquire the exclusive
   writer for the verified workspace identity. Check unfinished intent
   before new work. Recompute inputs and destination ownership from safe
   handles. Reject stale plans with 6 and unsafe boundaries with 3.
2. Validate the entire ordered target set before mutation. Only catalog,
   engineering profile and workspace paths from SF-20 qualify. Require
   absence for creates and unchanged owned preimages for updates. Reject
   redirections, hard links, special files, case aliases and unknown formats.
   Preserve unrelated files and checkout-local seeds. Consume authorization
   durably once before staging. Failed attempts require fresh approval.
3. Privately stage exact bytes on a compatible volume. Capture preimages,
   absent parents, identities and permissions. Flush staged data and durable
   intent with ordered targets, old and new digests, predecessor revision
   and operation ID before any visible change including directory creation.
   Cancellation before intent discards private staging and cannot reuse approval.
4. Publish in sorted path order. Guard identity, ancestry and expected
   contents at every operation. Require exclusive creation or conditional
   replacement safe against concurrent edits. A check followed by an
   unguarded rename is insufficient. Preserve safe permissions, flush
   affected directories and record progress. If guarantees are unavailable,
   refuse writing. External readers may see intermediate files.
5. Reload all outputs, validate schemas, references, exact digests and
   current authority. Persist verified marker before advancing the protected
   baseline and receipt together exactly once. Include accepted evidence,
   version and digest pins, choices, owned bytes and local identities.
   Retire intent only after durable completion. An unchanged repeat does
   no writes. A separately approved evidence-only revision uses the same
   guards and protected transaction with zero destination writes.

## Recovery and inverse

Under exclusive authority, compare the full journal against all actual
paths before touching any. Verify both identities and bytes. Journal
progress can lag publication. Never assume a missing progress flag proves
absence. Interruption after intent enters recovery even on cancellation.

| Observed durable phase | Required action |
| --- | --- |
| Intent, no verified marker | Restore matching effects in reverse order. Skip already restored paths. |
| Verified, all outputs match | Recheck authority and finish the baseline exactly once. |
| Receipt committed | Verify recorded revision and retire matching intent without replay. |
| Missing evidence, divergent edits, unsafe ownership or inconsistent records | Preserve all evidence, block writes and report recovery_required (7). |

Restore only recorded preimages or remove unchanged owned creations.
Remove a created directory only when verified empty and still owned.
Flush restoration progress and verify the old state before clearing intent.
Repeat recovery safely after further interruption. Require fresh review for
any retry. Never recursively remove a workspace or restore historical grants.

User-requested rollback is distinct from crash recovery. Present a separate
local inverse with exact prior bytes, deletions and affected revision.
Revalidate every affected target and current policy before any mutation.
Apply the same journal protocol with fresh one-use approval. Record a new
revision. SF-20 initial adoption never emits deletes. No new public rollback
command or external inverse-plan format is introduced.

## SF-28A · Writer admission rehearsal

Cases 01–10 exercise the private Go model in `internal/transaction`.
The harness supplies authenticated synthetic decisions and validated
planner snapshots. Neither a JSON preview nor a terminal answer is a
writer credential. The public CLI stays unchanged.

All coordinators for the same physical workspace share one protected
authority. It copies the reviewed request and uses an opaque in-memory
nonce. Reservation retires the nonce even on contention or failure.
While holding the writer, check for unfinished recovery, validate the
ordered target list, then reobserve current authority and destination
facts through safe handles. The adapter must reject unsafe ancestry
before traversing it and verify physical layout and ownership. A parent
identity includes the verified ancestry and any absent path components.
The final comparison runs inside the adapter's conditional guard.
The adapter must call it once, synchronously. Duplicate calls invalidate
the guarded result. The callback expires before the writer releases,
including on refusal or panic. A retained call returns unsafe even
during a later writer's attempt.

| Rehearsal result | Meaning |
| --- | --- |
| Admitted | One guarded entry. No publication, success receipt or reusable lease. |
| Unsafe (3) | Invalid target, unsafe ownership or containment, or unavailable protection. |
| Stale (6) | Replayed, contended or changed authority. Obtain fresh review. |
| Recovery required (7) | Pending intent blocks a new attempt. Preserve evidence. |

For example, replacing the app root with an identical checkout at the
same path changes its local identity and invalidates the approval.
Removing a lock marker changes the evidence even if pnpm remains selected.
An unavailable conditional guard leaves safe previews usable.

Run `go test -race -count=1 ./internal/transaction`. The doubles simulate
protected storage, exclusive admission and guarded directory operations.
They establish no native filesystem guarantees. A journal would need
ordered flushes and replay checks. A transactional database could group
nonce and revision metadata but would still need guarded filesystem
operations and coordinated recovery. No backend is selected. Staging,
durable consumption, publication, recovery and inverse review remain
separate increments.

## SF-28B · Protected staging rehearsal

Cases 11–20 use the same writer with a private test store. A store must
verify exclusive access, isolation from the workspace and all roots,
compatible staging volume, capacity, retention and flush support before
accepting confirmation. Each operation must enforce those guarantees
throughout its own access. A missing store supports admission rehearsal
only and cannot produce a staged result.

The handle adapter checks names, ownership and file types before reading
content. It supplies ordered metadata at inspection and again inside the
conditional guard. For example, an owned profile update retains the exact
old bytes, mode and identities. A creation retains an absence marker and
the number of missing parent components under the verified ancestry.
A newly linked profile stops the operation before another content read.

After the final comparison the writer retires the approval in the private
store, stages both images and flushes them before sealing intent. Intent
binds the operation ID, predecessor, roots, ordered metadata and digests.
A confirmed failure discards only that operation's private staging.
Uncertain intent durability preserves evidence and requires recovery (7).
A staged result leaves the baseline and destination unchanged. Pending
intent blocks another attempt. Publication requires fresh path guards.

Run `go test -race -count=1 ./internal/transaction`. These in-memory
faults model the ordering required of a future store. They do not qualify
a filesystem, database, journal implementation or live approval source.

All targets must agree on whether `.tforge` exists at each observation.
For example, the profile can have one missing parent when only
`profiles` is absent. If `.tforge` is also absent, the profile must
report two missing parents and the catalog and workspace must each
report one. Conflicting evidence is unsafe (3). A coherent change
between observations makes the approval stale (6).

The test store enforces protection at each access. If it loses access
before consumption, it refuses without staging. If it cannot safely
discard an incomplete operation, it quarantines the operation ID locally
and returns recovery required (7). Quarantine blocks new staging even
after access returns. It does not create sealed intent. Loss of confirmation
after sealing preserves the journal and its private images for recovery.

## SF-28C · Publication rehearsal

Cases 21–30 extend the private writer through completion. Only a fresh
approval can start this path. An existing intent blocks the attempt.
The coordinator checks the entire ordered change set against the
protected predecessor and current destinations before the first write.
For example, an externally created workspace file blocks the catalog
creation too. After sealing intent, even a refusal with zero writes
keeps the evidence for recovery (7).

Each synthetic replacement checks authority, parent identity and the
exact preimage or absence at the operation. The adapter flushes the
changed file and affected directories before recording progress. Reload
covers catalog, engineering profile and workspace, including unchanged
managed documents. The double compares exact schema-checked shared
fixtures and their approved profile variant. It models the schema and
reference checks required of a live adapter.

A verified marker precedes the single baseline and receipt transition.
Only durable completion permits retirement. If persistence fails after
verification, preserve the marker and block new work. A repeat validates
the current receipt, authority, identities and bytes without consuming
another approval or writing anything. Replaying the old nonce still fails.

Run `go test -race -count=1 ./internal/transaction`. These tests use
in-memory files, synthetic identities and deterministic interruptions.
No CLI, native storage, restart recovery or rollback is enabled.

The writer, sealed journal, verified marker and committed receipt retain
independent snapshots. Each conditional replacement checks the approved
image against private staging and the journal before changing any bytes.
For example, changing the staged profile after the catalog write stops
publication before the profile write and preserves the catalog progress.

A repeat compares all live documents, their identities and permissions,
current authority and the accepted receipt together after reload. An edit
to an earlier document during a later read prevents an unchanged result.
Before advancing the baseline, the marker must match the complete proposed
receipt. Before retiring intent, the committed receipt, marker, progress
and sealed evidence must still agree. A mismatch at either boundary
preserves intent for recovery. An already committed revision stays in
place and cannot be advanced again by retrying.

## SF-28D · Crash recovery rehearsal

Cases 31–40 reopen the synthetic store under a fresh coordinator and run
recovery twice. The exclusive writer compares the protected predecessor,
intent, staged identities, preimages and progress with the full live set
before making any change. It rechecks the evidence and current authority
at each guarded effect. Historical approval cannot authorize a retry.

For example, the first creation can be visible before its progress record
is flushed. Recovery recognizes it by its reserved identity and exact
contents. With no verified marker it restores matching changes in reverse
order, skips already restored paths, flushes progress and checks the old
state before retiring intent. A directory created by this operation may
be removed only if still owned and empty. A later edit, even to an earlier
target, blocks restoration and leaves the journal pending (7).

A matching verified marker permits completion of the baseline and receipt
once. If the receipt was already committed, only matching cleanup remains.
A successful second pass with no pending evidence performs no writes.
Inconsistent evidence stays blocked for investigation.

Run `go test -race -count=1 ./internal/transaction`. The harness models
protected records, file identities and flush boundaries in memory. It
does not qualify native crash durability, introduce a storage backend or
enable user-requested rollback.

The rehearsal checks original directories, reserved file identities and
phase flags against a separate protected copy at each guarded effect.
Publication and reverse recovery can leave only an ordered prefix of
changed outputs. The baseline can advance once from the sealed predecessor.
An interrupted restore flush must finish before cleanup, even when the
old bytes are already visible. A fresh approval after recovery starts
its own progress count while lifetime write and flush totals accumulate.

## SF-28E · Inverse review rehearsal

A separate local preview starts from an accepted publication, its protected
preimages and a fresh policy evaluation. It identifies the affected revision
and shows the exact bytes to restore or the owned creations to remove.
For example, reversing the reviewed npm profile update restores the original
pnpm document including its final newline. Reversing initial creation removes
the three matching files individually and leaves directories, seeds and
unrelated entries alone. Neither action is valid in a forward adoption plan.

Declining the preview produces no approval. The synthetic coordinator
consumes a fresh confirmation once and compares the complete current set
before mutation. A later edit, substituted identity, missing preimage or
revoked grant prevents publication. Each effect rechecks the protected
reservation, live state and current authority. The inverse has a separate
intent and operation ID. A restart before verification restores the
pre-inverse state. A verified restart finishes the new revision once.
Ambiguity preserves intent and blocks new work.

The accepted receipt carries the operation, reviewed input pins, roots
and exact outputs. A removed target is absent. A restored update has a new
file identity. A matching repeat writes nothing. Run
`go test -race -count=1 -run TestInverse ./internal/transaction` for cases
41–48 and interruption controls. The private adapter uses synthetic handles
and simulated flushes. Native storage, a rollback command and a portable
inverse format remain outside this rehearsal.

The rehearsal checks the allocation count against consumed approvals and
reserves an unused staging slot. Failed staging can discard only its own
matching images. At each effect, handle metadata must agree with the
observed files. A separate protected copy corroborates the operation,
visible changes, recorded progress, pending flush and verification phase
across restarts. Recovery also compares the journal and progress with its
initial snapshot before restoring or clearing intent.

The approval identifies the predecessor. After a verified inverse, the
accepted revision identifies the new operation and its baseline digest
covers the resulting outputs. A fresh observation of those same inputs
and outputs requires no publication. The old revision or digest is stale.
