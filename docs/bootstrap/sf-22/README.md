# SF-22 · Adaptive engineering profile inference

[Issue #75](https://github.com/Thingstead/thingstead-forge/issues/75) ·
[D30](../../decisions/D30-practices.md) · [Cases](cases.json) ·
[STEAD handoffs](handoff.md) · [Shared inputs and controls](../m15-shared/README.md#onboarding-extensions)

## Propose a choice

Consume a complete [SF-21 inventory](../sf-21/README.md), the trusted
configuration graph and optional reviewed choices bound to the current
inventory and policy. Use [Rune](../sf-24/README.md) for all precedence.
Never probe the checkout again. A and B may use pinned synthetic decisions
until Rune is available. D requires actual replay.

1. Partition facts by logical repository, stack and relative manifest.
   Preserve source locators, digests or presence markers, competing values
   and diagnostics. Keep Go declarations and mise hints separate. Neither
   proves installation. Ignore tasks. Preserve SF-21 failures upstream.
2. Resolve without new choices. Present observed, configured, effective,
   conflict, reason and rule references per practice. A single supported
   observation or a default needs no new rule. Compatible tests coexist.
   A list of allowed tools alone never selects a test or authorizes use.
3. Ask only for an actionable ambiguity. Show both locks for demo/app web.
   A default cannot settle disagreement. Deferral leaves the original
   needs_decision result. Explain a denied choice without substitution.
4. Validate a reviewed choice against fresh evidence and restrictions.
   Match one component by repository and exact directory. If the selector
   would cover multiple manifests, refuse projection. Re-run Rune on the
   whole graph. Require unchanged unrelated decisions and evidence.
5. Propose a minimal [Profile](../m15-shared/engineering.json) diff only for
   deliberate changes. Preserve existing practices, test choices, inheritance
   and environment settings. Empty tests select nothing explicitly. Never
   synthesize a manager to encode a test-only change or an allowlist from
   current observations. Keep unrepresentable choices pending review.

## Review contract

Case outcomes apply to the named practice. **observed** adds no preference,
**proposed** means a representable reviewed change, **review** retains an
open question, **blocked** prevents the affected choice and **invalid**
discards unsafe or stale proposals. Keep unknowns visible. Use SF-24's
SF-20 projection unchanged. Sort changes by repository and relative directory.
Identical replays produce no diff. Revalidate before SF-28. A review never
installs, migrates, runs tasks or edits repository files.

## SF-22A · Component evidence

Pass the practice facts from SF-21 to `engineering.Partition` in memory.
The coordinator must set `Inventory.Complete` only after every selected
root and reader succeeds. Include diagnostics from all readers, even when
a failed root supplies no components. An invalid index retains safe
diagnostics and withholds the projection.

Use the detailed facts before snapshot flattening. Supply each manifest
digest, the Node declaration or NuGet observation in `ManifestManager`,
the unsupported declaration flag, test names and separate lock paths.
For example, web retains both npm and pnpm presence markers. Adding Jest
to admin leaves web unchanged. Keep Go minimum and toolchain separate.
A mise hint compares literal versions only in its directory and descendants
within one repository. A difference identifies a review question and
leaves both sources intact. No installation, compatibility or selection
follows from that comparison.

Run `go test -count=1 -v ./internal/engineering` for cases 01–08 and
scope checks. The canary enters as a digest and diagnostic only.
Independent observation of file, process and network activity remains
an acceptance gate. Revert the package, verification inventory and this
section together and discard dependent previews on regression.

## SF-22B · Minimal candidates

Call `engineering.Assess` with a fresh, complete partition and trusted
policy. The coordinator supplies one component digest and applicable
requirements per tuple, including unrestricted components, plus the
policy digest, pinned rules and existing preferences. Keep the original
index alongside the result for Go declarations, hints and diagnostics.

Read each candidate row with the corresponding Rune trace in tuple order.
A single pnpm lock needs no preference. With both locks, even a pnpm
default leaves the manager in review. Without locks or a declaration,
an allowed default can apply. An optional unknown stays visible in the
trace and has no SF-20 manager entry. A test allowlist alone leaves tests
unknown. A manager veto retains the denying rules. The empty intersection
flag distinguishes incompatible requirements from a denied choice.

Rune supplies the unchanged SF-20 projection. Invalid pins, incomplete
inventory and Rune errors such as unresolved required tests withhold all
rows. No candidate adds a preference or grants permission. Scoped choices
belong to SF-22C.

Run `go test -count=1 -v ./internal/engineering` for cases 09–16 and
the pin, scope and ordering checks. Independent observation and replay
remain acceptance gates. On regression, discard derived candidates and
revert the candidate implementation, its tests and this section together.

## SF-22C · Scoped preferences

Save `Candidates.Pins()` at review time. Pass both the Rune input pin and
policy digest back to `engineering.Propose` with the fresh partition, policy
and reviewed requests. The trusted mapper identifies editable Profile rows
as direct, non-inherited repository overrides. Keep other scopes separate.
A missing target, duplicate request or stale pin invalidates the whole batch.
A selector matching several manifests stays in review, even across stacks.
Use the exact relative directory, including `.` for a repository root.

For example, request pnpm for demo/app at web and omit tests. With no prior
row the patch adds the [shared override](../m15-shared/engineering.json)
with an empty test list. With explicit Vitest it keeps Vitest. An explicit
empty list clears the row's test preference. A test-only request needs an
existing editable manager. Omit both choices to defer. A denied request
remains visible in Findings with no replacement. Baseline retains both lock
sources and the original conflict.

Only Changes supplies provisional insertions and replacements, ordered by
repository and directory. Leave all other rows, practices, inheritance,
environment and metadata untouched. SF-22D must replay the resulting graph
and verify unrelated decisions before use. This step writes nothing.

Run `go test -count=1 -v ./internal/engineering` for cases 17–24 and the
batch checks. Independent observation and replay remain acceptance gates.
On regression discard provisional patches and revert the scoped preference
code, tests and this section together.

## SF-22D · Whole graph replay

Call `engineering.Replay` with the fresh partition and policy, the original
review pins and the requests. It rebuilds the scoped patch, then runs Rune
over all components again. A stale pin, missing evidence or a change to an
unrelated practice discards the preview. A higher priority rule that keeps
a proposed choice from taking effect also invalidates the patch.

Keep Baseline, Findings and After together for SF-27. After contains the
SF-20 manager projection and the full traces. In the extended example,
admin keeps npm and Jest. Web selects pnpm and Vitest with both lock
sources still visible. Changed rule pointers refer to the SHA-256 digest
of Go's compact JSON encoding of Changes and the corresponding field,
for example `#/0/Manager`. Unchanged practices retain their original pins.

Only Changes supplies Profile upserts. Map Repository, Directory, Manager
and Tests to repository, path, manager and tests. Preserve other fields.
Reapplying the accepted row produces no diff. With fresh pins after a
policy revocation, inspect the blocked trace and keep the existing file.
Deployment proof expiry is assessed separately by Ravn. Nothing executes
or persists. The coordinator still checks the complete SF-20 input digest.

Run `go test -count=1 -v ./internal/engineering` for cases 25–32 and
practice isolation. Independent observation and replay remain acceptance
gates. On regression, discard dependent previews and revert the replay
code, tests and this section together.
