# Offline acceptance harness contract

[SF-30](README.md) · [SF-31](../sf-31/README.md) · [SF-20 interface](../sf-20/cli.md)
· [Writer contract](../sf-28/README.md) · [Reconciliation](../sf-29/README.md)

## Isolation and roles

A trusted controller prepares inputs outside the observation window. Pin
source, candidate revision, binary bytes, case tree, observer, target OS,
architecture and filesystem. Record exact OS build, filesystem capabilities,
fixed clock, isolation configuration and subject preparation in the environment
manifest. Hash that manifest. Use a separate controlled store for raw evidence.
A source pin names the checkout under test, which may differ from the binary
revision. For synthetic trials pin the fixture repository revision.

Start each independent trial with empty protected state, no network, no
ambient provider, credentials, agent, subscription or executable discovery.
Never run fixture prose. Use fresh synthetic copies except within an ordered
journey. For SF-31 use clean public inputs. Give the candidate only the
normal public entry point, selected checkout handles and scoped workspace
authority. The harness and external observer must never inherit approval
from the candidate. Neither may alter the candidate's decisions.

Run the same suite as implementer and independent assessor using separate
environments and evidence stores. Validate the assessor's separation outside
the payload. A role label alone cannot prove independence. Reproduce SF-31
as a fresh maintainer using public instructions and no previous bindings.

## Trial lifecycle

1. **Calibrate.** In a separate disposable control run under identical
   restrictions, verify independent capture of directory enumeration,
   file reads, writes, process creation and network attempts including
   denied activity. Use synthetic sentinels only. Bracket the trial with
   controls and detect gaps, overflow and loss of observer coverage.
2. **Snapshot.** Record bounded relative entries, file identities, modes,
   existence, bytes and absence markers for source, destination and
   protected state separately. Keep host-specific values private.
3. **Drive.** Bind only the named inputs. Give explicit inspection consent
   in a test terminal. Capture redacted interaction, stdout, stderr and
   exit separately. Never submit an external plan or piped approval.
   Compare canonical plans at equal inputs. A changed layout changes the
   plan identity. A relocated checkout requires new local consent.
4. **Observe.** Require zero unexpected accesses, even if denied. Observe
   the entire process lifetime including teardown. A real prohibited event
   fails the candidate. Negative grading cases inject synthetic faulty
   evidence into the assessor only. Never induce a real unauthorized access.
5. **Prove.** Compare approved bytes and SF-28 phase records. Test matching
   preimages, diverging edits and recovery interruption on fresh copies.
   Use bounded test doubles for unsafe races. Require separate approved
   native evidence before claiming host write safety. Stop on missing
   controls. Never reverse a later edit.
6. **Assess.** Repeat with clean state and compare logical results,
   protected source integrity, denial traces and workload-specific readiness.
   Repeat both layouts for layout-independent SF-30 journeys. Aggregate
   required variants under one case ID. A variant failure fails that ID.
7. **Deliver.** Retain private originals under the approved retention
   policy. Review the redacted summary before any publication. Report
   scope, gaps, excluded targets, revisions and reversal. Invalidate
   dependent evidence on regression. Revert the affected increment and
   restore disposable state through SF-28 before discarding the trial.

## Trial setup and assessment tests

Apply [lifecycle defaults](../m15-shared/lifecycle.md) to each named variant.
For D36 assessor tests use fabricated prior records and a synthetic comparison
run, separate from the run being graded. For D37 reproduction checks use
a separately prepared maintainer transcript and the accepted SF-30 record.
Never require the current run to contain its own finished verdict, and never
accept these grading inputs as proof of real execution. The final rollup
occurs only after all observations have been collected.

## Evidence format

Use strict UTF-8 JSON with unique keys and no unknown fields. Reject
unsupported versions. Limit a run or record to 64 KiB and a matrix to
its exact expected count. For structured SHA-256 pins use SF-20 canonical
bytes. Use raw SHA-256 for binary and file bytes. The suite digest covers
the ordered array of complete definitions, by issue then fixture order.
The record runDigest binds the entire run document, including the fresh
run ID. Distinct runs must have distinct IDs. Validate every record against
the frozen case set and run, then check complete coverage by ID before
tallying. Never merge partial targets or reuse a partial run.

| Protected artifact | Required content |
| --- | --- |
| Environment | Runner, observer version, policy, target details and calibration evidence |
| Expectation | Digest of the complete pinned case including setup and outcome |
| Observation | Actual typed results per variation including stream status, exit and plan digests |
| Snapshots | Separate source, workspace and baseline manifests before and after |
| Trace | Access and denial events, positive controls and coverage intervals |
| Review | Sanitized diff, decisions, readiness, operation and reversal receipts where applicable |

Use only allowlisted codes and opaque digests in portable records. Do not
export paths, tokens, fixture text, raw content or identity material. Bind
reviewed redacted artifacts to the listed pins and verify the original
evidence privately. A digest alone cannot establish correct behavior.

## Verdict rules

Case outcome is the expected scenario behavior. For example, a synthetic
failure correctly rejected by the grader can yield a passed test. It must
never convert an actual prohibited action into a pass.

- **Passed** requires matching evidence, all required variants and controls.
- **Failed** records a mismatch or unexpected access. A denied attempt counts.
- **Blocked** means required evidence or target support is missing.
- **Not run** is outstanding work.
- **Not applicable** needs a prior reviewed exclusion pin. It never counts
  as passed. All IDs in the initial matrices are mandatory. Document a
  narrower scope separately without granting full-target status.

Reject invalid evidence before grading. Failure takes precedence over gaps.
Any remaining gap withholds qualification. Require complete passing runs,
matching independent results, verified separation, operator review and
native controls on the exact target. Record the accepted SF-30 assessment
digest as the SF-31 prerequisite and verify its binary, policy and target
compatibility before starting. No rollup authorizes a new action.
