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

## SF-23A · Component index

Run `go test -count=1 -v ./internal/catalog` to compare the
[shared inventory](../m15-shared/inventory.json) with the four baseline
components. For example, the two Go manifests yield distinct IDs with
directories `.` and `tools`, even if their contents agree.

Call `catalog.Index` with one complete root per selected repository.
Group the observed stack and manifest pairs under their logical repository.
The coordinator must first verify scope and supply a nonzero local token
per physical checkout. Aliases must share a token. The index rejects
repeated tokens before deriving IDs. On any error discard the entire
candidate. Only the ordered components pass to relationship review.

The tests model relocation and independent layouts with inert values.
Physical alias detection, fresh consent and actual layout replay require
separate upstream verification. No binding or access decision travels with
a component. Revert this package, its check inventory and this section
together on regression and discard dependent previews.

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

## SF-23B · Candidate relationships

Run `go test -count=1 -v ./internal/catalog -run 'TestRelationships|TestDeclarationBinding'`.
With no claims the four components yield no links. With the reviewed
[shared declaration](../m15-shared/onboarding.json) at `/declaration`,
web consumes the API. Two reviewed pointers for that triple produce one
candidate edge and two local findings.

Pass the ordered result of `Index`, candidate claims and a separate
`DeclarationReview` to `catalog.ReviewRelationships`. The coordinator
must verify the current inventory, approval and exact claims against
the trusted input before supplying the review. Keep an independent
snapshot of the reviewed components. Each claim identifies the containing
document by the lowercase SHA-256 of its raw bytes and a pointer such as
`/declarations/0`. This slice accepts pointer segments of ASCII letters,
digits, underscores and hyphens. A matching digest alone cannot approve a link.

Keep findings local. Pass candidate edges and supporting findings to SF-23C
for conflict and drift checks before projection. Membership hints stay
outside this interface. Case 15 exercises the unchanged component input
after that separation. Actual hint extraction and independent observation
of filesystem, process and network activity remain separate checks.
On regression withdraw dependent candidates and revert the relationship
code, tests and this section together.

## Reconciliation

**projected** is a candidate for review. **review** withholds disputed
changes and records a reason. **invalid** suppresses the entire projection.
Compare previous accepted, current edited and candidate graphs by ID.
Preserve existing custom IDs and edits pending reviewed one-to-one mappings.
Renames change the derived identity. Never transfer approvals or delete
missing nodes automatically. Revalidate references after mapping. SF-27
shows the diff and SF-28 owns writes. A relationship grants no authority.

## SF-23C · Identity drift

Run `go test -count=1 -v ./internal/catalog -run '^TestReconcile'`.
Supply `catalog.Reconcile` with validated accepted and edited snapshots
(unique component IDs and edge triples), the fresh ordered index and
separate positive and negative declarations. The coordinator verifies
each polarity independently and supplies the complete current claims
alongside their reviewed snapshots. Reconciliation repeats SF-23B checks
for each side. A changed pin or opposing declaration holds the triple
even alongside a reviewed assertion. Unknown endpoints and locators
produce only reason codes.

Manifest evidence is optional in each historical snapshot. Compare every
known manifest for the same ID. If the accepted snapshot lacks a manifest
and the edited snapshot names `Other.csproj` while the index names
`Api.csproj`, hold the component and withhold dependent links. A matching
edited manifest or two absent historical manifests allow projection when
all other checks pass.

Retain the two snapshots locally. Holds use zero-based positions in each
snapshot, with -1 for absence. For example, moving web to client leaves
web under review and lists client as an addition. No mapping is inferred.
Give SF-23D the snapshots, index, holds and findings together. A review
result cannot authorize replacement or removal. Independent observation
of private sibling access and other side effects remains an acceptance
step. On regression discard dependent previews and revert the SF-23C
code, tests and this section together.

## SF-23D · Portable preview

Run `go test -count=1 -v ./internal/catalog -run '^TestPreview'`.
Call `catalog.Preview` with complete roots, desired metadata, the accepted
and edited snapshots and both declaration sets. Use nil for an absent
destination. The coordinator must validate the existing document schema,
supply portable logical names and verify approvals against the current
inputs. Metadata names, versions
and stack names use ASCII tokens beginning with a letter, digit, underscore
or hyphen and permit dots after that. Version is optional.

Historical component IDs are unique, nonempty UTF-8 strings within each
snapshot. Match them exactly as local keys. Never interpret them as paths
or copy them into diagnostics. An unmapped custom ID stays in review.
Only the current index supplies component IDs for the portable document.

For example, a prior ID of `team/web` requires a separately reviewed mapping
to the current digest of `demo/app`, `node`, `web/package.json`. Supply
that pair in `ReviewedMappings` only after verifying both snapshots and
the inventory. Each source must be a prior ID outside the current index.
Each destination must be a distinct selected ID absent from both snapshots.
The preview compares copies with mapped IDs and endpoints. A changed
directory remains under review. Even after mapping, the link to the API
needs a fresh declaration naming the selected digests.

Give SF-27 the snapshots, mappings and result together. Only `projected`
includes candidate bytes, encoded as SF-20 compact sorted-key JSON without
a newline. The shared baseline regenerates the same logical Catalog with
`Changed` false. Adding admin yields one addition and no new links without
declarations. Ordering and formatting alone do not count as logical edits.
Keep findings local. A review or invalid result withholds the entire
document. No outcome authorizes writes or launches. Independent side-effect
observation and destination byte checks remain separate. On regression
discard dependent previews and revert this increment and its tests.
