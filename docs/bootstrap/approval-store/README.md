# Protected approval store · implementation specification

**Proposed under [D25](../../decisions/D25-approval-store.md) and [#55](https://github.com/Thingstead/thingstead-forge/issues/55).**
Baseline `ae293c8`. This internal release pilot defines no public API or new
workspace setting. It grants no approval. Keep the [SF-08C](../../../tools/sf08/REHEARSAL.md)
checks and [SF-08D simulator](../../../tools/sf08/SIMULATOR.md) unchanged.
D23 adoption, D25 adoption, deployment access and authorization for a specific
release are separate decisions.

Start with [the six STEAD handoffs](handoff.md). Use [the fixture catalog](cases.json)
for conformance and [the publisher design](publisher.md) for GitHub integration.
See the [X1–X5 integration plan](integration/README.md) for proposed service-level acceptance.

## Boundary

A trusted service outside the candidate checkout resolves scope, authenticates
callers, presents evidence to a human and gives one writer a recoverable claim.
Keep the Go domain independent of SQL, GitHub and the CLI. Proposed ports are
identity and policy resolution, trusted time, immutable objects, transactional
records, remote readback and a restricted effect broker. Inject deterministic
fakes first. No package, persistent driver, network listener or key is approved
by this specification.

Use opaque, non-recycled IDs and a server-resolved scope of installation,
tenant and stable repository ID. Include the GitHub host in repository identity.
All foreign keys and lookups enforce scope. Reject an inaccessible and an
absent record identically. Keep the version lock unique across ownership
transfers on that host even when tenant or installation changes.

| Binding | Submitter | Required human |
|---|---|---|
| Personal repository, explicitly enrolled individual | Authenticated preparation worker delegated by the owner | The enrolled owner confirms after independent verification |
| Organization repository or organization policy minimum | Authorized human or worker with a verified human sponsor | A different eligible human outside the initiating delegation chain |

Use stable issuer and subject pairs mapped to accountable humans. Validate each
delegation link, scope, validity and audience. Reject cycles, ambiguous aliases,
shared accounts, direct self-approval and approval by the builder, verifier or
publisher. An owner who initiated work may approve a separate worker submission
only in individual mode. The machine owner remains the local trust root.
No binding, no eligible reviewer or unreadable policy means no dispatch.
A candidate cannot choose policy. Thingstead remains in organization mode.

## Exercise Increment I locally

Run `go test -count=1 -v ./internal/approval` from the repository root.
The tests use synthetic identities and trusted time. The internal Go function
`approval.Evaluate` expects a resolver to authenticate both actors and supply
one current binding for the exact host, installation, tenant and repository.
The resolver also supplies the complete delegation chain for this submission.
Each worker needs one valid incoming link for the submission audience. Links
can arrive in any order and expire at the stated Unix second.

For example, when Ari delegates to W, the result preserves W as submitter
and Ari as initiator. In individual mode Ari can confirm. In organization
mode even Ari's second login fails the distinct-human check. If Bo is an
eligible independent reviewer, Bo can confirm.

| Result | Meaning at this stage |
|---|---|
| `approved` | The identities satisfy policy. Evidence checks and a human decision remain separate. |
| `reject` | The binding, sponsorship or supplied reviewer fails policy. Missing and foreign bindings return the same reason. |
| `hold` | Trusted facts or a suitable reviewer are unavailable. Never switch to individual mode to proceed. |

Only successful results carry identity details. The evaluator has no clock,
storage or network access and creates no claim or audit record. The CLI and
publication simulator do not call it. Authentication, evidence verification
and durable recording remain outside this increment.

## Exercise Increment E locally

Run `go test -count=1 -v ./internal/approval` for the identity and evidence
cases. Start with an empty in-memory `ReviewStore` for each trial. Supply
the eight original files, freeze, observation and exact notes separately
from the trusted verifier's pins. Only the synthetic test resolver can
supply the protected facts in this exercise. Never derive the trusted
pins from a submission in a real adapter.

1. **Submit.** W submits for Ari with key K. After identity checks and
   verified readback, the pending receipt identifies the request and exact
   presentation. Retrying K returns the same receipt. A partial upload
   waits. A changed file or different notes under K fail review.
2. **Review.** Check the presentation bytes including the final LF. Resolve
   the notes and other evidence by digest. In individual mode Ari reviews
   W's submission. In organization mode Bo reviews it. The named reviewer
   must authenticate against this request, presentation and challenge.
3. **Decide.** Reload current policy and evidence before accepting a grant
   or denial. A change to the reviewed tuple requires a new presentation.
   A denial stays terminal even if a later confirmation requests approval.

The pilot qualifies a principal by URL query escaping its issuer and
subject separately and joining them with a colon. To reproduce the
delegation digest, sort links by qualified recipient and encode each
with `from`, `to`, `audience`, `issuedAt` and `expiresAt` in the canonical
array. Scope is checked on every link and appears in the presentation.
The Go encoding test uses a fixed request ID and a digest computed
independently with the Python rehearsal encoder.

The model trusts synthetic authentication, qualification and object
readback results. It cannot establish those facts itself. Discarding the
store ends the trial. A receipt confers no release authority. Durable
storage, restart recovery, version claims and publisher effects remain
outside this exercise.

## Exercise Increment C locally

Run `go test -race -count=1 -v -run '^TestC0[1-8]' ./internal/approval`
to exercise claims in both modes. Each trial starts with an empty review
store. Enroll the publisher and set the protected binding generation before
submitting evidence. Use the decision returned by Increment E.

1. **Claim.** Open a client with `store.Claims("")`. Supply the authenticated
   publisher, request and decision IDs, a stable operation key, current
   evidence and a fresh remote observation. The version belongs to the
   host, stable repository ID and tag across tenant or installation changes.
   A successful transaction reserves the version, consumes one grant,
   creates one operation and records the receipt together.
2. **Recover.** At time 199 a grant expiring at 200 can be claimed. Retry
   the same key after a lost response to recover the original operation.
   A new claim at 200 fails. Inspect the reservation, consumption, operation
   and receipt counts together with `InspectClaims` in the test harness.
3. **Revoke.** The reviewer can withdraw a grant with a reason. Revocation
   before claim prevents consumption. Revocation after claim blocks further
   work and preserves the reservation and its history.

For rollback tests inject a failure after `reserve`, `consume`, `operation`
or `receipt`. Each leaves all four counts at zero. With `lost_response`
the commit survives and all four counts are one. The in-memory model
supports fresh clients against a surviving store. Discard the store after
the trial. Persistent recovery belongs to Increment R. No remote writes
or release credentials are involved.

## Exercise Increment J locally

Run `go test -race -count=1 -v -run '^TestJ0[1-8]' ./internal/approval`.
Start from an Increment C claim. The synthetic publisher models one draft,
five uploads in sorted asset path order, one tag and a visibility change.
No GitHub account or release credential is involved.

1. **Begin** records the intended effect under a stable key before a write.
2. **Send** checks current authority and writer generation again. A lost
   response leaves the outcome uncertain. Keep the key and reservation.
3. **Reconcile** checks the remote result against the reviewed operation.
   For example, after an upload timeout, confirm a completed matching
   asset by its ID and bytes. Leave an incomplete starter asset in place
   and hold the operation. Never delete it or retry blindly.

For a crash before draft creation, prove the old writer stopped, no request
is in flight and the draft is absent. Only then transfer ownership and
resume the original intent. Lease expiry alone cannot establish those facts.
A stale generation cannot append an intent or send a write.

After visibility changes, exact readback records one publication receipt.
The release still awaits independent observation. The journal and remote
are in memory. Discard both after the trial. These tests cover interrupted
commands while the store survives. Increment R covers durable recovery.

## Records and invariants

| Record | Required fields and constraints |
|---|---|
| Binding | Scope, repository name and owner, mode, protected membership source, policy revision, trusted verifier and publisher revisions, active generation. Changes suspend affected work. |
| Request | Scope, request ID, submission key, submitter, initiating human and verified delegation, immutable tuple and presentation digest, evidence references, created time. Unique submission key per scope and principal. |
| Decision | Request ID, unique decision ID, authenticated human and proof reference, tuple digest, binding revision, grant or denial, issued and expiry times. One terminal decision per request. Append revocation separately. |
| Operation | Operation ID, scope, unique decision ID, unique host/repository ID/tag, claim key, tuple digest, state, ownership generation, remote release and asset IDs. Never reuse a spent decision or version. |
| Journal | Operation ID, monotonic sequence, generation, effect key, intended inputs, time, result and remote proof. Unique intent per operation and effect. Append attempts and confirmations without rewriting history. |
| Observation | Operation and release IDs, observation key, stable URLs, hashes, test and cleanup evidence, result, incident and supersession links. Unique observation key per operation. |

**Tuple.** Bind scope and repository name, protected full commit, exact tag,
ordered targets, three archive names, manifest and checksum list, all five
lengths and SHA-256 values, recipe, build and qualification pins, accepted
observation, freeze and exact notes digests, policy and trusted code revisions.
The first inventory is unsigned Linux x64. Verify [all eight files](../../../tools/sf08/FREEZE.md)
against independent pins. Reject duplicate keys, ambiguous filenames, mutable
references, unexpected files and noncanonical encodings. Keep original bytes
including trailing LF. Never serialize an object again to recover a file hash.

For the pilot, encode the presentation as a versioned object using the
[SF-08A canonical encoder](../../../tools/sf08/candidate.py) rules with fixed
field names, integer byte counts, ASCII identifiers and ordered arrays.
Hash the exact presentation bytes once
and store them. Show the human identity chain, scope, tag, revision, targets,
notes, checks, digests and expiry. Require fresh authentication bound to the
displayed digest and a single-use challenge. A digest alone proves no identity.

### Internal presentation format

Use the following closed field sets for the first conformance driver. These
are fixture conventions, not a public wire format. Require every field.
Reject unknown fields, nulls, floats, duplicate entries and noncanonical
bytes before comparing digests.

| Object | Fields |
|---|---|
| Presentation | `version` (integer 1), `scope`, `requestId`, `submitterId`, `initiatorId`, `delegationSha256`, `policyRevision`, `verifierRevision`, `publisherRevision`, `expiresAt`, `release` |
| Scope | `host`, `installationId`, `tenantId`, `repositoryId`, `repositoryName` |
| Release | `commit`, `tag`, `targets`, `files`, `freezeSha256`, `observationSha256`, `notesSha256` |
| File | `path`, `bytes`, `sha256` |

Use nonempty strings for IDs, including decimal GitHub IDs. Use the
protected, fully qualified principal IDs for submitter and initiator.
Represent direct submission by the digest of the canonical empty delegation
array. Use integer UTC seconds for expiry, positive integers for lengths,
lowercase 64-digit hex for SHA-256 and full Git commit IDs for code revisions.
Use `["linux/amd64"]` for targets. File paths match the exact freeze keys,
five under `assets/` plus the recipe and two target-prefixed records.
Sort all eight by ASCII path. Resolve all digest references before use.

## Commands and transaction boundaries

Each command accepts an authenticated context and idempotency key. Bind
that key to scope, principal, command and input digest. Return the same
receipt for an authorized identical retry. Reject different input under the
same key. Recheck read access before returning receipts. A receipt never
reopens a decision. Use UTC server time with an exclusive expiry. Halt on
uncertain time, unavailable membership or missing evidence.

1. **Submit** finalizes private immutable objects only after length, digest
   and durable readback checks. Commit the request and object references
   together. Collect unreferenced uploads only after the recovery retention
   period. A missing object blocks use. Never accept a rehearsal as live proof.
2. **Decide** reloads the binding, evidence and presentation. Atomically
   consume the challenge and append the grant or denial. A denied request
   requires a new submission. **Revoke** serializes against claim, appends
   the reason and disables further effects even for a consumed grant.
3. **Claim** refreshes remote main, tag, drafts, releases and evidence.
   In one serializable transaction lock binding and decision in that order,
   validate snapshot freshness, generation, current membership and
   `issued <= now < expires`, then claim the version, consume the decision,
   create the operation and record its receipt. Uniqueness or serialization
   failure rolls everything back. Retry only after refreshing all checks.
   If commit acknowledgement is lost, look up the original key first.
4. **Begin effect** rechecks ownership, authorization, pins and remote state.
   Commit intent before sending. **Confirm effect** appends independent
   readback against exact IDs, bytes and visibility. Never hold a database
   transaction across GitHub I/O. An uncertain write enters reconciliation.
   Resume a missing effect only after proving absence and stopping the old
   sender. A lease timeout alone is insufficient. No blind retry.
5. **Observe** appends evidence independently of writer access. Confirmed
   visibility is published, not yet verified. A failed check preserves
   evidence and withdraws the recommendation. Require a new version for
   changed bytes. Read-only reconciliation and warnings survive revocation.

The normal sequence is pending → approved → claimed → staged → published
→ observed. A rejection leaves prior state unchanged. A denial is terminal.
A hold blocks writes without freeing a reservation. A warning preserves
publication history. There is no remote exactly-once guarantee. When ownership
or readback cannot be proven, prefer a stopped operation to duplicate writes.

## Persistence and recovery

Run the [Increment R qualification](recovery.md) to exercise the disposable adapters.

Evaluate SQLite on one host with a restricted writer, local disk and private
files. Sync staged bytes, atomically install without replacement and sync the
parent before referencing them. Evaluate PostgreSQL with serializable claims
and versioned private objects for shared deployments. Confirm object version
and digest before linking it. Test both using the same contract. No network
filesystem for the local writer. No production backend is selected here.

Back up the database, objects and independent append-only audit history.
Restore with dispatch disabled. Reconcile spent IDs, version reservations,
journal watermarks, open intents and GitHub readback before issuing credentials.
Missing history, split ownership or an unverifiable backup keeps dispatch
disabled. Drain and fence old writers on migration. Never carry an unused
grant to a new policy binding. Require an approved retention and deletion
schedule before deployment. Export only redacted receipts. Imported receipts
have no authority.

## Fixture protocol

Run `uv run --offline --frozen python tools/check.py` from the repository root.
This checks catalog structure, safety invariants and handoff coverage only.
A future driver must run each variation in a fresh namespace with independent
assertions on transaction records, object bytes and the fake remote's event log.

- Use fictitious tenant T, installation L, repository 17, owner Ari, second
  maintainer Bo and worker W. Use distinct verifier and writer principals.
  The organization default is W sponsored by Ari with Bo approving. The
  individual default is W sponsored by Ari with Ari approving. Use logical
  time 100, issuance 90 and expiry 200 unless overridden.
- Generate the five assets and three private files from the inert
  [fixture](../../../tools/sf08/rehearsal.py). Use a separate fake trust root
  for valid test evidence. No test record may enter a live namespace.
  Begin at the minimum valid prerequisite state in each setup. Run each
  listed alternative independently. Use real restart boundaries for recovery.
- Scopes `personal` and `organization` select individual and organization
  policy respectively. Run each on both backends. Scope `both` runs on each
  backend in every applicable mode. Local and shared select backend-specific
  probes. Claims count occupied versions
  for the subject operation, including prior externally recorded claims.
  Effects count cumulative fake mutations, including preloaded effects and
  incomplete uploads. Reads, credentials and local journal entries count zero.
  The eight effects are draft, five uploads, tag and visibility. Compare
  result, counts and proof together. Never count a skipped case as passed.


### Conformance receipt

Each backend driver emits one JSON record per variation. Use the fixture ID,
mode, backend, variation and attempt as the test identity. For example, a
synthetic C01 run should produce this summary.

```json
{"id":"C01","mode":"organization","backend":"shared","variation":"retry","attempt":1,"result":"claimed","claims":1,"effects":0,"consumptions":1,"synthetic":true}
```

Compare the result and exact counts against the catalog. Derive the counts
from independently inspected rows and the fake remote. Retain a private
transcript keyed by the test identity to demonstrate the case-specific
proof and cleanup. A summary alone cannot pass a case. Normalize only
run-specific times and opaque IDs when comparing backends. Preserve
identity equality, sequence order, expiries and all input digests.
