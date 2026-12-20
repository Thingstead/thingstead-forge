# SF-09 · Four STEAD handoffs

Read [AGENTS.md](../../../AGENTS.md), [the method](../../METHOD.md), [D21](../../decisions/D21-qualification.md), [setup](README.md), [protocol](protocol.md) and [cases](cases.json). Confirm live #9, maintainer authorization and preceding merge for each increment. A begins on the reviewed specification merge. Use one isolated branch per increment.

At Translate, record base SHA, tool versions and external hashes of D16–D21 and the SF-04 through SF-09 contracts. Keep those inputs frozen. At Execute, capture a failing assertion and the minimum passing change. Keep experimental code in a separate spike harness. No shipping commands, public SDKs, production module edits, CI permission changes, live services or releases. Stop for unreviewed dependencies, changed contracts, new privileges or insufficient outer containment.

At Assess, a separate verifier repeats assigned and preceding cases on the exact candidate from a clean checkout. Include the [spec check](README.md), bootstrap checks, existing Go suites and offline regression evidence. Record commands, native environment, actual outcomes, missing rows and cleanup. At Deliver, provide a focused PR with the evidence, limitations and rollback. Refresh after any revision. Revert increments in reverse order and discard only disposable fixtures. A merged experiment grants no deployment permission.

## SF-09A · Native builds and catalog (A01–B08)

- **Specify** — Establish the toolchain-free CLI baseline and evaluate both [driver pins](dependencies.md) on all three targets.
- **Translate** — Prepare separate modules, native build recipes, notice inventories and the catalog oracle. Use a minimal inert Go peer for A08 until B supplies the real peer.
- **Execute** — Build and extract locally, test the core, inject transaction failures and capture comparative measurements.
- **Assess** — Verify clean-host results and inspect dependency and license differences independently. Keep any untested target pending.
- **Deliver** — Submit recipes, repeatable probes and candidate table. Hand the immutable release data and reopen harness to B. No driver adoption.

## SF-09B · Language interoperability (C01–C08)

- **Specify** — Require the same release evidence and lifecycle from independent Go and Python peers.
- **Translate** — Map the transcript to both peers and a test host. Allocate independent digest oracles and preapproved confined runners.
- **Execute** — Implement the narrow wire profile and replay positive and malformed conversations. Use simulated transports where containment is unavailable and label them accordingly.
- **Assess** — Rerun A08 on the real Go peer. Compare decoded messages, identity checks, input scope and authority rejection. Simulations cannot qualify a backend.
- **Deliver** — Submit both peers, transcript runner and compatibility report. Hand fault injection points to C.

## SF-09C · Supervision (D01–D08)

- **Specify** — Bound parser memory, cancellation, shutdown and descendant lifetime.
- **Translate** — Define monotonic timing probes, controlled faulty peers and an independent process observer. Require containment before spawning.
- **Execute** — Inject each fault and recover using A's committed catalog. Track ownership from launch through final pipe closure.
- **Assess** — Verify actual deadline bounds, clean restarts, no leaked output and zero survivors outside the supervisor's own accounting.
- **Deliver** — Submit the supervisor comparison, fault transcripts and cleanup evidence. Hand the experimental adapter and residual risks to D.

## SF-09D · Isolation and qualification (E01–E08 and full replay)

- **Specify** — Qualify each native mode independently and preserve standalone discovery on unsupported hosts.
- **Translate** — Map filesystem, network, credential and tree guarantees to OS controls. Prepare a disposable local listener, random canaries, an external observer and positive controls.
- **Execute** — Exercise admission and denial, then rerun all applicable cases with real enforcement. Keep probes inside the outer test environment.
- **Assess** — Correlate host audit, endpoint and process evidence. Missing controls invalidate a denial claim. Quarantine failed modes and retain unsupported rows.
- **Deliver** — Publish the reviewed matrix and rationale on #9, propose follow-up decisions and pass qualified targets to SF-08. Do not publish artifacts.
