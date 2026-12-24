# SF-25 · Built-in profiles and progressive configuration

[Issue #78](https://github.com/Thingstead/thingstead-forge/issues/78) ·
[D32](../../decisions/D32-presets.md) · [Cases](cases.json) ·
[STEAD handoffs](handoff.md) · [Shared inputs and controls](../m15-shared/README.md#onboarding-extensions)

## First visit

Resolve [minimal Workspace](../../factory-spec/examples/Workspace.minimal.yaml)
offline with no credentials, agent, VM, subscription, external binaries
or selected repositories. Resolution alone never initiates inspection.
Offer **Use existing practices** first. Show the baseline, let users change
individual settings and expose the complete explanation on demand. SF-27
owns presentation. All views consume one resolution.

Use the synthetic [bundle](../m15-shared/onboarding.json) as the initial
reference. These presets compose versioned local resources and review
expectations. They add no public enum. Personal supplies the common base.
Union selected checklist entries in the order below, deduplicating by ID.
Resolve engineering preferences separately through [Rune](../sf-24/README.md).

| Starting point | Review behavior |
| --- | --- |
| Personal | Local STEAD preview, adaptive practices, advisory retrospective, remote and metered use off, publication unconfigured. |
| Open Source | Review contributions, disclosure and release evidence. Visibility stays unchanged. |
| Team | Present shared practices and reviewer assignments. Missing reviewers remain unresolved. |
| Organization | Require a verified policy binding. Check worker proof and approvals per workload. No implicit grant. |

Select Personal automatically only for new unconfigured workspaces.
Never infer a selection from ownership, visibility, remotes or repository
count. Retain explicit choices. Intersect mandatory constraints across all
layers even when switching presets. Missing required policy blocks dependent
work. Do not fall back to Personal. SF-26 alone evaluates worker readiness.

## Explanations and upgrades

For each value expose key, effective value, scope, reason, source version,
digest, pointer, mutability and any shadowed or denied preferences. Base
values use factory scope and reason built-in unless superseded. For example,
a local request for remote work under the sample restriction is blocked.
Show false, the request and the mandatory policy reference. Preferences
cannot turn readiness into authorization.

Bind ordered selections, bundle version and canonical SHA-256 digest,
referenced resource pins and policy digest to the reviewed adoption
baseline under SF-28 ownership. Keep these in review state until that
durable contract exists. No fourth output file or new Workspace field.
If pin persistence is unavailable, allow preview only. A copied legacy
workspace without its baseline needs explicit binding review.

Verify pins before expansion. No network fallback. Compare old, edited
and candidate effective settings on upgrade. Show even inherited changes.
Decline retains prior pins. Acceptance requires a fresh review and atomic
baseline update. Reversal verifies the prior bundle against current policy
and requires a fresh diff. Never restore old authority.

**resolved** means configuration is explained, **review** requires a
choice, **blocked** denies affected use and **invalid** rejects malformed
or mismatched inputs. These internal outcomes add no CLI exit codes.

## SF-25A · Local composition

`internal/presets.Compose` takes an expected pin and a selection. For an
initial preview, use `BuiltinPin()` and set `NewUnconfigured` only when the
caller has established that the workspace is new and unconfigured. With no
IDs, other workspaces return `ErrReview`. Unknown IDs and pin mismatches
return `ErrSelection` and `ErrPin` respectively, with no partial preview.

The composer verifies the canonical digest of the compiled 0.1.0 bundle.
It accepts no external bundle bytes. Selecting Team followed by Open Source
returns Open Source then Team, the common seven base values and five checks.
Personal appears in the selection only when requested or chosen by default.
Organization lists requirements. Policy resolution, proof checks, access
decisions and persistence remain outside this step.

Run `go test -count=1 -v ./internal/presets` for cases SF-25-01 through
SF-25-08 and pin controls. These tests exercise composition in memory.
Independent observation remains required for acceptance. To reverse the
increment, revert the package and inventory update together, discard
derived previews and return to the prior verified baseline.

## SF-25B · Offline defaults

For a new [minimal Workspace](../../factory-spec/examples/Workspace.minimal.yaml)
call `presets.ResolveOffline(presets.OfflineInput{NewUnconfigured: true})`.
The caller supplies the validated lifecycle state, never repository context.
Existing workspaces need an accepted in-memory selection and pin. Missing
baselines need review. Team needs assigned reviewers. Missing required policy
blocks even when another layer also needs review.

The preview retains the original bundle. Read effective environment and
retrospective values from their Rune rankings. An unset environment stays
unknown. Explicit user preferences target this workspace and carry user
source IDs. Supply verified restrictions independently of preset choice.
A blocked ranking has no effective alternative. The result cannot authorize
work or save a baseline.

Run `go test -count=1 -v ./internal/presets` for SF-25-09 through SF-25-16.
Repository names are excluded at the input boundary. Independent checks
must still observe ambient isolation and the supplied Workspace projection.
To reverse, remove the offline resolver and its tests and discard resolutions.

## SF-25C · Policy explanations

Call `presets.Explain` once. Use the returned settings for details and
`Compact()` for their effective values and source references. For example,
a new unconfigured workspace shows remote work off with the factory pin and
`/base/remote`. With the shared mandatory restriction and local request,
remote stays false. The explanation cites `/restriction/remote` and keeps
the denied `/request/remote` preference. The overall outcome is blocked.

`Mutable` describes whether policy permits changing the effective value.
An unrestricted or multi-value choice is mutable. A blocked setting or
one with only one distinct permitted value after intersection is fixed.
Editing or removing a preference cannot by itself override that limit.

Keep all applicable references in `Mandatory`. For a blocked candidate,
`Source` identifies a rule that excludes it. When several rules veto it,
use the first by digest, version and pointer regardless of input order.
For example, if one rule allows native and managed environments and a
second permits only managed, the second explains a denied native request.
With no candidate and an empty intersection, use `empty-intersection`
and leave the individual source empty. The rules explain the conflict
together.

The coordinator verifies the source documents and maps their pins and
values together. Supply every mandatory denial independently of the selected
layers, including after a switch. Map offline Rune rule IDs to reviewed
pins in RulePins. A missing required policy keeps remote and metered use
off. The optional document is the JSON bundle object alone. It must match
the compiled pin after canonicalization. Duplicate keys are invalid.
Omit it to use the compiled bundle directly.

Pass the two current Ravn statuses through Availability. ForDeployment
requires a ready deployment status. Local readiness remains separate.
These views grant no permissions. Retrospective suggestions cannot change
approval gates. Proof verification and policy authentication stay upstream.

Run `go test -count=1 -v ./internal/presets` for SF-25-17 through SF-25-24
and earlier cases. Independently replay the shared denial and expired proof
before acceptance. To reverse, revert the explanation code, document checks
and tests together and discard derived views.

## SF-25D · Upgrade replay

Give `ReplayUpgrade` an existing reviewed selection and the exact local
bundle in `ReviewInput.Document`. Supply pins independently of the bytes.
A nil proposal replays only the accepted version, even if newer bundles
are installed. Missing bytes block resolution. Invalid documents and pin
mismatches return errors. The local format keeps the original checklist
layers and permits changes to version, retrospective, remote and metered
defaults only. A true default is a request subject to current policy.

When a required policy is missing and the bundle requests remote or
metered use, both views show false with an empty source reference.
The organization safeguard has no verified policy document to cite.
Details show `missing-policy` and retain the denied bundle request or
the explicit preference if present. A verified veto still cites its rule.

Use `preview` to compare the old defaults, the accepted version with local
edits and the proposed version with those edits. All three views use current
constraints. For example, moving from advisory to disabled in 0.2.0 remains
visible even if the user already disabled retrospectives. A reversal uses
the same path with the previous version as the proposal.

Use `decline` to replay the retained settings. Even `accept` yields at most
a pending selection for review. SF-28 owns binding the complete resource
and policy pins and committing a fresh, atomic baseline. No result grants
permission or writes a file. To reverse this increment discard previews
and revert the replay changes together.

Run `go test -count=1 -v ./internal/presets` for SF-25-01 through SF-25-32.
Independent replay and observation remain required before acceptance.
