# SF-24 · STEAD implementation handoffs

[Specification](README.md) · [Cases](cases.json) · [Shared gates](../m15-shared/README.md#handoff-rules)
· [Method](../../METHOD.md)

Begin with the shared gate and accepted predecessor. Each increment owns
one focused PR. The independent verifier repeats the assigned range and
any affected [SF-20](../sf-20/cases.json) controls. The final increment
replays this entire suite. Case outcomes refer to the specified component
or workload. A diagnostic preserves supported facts. Unknown means no safe
selection. Incomplete and unsafe results prevent an actionable plan.

## SF-24A · Pinned reference graph

Owner · Rune · SF-24-01 through SF-24-10 · SF-20 I13–I18

- **Specify** — Require pinned, acyclic trusted inputs.
- **Translate** — Map reference IDs to local digest-checked documents and source pointers.
- **Execute** — Build graph validation and deterministic expansion.
- **Assess** — Inject missing pins and cycles and check for zero fetches.
- **Deliver** — Hand the verified graph to B. Invalidate unsupported graphs.

## SF-24B · Constraints and preference precedence

Owner · Rune · SF-24-11 through SF-24-20 · SF-20 I13–I18

- **Specify** — Enforce mandatory constraints before preferences.
- **Translate** — Define the scope and specificity order and explicit empty sets.
- **Execute** — Implement intersection and candidate ranking as pure functions.
- **Assess** — Permute equivalent sets and prove no relaxation on override.
- **Deliver** — Hand ranked constraints to C. Discard compromised resolutions.

## SF-24C · Component and practice resolution

Owner · Rune · SF-24-21 through SF-24-30 · SF-20 I13–I18

- **Specify** — Choose practices without erasing observed conflicts.
- **Translate** — Map exact component and test cardinality rules from D17.
- **Execute** — Implement manager and test decisions with reason codes.
- **Assess** — Compare the two shared resolutions and unaffected siblings.
- **Deliver** — Supply practice traces to D. Restore prior rule behavior on regression.

## SF-24D · Provenance and integration

Owner · Rune · SF-24-31 through SF-24-40 · SF-20 I13–I18

- **Specify** — Expose reproducible reasons for each selection.
- **Translate** — Bind evidence references, profile pointers and policy digests.
- **Execute** — Build the internal trace and limited plan projection.
- **Assess** — Recompute portable outputs and prove stale inputs invalidate review.
- **Deliver** — Hand reviewed vectors to SF-25 and SF-27. Expire affected plans on reversal.
