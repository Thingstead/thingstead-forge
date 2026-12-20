# D20 · Recover decisions and revalidate evidence

**Accepted for the M1 specification · 19 December 2026 · Thingstead Forge maintainers**

[SF-07 discussion](https://github.com/Thingstead/thingstead-forge/issues/7#issuecomment-7879558852) · [P08](../bootstrap/Initiative.recover.yaml) · [Contract](../bootstrap/sf-07/README.md)

## Problem and choice

A maintainer who loses local state must be able to read the last recorded rationale and determine whether the source still supports it. Copying a database requires a compatible runtime and risks replaying operational state. Markdown alone is portable but cannot reliably identify a particular observation. A typed record alongside Markdown costs an extra file and a parser review. It gives the reader stable evidence and lets a text editor recover the reasoning.

Following [D05](D05-state.md), Edda loads one untrusted decision, Havn binds caller-selected repositories, Fjord supplies the existing [D16](D16-explain.md) observation and Varde compares evidence. Keep these as application responsibilities in one process. Never dispatch work, infer a path from prose or load an approval. An accepted status is historical data. It cannot authenticate its author.

## Invariants

- Preserve the recorded decision and rationale, even when evidence expires. Keep present verification and effective authority separate. No grants survive import.
- With knowledge alone, report unavailable. After explicit rebinding, require both the exact original bytes by digest and matching structured facts for confirmation. A changed digest stays stale even if the reference survives. Missing evidence inside a readable tap is stale. Lost access is unavailable.
- Use a single fresh bounded observation. Reuse the explanation logic without changing its public contract. Keep publication and installation unknown.
- The new CLI is additive. No migration, new MCP tool, database, authoring command, hidden lookup or backup restore. A future format requires explicit version handling.

## Validation and review

Require [32 cases](../bootstrap/sf-07/cases.json), existing regression suites and an independent offline restore drill. Review [YAML](../bootstrap/sf-07/dependencies.md) again before acquisition under [D19](D19-hybrid-dependencies.md). Revisit before adding evidence kinds, automated authorship, signatures or shared access. Reversal leaves ordinary readable files behind.

The maintainer selected this direction. No dissent recorded at drafting. Keep the [governance](../../GOVERNANCE.md) feedback window open and record any dissent and final disposition before merging the public contract. This specification grants no implementation or release authority.
