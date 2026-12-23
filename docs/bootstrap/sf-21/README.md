# SF-21 · Passive discovery

[Issue #74](https://github.com/Thingstead/thingstead-forge/issues/74) ·
[D27](../../decisions/D27-passive-discovery.md) · [Cases](cases.json) ·
[Handoffs](handoff.md) · [Dependency review](dependencies.md)

## Boundary

Use [D26 ownership](../sf-20/ownership.md) and [SF-05 limits](../sf-05/README.md).
Havn supplies explicit IDs and verified handles. Keep parent and independent
layouts identical to readers. No parent listing or inference from a sibling.
Validate identity at open time. Apply the SF-20 checkout .tforge exclusion
and exact workspace marker check only to onboarding. A selected link, alias,
escape or unenforceable boundary stops all planning with exit 3. Invalid
syntax returns 2. Exhaustion discards that root’s partial inventory and
prevents an actionable plan with exit 4. Preserve unaffected root diagnostics.

## Reader interface

A built-in reader receives bounded immutable bytes or a presence marker
with a logical ID and relative path. It returns facts and safe diagnostic
codes only. The coordinator controls enumeration, total budgets, ordering
and deduplication. No reader opens another file, imports plugins, executes
code, follows a URL, acquires a module or sees ambient credentials.
Malformed recognized inputs produce incomplete evidence for the affected
scope. Unsupported optional hints remain explicit diagnostics. An unsupported
required fact cannot silently become absence. Never include source snippets.

| Input | Interpretation |
| --- | --- |
| Node and .NET | Preserve D17 evidence, same-directory lock ownership and multiple test observations. Do not evaluate scripts or MSBuild. |
| go.mod | One component per valid file, including nested modules. Require a module declaration. Record separate literal go minimum and toolchain preference when present. Never resolve replace paths. |
| go.work | Record a workspace hint only. No implicit member selection, ownership transfer or access through use or replace. |
| go.sum | Presence only. Do not claim successful dependency verification. |
| mise.toml and .mise.toml | Report literal supported tool versions and their directory scope. Retain competing hints. Ignore tasks, environment, includes and dynamic values with safe diagnostics. |

Start with literal numeric dotted strings for go and node under tools.
Do not coerce booleans, arrays, template syntax or aliases. A preference
at a parent scope is no proof that every child uses it. Compare candidate
hints only inside a selected root. Preserve native declarations independently.

## Integration

See the [shared workspace](../m15-shared/README.md) and [expected inventory](../m15-shared/inventory.json).
Use the repository, stack and relative manifest tuple. Digest content and
retain presence-only markers distinctly. Do not infer a distribution edge,
choose a manager or check installed tools. SF-22 and SF-23 own inference
and catalog generation. SF-24 may use the pinned inventory in parallel.
Never add Go to the existing SF-05 closed result enum without public review.
The Forge baseline contains six go.mod files. Reproduce that topology with
synthetic data first. SF-31 owns the actual clean checkout exercise.

## SF-21A · Scope check

Use `workspace.BindOnboarding` with an existing destination and explicit
repository bindings. It checks directory identities and the selected routes
before any reader runs. On macOS and Linux each component is opened relative
to the pinned parent directory. Temporarily replacing its name cannot redirect
a child or marker lookup. For example, selecting `demo/app=app` and
`demo/api=api` returns the same ordered IDs for a common parent and for a
disjoint destination. Close the scope after use. A failed `Current` check
invalidates the selection. Rebind explicitly before retrying.

Run `go test -count=1 ./internal/workspace -run Onboarding` for cases
01–08. This increment neither scans a checkout nor claims ownership of
existing outputs. The SF-05 query remains separate. Reader budgets belong
to SF-21B and native access observations remain an acceptance requirement.

## SF-21B · Bounded reader inputs

Call `discovery.CollectInputs(scope, workspace.DefaultLimits())` before
dispatching built-in readers. A failed scope or unsafe entry discards all
batches. A budget failure leaves only a diagnostic for that repository.
Withhold the plan if any batch is incomplete. Other batches remain available
for diagnosis. Limits count excluded entries but skip their descendants.
Onboarding also skips case variants of reserved directories and checks only
the exact workspace marker inside a checkout-local `.tforge` directory.
Check that marker before entering children, even when a name such as
`!first` sorts earlier. A manifest with multiple hard links is unsafe.
Verify its link count before opening, on the opened file and after reading.
These extra checks apply only to onboarding.

For example, `app/go.mod` supplies immutable content and its SHA-256.
`app/go.sum` supplies presence alone. An empty file selected for reading still
has a digest. Pass only the source references to `discovery.MergeSources`
to combine reader provenance. A `.tool-versions` marker is an unsupported
optional hint and neither establishes a tool version nor blocks the scan.
Keep content local to parsers. Go and mise interpretation follow in C and D.

Run `go test -count=1 ./internal/workspace ./internal/discovery -run 'Onboarding|EntriesA05'`
for the scope and coordination regressions. CLI exit mapping and complete
inventory integration remain later checks.

## SF-21C · Passive Go module evidence

Pass each ordered batch from `CollectInputs` to `discovery.ReadGo`. For
example, a root and a nested `tools/go.mod` yield two components keyed by
repository, stack `go` and relative manifest path even if their bytes match.
A declaration `go 1.26.12` with `toolchain go1.26.13` yields minimum
`1.26.12` and preference `go1.26.13` with the same manifest digest.
A local replacement yields `ignored-replace` without exposing its target.
Within one go.mod, repeated replacements for the same module must have
identical literal targets. For example, replacing example.org/x with both
`../one` and `../two` makes that module incomplete. The reader neither
normalizes nor opens either target. Distinct modules may use different targets.
A go.work digest yields `workspace-marker-only` regardless of membership.
A go.sum marker carries no digest. Neither marker authorizes another read.

The dependency-free goreader leaf accepts a bounded subset of unquoted
ASCII directives, line comments, one module, optional numeric Go 1.x and
toolchain declarations, simple require lines or blocks with release or
timestamp-hash versions, and single local replacement lines. It checks
require major suffixes but does no dependency resolution or verification.
Quoted paths, gopkg.in paths, other directives and unsupported versions
conservatively yield `invalid-or-unsupported-module`, as do malformed
declarations and inputs over 1 MiB, 4096 bytes per line or 4096 nonempty
lines after removing comments. Affected modules yield no component.
Retain sibling evidence for diagnosis and withhold the plan. A broader
grammar remains subject to [parser review](dependencies.md).

Run `go test -count=1 ./internal/discovery/...` for cases 17–24 and parser
seeds. Run `go test -bench BenchmarkModule ./internal/discovery/goreader`
for synthetic allocation measurements. Independent access observations
remain required before acceptance. On regression disable the projection
and invalidate downstream inventory.

## SF-21D · Passive mise hints

Call `discovery.ReadMise` on each complete `CollectInputs` batch. For
example, `[tools]` followed by `go = "1.26.12"` in mise.toml supplies a
root preference at `.` with the file digest. A child .mise.toml can record
`node = "24"` independently. Neither changes a native minimum. Competing
values in the same directory yield `conflicting-hints` and preserve both
sources without selecting either.

The [bounded reader](dependencies.md) recognizes bare keys, simple tables,
single-line quoted strings without basic-string escapes, booleans and
flat single-line arrays of those scalars. Only quoted numeric components
separated by dots, up to 64 bytes, qualify for Go or Node hints. Dynamic
strings, arrays and booleans yield `unsupported-hint` in the tools table.
Tasks, environment and includes produce fixed diagnostics. No task runs,
template expands or include loads. Duplicate keys, malformed files and
syntax outside the subset yield `invalid-or-unsupported-mise`. Withhold
the plan but preserve sibling observations for diagnosis.

Run `go test -count=1 ./internal/discovery/...` for cases 25–32 and parser
seeds. Run `go test -bench BenchmarkLiteral ./internal/discovery/misereader`
for synthetic allocations. Independent observation remains required before
acceptance. On regression disable the projection and retain markers only.

## SF-21E · Mixed offline inventory

Bind fresh roots with `workspace.BindOnboarding` and pass the live scope
to `discovery.DiscoverMixed(scope, workspace.DefaultLimits())`. Close it
after use. Unsafe access returns an error and no roots. One bounded scan
supplies Node, .NET, Go and mise. Keep the local root facts for declarations,
toolchain preferences, markers and path-specific diagnostics.

Call `Snapshot()` for the internal [inventory](../m15-shared/inventory.json).
A false result withholds the entire projection on incomplete evidence or an
unrepresentable component, source or hint path. Never plan from partial
observations. Rebind and recheck before reuse. A portable digest grants
no authority. The existing SF-05 query still returns only Node and .NET.

In the shared example the web manifest comes first in its source list,
followed by its two same-directory lock markers in path order. Both markers
have null digests. Each native component needs exactly one manifest source
matching its path with a lowercase SHA-256 digest. For example, a list
containing only the two locks withholds the entire snapshot. Recheck the
original inputs when freshness matters. A well-formed digest alone cannot
establish freshness. A parent lock adds an orphan diagnostic without changing
the web choices. A child `.mise.toml` remains scoped to its directory.
No profile selection, catalog inference or application occurs here.

Run `go test -count=1 ./internal/workspace ./internal/discovery/... ./internal/cli`.
Repeat the full SF-21 suite and applicable SF-20 controls independently before
handoff. On regression withdraw the mixed adapter and invalidate derived facts.
