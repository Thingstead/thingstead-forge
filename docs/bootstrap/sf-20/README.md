# SF-20 · Initialize an existing workspace

[Issue #73](https://github.com/Thingstead/thingstead-forge/issues/73) ·
[Proposed D26](../../decisions/D26-workspace-adoption.md) · [M1.5](../M1.5.md)
· [CLI](cli.md) · [Ownership and migration](ownership.md) · [Handoffs](handoff.md)

**Specification only.** The following commands describe the first implementation.
They are not available in the current CLI. Existing discover, explain, recall
and MCP behavior stays unchanged. SF-20 defines the contract and test inputs.
SF-21 through SF-31 implement and independently demonstrate it.

## One parent, two selected checkouts

Start offline in an existing directory containing app, api and private.
Give app a single package-lock.json and package.json and api a .NET project.
Keep an unreadable canary under private. No model or tool installation is needed.

```sh
thingstead-forge init --workspace . --name demo \
  --repo demo/app=./app --repo demo/api=./api --format json
```

Only app and api are selected. Compare the [parent plan](examples/parent.json)
with its proposed [workspace bytes](examples/workspace.yaml). Nothing is
created during preview. Even listing private would violate this contract.
The JSON examples use fixed synthetic pins. Compare exact bytes only with
the matching fixture inputs. Real observations supply their own digests.
With an existing sibling folder named workspace, change only the destination
to try an independent workspace.

```sh
thingstead-forge init --workspace ./workspace --name demo \
  --repo demo/api=./api --repo demo/app=./app --format json
```

The [independent plan](examples/independent.json) has the same output bytes
and a distinct layout. Moving all roots together within a layout retains the
logical plan. Every move requires fresh local binding and approval.

## A decision and a repeat

Add pnpm-lock.yaml under app. The [ambiguous plan](examples/ambiguous.json)
returns 5 without prompting or writing. Rune shows both managers and leaves
the effective choice unset. A scoped choice of pnpm retains the npm evidence
and leaves api unchanged. Recompute the whole plan including the profile diff
before review. Never remove a lock or run a task. Cancel from interactive
review to leave no state. After a successful future adoption of the original
unambiguous inputs, [repeat](examples/unchanged.json) returns 0 with no changes.

## Fixture protocol

Use a new disposable copy of the parent scenario for each case unless
the setup selects a different layout. For synthetic plan vectors, the
canonical inventory, policy and empty baseline stand-ins are the arrays
`["fixture-original"]`, `["fixture-policy"]` and `["absent"]`. Substitute
`["fixture-conflict"]` for the changed inventory and the one-element array
of the accepted workspace file digest for an unchanged baseline.
Compare parsed plans and canonical bytes, ignoring only terminal presentation.

Capture the return code, stdout, stderr, before/after snapshots and independent
access trace. Use an external observer to check attempted enumeration, reads,
writes, subprocess launches and network access. Include a positive observation
control. Require zero unexpected operations, even if denied by the OS.
For multi-part cases reset between variations. In I31 exit 7 applies to the
unprovable recovery branch. Verify the other branches against their preimages
or approved postimages. Missing controls block the verdict.

## Verification

Run `uv run --frozen python tools/check.py` from the repository root or
`uv run --frozen python docs/bootstrap/sf-20/check.py` for this contract.
The [validator](check.py) checks the proposed [plan schema](plan.schema.json),
examples, fixture definitions and handoff coverage. It checks each decision’s
repository and component digest together against the fixture inventory.
The [32 cases](cases.json) are runtime acceptance specifications. No runtime
case passes from static validation. Keep missing observations blocked.
