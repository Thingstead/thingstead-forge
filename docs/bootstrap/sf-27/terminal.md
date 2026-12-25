# Forge terminal design system

[Review session](README.md) · [Identity](../../IDENTITY.md) · [Nidavellir](../../../.tforge/nidavellir.yaml)

## Ten design principles

1. **Guided first, persistent thereafter.** First adoption opens setup. Later visits use the verified baseline with fresh bindings.
2. **Keyboard first.** Provide a visible focus and a keyboard route to every action.
3. **Progressive disclosure.** Keep the decision concise. Expand settings, evidence and exact diffs in place.
4. **Explain everything.** Show effective value, source, reason, restrictions and affected scope.
5. **Contextual visualization.** Highlight the selected component. Draw only evidenced dependencies.
6. **Capability-aware navigation.** Show relevant unavailable actions with reasons and no implicit setup.
7. **Approval by design.** Separate reading consent from a default-decline write prompt.
8. **One engine, multiple interfaces.** Render one semantic plan and keep presentation out of policy.
9. **Themeable from inception.** Resolve trusted semantic tokens with monochrome and ASCII fallbacks.
10. **Useful without AI.** Complete setup and local review offline without a model or subscription.

## Anatomy

Use the Thingstead home path and Forge wordmark in text. Rich clients use
the approved N3 hammer. Retain the host background by default. Apply
these trusted Nidavellir defaults where supported. Symbols always have labels.

| Semantic token | Value | Role |
| --- | --- | --- |
| color.background | #151616 | Optional canvas |
| color.surface | #1d1e1e | Command and status bars |
| color.text | #f2eadb | Main copy |
| color.muted | #b9b2a7 | Secondary explanations |
| color.border | #494540 | Nonessential dividers |
| color.accent | #edc986 | Focus and current stage |
| color.attention | #f59b6a | Decision or blocker |

At 100 or more columns show interaction beside context. Stack below 100.
Below 60 use numbered linear prompts. Preserve focus, selected IDs and
scroll anchor on resize. Wrap by terminal cell width without splitting
graphemes. Make every byte of a safe diff reachable. Plain output uses
no cursor motion, colors or box drawing. Respect NO_COLOR and reduced
motion. Never require a mouse, time limit or alternate screen.

```text
~/ Forge   [1 Scope]  [2 Practices*]  [3 Review]  [4 Approval]
demo/app/web                              demo
Which manager should Forge use?           + app  root, tools, web
> pnpm   pnpm-lock.yaml                   + api  Api.csproj
  npm    package-lock.json                Local preview ready
  Decide later                            Deployment blocked
Both lockfiles stay in place.             Isolation proof expired
Up/Down Move   Enter Select   E Evidence   ? Help   Esc Cancel
```

The focus marker is a cursor only. It never resolves conflicting evidence.
Use explicit labels and repeatable numbered answers in linear mode. At
approval the only default is No. Enter activates focus, Tab traverses
controls, arrows move options, E explains, D opens diff, ? opens a local
command list and Escape dismisses overlays before cancelling setup.
Ignore repeated confirmation keys. Ctrl+C before commit cancels. Restore
cursor, echo and input mode on normal exit, error and handled interrupts.

## Returning workspace

```text
~/ Forge    demo    revision 01    local
[1 Overview]  2 Catalog  3 Practices  4 Readiness  5 History
4 components in 2 repositories      Web manager   pnpm (reviewed)
0 declared dependencies             Preview       Ready
Pending decisions   none            Deployment    Blocked
E Explain    D Inspect changes    ? Commands
```

Overview prioritizes pending reviews. Catalog expands selected nodes and
their sources. Practices separates observed, configured and effective
values. Readiness distinguishes verified controls from availability.
History shows retained verified revisions and recovery status only.
Navigation and help never mutate state. Re-enter after scoped checks,
without a resident process, silent scan, cloud account or restored grants.

Render untrusted labels as bounded escaped text. Suppress control strings,
terminal hyperlinks, bidi overrides and raw diagnostics. Never evaluate
commands from metadata. Refuse approval when exact safe review is impossible.
Announce changed headings and blockers once in reading order. Provide a
linear transcript without animation. Progress reflects actual events only.

## Tooling assessment

Start with Go standard I/O for pure views, redirected output and a linear
interactive fallback. A rich terminal needs qualified TTY detection, cell
measurement and restoration. Evaluate Bubble Tea for event handling,
Bubbles for controls and Lip Gloss for styling against the same transcript,
accessibility, license, offline packaging and dependency gates. No toolkit
is selected here. Keep the reducer independent and require dependency review
before any addition. Defer graphical maps and natural-language commands.

## SF-27B implementation boundary

The internal Go package `internal/terminal` renders a static, monochrome
ASCII frame from an SF-27A session. It never changes terminal modes or
reads themes, environment variables or repositories. There is no timer,
alternate screen or animation. The same output works with NO_COLOR and
reduced motion. Non-ASCII characters and controls use visible Go escapes.
Local path spaces appear as `\x20`. Paths over 4096 bytes disable the
inspection question. The ASCII fallback avoids measuring host-dependent
glyph widths. Native Unicode layout and rich styling remain unqualified.

Use `Open` on each new session, then call `Render` with a column count and
a linear-mode flag. Resize the same screen to retain keyboard focus. The
whole frame is returned, with no viewport or scrolling. A host should
announce changed headings and blockers only once. Pass logical key names
and repeat status to `Key`. A number answers directly, arrows and Tab move
focus, Enter answers and ? opens help. Escape dismisses help. Linear and narrow menus spell out “Focused” on the current option.
The cursor alone never answers. A returned choice is a proposal tied to the displayed
prompt or plan. The coordinator checks freshness before handling it.

The question, catalog and manager summary label the repository, manifest
and stack separately. This distinguishes a nested repository ID from a
nested directory. If any focused identity field is empty or exceeds 4096
bytes, the manager menu is unavailable and no answer can be submitted.
An unrelated long label does not block a fully identified component.

This slice exposes no writer, CLI entry point, diff or approval action.
The dashboard shows only the verified revision and facts supplied by A.
The preview screen has no in-flight input listener. The guided host adds
cancellation during observation in SF-27D.

Run `go test -count=1 ./internal/terminal` to compare the wide, stacked,
linear and scope transcripts and exercise cases 11–20.

## SF-27D · Guided confirmation

Use `Guided` only in the interactive host. The existing `Open` view keeps
its preview shortcuts. In guided review **D** opens the complete local
diff as a separate step. Press **A** there to see target, counts, unchanged
repositories and readiness with No focused. The terminal returns a choice
to the host. It cannot issue an intent or perform a write. See the
[consent and parity contract](README.md#sf-27d--consent-and-parity).

For example, after **Yes, inspect**, the guided terminal displays
**Waiting for inspection results** with **Esc or Ctrl+C** to cancel.
The same controls apply when refreshing a choice or comparing the final
snapshot. A key used during a wait cannot answer the next prompt. JSON
and redirected text never install these controls.
