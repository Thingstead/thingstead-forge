# SF-17 · Disposable Apple Silicon observer experiment

**Design proposal only.** No VM, runner, system extension, entitlement or
privilege change is authorized. [D24](../../docs/decisions/D24-macos-qualification.md)
and the [M05–M08 criteria](../../docs/bootstrap/sf-17/cases.json) still apply.

## Why another experiment

In the [merged run](https://github.com/Thingstead/thingstead-forge/actions/runs/50665076140/job/156336285348)
the allowed sibling reached both loopback listeners. The confined sibling
reached neither. The independent log captured the denied private read and
fixture write, but missed both network attempts. Resolver visibility,
subscription readiness and event loss were unknown. M06 and synthetic M08
passed. M05 and M07 remain pending. A virtual switch could corroborate an
escape, but it cannot see an operation stopped inside the guest.

## One trial

1. **Prepare outside CI.** Use a dedicated Apple Silicon Mac with a trusted
   controller based on [Apple Virtualization](https://developer.apple.com/documentation/virtualization/running-macos-in-a-virtual-machine-on-apple-silicon).
   Record host build, restore image digest, guest OS build, baseline disk,
   observer build, policy digest and tool versions. Keep an immutable base.
   Give each run a disposable writable disk, machine identifier and auxiliary
   storage. Never reuse a live guest or a user profile.
2. **Keep authority on the host.** Accept only a reviewed experiment ID and
   pinned inputs. Never expose this machine as a general PR runner. Stage
   verified fixed probes and synthetic fixtures through a read-only disk.
   Disable host folders, clipboard, cloud accounts, external network adapters
   and credentials. Use only guest loopback for the controls. The host owns
   the deadline and evidence log. Use a narrow, bounded host–guest channel
   accessible only to the trusted guest observer. No shell or upload service.
3. **Separate identities.** The guest supervisor starts an observer outside
   the confined account. The account gets a fresh home, scratch and read-only
   fixtures. Keep developer tools out of the runtime. Repeat A's image,
   library, tool, credential and descriptor checks. Pin the same sandbox
   policy and fixed executable before each trial. No Forge launch in B.
4. **Arm before launch.** Require an authenticated ready event for each
   required source and a trial nonce. Capture the initial sequence counters
   and monotonic timestamps. Enforce confinement before the first instruction.
   Check the live policy from the parent before releasing the fixed probe.
5. **Run matched controls.** Require exactly one allowed TCP connection
   and UDP datagram. Separately test denied socket creation, connection,
   datagram, local resolution, private read and fixture write. Verify allowed
   scratch and fixture operations. Require an independent event for each
   attempted operation with process identity, time and result. A denied
   socket creation cannot prove that connect or send was reached. Never
   weaken confinement to manufacture an event.
6. **Drain through teardown.** Observe all descendants through exit, stop
   listeners, verify hashes, reap the process group and require a final
   sequence watermark from every source. Reject missing, duplicate, stale
   or cross-trial events. Deliberately disable each source and inject loss,
   late readiness and missing identity into recorded evidence. Each must
   prevent admission.
7. **Destroy and review.** Preserve sanitized event categories, monotonic
   intervals, sequence ranges, process ancestry, trial ID, pins, control
   results and teardown receipt on the host. Destroy writable state, auxiliary
   storage and input media. Quarantine on escape, unexpected writes, survivor
   or uncertain teardown. Missing proof keeps the target pending.

## First decision gate

Spend the first experiment on sensor feasibility. Use the existing fixed
controls and a machine already approved for testing before investing in a VM
pool. Evaluate these sources separately.

| Candidate | What to measure | What remains unproven |
|---|---|---|
| Endpoint Security in the guest | Process ancestry, file events and [per-client sequence gaps](https://developer.apple.com/documentation/endpointsecurity/es_message_t/global_seq_num) | Apple requires an [entitlement](https://developer.apple.com/documentation/bundleresources/entitlements/com.apple.developer.endpoint-security.client). Verify event ordering relative to denial and coverage of each operation. |
| Network Extension flow observation | Associate observed flows with a [source audit token](https://developer.apple.com/documentation/networkextension/nefilterflow/sourceappaudittoken) when available | A sandbox denial may happen before a flow exists. Cached name resolution may create no flow. |
| Independent guest tracing, subject to separate review | Correlate attempted operations before denial with results, including local resolver calls | Demonstrate feasibility on a stock guest with platform protections intact. No inference from the probe's own report. |

Require a process instance ID stronger than PID alone and separate health
and loss accounting for every stream. Never treat the absence of packets
as zero attempted calls. If the sensors cannot cover pre-denial calls and
the resolver, stop and document the unsupported capability. A new VM by
itself cannot resolve this gap.

**Handoff.** Only after independent M05–M08 acceptance can [SF-17C](../../docs/bootstrap/sf-17/handoff.md)
repeat A and B on the exact main revision, bind the verified extracted CLI
and complete Q01–Q12. A frozen Linux inventory remains unchanged.

See the [observer feasibility spike](FEASIBILITY.md) for the decision criteria and STEAD handoff.
