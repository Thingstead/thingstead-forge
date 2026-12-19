# D06 · Give each workspace one active coordinator

Accepted · 19 December 2026 · P05, P07, P08, P11

**Context.** A local client, an always-on organization service and a remote worker may see the same request more than once.

**Options.** Independent writable replicas support offline actions but create conflicting grants and deployment risk. One logical writer simplifies authorization and recovery, at the cost of pausing shared mutations during outages.

**Decision.** Serialize state transitions in the workspace database. Allow multiple processes behind that authority with transactions, expiring leases and fencing. Remote users can draft offline. Brokers recheck permissions and external effects at publication.

**Validation.** Disconnect a worker after a release is accepted but before its acknowledgement. Require reconciliation without a duplicate release. Revisit if disconnected collaborative execution becomes a core requirement.
