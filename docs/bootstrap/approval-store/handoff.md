# STEAD implementation handoffs

[Specification](README.md) · [Fixtures](cases.json) · [Method](../../METHOD.md)

These are internal work packages. No new backlog IDs or deployment rights.
Start from a reviewed SHA with explicit implementation authorization. Use a
clean branch and failing tests first. Independent assessment repeats each
assigned case on the candidate SHA and records backend, mode, injected fault,
expected and actual results, audit references, cleanup and omissions.
Run the frozen bootstrap checks, backlog preview and affected Go tests.
Stop for review before any dependency, privilege, trust or infrastructure
change. A governance proposal cannot authorize a live test.

| Cases | Specify | Translate | Execute | Assess | Deliver |
|---|---|---|---|---|---|
| I01–I08 | Resolve human accountability | Protected bindings and delegation graph | Implement pure policy checks with fake principals | Test both modes, aliases, cycles and tenant isolation | Decision reasons and no-write evidence |
| E01–E08 | Preserve the exact reviewed tuple | Immutable objects and presentation digest | Implement submit and decide after I | Mutate all eight files, notes and challenge inputs | Reproducible presentation and denial receipts |
| C01–C08 | Spend an approval once | Transaction port and unique version key | Implement claims and revocation after E | Race clients and inject lost commits | Claim receipts and rollback evidence |
| J01–J08 | Recover interrupted effects | Intent, ownership generation and readback | Connect C to the synthetic publisher | Reconcile partial, stale and unknown outcomes | Journal and held-operation evidence |
| R01–R08 | Prove durability | Separate local and shared adapters | After J and dependency review run disposable restart trials | Repeat common cases and backend-specific failures | Backend comparison and restore report |
| P01–P08 | Restrict publisher access | Fake signer, token broker and download observer | Exercise provider responses after J with no real credentials | Recheck scope, expiry, revocation and downloads | Synthetic receipts and a live integration gap list |

R and P may proceed independently after J. Require both before proposing a
disposable integration. Revert an unshipped increment with its fixtures and
discard synthetic data. Preserve journal and evidence on any real incident.
