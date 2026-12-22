# SF-23 · Portable workspace catalog and relationships

[Issue #76](https://github.com/Thingstead/thingstead-forge/issues/76) ·
[D31](../../decisions/D31-catalog.md) · [Cases](cases.json) ·
[STEAD handoffs](handoff.md) · [Shared inputs and controls](../m15-shared/README.md#onboarding-extensions)

## Identity and projection

Consume complete [SF-21 inventory](../sf-21/README.md) and separately
reviewed relationship evidence. Derive each new ID with the SF-20
componentDigest algorithm over [repository ID, stack, relative manifest path].
Use the full lowercase hex digest. Project the parent directory as path
(root is a single dot). Sort by tuple in byte order. Reject duplicate tuples,
aliased bindings, invalid paths and digest collisions before projection.
A shared directory alone cannot identify a project. Never include machine
paths, remote URLs, checkout names or credentials in the identity.

The [baseline catalog](../m15-shared/catalog.json) has four components
and zero relationships. Reversing bindings or relocating both checkouts
leaves it unchanged. Rebind and reapprove access after any move.

## Edge review

For each candidate keep a local record of source ID, exact relation,
target ID, evidence class, trusted input digest and pointer, plus disposition
and reason. Verify both endpoints against selected IDs. Allow only the
reviewed consumesApi relation for new projections here. It points from web
to API. Reject self-links for this relation. A new reader or relation needs
review. Preserve unsupported existing records for explicit reconciliation.

| Evidence | Initial handling |
| --- | --- |
| declared | Require an explicit reviewed declaration bound to this inventory. |
| detected | A supported reader would need literal evidence and a verified source. No such reader is enabled here. |
| observed | Require a separate approved observation contract before projection. |
| inferred | Keep as a suggestion until a human supplies a declaration. |

Co-location, matching names and go.work supply no edge. Collapse identical
verified triples and retain all supporting references in the review.
Order by source, relation and target. Contradictions, stale evidence,
unknown endpoints and unsupported claims stay out of the proposed graph.
Report only bounded codes for out-of-scope targets. Never follow a path
or expand scope to explain a dependency. Cycles cannot imply execution order.

## Reconciliation

**projected** is a candidate for review. **review** withholds disputed
changes and records a reason. **invalid** suppresses the entire projection.
Compare previous accepted, current edited and candidate graphs by ID.
Preserve existing custom IDs and edits pending reviewed one-to-one mappings.
Renames change the derived identity. Never transfer approvals or delete
missing nodes automatically. Revalidate references after mapping. SF-27
shows the diff and SF-28 owns writes. A relationship grants no authority.
