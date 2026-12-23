# SF-26 · Ravn readiness

[Issue #79](https://github.com/Thingstead/thingstead-forge/issues/79) ·
[D29](../../decisions/D29-readiness.md) · [Cases](cases.json) ·
[Handoffs](handoff.md) · [Synthetic inputs](../m15-shared/workspace.json)

## Scope

This is a pure offline assessment of a supplied snapshot. No host detection,
credential lookup, provider contact, network probe, worker enrollment,
allocation, command execution, approval or fallback occurs. A client can
plan locally without a subscription, dedicated OS account or hypervisor.
Provider identifies the agent runtime. Worker supplies placement. Execution
connects a role to both. Local planning needs no agent route.

A workload defines mandatory capabilities, accepted versions, workspace,
data boundary, allowed placements and proof requirements. For each proposed
route compare platform, toolchain, isolation, storage, identity, observation
and lifecycle constraints as applicable. Filter out-of-scope inputs before
rendering. Represent unknown, missing and explicitly denied separately.

## Case defaults

Use the shared pair as written for the two-route report and expiry tests.
For isolated deployment cases first set the remote expiry to 150 at clock
100 and assume an authorized synthetic route with compatible versions,
sufficient capacity, working revocation checks and a trusted independent
observer. Change only the named input. For the cross-workload test vary the
workload element of the scope tuple even if the worker is unchanged.
A control without valid proof appears in missing even when advertised.
The finding's reasons distinguish absence from proof failure.

## Evaluation

1. Reject malformed, duplicate or incompatible inputs. Check policy,
   workspace membership, provider compatibility, interactive context,
   data permissions and billing limits. No implicit metered path.
2. Record advertised capabilities separately. A low-risk policy may accept
   a supplied local observation for planning. Every sensitive requirement
   needs independent proof, even when the worker advertises it.
3. Match trusted verifier identity, authenticity result, workload, worker,
   adapter version, platform, image, observer and policy pins to the exact
   control. For the fixture, opaque scope IDs stand for these tuples.
   Never accept a worker-supplied trust flag. Synthetic records model the
   output of a separate verifier. Live proof verification requires review.
4. Require issued <= evaluation time < expiry and current non-revocation.
   Unknown time or revocation blocks sensitive work. Reject future, revoked,
   mismatched, untrusted, stale and self-attested proof. Never combine
   different workers’ evidence or carry a verdict to another workload.
5. Report eligibility separately from capacity. A compliant busy worker
   is unavailable. Pause when unavailable or uncertain. A different route
   needs a fresh evaluation and explicit permission. No automatic retry.

## Output

Return one [finding](../m15-shared/readiness.json) per workload and route
with required, advertised, verified, missing and denied controls, stable
reason codes and availability. Record failed proof reasons without private
inventory. Denial wins over uncertainty. Missing mandatory evidence blocks
the affected workload. Unknown availability cannot yield a ready summary.
Evaluation uses a fixed test clock. Keep raw times, host addresses, identity
material and operational details out of the portable plan.

SF-20 local is ready only for eligible, available planning. Report blocked
on a known failure and unknown on insufficient availability information.
Deployment is blocked on a failed gate and otherwise unknown in this preview,
even with a positive synthetic assessment. Recheck evidence at any future
authorization boundary. No result constitutes a grant.

Forge owns this vocabulary and shared synthetic vectors. SteadKit can later
expose a reviewed adapter contract. Deployment operators own private worker
custody, measurements, local controls and approval decisions. A private
qualification profile may require a VM. Preserve portable alternatives for
other workloads. No privileged Thingstead route is assumed.

## SF-26A · Offline inventory check

Call `readiness.Check` with one requested route and a supplied inventory.
The example local preview needs the read capability and no provider.
The synthetic deployment route requires isolation and a compatible provider.
An advertised control can satisfy this input check without proving the
control is effective. An incompatible route never selects another worker.

Run `go test -count=1 ./internal/ravn/readiness` for cases 01–08.
The internal snapshot uses `internal/1` for the synthetic adapter protocol.
A compatible snapshot is input for SF-26B. Proof, eligibility, capacity
and portable reporting remain separate. No provider or worker is contacted.

## SF-26B · Synthetic proof coverage

For each required control, pass the compatible snapshot from SF-26A,
independently selected environment pins, the control, a synthetic claim
and a trusted evaluation context to `readiness.CheckProof`. The context
selects one trusted verifier for this check and supplies an authenticity
result and revocation observation keyed by the entire claim. A change to
any claim field requires a matching observation. The revocation check
must be current at the supplied evaluation tick.

For example, a deployment isolation proof issued at 50 and expiring at
100 can cover the selected route at 99. At 100 the result is `expired`.
The local preview's separate read proof can still be `verified`. Carry
only verified controls into coverage and keep every other required
control missing with its reason. SF-26C owns policy and eligibility.

Run `go test -count=1 ./internal/ravn/readiness -run Proof` for cases 09–16.

## SF-26C · Route eligibility and capacity

Call `readiness.Assess` once per proposed workload and route. Supply a
trusted `RoutePolicy` for that exact workspace, workload and destination,
one synthetic claim per required control and a fresh proof context.
The coordinator supplies current policy pins, transfer permission,
provider terms and capacity independently of the worker. A policy change
requires a new pin. Verify all mandatory controls even when advertised.
Keep failed proofs in missing and record explicit route denials separately.

For an in-scope deployment requiring read and isolation, a worker might
advertise only isolation. A valid isolation proof still counts. Read stays
missing even if a claim exists for it. A transfer denial and the supplied
capacity remain visible. The route stays ineligible and `Check` withholds
the snapshot. Hidden or incompatible routes reveal no partial findings.

For example, at tick 100 a remote isolation claim valid from 50 to 150
can satisfy proof. A cost of one unit against a zero allowance still
denies the route. With one unit allowed, transfer permitted and any
required interaction available, a busy worker remains eligible but
unavailable. Unknown capacity also pauses use. A provider route needs a
known cost even when free. Local preview needs no provider terms.

Run `go test -count=1 ./internal/ravn/readiness -run Assess` for cases
17–24. No finding selects a fallback, reserves capacity or grants
execution. Portable reporting and summary projection belong to SF-26D.

## SF-26D · Redacted readiness report

Call `readiness.Evaluate` with one workspace, its supplied inventory,
coordinator proposals and a shared trusted proof context. Repeat at the
current tick for every preview. A blank workspace, a mixed workspace,
an unknown workload or a duplicate workload and route pair rejects the
report. A mismatched policy blocks its route without revealing its details.

Findings follow workload, worker, provider, scope and placement order.
This order distinguishes routes even when several workers share a placement.
Keep the mapping private. Only the validated placement label appears
alongside the workload and assessment. Hidden routes reveal no worker
or placement. Keep findings local. Project only `Report.Summary` into
SF-20. Each proposed route is required. A failed gate, busy worker or
known disconnection blocks that workload even when another route passes.
An absent workload or otherwise eligible route with uncertain capacity
yields unknown. Only eligible, available local preview can be ready.

At tick 100 the shared local read proof still covers preview and the
remote isolation proof has expired. The result is local ready and
deployment blocked. Renewing the remote proof with matching independent
evidence and sufficient capacity changes deployment to unknown. It grants
nothing. These displayed summaries participate in planDigest. Reissuing
proof with unchanged summaries leaves preview identity unchanged.
Proof-dependent authorization remains outside this preview.

Run `go test -count=1 ./internal/ravn/readiness` to replay A–D, including
the shared readiness vector and cases 25–32. Invalidate stale summaries
and withdraw the projection on regression.
