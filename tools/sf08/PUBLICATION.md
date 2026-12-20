# SF-08D · Protected preview publication and observation

**Architecture proposal for [#8](https://github.com/Thingstead/thingstead-forge/issues/8).**
Baseline `6faf39e`. This defines the next implementation handoff under
[D23](../../docs/decisions/D23-preview-integrity.md). No publisher, credentials,
reservation, tag, freeze or release are created. The first implementation
uses a fake remote and synthetic bytes only.

## Specify · what a user can trust

A user following the release links must receive the exact five files a
maintainer approved. A separate observer must prove the downloaded CLI
works offline and the downloaded offline source builds with empty caches.
Report publication and successful observation as two different facts.

The scope is one unsigned Linux x64 alpha. Exclude Windows and defer macOS
to [SF-17C](../../docs/bootstrap/sf-17/handoff.md) and a new inventory.
Changing targets, signing, repacking or rebuilding invalidates the handoff.

## Translate · separate authority from candidate bytes

| Component | Inputs and authority | Output |
|---|---|---|
| Independent verifier | Read-only protected main, retained rehearsal and reviewer pins | [B freeze](FREEZE.md) after named acceptance of the exact observation digest |
| Protected store | Immutable objects by digest, trusted clock, external policy, authenticated requester and distinct named approver | Reviewed decision and durable operation journal |
| Publisher | Separately reviewed code pinned outside the candidate, read-only object access and narrowly scoped release writes | Draft, exact tag and prerelease receipt |
| Download observer | Public links and independent read-only records, no publishing credentials | New evidence and observation receipt |
| Maintainer | Verified receipts and incident procedure | Separate release and observation entries on #8, or warning and correction |

**Preconditions.** Record the governance outcome and independent checks,
then qualify and retain the resulting protected main SHA. Complete the
[protected handoff](README.md#protected-handoff). Store all eight files,
the exact freeze, accepted report, reviewer records and notes privately
before the short-lived rehearsal expires. Check availability and retention
through observation and incident review. Expiry or drift blocks promotion.
The [C recorder](REHEARSAL.md) and public dispatch inputs cannot grant authority.

**Decision.** Require a fresh, authenticated, single-use decision binding
the repository ID and name, protected source SHA, unused tag, ordered
targets, recipe, freeze, accepted evidence, exact notes, and each managed
basename, byte count and SHA-256. Include policy revision, unique decision
ID, requester, approver, expiry and revocation status. Pin the publisher
revision in trusted policy. Hash original bytes, including final line feeds.
The freeze and report use different JSON spacing from compact technical
pins. Compare against independently stored digests. Solo governance review
does not waive C's distinct approver rule. Stop if no eligible pair exists.

**Deployment boundary.** Propose an independently controlled release service
with a transactional store and a single-repository GitHub App installation.
Only the service can obtain a short-lived Contents write token. Keep the
installation key and tokens out of Actions jobs consuming candidate code.
The service accepts only an authenticated protected-main request and opaque
decision ID. Resolve all other inputs from trusted records. No shell, build,
checkout, archive extraction, hooks or user-supplied upload URL in the writer.
Restrict its API client to the selected repository and release operation.
[GitHub's release API](https://docs.github.com/en/rest/releases/releases)
can require additional workflow permissions for some targets. Stop on that
condition. Never broaden the credential automatically.

On 20 December 2026 the repository reported no deployment environments,
only an active branch ruleset and immutable releases disabled. Review the
service, credential custody, exclusive tag and release writers, bypass
controls, protected tag creation and [immutable releases](https://docs.github.com/en/code-security/concepts/supply-chain-security/immutable-releases)
before live use. Immutability still permits notes edits and automatically
adds an attestation. Review that behavior separately. An environment gate
alone cannot enforce single consumption or prevent another writer.
Keep live mode blocked until effective protections and the actual tag
visibility sequence have been demonstrated in an approved disposable repo.

## Execute · one operation per repository and tag

1. **Validate.** Resolve protected main and current policy independently.
   Verify caller, approver, time, decision, notes and the full frozen set.
   Recompute all hashes and lengths. Check remote tags, drafts, releases
   and private reservations. Reject a pre-existing identity before writes.
2. **Reserve.** In one serializable transaction uniquely claim repository
   and tag, consume the decision ID once and create the operation record.
   Store the approved tuple digest, policy, actor identities and operation
   ID. Concurrent requests get the existing receipt or a conflict. A crash
   never returns the decision to the unused pool.
3. **Stage.** Create a draft prerelease with the exact tag, explicit full
   commit SHA, fixed title and approved notes. Disable generated notes and
   latest promotion. Persist the returned release ID. Upload exactly the
   Linux distribution, ordinary source, offline source, manifest and
   checksum list. Paginate the asset list and read back actual bytes by ID.
   Compare names, counts, sizes, hashes, notes, flags and intended target.
   Exclude host-generated source links. Private evidence stays out of assets.
4. **Bind the tag.** A draft may have no Git ref. After staged verification,
   require continued absence and create the approved lightweight tag once,
   without force, under the same reservation. This can expose the tag before
   the release and trigger tag workflows. Require explicit approval of that
   visibility and review downstream triggers first. Verify the actual ref
   resolves to the approved SHA. GitHub ignores the requested target when
   the tag already exists. Never adopt an unrelated tag.
5. **Publish.** Recheck all authority, staged content and the remote tag,
   then change only this draft's visibility. Read back the release ID,
   prerelease status, tag, notes, asset IDs and advertised URLs. Record
   publication time and receipt. Drop write credentials before observation.

### Recovery rules

Journal each intent before sending it and its result after readback.
Serialize all effects through one writer with an ownership generation.
On failover, establish that the previous writer cannot issue more requests
before resuming. A lease timeout alone cannot fence a remote API call.
Recheck main, policy, expiry, revocation and ownership before every write.
A local transaction cannot make GitHub writes atomic.

| Ambiguous outcome | Required response |
|---|---|
| Draft creation timed out | Inspect all drafts and releases. Resume only with proven operation ownership and exact identity. An unprovable match requires manual review. |
| Upload lost its response | Read the named asset back. Record an exact completed match. Retry only a confirmed missing upload after excluding an in-flight write. A duplicate, conflicting or [incomplete starter asset](https://docs.github.com/en/rest/releases/assets) stops the operation. |
| Tag creation or publication timed out | Inspect the actual ref, release ID and visibility. If already published, proceed to observation. If only the tag exists, preserve it and reconcile the same draft. Never issue a second creation blindly. |
| Authority changed or remote state is uncertain | Halt writes, retain the reservation and evidence and escalate. Read-only discovery and warning remain available even if the decision expired. Never delete, overwrite or retag automatically. |

## Assess · verify what users received

Start a fresh read-only job from a trusted verifier revision. Fetch all five
advertised HTTPS downloads into empty storage without credentials. Constrain
redirect destinations and byte counts. Record stable public URLs, lengths,
hashes and timestamps without signed redirect parameters. Reject missing,
extra, partial or altered assets against independent approval **before**
extracting anything. An adjacent checksum list can be replaced too.

Restore only `recipe.json`, `linux_amd64-build.json` and
`linux_amd64-qualification.json` from the independent store. Reconstruct
the eight-file layout with the five fresh downloads under `assets/`.
Repeat [B](README.md#sf-08b--independent-offline-acceptance) with the original
pins on disposable native Linux x64. Compare command outcomes, controls,
inventory and cleanup. Preserve a new report digest because timings vary.

The [current verifier](verify.py) checks current main. If main advanced,
block the success claim. A separately reviewed observation-only entry point
must bind the historical source checkout to the release and approved SHA,
keep trusted verifier code separate, and have no freeze or write path.
Never change B's main check or use rehearsal mode to bridge this gap.

| [Case](../../docs/bootstrap/sf-08/cases.json) | Required synthetic proof before live authorization |
|---|---|
| O01 | Change a name, count, size, note or tag target. Every mismatch blocks visibility. |
| O02 | Crash before and after each effect. Race two workers, lose responses and exercise incomplete uploads. Require one operation and no replacement. |
| O03 | Fetch all five advertised files afresh. Assert exact destinations, lengths and independent digests. |
| O04 | Substitute an archive and checksums together. Assert rejection before extraction or launch. |
| O05 | Repeat V01–V08 with the downloaded Linux distribution, including denied network controls and all demos. |
| O06 | Repeat S05–S08 on downloaded sources with empty caches, denied network, notice checks and missing-vendor control. |
| O07 | Induce post-release failure. Require a public warning, preserved evidence and a new version for changed bytes. |
| O08 | Record linked observation with retrospective enabled and disabled. Assert identical authority and future policy. |

## Deliver · stop conditions and reversal

Record the public release link, revision, tag, approved asset identities and
publication time first. Separately link the observation result, stable URLs,
verified hashes, demonstrable controls and cleanup. Mark unverified while
pending. On failed verification, immediately withdraw the recommendation,
warn on the release channel and #8 through an authorized maintainer, preserve
evidence and point to a previously verified version if available. For a
first release with no fallback, advise against installation. Corrected bytes
require a new version and the entire review cycle.

Next handoff proceeds from local fault simulation to independent case review,
then separately authorized disposable integration and a distinct live decision.
No live approval follows from passing simulations. To stop, disable dispatch,
revoke writer access, reconcile outstanding intents and preserve receipts.
Reverting this proposal changes no remote resources.

[Run the local fault simulator](SIMULATOR.md) or review the [protected store requirements](STORE.md).
