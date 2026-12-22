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
