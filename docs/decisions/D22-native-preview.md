# D22 · Native preview support policy

**Accepted · 20 December 2026 · Thingstead Forge maintainers**

Extends [D21](D21-qualification.md). Applies to [SF-09E](../bootstrap/sf-09e/README.md)
and the [SF-08 preview](https://github.com/Thingstead/thingstead-forge/issues/8).
Acceptance fixes the policy. Every platform still needs evidence and review.

## Problem and choice

A user should be able to unpack Forge and inspect a workspace offline without a
provider, development tools or extensions. The [SF-09D assessment](https://github.com/Thingstead/thingstead-forge/issues/9#issuecomment-7889882496)
shows that clean CLI execution, catalog recovery and confined peer execution have
different prerequisites. A single pass count hides those differences.

| Option | Evidence a user can rely on | Delivery cost |
|---|---|---|
| Advertise every successful build | Compilation alone misses loader and filesystem failures | Low initial cost, unverified downloads |
| Require every backend on every target | Tests modes the standalone user never invokes | A missing sandbox delays every archive |
| Qualify each target and capability separately | Every advertised mode has native evidence and a documented boundary | Maintain a matrix and rerun affected rows |

Choose separate qualification. Identify a target by OS, architecture and runtime
prerequisites. Record the tested OS build and toolchain. Never extrapolate to
other architectures or an untested minimum OS version.

## Decisions

- **Standalone core.** Prioritize Linux x64 and macOS ARM64. Evaluate Windows x64
  natively. Admit any subset that passes the [standalone gates](../bootstrap/sf-09e/README.md#acceptance-gates)
  and receives maintainer review. No guaranteed target count or automatic promotion.
  An empty set blocks packaging handoff.
- **Catalog.** Prefer modernc for the first persistent catalog because its build
  avoids a C compiler. Retain mattn as the smaller CGO comparator. Both passed
  recovery on the measured hosts. The pure Go experiment cost about 0.8–0.9 MB
  more per compressed catalog binary. Reconcile the [dependency and notice inventory](../bootstrap/sf-09/dependencies.md)
  and Windows findings before adoption. Neither driver enters the preview CLI.
- **Supervision.** Adopt worker ownership of admission, bounded stdio, deadlines,
  cancellation, process-tree cleanup and quarantine on uncertain cleanup, in line
  with [D10](D10-plugins.md). Retain the spike supervisor as a reference. A
  process group alone cannot establish filesystem or network isolation.
- **Extensions.** Keep third-party launch disabled on every target. A future
  backend needs reviewed identity binding through execution, per-runtime denial
  and resource controls, independent observation and zero survivors. Missing
  guarantees must cause refusal before launch. Built-ins retain their own access
  checks. The experimental SteadKit transcript grants no SDK stability promise.
- **Artifacts.** Require reproducible native archives from identical inputs.
  Pin the recipe, normalize metadata and compare independent generations.
  Bind evidence to the revision, archive and extracted executable. Follow
  [D19](D19-hybrid-dependencies.md) for source distribution. SF-08 owns the
  exact release bytes, approval and verification of published downloads.

## Review and reversal

Apply the [STEAD handoff](../bootstrap/sf-09e/handoff.md) on the actual candidate.
Reopen affected rows after changes to source, toolchain, OS image, compiler flags,
packaging, driver, protocol, isolation, permissions or evidence collection.
Retain prior observations with their original scope. Withdraw a disputed row
from the support list until reassessed. Supersede this decision for a policy
change. No release, privilege change or production dependency is authorized here.
