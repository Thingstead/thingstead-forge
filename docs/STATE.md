# State, persistence and institutional memory

**Accepted storage model** · A developer with a text editor should be able to understand a product, its constraints and the last accepted decisions. A running coordinator is needed to exercise authority.

## Component ownership

[Thingstead Forge components](IDENTITY.md) share one authority per fact. Havn binds workspace membership, Rune resolves configuration, North and Saga preserve strategy and product intent, and Fjord indexes relationships. Stave provides design references. Keel owns job state, Ravn produces checkpoints, Varde links evidence and Edda preserves reviewed decisions. Rebuilding an index must never recreate authorization.

## Where each fact lives

| Record | Authority | Portable form and recovery limit |
|---|---|---|
| Vision, roadmap, accepted requirements | Chosen product record, initially Markdown in Git | Stable IDs and links. If an external tracker owns an item, export a dated read-only snapshot. |
| Conventions, themes, workflow definitions and dependency pins | Reviewed configuration revision | YAML and lockfile. Archive pinned bundles if upstream disappearance must be tolerated. |
| Code, contracts, component decisions | Source repository at recorded commit | Git references plus mirrors or bundles for independent recovery. A URL alone cannot recover a deleted repository. |
| Architectural intent and dependency facts | Declarations for intent, manifests for source facts, provider for runtime facts | Export relationships with evidence, time and status. Rebuild indexes and retain conflicts. |
| Job state, attempts, budgets, leases, pending side effects | Active coordinator database | JSON Lines export for inspection, consistent database backup for full recovery. Do not reinstate leases. |
| Approval history | Protected decision log and current authorization service | Historical evidence is exportable. Never accept an imported approval as live authorization. |
| Patches, screenshots, test reports and build artifacts | Immutable scoped blobs referenced by digest | Include selected bytes with manifest, retention and missing-item report. A digest alone is insufficient. |
| Actual releases, resources and deployments | Relevant provider or infrastructure backend | Record last observation. Requery after restore. Protect infrastructure state independently. |
| Lessons and reusable practices | Reviewed scoped memory records | Markdown with evidence, author, scope, dates and supersession. Indexes can be discarded. |
| Secrets, tokens and decryption keys | Individual keychain or organizational secret manager | Export references only. Back up key recovery material separately and test access. |
| Conversations, model sessions and derived embeddings | Optional restricted data | Exclude raw transcripts by default. Store accepted decisions independently. Re-index authorized text as needed. |

## Two workable layouts

**Individual.** Keep a private knowledge folder beside existing checkouts. It can be its own Git repository even if the parent is not. No edits to managed source repositories are necessary. Local-only operation requires no remote. A second copy on another device is necessary to survive disk loss.

```text
Development/
  workspace-knowledge/          optional private Git repository
    workspace.yaml
    extensions.lock
    products/shelf/vision.md
    initiatives/I-17/spec.md
    decisions/D-04.md
    lessons/L-02.md
  git-shelf/
  homebrew-tap/
Local application data/
  <workspace-id>/state.sqlite
  <workspace-id>/artifacts/
  <workspace-id>/checkpoints/
  <workspace-id>/indexes/
```

**Thingstead.** Put reusable standards in a public profile, organization rules and cross-product planning in a protected workspace repository, component decisions near their source when appropriate. Use separate restricted stores for records whose readers differ. Git histories preserve earlier versions, so never mix private material into a public history. Explicitly publish reviewed summaries. Keep developer-specific paths and credentials local.

## A lesson from delivery

