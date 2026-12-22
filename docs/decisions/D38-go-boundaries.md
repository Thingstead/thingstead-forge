# D38 · M1.5 Go application architecture and capability boundaries

**Proposed · 22 December 2026 · Thingstead Forge maintainers**

[Feedback #91](https://github.com/Thingstead/thingstead-forge/issues/91)
· [Governance](../../GOVERNANCE.md) · [Parallel handoffs](../bootstrap/m15-shared/parallel.md)

Keep feedback open through at least 2026-12-29 20:44:34 UTC. The lead records
disposition and dissent separately. Merge and elapsed time do not adopt D38
or any [M1.5](../bootstrap/M1.5.md) prerequisite.

## Problem and decision

Three teams need to develop discovery, configuration and readiness independently.
Passing a workspace object to every package would give policy evaluators access
to local resources. Reimplementing rules in each client could give a different
answer for the same reviewed inputs.

Retain the single core Go module and inward dependencies of
[D16](D16-explain.md). Coordinate initialization in internal/onboarding.
Keep authority at the edges. Use concrete functions first and introduce narrow
consumer-owned interfaces when substitution or testing requires them.
Product names describe capabilities and need no package renames.

## Shared vocabulary

The following internal Go sketch describes values, with no wire tags or public
SteadKit API. Introduce each type at its first shared use. Keep schema versions
and serialization in explicit adapters. Constructors validate untrusted inputs.

```go
package domain

type RepositoryID string
type WorkspaceID string
type ComponentID string
type Digest string

type ComponentKey struct {
    Repository RepositoryID
    Stack      string
    Manifest   string
}

type EvidenceRef struct {
    Repository RepositoryID
    Path       string
    Digest     Digest
}

type SourceRef struct {
    Document Digest
    Pointer  string
}
```

Use the [SF-20 contract](../bootstrap/sf-20/cli.md) for names, identity and
canonicalization. ComponentID uses the full componentDigest over repository ID,
stack and relative manifest path in that order. Reject duplicate identities,
aliases and collisions. Paths are validated relative paths. EvidenceRef identifies
raw file bytes by SHA-256. SourceRef locates a rule in a separately trusted,
pinned document. A digest establishes neither trust nor permission.

Preserve semantic sequence order and sort sets according to the
[shared conventions](../bootstrap/m15-shared/README.md). Copy mutable inputs
at ownership boundaries. No host paths, bindings, clocks, credentials, grants
or live handles in portable values. Relocation preserves logical identity and
requires new bindings and consent.

## Dependency and authority rules

The following are proposed production dependencies under internal/. Each row
may use pure domain values. Keep evaluation inputs explicit.

| Owner | Consumes and produces | Excluded authority |
| --- | --- | --- |
| domain | Validated scalar values, tuple and reference helpers | Capability packages and I/O |
| Havn · workspace | Explicit selections to verified local handles and bounded reads | Policy, UI, implicit sibling traversal |
| Havn · discovery | Coordinator maps bounded input to observed inventory. Isolate new pure readers in leaf packages | Reader file opens, subprocesses, provider access |
| engineering and Fjord catalog | Inventory values to candidates and evidenced relationships | Filesystem handles, inferred consent |
| Rune · rune and conventions | Facts, pinned documents and choices to decisions with provenance | Discovery queries, filesystem, network, worker selection |
| presets | Reviewed local bundles to Rune inputs | Runtime registry lookup or policy bypass |
| Ravn · ravn/readiness | Workload, inventory, independent proof and evaluation context to findings | Enrollment, probing, provider calls, execution |
| onboarding | Maps capability results into one plan and coordinates requests | Importing clients or granting approval |
| review and terminal | Pure review state and typed events, then presentation | Repository access, policy evaluation or direct writes |
| transaction and reconciliation | Compare owned snapshots separately from authorized mutation. Writer revalidates under exclusive authority | Implicit apply, unchecked inverse changes |
| cli and composition root | Parse inputs, supply adapters, map outcomes and render | Duplicating domain rules |

Keep orchestration acyclic. Define narrow input values at the receiving
capability and map them in onboarding. For example, convert observation
values to conventions.Facts there. Rune must never import discovery to reach
a fact type. Existing discovery.Query already imports workspace and conventions.
Preserve that M1 facade. Separate new pure readers from it before enforcing
leaf rules. Keep local document loading outside Rune. Keep the transaction
request type with the writer so it never imports onboarding. Review returns
events to the coordinator and never calls back into it.

## One preview, separate effects

1. Confirm explicit inspection scope. Havn validates containment before reads.
   Stop on unsafe input. Incomplete evidence cannot produce an actionable plan.
2. Project inventory into engineering candidates and Fjord identities. Rune
   checks pins and mandatory intersections before preferences. Retain observed,
   configured and effective values using existing conventions where compatible.
3. Ravn reports eligibility separately from capacity for each workload.
   Proof expiry affects readiness independently of practice resolution.
4. Onboarding constructs the [SF-20 plan](../bootstrap/sf-20/README.md).
   The [review reducer](../bootstrap/sf-27/README.md) discards stale replies.
   A material choice invalidates prior approval and recomputes the plan.
   JSON and noninteractive text remain preview-only.
5. Only [SF-28](../bootstrap/sf-28/README.md) may introduce the approved
   writer. Recheck input and destination identity under lock. Recover before
   further changes. [SF-29](../bootstrap/sf-29/README.md) proposes reconciliation
   and preserves later edits. Readiness never authorizes execution.

## Alternatives, compatibility and review

A common mutable workspace reduces mapping code but couples agents and expands
access. Separate services isolate deployment at the cost of local transports,
authentication and orchestration. Internal packages preserve offline use at
the cost of explicit mapping and behavioral checks. Go imports alone cannot
enforce process isolation.

Adopt incrementally behind existing M1 entry points. Keep discover, explain,
recall and MCP compatible. No public command, schema, SDK, dependency, runtime
permission, state migration or STEAD change follows from this document.
Revert an incompatible adapter and its dependent wiring together. Reopen for
a new trust boundary, a public type export, a second coordinator that duplicates
policy or an inability to verify access. Require the
[architecture checks and independent handoffs](../bootstrap/m15-shared/parallel.md)
before claiming implementation evidence.
