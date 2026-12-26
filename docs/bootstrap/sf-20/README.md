# SF-20 · Initialize an existing workspace

[Issue #73](https://github.com/Thingstead/thingstead-forge/issues/73) ·
[D26](../../decisions/D26-workspace-adoption.md) · [M1.5](../M1.5.md)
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

## Read-only integration checkpoint

The private [CLI adapter](../../../internal/cli/init_preview.go) prepares
explicit arguments for guided review. After inspection consent, the
[coordinator](../../../internal/onboarding/inventory.go) uses one Havn scan
for the engineering and catalog indexes. No command has been registered.
To exercise the example above internally, run the following in an offline
Go checkout on macOS or Linux.

```sh
go test -count=1 ./internal/cli -run '^TestInit'
```

The [mixed fixture](../m15-shared/workspace.json) adds two Go modules
and competing web locks. Expect four matching identities in both layouts.
The private host supplies versioned preset and policy pins, scoped Ravn
proposals and independently observed proof records. Inventory alone yields
no plan. A missing or expired proof blocks the affected readiness scope
without changing practice resolution. An existing .tforge directory stops
this fresh-destination adapter before reading any of its contents.

With complete inputs the [planner](../../../internal/onboarding/preview.go)
returns needs_decision (5) for competing locks. Choose pnpm for web in
the simulated session to reproduce the [reviewed plan](../m15-shared/review-plan.json).
Review the complete diff with D, then press A for the finish prompt.
Enter cancels by default (130). Deliberate finish refreshes the proposal
and returns the reviewed preview only if it still matches. No write
request or approval is issued. JSON and redirected text never prompt.

A checkout, environment variable, piped answer or sample plan cannot supply
a trusted choice. Only a fresh session choice is implemented here.
Using an existing workspace requires separate verification of provenance
and ownership. Production resource sourcing, a real terminal host, public
dispatch and [independent qualification](../sf-30/handoff.md) remain pending.

A refresh compares local Go workspace digests and the repository and path
of each go.sum marker. Changing only go.sum contents has no effect. These
local comparisons leave the portable plan format unchanged. A known proof
evaluation tick may stay equal or advance within a session. A backward
tick stops review with stale (6). Trusted clock and verifier sourcing
remain host responsibilities.

An expired deployment proof has a local explanation in guided review.
Revocation, capacity limits and local proof expiry alone do not produce
that message. A changed explanation at finish also requires a fresh review,
even if deployment remains blocked.
