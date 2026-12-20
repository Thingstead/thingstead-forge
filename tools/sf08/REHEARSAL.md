# SF-08C · Rehearse a protected promotion

[STEAD handoff](../../docs/bootstrap/sf-08/handoff.md) · [G01–G08](../../docs/bootstrap/sf-08/cases.json) · [D23](../../docs/decisions/D23-preview-integrity.md) · [SF-08B handoff](README.md#protected-handoff)

## Run the local exercise

Use the prepared Python environment in a trusted checkout. The driver creates
one synthetic Linux-only handoff in memory. It takes no release inputs, reads
no credentials and provides no live publishing adapter.

```sh
uv run --offline --frozen python -m unittest -v tools.sf08.test_rehearsal
uv run --offline --frozen python -m tools.sf08.rehearsal
```

The fixture adapts the [Linux example](../../docs/bootstrap/sf-08/examples/linux.json).
Its archive bytes and review records are inert markers. The B-shaped object
uses the same asset paths, targets, revision, exclusions, evidence digest and
freeze flags as the [verifier](verify.py). No executable or production decision
is generated. The injected logical clock and identities make the exercise
repeatable. Its output cannot stand in for a reviewed B freeze.

## Approval workflow

1. **Read-only assembly and assessment.** The independent verifier checks the
   actual files and evidence before a maintainer accepts B. Keep candidate
   jobs, pull requests and forks away from publication authority. This
   exercise starts with synthetic evidence after that boundary.
2. **Detached review.** A trusted service outside the candidate supplies the
   repository, branch, event, requester and current policy. It looks up
   decisions by unique identity. Require a named, distinct maintainer, policy
   revision, expiry and revocation state. Bind the tag, full source revision,
   target set, recipe, freeze bytes, evidence, release notes and every managed
   basename, size and SHA-256. The freeze also pins build and qualification
   records. Those records stay private.
3. **Separate publisher.** Under a single lock, recheck current authority
   and recompute the inventory from immutable bytes. Reject missing, changed,
   duplicate and additional inputs. Reserve the repository and tag once,
   consume the decision once and record those same five assets and notes.
   Never rebuild or execute candidate code. A rejected request adds only a
   fixed reason to the audit log.
4. **Stop.** A real publisher requires separately reviewed protected code,
   authenticated inputs, a trusted clock, durable atomic reservation and
   single-use state shared across workers. The in-memory lock covers threads
   within one recorder. It cannot handle crash recovery or coordinate hosts.
   SF-08D must reconcile uncertain outcomes before retry, verify the staged
   release and observe downloads. Live access requires explicit authorization.

## Expected rehearsal log

| Case | Observation |
|---|---|
| G01 | Offline run succeeds with socket creation and subprocess launch disabled by the test. |
| G02 | Pull request, fork, wrong repository and untrusted branch leave no records. |
| G03 | Candidate policy, obsolete policy, self-approval and unknown approver fail. |
| G04 | Missing, revoked, expired or mismatched decisions fail without echoing input. |
| G05 | Each tuple mutation, including each of eight pinned files, invalidates the decision. |
| G06 | Mutable references, byte buffers, duplicate entries and rebuild requests fail. |
| G07 | A pre-existing reservation survives. Two independent decisions racing for one tag produce one winner. |
| G08 | One exact recording survives replay with the original revision, assets and notes. |

The final command prints a receipt like this one.

```json
{"assetCount": 5, "audit": ["recorded", "decision consumed"], "next": "stop before live authorization", "publication": false, "recordings": 1, "synthetic": true, "targets": ["linux/amd64"]}
```

Exit discards all simulated state. To withdraw the exercise, remove the
driver, tests and this guide together. There is no remote tag, upload or
live approval to undo.

See the [SF-08D publication proposal](PUBLICATION.md) for the durable handoff, recovery rules and independent observation plan.
