# SF-17B · Independent observation controls

[Decision D24](../../docs/decisions/D24-macos-qualification.md) · [M05–M08](../../docs/bootstrap/sf-17/cases.json) · [STEAD handoff](../../docs/bootstrap/sf-17/handoff.md) · [Preflight](../sf17a/README.md)

The hosted experiment measures the controls available to an unprivileged
observer. It never launches Forge or grants admission. A successful command
can report **pending** coverage. Do not use it as evidence of zero attempts.

## Reproduce

Run the synthetic tests in the locked environment. These require no listener
or live log access.

```sh
uv run --offline --frozen python -m unittest -v spikes.sf17b.test_observation
```

Run the native experiment only on an authorized disposable ARM64 runner
using the [existing job](../../.github/workflows/sf09c.yml) and its prepared
dependencies. Use the independently reviewed image tuple for a replay. A
tuple obtained from the running job only describes the current environment.

```sh
.venv/bin/python -m spikes.sf17b.run "$EXPECTED_SHA" "$EXPECTED_IMAGE" "$EXPECTED_IMAGE_VERSION"
```

The harness repeats A on the same clean revision and verifies the policy
digest before each trial. Review A's build, tools, host and cleanup record
alongside B. Retain only the structured results. Revert the new directory
and its workflow step and trigger together to withdraw the experiment.

## Assess the evidence

- **M05** uses a compiled fixed control and two ephemeral IPv4 loopback
  ports. A host-side parent verifies the live sandbox before releasing
  the child. A kernel log predicate selects only sandbox denials for the
  single-use executable name. Match the PID, release-to-reap time interval,
  operation and exact port or fixture path. Discard raw messages. A refusal
  at socket creation may leave no endpoint-specific event.
- **M06** requires one TCP connection and one UDP message from the allowed
  sibling, followed by zero arrivals from either confined sibling. Repeat
  the denied trial with the event stream disabled. The listener proves
  delivery only. The disabled trial must never establish observer coverage.
- **M07** expects the fixed probe to read the fixture, write and read scratch,
  and receive permission errors for private reads and fixture writes. The
  parent compares before and after hashes and checks scratch independently.
  A policy query or matching hash cannot establish the occurrence of a
  denied operation. Inspect the independent events separately.
- **M08** injects delayed policy, event loss, missing process identity and
  silence into synthetic evidence. Never delay enforcement on a real child.
  Missing prerequisites or unexpected exits stop the run. Quarantine any
  observed violation or uncertain cleanup and preserve sanitized evidence.

## Where the hosted experiment stops

The stream has a bounded startup wait and a bounded diagnostic drain.
Process liveness does not establish subscription readiness. No trusted loss
counter or end-of-session watermark is available here. Unavailable, omitted,
redacted, late or differently formatted events cannot count as observations.
The confined probe asks only about `localhost`. Its result distinguishes
loopback, denial and unavailability. A local answer can come from cache and
cannot prove independent resolver visibility. Unexpected resolver errors
fail the control.

M05 and M07 therefore remain pending. Before SF-17C can admit the CLI,
require a separately reviewed observer with before-launch readiness,
loss accounting, PID and descendant correlation, resolver, connection,
datagram and filesystem visibility through teardown. Repeat the controls
on the same main revision and policy. If the hosted runner cannot provide
these guarantees, propose the disposable ARM64 VM and external observer
for separate review. No new privileges or infrastructure are assumed.

See the [disposable VM and observer proposal](VM.md) for the next capability test.
