# SF-08D · X6 private GitHub rehearsal

[Proposal on #8](https://github.com/Thingstead/thingstead-forge/issues/8#issuecomment-7899808046) ·
[STEAD handoffs](handoff.md) · [34 acceptance fixtures](cases.csv) ·
[Publisher boundary](../publisher.md) · [Publication protocol](../../../../tools/sf08/PUBLICATION.md)

**Proposed only.** Demonstrate that one independently approved operation produces
one intended prerelease in a disposable private repository and that a different
reader can verify it. Preserve all [X1–X5](../integration/README.md) oracles.
Synthetic receipts, lab identities and decisions convey no authority here.

The lead records the X6 feedback outcome and dissent after the default seven
days. Require separately recorded D23 and [D25](../../../decisions/D25-approval-store.md)
dispositions, accepted X1–X5 evidence on a pinned revision and reviewed real
service isolation before live trials. Require explicit approval for target,
cost, access, test probes, fault schedule and each private release operation.
Keep offline design and tests available while any gate is pending. No inventory,
plan upgrade, live adapter, workflow, CLI contract or public release ships here.

## X6A · Establish an isolated target

Use a private organization repository with an independently pinned protected
default branch. Seed a reviewed, buildable source snapshot as a new test commit.
Build and verify against that sandbox SHA. No production history, secrets, automation, inherited
consumers or production App. Record host, owner and repository IDs, main SHA,
test App and installation IDs, signer, policy and publisher revisions outside
candidate control. Inventory owners, teams, base roles, deploy keys, other Apps,
draft editors, bypasses, immutable release settings and ref-triggered effects.
Block unknown access or drift. Record the unavoidable owner trust explicitly.

Propose a reusable sandbox preset in a separate infrastructure review. Compose
private visibility, production branch protection and the existing
[protected-preview profile](https://github.com/Thingstead/github-infra/pull/57).
Use the numeric App ID for the sole creation exception on refs/tags/v*. An
independent active rule denies updates and deletions with no bypass. Require
read-only workflow defaults, no workflow PR approval and disabled execution.
Check [private ruleset support](https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-rulesets/about-rulesets)
and effective GitHub state independently. A successful plan alone proves neither.

Use preapproved, expendable refs outside the candidate namespace with a
known-good second commit for mutation probes. Prove the non-exempt principal
otherwise has write access. Exercise probes through a separately reviewed fixed
test harness before enabling the broker. Never add update or delete methods to
the publisher. Stop on unexpected success, preserve refs and retire probe access.

## X6B · Bind one approval

Keep Aspire and agent clients outside the protected service. Authenticate the
caller separately from the operation ID. Resolve workers to accountable human
sponsors. Require a distinct authorized human reviewer under organization policy,
including when only one maintainer is available. No personal fallback.

Independently rebuild a test-only Linux x64 freeze for this exact target.
Bind the X6A pins, caller and sponsor, reviewer, decision ID, expiry, unused
test version and tag, title, exact notes, flags, target set, freeze and accepted
verification records. Bind names, lengths and SHA-256 of the Linux archive,
ordinary source, offline source, manifest and checksum list plus private
`recipe.json`, `linux_amd64-build.json` and `linux_amd64-qualification.json`.
Recompute from immutable storage. Reject existing identities, stale authority,
unknown time or drift. Never reuse a production freeze.

Apply the [store contract](../README.md) with durable serializable claims and
external audit. Reserve repository and tag, consume once and create the operation
atomically. Same-key equivalent retries recover the same receipt. Reject
conflicts. Require audit acknowledgement and a fenced current writer before
dispatch. Missing evidence after recovery leaves the reservation spent.

## X6C · Record eight effects

Only the fixed broker can ask the isolated signer for one-repository installation
access. Use the installation ID, Contents write and required metadata only.
Keep keys and tokens out of clients, builds, IaC, evidence and logs. No arbitrary
URLs, shell, checkout, workflow writes or permission escalation. Recheck pins,
policy, installation, expiry, revocation, fencing and authorized state immediately
before every send. Journal intent first and confirm by independent readback.

1. Create a draft prerelease at the exact SHA with approved tag, title and notes.
   Disable generated notes and latest promotion. Record release ID and tag absence.
2. Upload the five managed assets individually. Paginate, exclude host-generated
   links, download by ID and compare actual bytes, flags and exact inventory.
3. After explicit early-visibility approval and trigger review, create one
   lightweight tag without force. Verify its target. Stop if already present
   before the intended send, even at the right SHA.
4. Revalidate staged state and change only the owned draft to published prerelease.
   Record time, ID, tag, notes, flags and assets. Keep the repository private.

After a lost response, fence the previous sender and use the broker to reconcile
all pages against the journal. [Draft listings](https://docs.github.com/en/rest/releases/releases)
require push access. A reader's empty list proves nothing about drafts. Resume
only after exact ownership and effect are established. Hold ambiguity, in-flight
calls, partial assets and conflicting identities. Never blindly retry, overwrite,
delete, force or recycle. End partial trials by fencing and revoking access too.

## X6D · Observe and retire

Stop issuance, revoke writer credentials and verify fencing before starting a
separate read-only observer. Resolve the advertised release, ref and five
downloads independently. Limit redirects to reviewed HTTPS destinations, strip
cross-origin authorization and discard signed URLs. Verify pins before extraction.
Use the [SF-08 acceptance procedure](../../sf-08/README.md) in fresh network-denied
Linux x64 environments. Check standalone behavior without tools, ordinary source
contents and offline builds and tests with empty caches. Keep build tools away
from the standalone check. Record publication and observation separately.

For private observation adapt the [offline verifier](../../../../tools/sf08/README.md)
only after separate review. Reconstruct the eight-file layout from the five new
downloads and three independently retained records. Bound download sizes and
redirect counts. Require the pinned main revision to remain current. Record
a fresh report digest. Do not relax the public verifier's anonymous checks.

Failure after publication preserves the release, warns the designated private
reviewers and blocks advancement. Changed bytes require a fresh version and
decision. On every exit retire temporary grants, verify revocation, preserve
spent identities, isolate unresolved intents and retain private evidence under
the approved retention policy. Deletion requires separate review. X7 must still
establish anonymous public access under a new decision.

## Reading the catalog

Run `uv run --frozen python tools/check.py` from the root for structural checks
only. Each row describes a required observation. Expand every listed alternative
and field independently, including every dispatch boundary in X6C-09. Use fresh
identities per trial except explicit retries. A model case uses a deterministic
fake. Service cases exercise protected transactions with outbound writes disabled.
Inspect means authenticated readback. Probe means authorized sacrificial ref
operations. Private means actual sandbox publication or download. Offline consumes
verified downloads without credentials. Never substitute a fake for a live gate.

Record case, variation, exact source and input digests, channel, expected and
observed result, independent assessor, timestamps, redacted requests, effect
counts, audit and cleanup references. Keep authenticated evidence private.
A hold passes only when expected and proven. Missing, skipped or unexplained
results block qualification. Preserve failed attempts alongside any reruns.
