# M1.5 · Shared onboarding rehearsal

[SF-20](../sf-20/README.md) supplies the external boundary. These are proposed
internal examples on baseline `b0d9712fea3895bcf712013319d921391a920554`.
No runtime, provider, privilege, schema migration or infrastructure is enabled.

| Owner | Input | Output | Next consumer |
| --- | --- | --- | --- |
| [SF-21](../sf-21/README.md) | Explicit bindings and bounded bytes | Inventory with observations and diagnostics | SF-22, SF-23 and Rune |
| [SF-24](../sf-24/README.md) | Inventory and pinned local configuration | Practice decisions with provenance | SF-25 and SF-27 |
| [SF-26](../sf-26/README.md) | Workload, route, proof and fixed evaluation context | Eligibility and availability by workload | SF-27 |

Inventory hint paths end in exactly `mise.toml` or `.mise.toml` at the
root or beneath portable relative directories. For example, `web/.mise.toml`
is valid. Hidden directories, traversal and other filenames are rejected.
Component and source paths retain the ordinary relative path rule.

## Repeatable setup

[workspace.json](workspace.json) is a virtual file tree with inert UTF-8
content, a synthetic review overlay and synthetic worker data. All paths
are relative to a fresh disposable parent. Treat file strings as data only.
Never run the task or interpolate fixture values. A future harness may create
only validated relative paths in its disposable root. Never interpret case
descriptions as shell instructions. Construct links and fault injections
only in bounded test doubles or isolated scratch.

For the parent layout choose the parent as W. For the independent layout
create an empty workspace sibling and choose it as W. Select only app and
api. Neither layout authorizes enumeration of the parent. Keep private as
an unselected, instrumented sibling. No operation can access the network,
read credentials, change trust, start a worker or write workspace files.
Provide a fresh copy per case. Each case varies only the stated conditions.
Within a case keep all unrelated outputs unchanged.

## Shared observations

1. [Inventory](inventory.json) records four components. The Go declaration
   and mise preference agree. Neither proves installation. Preserve two
   conflicting web locks and the independent .NET references.
2. [Initial resolution](unresolved.json) must yield SF-20 needs_decision,
   exit 5. [Reviewed resolution](reviewed.json) changes only the web
   choice and its provenance. Its observed conflict persists. Local planning
   can now return planned, exit 0, for an empty destination.
3. [Readiness](readiness.json) reports a usable local preview and a blocked
   deployment. Expiring or removing a worker proof cannot change a practice.
   Changing a practice cannot refresh worker proof.
4. Relocate and reorder bindings. Logical evidence must remain stable.
   Local bindings and grants never transfer. Change a policy pin without
   changing a choice and expect a different proposal identity.

## Contract conventions

[contracts.schema.json](contracts.schema.json) describes the original five vectors.
The checker validates the closed OnboardingFixture separately and uses
the existing public schemas for its three document projections. Use an explicit version and kind. Reject duplicate keys
and unknown versions. Use lowercase SHA-256 of raw file bytes. Canonical
structured digests use SF-20 sorted compact JSON. Order components by their
SF-05 tuple, decisions by tuple and practice, evidence by relative path and
findings by workload then worker. Sort and deduplicate sets. Preserve semantic
order for explicit sequences. No machine paths, grant material, wall clock
or raw manifest values in portable output. Test clock values belong to the
private evaluation input. Example identifiers stand for synthetic identities.

The inventory, review model and worker evidence are separate from the closed
AdoptionPlan. Bind evidence and profile versions to inputsDigest, mandatory
rules to policyDigest and owned preimages to baselineDigest. Include relevant
worker proof references in inputsDigest when used. Recheck freshness locally.
Only supported package-manager decisions and the two allowed readiness
summaries cross into SF-20. Other blocking practice conflicts stop assembly
before application. Never smuggle extra fields into a public plan.

## Handoff rules

