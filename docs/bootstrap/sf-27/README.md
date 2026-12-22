# SF-27 · Guided review and persistent workspace dashboard

[Issue #80](https://github.com/Thingstead/thingstead-forge/issues/80) ·
[D33](../../decisions/D33-review.md) · [Fixtures](cases.json) ·
[Handoffs](handoff.md) · [Shared rehearsal](../m15-shared/lifecycle.md)

## One review session

Use the [terminal design system](terminal.md) and the existing
[SF-20 CLI](../sf-20/cli.md). This proposal introduces no public flags,
bare dashboard command, alternate JSON format or headless apply endpoint.

A pure reducer consumes the current phase, explicit bindings, immutable
inventory, trusted pins, scoped decisions, destination snapshots, readiness
and one typed event. Return the next view, focus, safe explanation references
and at most one coordinator request. Ignore out-of-generation replies.
Renderers cannot open repositories or own credentials. Reuse SF-21 readers,
SF-22 practice candidates, SF-23 catalog, SF-24 Rune, SF-25 presets and
SF-26 readiness. Resolve the entire plan after material changes.

| Phase | Required display | Transition |
| --- | --- | --- |
| Scope | Name, destination, layout, selected IDs and paths | Explicit inspect action authorizes only these roots. Reject mixed layouts. |
| Practices | Four components, two locks, existing defaults and policy | Choose npm or pnpm for web alone, inspect evidence or defer with 5. |
| Review | Exact safe bytes and prior diff per path, ownership, reasons, removals, unresolved decisions, workload blockers | Never approve clipped, stale or unsafe content. Require a complete local review before advancing. |
| Approval | Target, counts, scope, unchanged repositories and default No | Only an explicit affirmative action for a valid current plan can request SF-28. |
| Overview | Verified revision, actionable questions and blockers | Open on verified completion or explicitly bound return. Never resume pending authority. |

Back preserves valid choices. Changing scope clears derived results and
requires inspection consent again. Changing a choice invalidates the old
approval and diff. Refresh policy, input, destination and readiness before
dispatch. Remote deployment may remain blocked during a valid local plan.
A missing required local capability blocks writing. An old plan digest
cannot authorize a newly computed plan.

## Parity and failure

Compare terminal and JSON at identical planner inputs, including reviewed
configuration already supplied by the trusted coordinator. A new interactive
answer changes the inputs. Never pipe it into JSON or accept an external
plan. Compare canonical SF-20 bytes before rendering. JSON and redirected
text are always preview-only. On 0 or 5 emit one JSON line in JSON mode.
For other exits emit only bounded redacted diagnostics on stderr. Respect
SF-20 error precedence. Keep display-only metadata out of all digests.

Cancel before the commit boundary restores terminal state and returns 130.
After durable intent, interruptions enter SF-28 recovery. Surface 6 for
stale authority and 7 for required recovery. Never print success before
the verified receipt. See [shared outcomes](../m15-shared/lifecycle.md).
