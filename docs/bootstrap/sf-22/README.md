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
