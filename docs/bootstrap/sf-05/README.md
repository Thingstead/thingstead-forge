# SF-05 · Discover mixed workspaces offline

**M1 · SF-01 · P01 and P02 · Experimental v1alpha1 specification**

[Issue](https://github.com/Thingstead/thingstead-forge/issues/5) · [D17](../../decisions/D17-discovery.md) · [Handoffs](handoff.md) · [Cases](cases.json) · [Output schema](result.schema.json) · [Expected result](resolved.json)

A returning maintainer can inspect selected checkouts, see how each component is built and explain which reviewed rule selected a practice. No initialization, hosted account or checkout edits are required. The commands below describe the target for increment D.

## Start with the same checkout twice

```sh
thingstead-forge discover --repo demo/app=./app --format json
thingstead-forge discover --repo demo/app=./app --format json --profile ./reviewed.json
```

In both runs, `web/package.json` is accompanied by npm and pnpm locks. The [reviewed input](reviewed.json) selects pnpm for this exact component.

| Layer | Without profile | With reviewed override |
|---|---|---|
| Observed | npm, pnpm | npm, pnpm |
| Configured | No matching rule | Override selects pnpm |
| Effective | Unset, ambiguous | pnpm, by override |
| Conflict | Present | Present, resolved for this decision |

Removing the profile restores the first result. Preserve the evidence paths, kinds and byte digests throughout. A complete scan can report ambiguity. No result grants permission to run a tool or remove a lockfile.

## A · Authorized traversal

Accept one or more explicit bindings. Split on the first equals sign. Repository IDs use one or two slash-separated SF-04 ID segments, allowing `demo/app` as a logical ID. Never turn an ID into a filesystem path. Reject duplicate IDs, missing directories, overlapping roots, aliases of the same root and selected symlink entries. Resolve relative paths from the caller's directory. Keep SF-04's syntax and narrower file limit intact.

Walk each authorized root independently with containment enforced at open time, including concurrent replacements. No symlink traversal. Reject a link encountered in scope, special files and path escapes without revealing targets. Fail closed where enforcement is unavailable. Do not inspect siblings, Git metadata, environment secrets or arbitrary file contents. No network, external commands, Git filters, hooks, installs, builds, task execution, credentials or writes. Ignore excluded directories before descent. Never evaluate repository-supplied configuration as instructions.

| Per-root bound | Initial default |
|---|---|
| Depth | Root 0, maximum entry depth 12 |
| Entries | 25,000 including directories and skipped entries, excluding the root |
| One selected content file | 1,048,576 bytes |
| All selected content files | 16,777,216 bytes |
| Excluded directory names | `.git`, `node_modules`, `bin`, `obj`, `dist`, `coverage`, `.venv`, `vendor` |

Use deterministic relative-path order. Bound directory enumeration before sorting. If a directory cannot fit the remaining entry budget, discard its partial listing and report the limit. Bound actual reads as well as checking metadata. At most one extra byte may probe overflow. On a budget failure stop that root and discard its partial component results. Continue other authorized roots. Only trusted caller policy can tighten these defaults. Automatic root selection, broader limits and custom exclusions require later review.

## B · Passive evidence

Each component key is the tuple of logical repository ID, stack and root-relative manifest path, rendered as separate fields. This separates two projects in one directory. Use `.` for the root directory and slash separators elsewhere. An absolute checkout move must preserve the key. Reject unsafe or unrepresentable paths. Never emit raw manifest contents. Digest each consumed file's original bytes with SHA-256. Presence-only markers carry a relative path and kind without a content digest.

| Input | Observation and boundary |
|---|---|
| Valid object in `package.json` | One Node component. Read a literal `packageManager` name with optional version and recognized direct dependencies/devDependencies for Jest or Vitest. |
| Same-directory `package-lock.json`, `pnpm-lock.yaml`, `yarn.lock`, `bun.lock` or `bun.lockb` | Record npm, pnpm, yarn or bun respectively using filename presence. Keep each path. Do not apply a parent lock to every child. Report an unowned lock as a diagnostic. |
| `.csproj` or `.fsproj` with a Project element | One .NET component per file. Record NuGet for literal PackageReference items, and xUnit, NUnit or MSTest for recognized test package IDs. Do not evaluate MSBuild expressions, conditions, imports, DTDs or external entities. |
| `.sln`, `global.json`, `Directory.Packages.props` | Record solution, SDK or central configuration presence only. No implicit ownership or SDK selection. |
| `mise.toml`, `.mise.toml`, `.tool-versions`, `.nvmrc`, `.node-version` | Record repository-relative marker presence only. Never load tasks or change trust. |

Normalize recognized practice names to lowercase. Preserve every contributing path even when names agree. Test dependencies establish tooling evidence only. Record unsupported declarations explicitly. Malformed or unsafe manifest content yields an incomplete root with a sanitized diagnostic and no decisions for that root. No automatic package repair, profile inheritance loading or persistent index in SF-05.

## C · Resolve each convention independently

Follow the existing [resolution rules](../../factory-spec/README.md). Each component exposes `manager` and `tests`. For each, `observed` contains sorted unique values with supporting evidence. `configured` lists matching rule sources and candidate values separately. `effective` contains the selected values, or an empty list with a reason. Order configured entries by pointer. Retain the profile SHA-256 even when its choice is blocked. Keep `conflict` true for competing manager observations even after selection. Evidence survives policy rejection.

1. Apply mandatory constraints first. Intersect applicable allowlists per stack and convention. An empty intersection or forbidden selection produces `blocked`. Never silently substitute a permitted alternative. An absent constraint is unrestricted.
2. Apply a reviewed override by exact repository ID and exact normalized directory, never prefix matching. A cross-stack or multi-project target that cannot be uniquely identified is ambiguous. Reject absolute paths and dot-dot segments. Equally specific conflicting selections are ambiguous. An empty override test list makes no test selection.
3. Prefer an explicit valid native declaration when compatible with the evidence. Distinct manager names in the same component, including declaration versus lock disagreement, yield `ambiguous` absent an authorized override. Multiple compatible test frameworks may coexist. Siblings resolve independently.
4. Use a single compatible observation. With no evidence use the closest applicable default. Defaults cannot break ties. A list of supported test frameworks alone never selects tests. Otherwise report `unknown`. Unsupported explicit values cannot silently become a default.

Accept an optional explicitly supplied, trusted [Profile](../../factory-spec/schemas/Profile.schema.json) in JSON syntax, a YAML subset. Limit the input to 1 MiB and require a regular, non-symlink file outside scanned roots. Read once, validate before scanning, identify rules by profile digest and JSON pointer. Never load profiles found in checkouts. This first adapter supports self-contained practices with exact directory paths or `**` and exact overrides. Prefer exact before wildcard defaults. Unresolved inheritance, unsupported patterns, duplicate keys or unknown fields fail validation. Additional environment and task metadata grants no execution. A future adapter can supply resolved profiles without changing the query.

## D · CLI and portable result

Use `discover --repo ID=PATH [--repo ID=PATH ...] [--profile FILE] [--format text|json]`. Default to text. Help requires no roots. Reject extra arguments, duplicate scalar options and invalid values. Use the same query for both renderers. Text names each component, evidence, ambiguity, effective selection and rule source, and clearly flags incomplete scans. JSON is one UTF-8 object followed by a newline, no progress messages. Sort repositories by ID, components by manifest then stack, and all lists by stable keys. Exclude absolute paths, raw errors, timestamps, secrets and host identity.

| Exit | Streams and meaning |
|---|---|
| 0 | Complete observation on stdout, including conflicts or blocked selections. Empty stderr. |
| 2 | Invalid invocation or profile. Empty stdout, sanitized stderr. |
| 3 | Unsafe root, path, unsupported containment or access failure. Discard the entire result, sanitized stderr only. |
| 4 | Partial observation on stdout with `complete=false`, affected repository and reason. Empty stderr. Never treat incomplete evidence as permission to proceed. |

Use `depth-limit`, `entry-limit`, `file-limit`, `byte-limit` and `invalid-manifest` for incomplete scans. Use `orphan-lock` for an unowned lock without making the scan incomplete. A repository diagnostic uses a stable code and safe relative path. Aggregate completeness is the conjunction of per-root completeness. Keep SF-06 transport parity and SF-07 rebinding possible without implementing either here.

## Acceptance protocol

Materialize [cases](cases.json) in fresh disposable directories. Unless specified otherwise use one binding named `demo/app`, no profile, and the default limits. File values are exact UTF-8 strings with no implicit newline. A case may reuse another case's input via `base`, applying only its declared changes. Inherit files and profile recursively from the base before applying setup. Setup descriptions are harness instructions, never shell input. Keep harness sentinels outside counted paths or account for them in boundary tests. Expected fields are minimum assertions. For the paired override compare the full [golden result](resolved.json) and schema. Check negative schema mutations and provenance independently.

For every case deny network access, plant synthetic Git hook and tool sentinels writing outside the roots, and compare contents, modes and link targets before and after. Require no marker, outside access, leaked canary or mutation. Repeat successful cases after moving the roots, reversing bindings and changing creation order. Require byte-identical JSON. Verify both renderers and both streams. Exercise limits at the boundary and one unit beyond. Each increment must retain all earlier proofs.
