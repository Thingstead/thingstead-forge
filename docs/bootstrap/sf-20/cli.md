# Proposed CLI and plan contract

[Scope](README.md) · [D26](../../decisions/D26-workspace-adoption.md)

## Inputs

```text
thingstead-forge init --workspace DIR --name ID --repo ID=DIR [--repo ID=DIR ...] [--format text|json]
```

Use the caller's directory for relative arguments. Split each binding at the
first equals sign. Reuse [SF-05](../sf-05/README.md) repository IDs, access
limits and exclusions. Workspace names use one lowercase ASCII letter followed
by up to 62 lowercase letters, digits or hyphens. Require exactly one existing
workspace directory, one name and at least one binding. Only --repo repeats.
Reject unknown flags, positionals, malformed IDs and duplicate IDs. No inferred
current root, ancestor search, automatic trust, force flag or ambient credentials.

Interactive text mode requires terminal input and output. Bare init then asks
for the destination, name and explicit roots before inspecting anything. Show
the selected scope and require confirmation before inspection. Show settings,
reasons, ownership, exact file changes, removals and readiness before a distinct
write confirmation, default decline. Changing a choice invalidates the old
plan. Never execute a command suggested by an input file.

Text defaults to preview without a terminal. JSON is always noninteractive.
Both require explicit inputs. Neither mode writes files or reads a reply from
a pipe. Send a single complete UTF-8 plan and LF to stdout on 0 or 5 in JSON
mode. Text renders the same semantic result. On other outcomes leave stdout
empty and give a bounded redacted reason on stderr. Keep raw file contents,
host paths and secret values out of diagnostics. No external plan submission
or unattended write interface in this version.

| Exit | Outcome | Caller action |
| --- | --- | --- |
| 0 | planned or unchanged | Inspect the diff or finish a no-op |
| 2 | invalid_input | Correct usage or incompatible contract |
| 3 | unsafe_or_unreadable | Stop on unsafe access, ownership conflict or I/O failure |
| 4 | incomplete | Resolve missing evidence or budget exhaustion before review |
| 5 | needs_decision | Supply a reviewed choice before applying |
| 6 | stale | Replan after changed inputs or lost write authority |
| 7 | recovery_required | Preserve evidence and hold writes after uncertain commit |
| 130 | cancelled | Stop before commit with no new workspace state |

Reject invalid syntax before reading. Unsafe access takes precedence over
incomplete evidence, which takes precedence over ambiguity. On a confirmed
interactive application report success with exit 0 only after verification.
After commit starts, interruption follows the recovery protocol. These codes
apply only to onboarding. Existing discovery can still return 0 with conflicts.

## Logical plan

Use [the separate v1alpha1 schema](plan.schema.json). Reject duplicate JSON
keys, unsupported versions, unknown fields and invalid combinations. Every
change targets an allowlisted workspace-relative path. A create has no prior
bytes, an update has different prior and proposed digests. Initial adoption
never deletes a file. A review must display the exact candidate bytes locally
from the same snapshot. Export only digests and safe reason codes.

The input digest covers the canonical, portable evidence inventory, resolved
choices, defaults and tool versions. Policy and owned destination baselines
have separate digests. Include absence markers. Use SHA-256 over original file
bytes for file digests. For structured values sort object keys, emit compact
UTF-8 JSON with no whitespace or trailing LF and no duplicate keys. Use only
ASCII identifiers and tokens in this envelope. Sort repositories by ID,
changes by path and decisions by repository and component. Reject duplicates.
Compute planDigest over the whole object except planDigest itself. See
[check.py](check.py) for executable vectors. Examples use synthetic input,
policy and baseline pins. Never include clock times or absolute paths.

Require every decision to reference a selected repository. Keep observed,
configured and effective practices and their reason separate. A conflict
without a choice yields needs_decision even when a provisional diff exists.
Show scope-specific readiness separately. An unavailable deployment operation
does not invalidate a local plan. A clean preview grants no execution rights.

Use the pair of apiVersion and kind to select the plan contract independently
of the documents it describes. componentDigest is the canonical digest of
the SF-05 tuple [repository ID, stack, relative manifest path]. Decisions
represent package manager choices. Resolve the digest to a human-readable
component in the local review. Refuse an unknown component. Deployment can
only be blocked or unknown in this offline preview. A missing decision is
not evidence of readiness.
