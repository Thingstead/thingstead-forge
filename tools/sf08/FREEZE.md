# Linux x64 freeze preparation

**Prepared, awaiting a retained build and independent review.** No reservation,
approval, freeze or publication exists. [D23](../../docs/decisions/D23-preview-integrity.md)
selects one unsigned Linux x64 distribution for the proposed first preview
`v0.1.0-alpha.1`. Neither macOS ARM64 (pending [SF-17](../../spikes/sf17b/VM.md))
nor Windows x64 (outside D23) enters this set.

## Reviewed baseline

[Main run 50665076140, attempt 1](https://github.com/Thingstead/thingstead-forge/actions/runs/50665076140)
at `80d118e1ab10f4af2a0375efc25fa043c32e86bc` passed Linux Q01–Q10
and the 12 SF-08B rehearsal cases. All 40 SF-09 IDs were mapped across
their respective targets and modes. The runner reported Q11 and Q12 pending.
No artifact was retained. The tag was absent when checked on 20 December
2026. This historical snapshot cannot authorize a later build.

| Observed item | SHA-256 |
|---|---|
| Standalone executable | `46fbcdbb99f34c6c429880d84256cf6c909a29a4fc05dca25f807f0ad1f72c34` |
| D22 single-file archive | `fa3a225a24819023d36cd03e729c0dc2f96a8d1d337eb5f25b40e98668426470` |
| Four-file Linux distribution | `89c8f0a8f6174ca033e2748deec973cafdac96410beed44d6b81e0cd552b5eb7` |
| Ordinary source | `b2806783c714cb6367ff119485ac3ce429a65cdf3677ace5332a0630eb6013a6` |
| Offline source | `e4723d94b6e5626bf8d3abfc651e99b971bef5d5de64095be8754c25157fa5e9` |

## Prepare and review one candidate

1. **Select the new revision.** After merge, choose a clean, protected main
   SHA. Check the repository, tag, release, draft and reservation records.
   Require a successful native push run on that SHA. Review the
   [D22 matrix](../../docs/bootstrap/sf-09e/README.md#acceptance-gates)
   and preserve Q11 reconciliation and a named Q12 review. Resolve governance
   feedback before adopting the public contract. Restart on revision drift.
2. **Retain only with explicit permission.** The
   [manual workflow](../../.github/workflows/retain-linux-preview.yml)
   takes that full SHA and a public-artifact acknowledgement on main.
   It runs A and B in rehearsal mode. A successful dispatch uploads one
   unsigned rehearsal for seven days. Anyone signed in with repository read
   access can download it. It contains the eight candidate files and
   `observation.json`. No raw logs, private approval or signing inputs belong
   there. Do not install or redistribute these files as a release.
3. **Establish independent identity.** Record run ID, attempt, immutable
   artifact ID and transport digest separately. Check the download against
   those values before unpacking into private staging. Compare the executable
   and single-file hashes against the separate main qualification run.
   Compare inventory, source, build stamps, recipe, target and prerequisites.
   The transport digest covers the upload archive. It cannot stand in for
   the individual file pins. Stop on mismatch or expiry.
4. **Assemble reviewed bytes.** Keep the rehearsal copy intact. In separate
   private staging follow [A's reviewed-input procedure](README.md#assemble-reviewed-inputs).
   Only the independent maintainer supplies the reviewed qualification and
   pin digest. Require equality of all three archive hashes. The reviewed
   qualification changes the manifest and checksum list. Independently pin
   all eight resulting files, including the target-prefixed evidence files.
5. **Accept and freeze.** On an independent trusted Linux runner, use
   [B's protected handoff](README.md#protected-handoff) with those pins,
   without rehearsal mode. Review all S05–S08 and V01–V08 results,
   including the final bytes and cleanup. Stop for explicit acceptance
   of the exact observation digest. Only then produce the freeze record
   and retain it, the observation, assets and protected review together.
   Expired inputs, a changed byte or a changed revision require a new review.
6. **Stop before publication.** The [C simulation](REHEARSAL.md) exercises
   a synthetic equivalent. It cannot consume or grant live release authority.
   SF-08D needs a separate maintainer decision on the exact frozen set,
   release notes, policy and tag. Never rebuild during promotion.

## Tooling and reversal

The manual job pins [actions/upload-artifact v7.0.2](https://github.com/actions/upload-artifact/releases/tag/v7.0.2)
by full commit. This adds a public Actions artifact storage path with
[limited retention](https://github.com/actions/upload-artifact#retention-period)
and no repository write permissions. Existing PR and push jobs keep their
test data disposable. To withdraw, disable the manual workflow, invalidate
any associated review and let test artifacts expire or request authorized
removal. Revert the workflow and retention verifier together.

## Independent Linux observation

The [manual observer](../../.github/workflows/accept-linux-preview.yml)
implements the runner portion of step 5. Keep it idle until independent
review. It has read access to repository contents and Actions. It receives
no signing keys, uploads nothing and cannot freeze. A successful dispatch
alone proves neither reviewer identity nor acceptance.

1. After all intended merges, repeat steps 1–4 at the new main SHA. Resolve
   the feedback window, check drafts and private reservations and retain
   the reviewed assembly privately. Record the named reviewer and approvals
   separately. Never dispatch private data, credentials, notes or signatures.
   Treat all inputs and the resulting observation as public.
2. Use the independent reviewer's technical qualification row and assembly
   pin object from [A](README.md#assemble-reviewed-inputs). Supply these as
   JSON in `qualification` and `review`. Supply B's complete final eight-file
   map as `pins`. This includes the two Linux-prefixed records. Obtain
   `review_sha` and `pins_sha` over the protected reviewer channel. Each
   covers its respective canonical JSON object with sorted keys, compact
   separators, ASCII escaping and one trailing LF. Use lowercase hex.
3. Dispatch once on protected main with `revision`, numeric artifact ID
   `artifact` and bare transport SHA-256 `transport` from step 3. The job
   checks the retention run, validates the ZIP, assembles a separate copy,
   checks both digests and runs B with the supplied pins. A new dispatch
   requires fresh checks. Reruns are excluded.
4. Save the exact one-line observation including its final LF. Compare its
   SHA-256 with the last step and verify the run, input digests, controls,
   main, expiry, releases and reservations independently. Keep the private
   assembly alongside this record. Stop for explicit acceptance before the
   [protected handoff](README.md#protected-handoff). Never use a synthetic
   observation, skipped job or stale snapshot. To withdraw, disable the
   observer and discard any pending observations.
