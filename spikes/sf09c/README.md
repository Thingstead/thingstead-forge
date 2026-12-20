# SF-09C · Supervise a bounded test conversation

[Handoff](../../docs/bootstrap/sf-09/handoff.md) · [Wire profile](../../docs/bootstrap/sf-09/protocol.md) · [Cases](../../docs/bootstrap/sf-09/cases.json) · [Test workflow](../../.github/workflows/sf09c.yml)

This experiment drives the frozen twelve-frame conversation with a fixed fault responder. It accepts no plugin path, user command or downloaded code. The SF-09B peers remain test-stream implementations. Production execution stays disabled.

## Supervisor comparison

| Approach | Deadline and resource behavior | Decision |
|---|---|---|
| Blocking reads and a wait on the leader | A held pipe or a blocked write can outlive the deadline. The leader can exit with a descendant still alive. | Reject for this experiment. |
| Collect both pipes with communicate | Useful for a single bounded exchange. Buffering the full reply and stderr cannot enforce incremental limits or timed cancellation here. | Keep for short trusted build tools only. |
| Nonblocking POSIX selectors and a dedicated session | Share monotonic deadlines across writes and reads. Bound each stream, reap the leader and check the process group independently. Requires platform-specific ownership and containment. | Test this adapter on macOS. |

A process group tracks cooperative descendants. It cannot prevent an arbitrary plugin from escaping the group. SF-09D must evaluate actual backend enforcement, inherited permissions, image binding and deliberate escape resistance before any plugin mode can qualify. Windows needs a separate supervisor and job ownership strategy.

## Reproduce

Use a trusted checkout with the [SF-09A caches](../sf09a/README.md) and frozen Python environment. Run these checks on macOS with host networking denied. The unit tests use pipes and mocks without launching a responder.

```sh
export GOWORK=off GOTOOLCHAIN=local GOPROXY=off GONOPROXY=none UV_OFFLINE=1
uv run --frozen python -m unittest spikes.sf09c.test_supervisor spikes.sf09c.test_containment
uv run --frozen python -m spikes.sf09c.run
```

The runner first verifies built-in discovery. Exit 3 means backend unavailable. The read-only pull request workflow requires native execution and treats any missing guarantee as a failure. It uses a disposable hosted macOS machine, pinned actions and a dedicated preparation step. Acquire only the existing locked modules and bootstrap tools. No secrets or persisted checkout credentials are needed.

The hosted-runner label selects the test environment. The actual inner boundary is a deny-default macOS sandbox profile applied by the trusted bootstrap with sandbox_init_with_parameters. Probe it separately before launch. In each child, load the interpreter and standard library first, then apply and verify the policy before the first responder instruction. Require network denial and denied read and write access to a file outside scratch. Only the synthetic responder runs with this profile. The responder can use private scratch and inherited protocol pipes. Further executable launches are denied. D07 alone permits fork. The child gets isolated Python startup, closed inherited handles, an empty search path and no parent credentials. Failure to apply the profile stops the run. There is no unsandboxed fallback. The macOS facility is platform-specific and experimental.

## Reading the evidence

The runner emits a revision and environment header followed by one JSON record per scenario. Do not retain raw peer output. A successful transcript has 12 frames. Any failure discards all frames and preserves the first failure separately from cleanup.

| Case | Required observations |
|---|---|
| D01 | Each malformed variant fails with protocol. |
| D02–D03 | Accept 65,536 bytes before LF and 8,192 cumulative diagnostic bytes. One additional byte yields limit. |
| D04 | A truncated reply yields protocol. Empty premature EOF yields exit. |
| D05 | Stop initialization at 2 seconds. At 5 seconds cancel the hung invocation and allow 1 second of grace. Require the receipt marker. |
| D06 | Verify both ordered cancellation replies. Discard a late success and stop the exchange. |
| D07 | Observe a live grandchild in the launched group holding stdout, then check its absence after the 1-second shutdown deadline. |
| D08 | Crash after initialization. Validate a new session and an intact generation 1 catalog. |

After every scenario reopen both committed SF-09A databases, compare rows and file hashes and repeat discovery. The independent observer times the launch, cancellation and termination, checks PID and group absence and requires positive descendant evidence for D07. Allow 250 ms for startup and scheduling in external measurements. Internal budgets stay fixed at 30 seconds per session and 2 seconds for cleanup. Any survivor or unverifiable cleanup stops the job and quarantines its disposable runner from further cases. A separate alarm bounds the fixture if the host dies.

Keep target rows pending until the relevant run succeeds. Even a passing macOS test applies only to this synthetic adapter. Record exact timings and cleanup in the PR. Revert the experiment directory and its path-scoped workflow to withdraw it. No migration or release is involved.
