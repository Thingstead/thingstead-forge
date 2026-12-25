# SF-29 · Evidence-based workspace reconciliation

[Issue #82](https://github.com/Thingstead/thingstead-forge/issues/82) ·
[D35](../../decisions/D35-reconciliation.md) · [Fixtures](cases.json) ·
[Handoffs](handoff.md) · [Shared rehearsal](../m15-shared/lifecycle.md)

## Compare three snapshots

Read B, the last verified SF-28 baseline with evidence and accepted pins,
C, current configuration bytes and ownership, and F, fresh observations
from explicitly rebound SF-21 roots under current policy. Hold incomplete
or unsafe inputs before proposing writes. Without B require binding and
adoption review. Never infer ownership or removal from missing data.

Match by component digest then practice and resource path. Retain raw byte
digests alongside semantic values. Recompute Rune decisions under current
mandatory policy before comparing preferences. Keep missing, denied,
unsupported and intentionally unset values distinct. Compare files by exact
bytes including comments and formatting. Never rewrite an edited file to
normalize it. Record field, previous, current, proposed, source references,
reason, affected paths and disposition in the protected local review.

| Condition | Result |
| --- | --- |
| C matches B and F agrees | Unchanged. No writes or new revision. |
| C matches B and F adds supported evidence | Propose minimal affected edits or evidence-only review. |
| Current override disagrees with F | Keep permitted choice, show conflict and ask. Block forbidden use. |
| C differs from B and F agrees with B | Preserve manual bytes and offer separate adoption. |
| C and F independently agree on a new value | Offer baseline review without rewriting the file. |
| C and F diverge | Hold disputed output and show all three values. Never silently merge a touched file. |
| Missing node, relationship or lock | Flag unresolved evidence. Do not remove existing data. |
| Changed identity or policy | Rebind or review mapping and recompute eligibility. Invalidate prior approval. |

## From drift to a decision

Order by repository, component, practice and target path. Coalesce matching
facts without losing their references. Blocked takes precedence over review,
then proposal, then unchanged. A separate unaffected proposal requires fresh
scope, a consistent graph and a fresh plan. Do not hide held differences
when presenting a partial preview. No background monitoring or writes.

For the shared reviewed web component, remove the pnpm lock marker.
Display the accepted override, current override and remaining npm evidence.
Keep pnpm visible if still permitted. Offer defer, retain with evidence
review, or change preference. Recompute on every selection. Adding a
repository requires an explicit binding and fresh inspection consent.
Renames require one-to-one mapping review and new access checks. Reject
collisions. Never transfer permissions through a mapping.

## Convergence

SF-27 reviews the diff. SF-28 alone applies it and advances B after
verification. A changed input invalidates approval even if the effective
choice survives. An evidence-only decision binds previous and next snapshot
digests, reasons and pins under separate explicit local consent. Never fake
a file update or authorize a baseline change from SF-20 unchanged JSON.
Without protected support, keep it pending. Defer leaves B intact.

Replay identical inputs after acceptance. Require an empty diff, stable
IDs and zero additional writes. Replay after deferral must repeat the pending
proposal. Reversal uses a freshly authorized inverse under current policy.
Keep the public CLI, schemas and dependency set unchanged.

## SF-29A · Drift classification rehearsal

The private classifier takes three local projections. The accepted snapshot
supplies the verified revision, owned byte digests, evidence, pins and
configured overrides. The current snapshot supplies safe ownership and
exact digests of the catalog, engineering profile and workspace. The fresh
snapshot contains only explicitly selected roots with current inspection
consent and complete observations. The coordinator supplies these facts.
The classifier has no repository handles and cannot apply a change.

The rehearsal uses the logical repository, stack and manifest path for
component identity. A changed Go minimum in `tools/go.mod` affects only
that module. Adding `demo/docs` yields a binding and a node for review.
Removing both web locks retains the pnpm override and reports missing
evidence. Moving the web manifest to `client` keeps the two identities
separate and requests mapping review. No identity or permission transfers.

Missing history requires binding and adoption review. Incomplete scans,
conflicting evidence and changed pins block the proposed update. A changed
managed file requires review. Field-level human edits, policy decisions,
mapping approval and convergence remain in later increments.

Run `go test -race -count=1 -v ./internal/reconciliation` to replay
SF-29-01 through SF-29-10 and the boundary tests.

Each new component produces at most one node addition. Other practices
on that identity keep their own evidence. Adding a practice to an existing
node does not add the node again. Equivalent empty sets normalize the same
way regardless of order. Denied or unsupported historical observations
block comparison. An intentional unset remains distinct from missing data.

Only same-directory Node locks and Go sums use presence alone in this
projection. A Go workspace file requires a content digest. Losing a lock
requires review even if the declared manager stays the same. A single
matching lock replaced by another with a new manager can be proposed
when there is no override. Removing a selected repository shows each
affected override with its previous component, practice, path and sources.
No choice transfers to a newly selected repository.
