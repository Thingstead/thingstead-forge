# SF-04 · Explain one Homebrew reference

**Construction specification · M1-E1 · Experimental CLI and JSON v1alpha1**

[Issue](https://github.com/Thingstead/thingstead-forge/issues/4) · [Architecture](../../decisions/D16-explain.md) · [Agent handoff](../handoff.md) · [M1](../M1.md)

A maintainer can trace a release reference from one selected tap to one declared producer while offline. This is a proposed executable contract. The bootstrap preview remains the working tool today.

## Invocation

From a disposable parent directory containing the two synthetic roots, run the future binary as follows.

```sh
thingstead-forge explain git-shelf \
  --repo git-shelf=./git-shelf \
  --repo homebrew-tap=./homebrew-tap \
  --source Thingstead/git-shelf --format json
```

- Consume the subject before parsing flags. Accept exactly two repeated `--repo ID=PATH` bindings in either order. Split on the first equals sign. Resolve relative paths from the caller's working directory. Require distinct, non-overlapping, existing directories. The subject selects the producer. The remaining ID identifies the tap.
- IDs match `[a-z][a-z0-9-]{0,62}` in full. Require one `--source OWNER/REPO` with two nonempty ASCII segments of letters, digits, underscores, periods or hyphens, excluding dot segments. This caller assertion maps the subject to GitHub. It does not attest checkout provenance. Never infer it from a folder name, Git remotes or a network lookup.
- Allow one `--format text|json`, default text. Reject extra arguments, unknown flags and duplicate scalar flags. Help exits 0 without reading roots. The optional `tforge` alias, when present, delegates to the same entry point. Alias installation, implicit discovery and the later M1 `--workspace` convenience are outside this slice.
- Exit 0 for a completed observation, including missing, unrelated and unsupported input. Emit one result to stdout, empty stderr. Exit 2 for usage errors, 3 for unavailable or unsafe roots, I/O errors or exceeded limits. Errors produce empty stdout and a short sanitized diagnostic on stderr. Never disclose absolute paths, raw source lines, credentials or environment values.

## What counts as evidence

1. Bind only those roots. Read only the tap's `Formula/<subject>.rb`. A missing formula or missing Formula directory yields `missing`. Reject symlinks in the selected root entry and beneath it, escapes and nonregular files. Enforce containment during open, including concurrent path changes. Fail closed on unsupported platforms. Read at most 65,537 bytes to detect inputs over 64 KiB. Never traverse siblings, invoke Git, evaluate Ruby, run hooks, fetch URLs or write into either root.
2. Support a small synthetic grammar. After trimming horizontal whitespace and ignoring blank and full-line # comments, require a single `class Name < Formula`, one `url "…"` or `url '…'` line, then `end`. Name is an ASCII capital followed by ASCII letters or digits. Allow LF and CRLF. Count physical lines from one. Reject interpolation, escapes, invalid UTF-8, multiple URLs, conditional code and other syntax as `unsupported`. A class containing only comments has no usable URL and is also unsupported. Never search arbitrary lines for a match.
3. Require an absolute, literal HTTPS URL. Parse it structurally. The matching form is `https://github.com/OWNER/REPO/releases/download/TAG/ARCHIVE`. Compare hostname and declared owner/repo with ASCII case folding. Require exact path boundaries, literal lowercase release segments, no user info, ports, query, fragment, percent encoding, extra segments or dot segments. TAG and ARCHIVE use the same segment alphabet as REPO. Require a nonempty archive stem ending in `.tar.gz` or `.zip`. Other well-formed hosts or owner/repository identities are `unrelated`. Malformed, ambiguous or unsupported URL forms yield `unsupported`. Only a match emits a claim.
4. Hash the exact original formula bytes with SHA-256. Report the tap ID, relative path, physical URL line, digest, declared source, tag and archive for a match. A matching reference confirms only that literal reference. Installation and publication remain unknown in every case.

## Query and rendering

| Value | Meaning |
|---|---|
| Component | Stable caller ID and role. Root handles stay private to the query. |
| Relationship | Directed edge from tap to subject with kind `distributes`. Zero or one edge. |
| Evidence | Source location and digest plus the observed release coordinates. |
| Verification | Reference is confirmed only for a match. An unrelated literal does not disprove other distribution channels. |
| Observation | `matched`, `unrelated`, `missing` or `unsupported`. Errors are separate from observations. |

Use the [result schema](result.schema.json) and [matching golden file](matched.json). Emit one UTF-8 JSON object with a final newline. Keep identical inputs byte-stable across runs, flag order and root relocation. Omit timestamps and machine identity. In text mode show the same facts, including the source digest and the two unknowns. For example, the opening lines of a match are

```text
homebrew-tap distributes git-shelf
Source  homebrew-tap/Formula/git-shelf.rb:2
Release Thingstead/git-shelf v1.0.0 git-shelf.tar.gz
```

For other observations name the subject, tap and reason, show the unknowns and omit the positive claim. No progress output in either mode.

## Acceptance

[Fixture manifest](cases.json) contains literal inputs and expected outcomes. Create fresh empty producer and tap directories per case. Write each supplied formula string as UTF-8 with no added newline. Null means absent. Apply any setup instructions in the test harness. A repeat count generates that many ASCII x bytes. Compare matching JSON against the golden file. For each other exit 0 require the listed observation, no edges and all three verification fields unknown. Validate both renderers.

For every case snapshot both trees including file contents, modes and links before and after. Require no changes. Include a synthetic hook sentinel that would write a marker outside both trees if invoked. Assert the marker stays absent. Deny network access during the run. Repeat the matching case with relocated directories and reversed bindings. Check identical JSON and a changed digest after adding a blank line. Reproduce in a fresh checkout. Require zero unsupported positive claims. Record host-specific gaps explicitly.
