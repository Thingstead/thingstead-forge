# D25 · Protected approval store and release policies

**Proposed · 20 December 2026 · Thingstead Forge maintainers**

[Proposal and feedback](https://github.com/Thingstead/thingstead-forge/issues/55) ·
[Governance](../../GOVERNANCE.md) · [D23](D23-preview-integrity.md) ·
[Store requirements](../../tools/sf08/STORE.md)

This proposal has its own seven-day feedback window. The lead records the
outcome, independent checks and dissent before adoption. It changes no
runtime behavior, release permissions or public configuration. Keep the
[existing distinct-approver checks](../../tools/sf08/REHEARSAL.md) intact.
A decision on D23 does not approve D25 or a particular release.

## Problem and alternatives

A solo developer needs a human checkpoint after an agent prepares a change.
An organization also needs independent human review. The same person's
second token, agent, bot account or session cannot create a second human.
The in-memory recorder cannot preserve spent decisions through restart.

| Option | Solo use | Human separation | Recovery |
|---|---|---|---|
| Require two humans everywhere | Blocks a single owner | Strong when identities are verified | Still needs durable state |
| Accept a different login or agent | Easy | Delegation can hide a shared principal | Still needs durable state |
| One store contract with explicit policies | Owner accepts a verified worker submission | Organizations compare accountable humans | Same journal and recovery tests for both |

Propose the third option. It adds identity mapping and operational cost.
A single owner controlling a host can ultimately alter it. Individual mode
offers an intentional checkpoint and an audit history. It cannot resist a
malicious administrator or supply an independent second human.

## Resolve the policy before accepting work

Select the policy from a protected installation and repository binding,
outside candidate control. Bind stable issuer and subject IDs, repository
ID, scope, trusted policy revision and publisher revision. Reject unknown,
ambiguous or missing bindings. Organization ownership or an organization
minimum prevents individual mode. A missing reviewer never lowers the
requirement. A checkout, plugin, chat message or workflow input cannot pick
a weaker mode. A hosted deployment can serve either policy with separate
tenant boundaries. Local execution alone does not select individual mode.

| Question | Individual | Organization |
|---|---|---|
| Enrollment | Explicitly enrolled personal repository and named owner | Organization-controlled repository and protected maintainer roster |
| Request | A separately authenticated preparation worker submits the exact verified candidate for its owner | An authorized human requests directly or delegates to an authenticated worker with a verified human sponsor |
| Approval | The enrolled owner reviews the completed evidence and authenticates separately. The owner may have initiated the work. | A different authorized human approves. Resolve the full delegation chain and reject shared, missing or ambiguous human identity. |
| Execution | Separate restricted publisher after approval | Separate restricted publisher after approval |
| Unavailable reviewer | Hold | Hold, including a one-maintainer organization |

In both modes require distinct submitting and approving principals, an
independent verifier and explicit human approval of the exact result.
Reject a human's direct self-submission and approval, agent approvals,
approval by the verifier or publisher, and a grant prepared before evidence
exists. Preserve the initiating human even when a worker submits. Verify
current membership, delegated scope, revocation and expiry on use.

**Individual example.** Ari starts a build. The enrolled worker submits a
candidate after the verifier checks it. Ari sees the repository, tag, commit,
targets, notes, digests and check results and confirms that specific tuple.
The worker cannot click through its own request.

**Organization example.** Ari asks a worker to prepare the same release.
The sponsor remains Ari. Ari cannot approve through another account.
Bo can approve after independent review if Bo is a current authorized
maintainer. Without Bo or another eligible reviewer the request waits.
Thingstead would use this mode. Repository visibility makes no difference.

## Store contract

Use the [four records](../../tools/sf08/STORE.md#what-survives-a-crash)
with an immutable evidence store. Scope every lookup and authorization
to the installation, tenant, repository and operation. Never authorize
from a digest alone. A protected service authenticates each caller and
fetches policy, evidence and trusted time itself.

1. **Submit.** Verify the exact accepted B report and freeze, all eight
   file pins, release notes and independent evidence. Persist the immutable
   tuple, submitting principal, human initiator, verified delegation and
   policy binding. Return an opaque request ID. No release credential.
2. **Decide.** Present the immutable tuple and evidence to the named
   reviewer. Record the authenticated human, decision ID, outcome, time,
   expiry and policy revision. A denial is terminal for that request.
   A correction requires a new request. Revocation adds an audit event.
3. **Claim.** Refresh evidence availability, live revision and remote tag
   state before the claim. In one serializable transaction validate the
   snapshot, current authority, expiry and revocation. Uniquely claim repository ID plus tag and consume the
   decision once. Persist the operation and ownership generation together.
   A failed transaction leaves neither a claim nor a spent decision.
4. **Execute.** A single writer records each intent before an external
   effect and appends readback afterward. Check authority again before
   each write, including a fresh remote check. The database transaction
   cannot lock GitHub. On interruption follow [recovery](../../tools/sf08/PUBLICATION.md#recovery-rules).
   Hold the reservation on uncertainty. Never resume a different tuple.
   If revoked after a write, stop writes and allow read-only reconciliation
   and incident reporting. Revocation cannot undo publication.
5. **Observe.** Preserve the release receipt separately from the download
   observer's findings. Retain failures and corrections. Neither observations
   nor retrospectives can mint new authority.

Use immutable references with independently verified lengths and hashes.
Keep the authenticated review and audit records private. Export redacted
human-readable receipts for inspection. Importing a receipt, copying a
workspace or restoring a backup cannot reactivate an approval.

### Deployment choices for validation

- **Single host.** Evaluate SQLite with atomic transactions, one restricted
  writer and a private file store. Persist and verify objects before making
  their references eligible. Reject shared network storage and concurrent
  hosts. Test lock contention, process death, disk exhaustion and restore.
- **Shared service.** Evaluate PostgreSQL with unique constraints and
  serializable claims plus versioned private object storage. Test competing
  writers, tenant isolation, service failover, object loss and stale backups.
  A timed-out lease alone cannot prove the previous writer stopped.

These are evaluation candidates. No backend, schema or provider dependency
is selected here. A backend that cannot establish the same invariants must
refuse publication. Keep release credentials and policy administration
separate from the workspace, evidence writer and ordinary database clients.

## Acceptance and migration

| Probe | Required result |
|---|---|
| Owner accepts a verified worker submission | Individual only, after enrollment and independent checks |
| Owner submits directly and self-approves, or worker approves | Reject in both modes |
| Same human through delegated agent, alternate login or refreshed token | Reject organization approval |
| Distinct authorized human with complete evidence | Allow one organization claim |
| Missing binding, ambiguous delegation, cross-tenant read or policy downgrade | Deny without writes |
| Expired, revoked, changed tuple, stale main or lost evidence | Deny new effects and retain prior evidence |
| Concurrent claims, crash after intent or restored spent decision | One reservation and at most one matching effect after reconciliation |
| Policy or ownership change during work | Stop, retain journal and require fresh review under the new binding |

No implicit conversion from synthetic records. Enroll explicitly, reconcile
remote tags and releases against the journal and require fresh decisions.
Before a policy transition disable dispatch, drain writers and resolve open
intents. Preserve spent decisions and occupied versions across migrations.
Rollback disables dispatch and revokes writer access. Never fall back to a
weaker mode. Reopen for changes to identity, delegation, backend guarantees,
retention, policy defaults or release authority.
