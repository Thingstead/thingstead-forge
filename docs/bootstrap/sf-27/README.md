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

## SF-27A implementation boundary

The internal Go package `internal/review` covers cases 01–10. Start with
`Start` and pass complete scope selections to `Reduce`. The host supplies
absolute slash-separated paths and renders local scope only. Echo the current
prompt handle on confirmation. A zero inspection value means no request.
Resolve each emitted value with `ScopeFor` on the latest session immediately
before inspection. Skip dispatch if it fails. Echo the value on reply.
Keep both handles in memory and serialize transitions against the latest
session. A scope edit invalidates both handles and discards derived data.

The coordinator owns physical containment, baseline verification, completeness,
and SF-20 validation of the trusted planner snapshot. The reducer checks
scope correspondence and projects components, manager decisions, questions,
readiness and the portable plan digest. Unsafe inspection takes precedence over
incomplete required evidence. Only a safe, complete inspection can return to
binding review for a missing baseline. Only a verified return shows Overview.
No event can apply a plan. Terminal rendering, diff review and CLI integration
remain separate. Run `go test -count=1 ./internal/review` for the session cases.

## SF-27C · Local evidence and diffs

Cases 21–30 use the confirmed SF-27A session and SF-27B screen. A trusted
coordinator can attach local `review.Details` to a snapshot. Use **E** for
manager evidence, **L** for inferred relationship suggestions and **D** for
the before and after versions of owned files. Escape closes the panel.
A suggestion has no declared evidence and adds no edge. An expired remote
proof blocks deployment independently of the local preview.

Pass a manager answer to `Session.Choose` on the latest session. Deferral
returns needs_decision (5). For a nonzero replan request, retain the pending
session, replay the full trusted input through `onboarding.ResolvePractices`,
rebuild the projection and return `review.Replanned` with that request.
Use the numbered Edit manager entry to send `review.Edit` before changing
a reviewed choice. Selection changes discard previous results. The host
must discard old screens and proposals after each transition.

Once a preview resolves, the session retains a private digest of all
changes outside the practices profile, including their paths, actions and
before and after hashes. Editing a manager can change the profile. Adding,
dropping or replacing a catalog or workspace change stops review with exit
4, even after a restricted retry. Select the scope again and confirm fresh
inspection to establish a new baseline.

The coordinator verifies the inventory, policy, baseline, schema, ownership
and safe local disclosure of both versions before setting the document
flags. The reducer checks paths, actions, byte hashes, completeness and the
printable ASCII plus LF display boundary (1 MiB per version). A bad row
withholds the entire diff. Use `ExpandedFiles` for exact unwrapped text in
the open diff panel. Never export local contents through JSON or diagnostics.

If a version needs wrapping, has trailing spaces, or contains a literal
warning line or row prefix, the diff labels that version as framed.
`Line |abc|` begins a source line and `More |def|` continues it, so these
two rows represent `abcdef` on one line. The outer bars delimit the bytes.
Below eight columns the same version uses quoted text with escaped line
endings. The separate final newline warning applies in every mode.

Run `go test -count=1 ./internal/onboarding ./internal/review ./internal/terminal`.
The synthetic coordinator uses shared fixture documents and in-memory
evidence. No real terminal, repository reader, approval, or writer is wired.
