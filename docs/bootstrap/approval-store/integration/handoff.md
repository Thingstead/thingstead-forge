# SF-08D · STEAD handoffs for disposable integration

[Method](../../../METHOD.md) · [Architecture](README.md) · [New cases](cases.csv) · [Replay](replay.json)

Each row is a separate proposed implementation PR. Start only with maintainer
authorization on a reviewed base. Record the exact source and input digests,
write failing controls first, then implement the smallest scoped change.
An independent assessor rebuilds and repeats the assigned cases from a clean
environment on the candidate SHA. The maintainer reviews discrepancies and
receipts before the next gate. Delivery here means a reviewed evidence packet.

| Gate | Specify | Translate | Execute | Assess | Deliver |
|---|---|---|---|---|---|
| X1 | After R and P, bound the offline lab | Review toolchain locks, isolation and resource graph | Add optional dev/aspire host, headless driver and inert probes | X1-01–X1-08 in both launch paths, including failed startup | Dependency assessment, graph, denial and teardown logs |
| X2 | After X1, preserve the reviewed tuple across clients | Map internal/approval transactions to SQLite and PostgreSQL | Add lab-only Go service, migrations and immutable evidence adapters | X2-01–X2-08 with independent database and object inspection | Schema, concurrency traces and reopen receipts |
| X3 | After X2, isolate publisher authority | Specify broker, fake remote and observer process identities | Connect test-only processes to the durable journal | X3-01–X3-08 with independent request counting and writer exit proof | Redacted effect ledger and observation comparison |
| X4 | After X3, preserve all 48 outcomes | Freeze scope and expand every variation before launch | Drive the service graph through a test client | Compare all 166 base cells plus variations against the parent oracle and inspect negative controls | Per-case receipts, coverage diff and unresolved gaps |
| X5 | After X4, prove recovery under interruption | Review kill barriers, restore points and primary fencing | Add confined supervisor and disposable replica trials | X5-01–X5-08 plus rerun X4 on the final SHA | Timeline, epoch and watermark evidence, cleanup and qualification recommendation |

Run the [contributor checks](../../../../CONTRIBUTING.md) and relevant Go tests
on every change. Record exact commands and versions for each new lab target.
Stop before adding dependencies, access, infrastructure, contracts or runner
permissions without review. A missing backend, failed control, changed pin or
unexplained difference blocks advancement. Repeat affected downstream gates
after changes. Revert the scoped increment and dependent changes in reverse
order, destroy synthetic state and retain sanitized failure evidence. Feed
lessons back as proposals only. No handoff grants release authority.
