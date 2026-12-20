# Publisher GitHub App · proposed trust boundary

[Store specification](README.md) · [Publication sequence](../../../tools/sf08/PUBLICATION.md) ·
[Release profiles](https://github.com/Thingstead/github-infra/pull/57)

**Design only.** A GitHub App identifies the writer. It cannot attest that
a human approved a particular release. For Thingstead, require the D25
organization policy and a separate explicit release decision. No registration,
installation, key, environment, live API write or rollout is authorized here.

```text
Protected caller ── operation ID ──> approval service ──> journal
                                          │
                                   authorized intent
                                          ↓
Private objects ── pinned bytes ──> effect broker ──> GitHub release API
                                          ↑                   │
                                  isolated signer             ↓
Read-only observer <──────── advertised downloads ───── public release
```

## Provisioning proposal

1. Use a private organization-owned App dedicated to publishing. Install
   only on the intended repository, initially Thingstead Forge. Keep test
   and production Apps, keys and installations separate. No webhooks,
   user OAuth grant or interactive login is needed for this pull-based
   design. Register the App ID, installation ID, stable repository and
   owner IDs, host, policy revision and trusted publisher revision outside
   the candidate. Verify the mapping on each issuance.
2. Request repository Contents write and required metadata access only.
   This is broader than release operations. Do not grant administration,
   Actions, Workflows, issues or PR writes. If [creating a release](https://docs.github.com/en/rest/releases/releases)
   or [creating a ref](https://docs.github.com/en/rest/git/refs) requires
   additional workflow access for the chosen commit, halt for review.
   Keep release notes and warnings on #8 under separate maintainer control.
3. Place the [App private key](https://docs.github.com/en/apps/creating-github-apps/authenticating-with-a-github-app/managing-private-keys-for-github-apps)
   in a sign-only vault where supported. Only the broker's workload
   identity may request a constrained App authentication signature. Never
   expose general signing, raw keys or tokens to agents, checkout code,
   OpenTofu state, workflow inputs or logs. Assign separate key custodians.
   Rotate with a tested second key, then revoke the previous key.
4. In a separate inventory PR review `protected-preview` and
   `release_app_id` using the numeric **App ID**, distinct from the
   installation ID used for token issuance. Verify the v-prefixed tag
   creation exception and the separate no-bypass mutation rule. Audit
   other writers, organization overrides and [tag-triggered jobs](https://docs.github.com/en/actions/how-tos/write-workflows/choose-when-workflows-run/trigger-a-workflow).
   The baseline profile leaves tag creation open to existing writers.
   Neither profile installs an App or restricts all draft edits. Review
   [immutable releases](https://docs.github.com/en/code-security/concepts/supply-chain-security/immutable-releases)
   separately, including automatic attestation and still-editable metadata.

## One approved operation

- Authenticate the protected caller independently of the operation ID.
  If Actions acts as a caller, verify issuer, audience, expiry, repository ID,
  protected ref, workflow identity, trusted revision and replay protection.
  Recheck main and repository protection through trusted readback. Never
  take policy, credentials, release bytes or arbitrary URLs from dispatch.
- Resolve the single-use claim and committed intent. Bind the broker to
  the active operation generation. The broker authenticates as the App
  and requests an [installation access token](https://docs.github.com/en/apps/creating-github-apps/authenticating-with-a-github-app/generating-an-installation-access-token-for-a-github-app)
  for one explicit repository ID and the minimal permissions. Confirm
  scope, identity and expiry from trusted responses or independent readback.
  Missing proof blocks use. Keep the token in broker memory only.
- GitHub installation tokens expire after one hour. Enforce the earlier
  decision expiry and revalidate authority before every effect even when
  the token is valid. Refresh only after renewed checks for the same
  operation. Never treat a refresh as a new decision or a retry permit.
- Allow only fixed reads and intents for the exact draft, five approved
  assets, create-only lightweight tag and visibility transition. Validate
  upload origin, path, release ID and name against trusted service metadata.
  Reject arbitrary proxying, write redirects, replacement, deletion, branch
  changes, workflow edits, rebuilt bytes and notes drift. A tag may become
  visible before the release. Require prior approval of that behavior.
- Record remote IDs and compare actual bytes after each effect. A timeout,
  [starter asset](https://docs.github.com/en/rest/releases/assets) or conflict
  enters reconciliation. Before failover fence the old sender and establish
  whether its last request took effect. Never issue a blind retry.
- [Revoke the installation token](https://docs.github.com/en/rest/apps/installations#revoke-an-installation-access-token)
  when done. A separate observer fetches the five public files without
  credentials, restores the three private evidence records independently
  and repeats B. Preserve separate release and verification receipts.
  If main has advanced, keep success blocked until the historical replay
  path receives independent review.

## Stop and recovery

On compromise or uncertain custody, stop issuance and dispatch, fence
writers, revoke tokens, suspend installation access and rotate affected
keys through a maintainer. Preserve redacted audit evidence and reconcile
all open operations before resuming. Never delete released bytes or reuse
a tag. Require an approved disposable integration to demonstrate scope,
effective rules, denial paths, credential rotation, interruption recovery,
workflow triggers and independent downloads before proposing production.

## Exercise Increment P locally

Run `go test -race -count=1 -v -run '^TestP0[1-8]' ./internal/approval`.
The in-memory broker models issuance and expiry with structured facts.
It generates no bearer string, signs no JWT and makes no network request.
The ten-second synthetic lifetime makes the refresh boundary deterministic.

1. Enroll the App ID, publisher and independent verifier before submission.
   Obtain an Increment C claim and begin a journal intent. An App-bound
   operation must use the broker for writes. The publisher receives only
   a receipt from `Issue`.
2. Use `Dispatch` for the exact pending effect. For an upload, supply the
   approved path, the owned release ID and the fixed upload host. An
   invalid installation response holds the write. Recheck authorization
   before refresh, even when the previous credential still has time left.
   Reconcile the resulting state before beginning another effect.
3. After visibility changes, discard the writer credential. The separate
   verifier supplies five synthetic downloads, the three private records
   and independent check results to `Observe`. A damaged download preserves
   a warning and requires a new version. An identical successful retry
   returns the same observation. The exported summary grants no authority.

The tests supply authentication, download bytes and control results.
They do not exercise an installed App, GitHub delivery, a real signer
or a live replay. Discard the in-memory trial after inspection.
