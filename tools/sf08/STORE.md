# SF-08D · Protected store and GitHub controls

**Proposed deployment requirements.** No backend, identities, credentials
or settings are provisioned. Follow the [publication design](PUBLICATION.md).
The simulator cannot serve as a production store.

[D25](../../docs/decisions/D25-approval-store.md) proposes policy and identity requirements. Existing checks remain in force during review.

See the proposed [implementation specification](../../docs/bootstrap/approval-store/README.md) and [publisher App design](../../docs/bootstrap/approval-store/publisher.md).

## What survives a crash

Use a private object store for immutable bytes and a transactional database
for authority and progress. PostgreSQL is a proposed hosted option. Keep
the interface independent of the provider. Store original bytes by SHA-256,
verify on read and retain through observation and incident review. Include
the eight files, accepted report, freeze, notes and review evidence. A
seven-day Actions upload is a transport copy with an expiry.

| Record | Constraints |
|---|---|
| Decision | Unique ID, repository ID and name, revision, tag, ordered targets, asset names, sizes and hashes, recipe, freeze, evidence and notes digests, requester, distinct approver, trusted policy and publisher revisions, expiry, revocation and consumption. Preserve authenticated provenance. |
| Operation | Unique repository ID and tag pair, unique decision ID, tuple digest, state, ownership generation, release ID and asset IDs. Never recycle a reservation after uncertain effects. |
| Effect journal | Append intent and independently observed result with operation ID, sequence, generation, actor, trusted time and expected digest. Do not log secrets or temporary URLs. |
| Observation | Link release ID and immutable publication receipt to stable URLs, actual digests, controls, cleanup and incident disposition. Preserve failures alongside newer attempts. |

In one serializable transaction validate current policy and decision, claim
the version, consume the decision and create the operation. On contention
read the winner. Return an existing receipt only for the same authorized
operation. Before each remote effect recheck authority, ownership and remote
identity. Commit intent before calling GitHub. Persist readback afterward.
GitHub cannot participate in this transaction. Drain or disable the previous
writer before failover and reconcile in-flight effects before retrying.
Reject stale generations. Test restore by reconciling GitHub against the
journal before enabling writes. Never restore a spent approval as unused.

Separate the builder, reviewer, publisher and observer identities. The
builder can deposit bytes only. The reviewer records an authenticated
decision through a protected channel. The publisher reads pinned objects
and records effects but cannot grant approval. The observer reads trusted
evidence and public downloads and appends results. Restrict policy updates
separately. Solo governance review does not waive the distinct approver rule.

## GitHub infrastructure checklist

The 20 December 2026 snapshot at Forge `5b87cab` and github-infra `0781e1f`
showed the open-source default branch profile, required contracts check,
zero mandatory approving reviews, a branch ruleset, no release environment
and immutable releases disabled. Repository Actions defaults allowed writes
and PR approval. All five Forge workflows explicitly limited their own
permissions to read access. Recheck effective organization policy and other
writers before relying on any snapshot.

1. Propose an opt-in release profile in github-infra. Keep ordinary branch
   protection separate. Plan and test only the selected repository. Confirm
   provider support for each control, with documented manual verification
   where unavailable. Keep private key material out of OpenTofu state.
2. Default Actions to read-only and disable automated PR approval after
   checking other integrations. If Actions requests promotion, protect its
   environment and restrict the requester to protected main. Authenticate
   the workflow identity and pinned revision outside the checkout. Send
   only the decision ID. No publishing token belongs in candidate jobs.
3. Give a separately controlled single-repository GitHub App short-lived
   [release access](https://docs.github.com/en/rest/releases/releases).
   Contents write is broad. Restrict service operations, audit other writers
   and deny permission escalation. A tag rule alone cannot prevent edits
   to draft releases.
4. Restrict creation of release tags to the publisher. Separately block
   updates and deletion without granting that creation bypass to mutation
   rules. Test effective bypasses, tag-triggered workflows, draft visibility,
   and interrupted operations in an explicitly approved disposable repo.
5. Assess [immutable releases](https://docs.github.com/en/code-security/concepts/supply-chain-security/immutable-releases)
   and their automatic attestation separately. Recheck editable metadata.
   Require signed-off access, recovery and retention decisions before any
   live dispatch. On withdrawal disable dispatch, revoke writer access,
   preserve receipts and reconcile outstanding effects before cleanup.
