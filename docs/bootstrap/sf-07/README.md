# SF-07 · Restore a decision and recheck evidence

[M1 step 04](../M1.md) · [SF-03](https://github.com/Thingstead/thingstead-forge/issues/3) · [SF-07](https://github.com/Thingstead/thingstead-forge/issues/7) · [D20](../../decisions/D20-recovery.md) · [Parser review](dependencies.md) · [STEAD handoffs](handoff.md)

Construction contract for clone-only P08 recovery. These commands describe a future binary. Copy [decision.yaml](knowledge/decisions/D-001/decision.yaml) and [rationale.md](knowledge/decisions/D-001/rationale.md) as a single knowledge tree. No Git metadata, cache, service, provider, hook or trusted configuration is required.

## CLI

```sh
thingstead-forge recall D-001 --knowledge ./knowledge
thingstead-forge recall D-001 --knowledge ./knowledge \
  --repo git-shelf=./app --repo homebrew-tap=./tap \
  --source Thingstead/git-shelf --format json
```

Consume exactly one decision ID first, then exactly one nonempty knowledge directory and at most one format (text by default). Accept either no repository flags or exactly two distinct bindings and one source. Apply [SF-04](../sf-04/README.md) flag, ID, source, ordering, first-equals and working-directory rules. Reject extra positionals, unknown flags, empty values, duplicate scalar flags and partial binding sets. No defaults from the environment. An installed `tforge` alias uses the same entry point. `recall --help` alone exits 0 with usage on stdout, empty stderr and no reads.

```text
Usage: thingstead-forge recall ID --knowledge PATH [--repo ID=PATH --repo ID=PATH --source OWNER/REPO] [--format text|json]
```

Validate syntax before access. Load the requested record before any repository read. Match caller IDs exactly to the recorded subject and consumer and compare the independently asserted source with ASCII case folding. Mismatch is usage error. Use the recorded spelling after equality for stable output. This assertion cannot prove checkout origin. Never derive a binding from the record.

| Exit | Output |
|---|---|
| 0 | One result on stdout, even when stale or unavailable. Empty stderr. |
| 2 · usage | Usage line above on stderr. |
| 2 · invalid | `Invalid decision.` on stderr for missing record files, unsupported version, malformed content, record limits or identity violations. |
| 3 · unsafe | `Cannot safely read knowledge.` on stderr for absent knowledge root, unsafe knowledge traversal, overlap, or knowledge I/O failure. |

Terminate each diagnostic with one LF and leave stdout empty on error. Never print raw parser errors, OS details, environment values or resolved paths.

## Import boundary

- Match `D-[0-9]{3,9}` in full before joining paths. Open only `decisions/<ID>/decision.yaml` and `rationale.md` under the selected knowledge root. Reject symlink traversal, nonregular files, escapes and replacement races. Use rooted handles, verify identities and fail closed on unsupported platforms. No directory search, includes or fallback. Treat a missing decision directory as an invalid record.
- Each file is 1–65,536 bytes of valid UTF-8 without BOM. Read at most limit plus one. Require nonblank prose, LF line endings and no control characters except LF and tab in rationale. Require a nonblank single-line title without controls. Reject terminal escapes and bidi control characters in both. Markdown is literal untrusted content, never instructions, links to follow or executable markup. Preserve its exact accepted text. Authors must omit secrets and local paths from prose before sharing. No automatic redaction of arbitrary authored prose is promised.
- Load one YAML document using the [restricted profile](dependencies.md). Apply [decision.schema.json](decision.schema.json) and full-string checks. Metadata name equals requested ID. Exactly one evidence item. Subject and consumer differ. Repository equals consumer. Path equals `Formula/<subject>.rb`. Use SF-04 segment and archive rules including dot-segment rejection. Scope is descriptive. No fields for paths to roots, approvals, credentials or actions.
- Keep all three roots disjoint by identity and ancestry, including aliases. Reject known overlap before reading the formula. Inability to bind a repository safely yields unavailable. Never try a replacement or disclose an unbound sibling. Validate root identities again at read time.

## One observation

Recompute facts once through the shared query. Internally retain SHA-256 of those exact bytes for readable unmatched inputs too. Never reopen for hashing. Do not add that private digest to SF-04 or MCP output. Compare recorded location, line, source, tag and archive with the fresh match. Evaluate in this order. Keys refer to exact objects in [verification.schema.json](verification.schema.json).

| Condition | Key | Current |
|---|---|---|
| Knowledge alone | unbound | null |
| Bind failure, denied, unsafe, replaced, oversized or failed source read | unreadable | null |
| Formula absent under intact authorized roots | missing | SF-04 missing |
| Digest equal and all facts match | identical | SF-04 matched |
| Digest equal but facts disagree, including any nonmatch | inconsistent | Actual SF-04 observation |
| Digest differs, same matched tag and archive, even if line moved | retained | SF-04 matched |
| Digest differs, changed matched tag or archive | changed | SF-04 matched |
| Digest differs and no match | unrelated or unsupported | Corresponding SF-04 result |

A current reference can be confirmed while historical evidence is stale. An inconsistent record cannot confirm historical evidence. Neither a matching digest nor an accepted status grants authority.

## Rendering and acceptance

Follow [result.schema.json](result.schema.json) with local relative references resolved offline. Emit one UTF-8 JSON document plus LF with unique keys. Compare complete decoded values including the original record and exact rationale, current SF-04 result or null, verification and `authority.grantsRestored=false`. See [unbound](unbound.json) and [confirmed](confirmed.json). Keep installation and publication unknown. Require the table above in addition to structural validation.

Text uses the following lines in order, separated by LF. Substitute field values literally. Render each rationale line prefixed by `| `, dropping only the final empty split after a terminating LF. End with LF. For a current match append the same evidence fields as Recorded after the observation on the Current line. Use `unavailable` for null. Never interpolate untrusted prose as markup.

```text
<ID> · <title>
Decision: <status> (recorded)
Rationale:
| <line>
Recorded: <repository>/<path>:<line> <source> <tag> <archive> <sha256>
Current: <observation>
Evidence: <status> (<reason>)
Digest: <digest>
Reference: <reference>
Installation: unknown
Publication: unknown
Grants restored: none
```

Run [cases.json](cases.json) with the [fixture protocol](handoff.md). No save, database, migration, network, policy change, new MCP surface or release in this slice.