Illustrative case using the existing [Git Shelf distribution workflow](https://github.com/Thingstead/homebrew-tap/blob/main/.github/workflows/sync-git-shelf.yml). The tap checks the release tag and checksum. Suppose the product changes its distribution format.

1. Discovery records a distribution dependency from the formula to the release. Link the precise workflow commit in a real run.
2. The temporary observation is “the current formula expects source archives.” Recheck it when either producer or consumer changes.
3. The initiative records the accepted outcome “the new release installs through Homebrew.” Evidence includes the release tag, formula revision and clean install result.
4. The retrospective proposes “check distribution consumers when release assets change.” One incident supports a proposal. Promotion to a required policy goes through normal review.
5. An accepted rule is versioned once. Search results and future task contexts cite that rule and evidence. If the tap is retired, invalidate the relationship and review the lesson.

### Example portable record

```markdown
# L-02 · Check consumers of release artifacts
Status — Proposed
Scope — Product / Git Shelf
Owner — Release maintainers
Source — I-17, distribution workflow and install report
Applies when — Release artifact naming, type or checksums change
Review when — Distribution channel changes or the next release completes
Visibility — Internal until reviewed for publication

The tap consumes the release artifact. Resolve its formula against the
candidate release and verify installation before declaring distribution complete.
```

Use the narrowest useful scope. Personal preferences stay personal. Product decisions do not automatically become organization rules. Retrieval returns current records, uncertainty and source links, filtered by access before searching. Rejected records keep their rationale where permitted. Superseded records remain available for history. Revocation and deletion must propagate to indexes, caches and generated summaries. Retention and backup expiry policies apply separately.

## Export and restore

Provide a readable knowledge export and a separately protected recovery backup. Neither should silently include unrelated repositories, unrestricted transcripts or credentials.

- **Knowledge export** contains Markdown and YAML, a manifest of stable IDs, relative paths, schema versions, source revisions, object digests, capture time and exclusions. Include an ACL-aware catalog snapshot and approved summaries. Import as untrusted data with execution disabled.
- **Recovery backup** adds database snapshots, an event watermark, pending operation ledger, selected checkpoint bytes and protected artifacts, plus Git mirrors where needed. Encrypt it. Store recovery keys separately. Include referenced files before finalizing the manifest and prevent garbage collection during capture. Record missing or excluded items.
- **Cross-mode transfer** uses a versioned logical export. Freeze the old writer, validate references and permissions, remap identities and secrets, reconcile effects, then enable one new writer. Never synchronize live SQLite files through Git or consumer file sync. A selective export may omit protected information by design.

### Personal restore drill

1. Start with an empty device. Clone the knowledge repository and permitted source repositories. Remap paths by stable ID. Verify pinned revisions and extension integrity. Restore credentials independently.
2. With only Git, rebuild catalogs and indexes, rediscover tooling and report unavailable data. Do not claim recovery of local patches, unpushed decisions, deleted artifacts or exact job history.
3. With backup, restore a consistent [SQLite snapshot](https://www.sqlite.org/backup.html), artifact store and checkpoint manifest into a separate directory. Verify checksums, run database integrity checks and inspect unresolved external operations.
4. Invalidate leases, reconnect providers, recheck access, compare source revisions and run affected checks. Present resumable, completed, uncertain and lost work separately. Keep privileged dispatch disabled until reconciliation finishes.

### Thingstead restore drill

1. Fence the prior coordinator and stop dispatch. Restore access controls and identity mappings from trusted configuration. Start in isolated read-only mode.
2. Restore PostgreSQL to a chosen recovery point using [base backups and archived logs](https://www.postgresql.org/docs/current/continuous-archiving.html). Match object versions and Git revisions to the recorded watermark. Report dangling references.
3. Reconcile GitHub PRs and releases, CI runs, deployment IDs, infrastructure state and current budgets. An operation completed after the backup may already exist. Unknown outcomes require investigation before a retry.
4. Clear old leases and pending authorization grants. Rotate compromised credentials if applicable. Test that a public identity cannot retrieve private evidence. Enable one coordinator and reconnect workers gradually.
5. Record actual lost work and elapsed recovery time. Set numeric recovery objectives only after measuring a drill and agreeing operational costs.

### Required fault cases

A restore test should simulate a deleted local cache, lost laptop with unpushed work, missing screenshot, corrupted backup, revoked contributor, stale lease and a crash immediately after a provider accepted a release. Success requires honest gap reporting, zero duplicate side effects, no revived permissions and a readable explanation for each blocked job.