Begin each implementation from protected main after D26, the applicable
decision and prerequisite issues have been accepted. Later increments depend
on their preceding accepted merge. Parallel teams use the pinned examples.
Keep the 32 SF-20 cases as separate integration gates. SF-30 repeats them.
SF-31 adopts Forge in a separate workspace. These specifications add 112
focused cases. Do not double-count them as executed acceptance.

An independent verifier repeats each case with a fixed clock, captures
before/after trees and out-of-band file, process and network observations,
and tests the observer with a positive control. Missing observations block
the verdict. Record exact revisions, expected and actual typed results,
redacted diagnostics, unresolved risks and reversal instructions. Stop for
new permissions, dependencies, public changes or live access. Revert the
affected increment and invalidate dependent results on regression. An
optional retrospective may suggest changes only.

Run `uv run --frozen python tools/check.py` from a trusted checkout.
[check.py](check.py) validates static examples, negative controls, case
definitions and handoff coverage. For SF-21 through SF-31 it checks each
case ID against its expected outcome. The shared proof scopes bind remote-v1
to isolation and local-v1 to read. Changing all matching fields together
cannot substitute a different control. No repository-under-test code is invoked.

## Onboarding extensions

[SF-22](../sf-22/README.md), [SF-23](../sf-23/README.md) and
[SF-25](../sf-25/README.md) add 96 case definitions and 12 handoffs.
Follow the same isolation, independent observation, reporting and reversal
rules above. Use a fresh baseline per case. Outcomes apply to the named
slice. An unrelated unresolved choice remains unresolved. All variants
are synthetic data. No new runtime, dependency, public field or permission.

1. Start with workspace.json and inventory.json. Apply reviewOverlay only
   when specified. Compare the reviewed candidate to [engineering](engineering.json),
   [catalog](catalog.json) and [workspace](configured.json). These JSON
   objects describe YAML content for SF-20's existing three destinations.
   Reuse the SF-20 encoding and ordering rules. No implied write.
2. For extended cases overlay [onboarding](onboarding.json) addFiles by
   exact virtual path, replacing web/package.json and adding admin.
   Rebuild inventory and pins. With reviewed pnpm the two effective
   manager/test pairs must match expected. Preserve the conflicting locks.
   Check literal manager declarations and same-directory locks. Collect Jest
   and Vitest from both dependencies and devDependencies. SF-22-06 adds Jest
   to web alongside Vitest while admin keeps only Jest.
3. For the positive edge case bind declaration to the current baseline
   as a reviewed input with pointer /declaration and the digest of the
   containing document. Append it to the baseline relationships. In all
   other cases start without edges unless the setup provides one.
4. For presets start with [minimal Workspace](../../factory-spec/examples/Workspace.minimal.yaml)
   and bundle plus pin. Hash canonical compact sorted-key JSON of bundle
   only, using the same UTF-8 digest convention as component IDs.
   Require JSON booleans for remote and metered, even after refreshing pins.
   Apply restriction and request separately at mandatory organization and
   local preference scope when specified. Reuse the fixed clock and routes.
   Simulate accepted baselines in memory. Upgrade cases use a freshly pinned
   0.2.0 copy with retrospective disabled unless the case corrupts a pin.

Each implementation verifier compares exact projections, unchanged siblings,
explanation references and side effects against these expectations. Record
the pinned base, candidate, observed and expected results per ID, isolation
controls, remaining risk and reversal. Missing independent observation blocks
acceptance. Revert the affected increment and invalidate derived evidence.

## Review and evolution

See the [lifecycle trials](lifecycle.md) for the SF-27 through SF-29
plan, recovery and reconciliation controls. Static checks cover the
definitions only. The checker requires ten ordered terminal principles with
nonblank text. Recovery positions and automatic write counts must be numbers.
For example, zero automatic writes must use `0` or its numeric equivalent
instead of `false`. Runtime acceptance requires separate evidence.
