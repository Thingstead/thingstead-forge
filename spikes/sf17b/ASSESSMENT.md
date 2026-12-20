# SF-17B · Observer assessment for macOS ARM64

**Pending. Stop before provisioning a VM.** The first missing capability is
an independent record of each attempted network operation and its outcome,
including a refusal before a flow exists. No reviewed source also covers
local resolver entry and return on both cold and warm paths. The evidence
does not establish that every stock macOS observer is incapable of this.
This is a paper assessment for [#41](https://github.com/Thingstead/thingstead-forge/issues/41).
No live trial or independent acceptance took place here.

## Hosted evidence

[Run 50670779629, attempt 1](https://github.com/Thingstead/thingstead-forge/actions/runs/50670779629)
used revision `6faf39e7cea2219b3013436002ff0171aa2eb1dc` on ARM64 macOS
26.7.3 (25G342), image `macos26` version `20261215.0569.1`. Compare the
macOS job's runtime prerequisites, observer controls and native archive
steps separately. M01–M04 passed. B reported policy active before launch,
successful cleanup, zero Forge launches and admission false.

| [Case](../../docs/bootstrap/sf-17/cases.json) | Recorded result | Limit of the evidence |
|---|---|---|
| M05 | Pending. Zero confined deliveries and no independent network denial records. Both confined probes reported resolver unavailable. | [The fixed probe](control.c) accepts denial at socket creation. Whether TCP connect or UDP send ran is unknown. Count either as unreached if its socket failed. One localhost lookup per probe gives no controlled cache comparison. |
| M06 | Pass for the hosted control. One allowed TCP connection and one UDP datagram. Disabling the observer left admission blocked. | The allowed sibling ran before log capture. Counts alone cannot bind delivery to a process generation or test each proposed source independently. |
| M07 | Pending. The active log recorded private read and fixture write denials. Scratch verified and the fixture stayed unchanged in both trials. | The silent trial produced no denial events. The active stream lacks independent positive read coverage and proof of completeness through reap. |
| M08 | Pass for synthetic faults only. | No live proof of source readiness or loss detection. The expanded replay, PID reuse, duplicate and final watermark cases in the [trial plan](FEASIBILITY.md) still need evidence. |

The separate native CLI step reported Q01–Q03 and Q09 passing, with
`cleanRuntime` and `networkMonitor` both false. Functional success on that
host cannot establish zero monitored attempts by the extracted executable.

## Source capabilities

Only the first two rows were exercised on 25G342. No guest build has been
verified for any source. API availability alone cannot qualify a build.

| Source and access | Event boundary and attribution | Start, loss and drain |
|---|---|---|
| [Hosted log stream](run.py), unprivileged | Selected sandbox messages after denial. PID, timestamp and operation matching lack process generation. Network events were absent. | Running before and after release. Readiness and drop count unknown. A timed drain has no final watermark. |
| [Guest loopback listeners](run.py), unprivileged ephemeral ports | TCP accept and UDP receive after delivery. No originating audit token or visibility before denial. | Bind and listen before release. A final queue check cannot detect dropped datagrams or guarantee a complete drain. |
| [Endpoint Security](https://developer.apple.com/videos/play/wwdc2020/10159/), separate root client with Full Disk Access and [entitlement](https://developer.apple.com/documentation/bundleresources/entitlements/com.apple.developer.endpoint-security.client) | Candidate for fork, exec, exit and file opens with [process audit tokens](https://developer.apple.com/documentation/endpointsecurity/es_process_t). AUTH pauses a covered operation for an ES decision. NOTIFY reports the ES result. Ordering against sandbox refusal and coverage of individual reads, socket calls and resolver results remain unproven. | [Subscription](https://developer.apple.com/documentation/endpointsecurity/es_subscribe%28_%3A_%3A_%3A%29) available since macOS 10.15. Require success and an initial event. [Global sequence](https://developer.apple.com/documentation/endpointsecurity/es_message_t/global_seq_num) on message versions above 4 detects gaps between client messages. It cannot detect ungenerated events or certify the tail after the last message. Final drain unknown. |
| [Network Extension content filter](https://developer.apple.com/videos/play/wwdc2019/714/), approved system extension with [filter entitlement](https://developer.apple.com/documentation/xcode/configuring-network-extensions/) | New TCP and UDP flows before the filter verdict. No flow exists for an earlier refusal or a cache-only lookup. Loopback coverage unknown. The optional [creator token](https://developer.apple.com/documentation/networkextension/nefilterflow/sourceprocessaudittoken) can differ from the source app token. | [Filter startup completion](https://developer.apple.com/documentation/networkextension/nefilterprovider/startfilter%28completionhandler%3A%29) signals provider readiness. Trial binding, loss counter and final drain unknown. |
| Independent guest tracing, no reviewed implementation or known supported build | Must pair socket, connect, send and resolver entry with return values across denial and cache hits. Process and parent generation support unknown. | Privileges, startup barrier, loss signal and final drain all unknown. |

## Decision for review

Keep the hosted checks for regression evidence. Adding flow metadata and
file events still leaves the pre-flow and resolver gaps. A VM changes
isolation without supplying those events.

Reopen feasibility only for a named independent source with documented
hooks on a pinned stock build, protections intact. Require a mapping from
each operation to its entry, outcome, process generation and stream
health. If an upstream denial prevents a downstream control, submit a
separate fixed probe design for review. Keep the policy unchanged.

Only after that review seek separate authorization for the [guest and
observer](VM.md), privileges and any probe change. Keep the workload
unprivileged. Require independent M05–M08 acceptance and fresh A/B on
the same main revision before [C](../../docs/bootstrap/sf-17/handoff.md)
can complete Q01–Q12. [D24](../../docs/decisions/D24-macos-qualification.md)
and the frozen Linux inventory remain unchanged. Withdraw this assessment
and its link to reverse the documentation change.
