# SF-31 · Public self-adoption and reproducible factory bootstrap

[Issue #84](https://github.com/Thingstead/thingstead-forge/issues/84) ·
[D37](../../decisions/D37-self-adoption.md) · [Cases](cases.json) · [STEAD handoffs](handoff.md)
· [Harness contract](../sf-30/harness.md)

## Public maintainer walkthrough

Require a qualified [SF-30](../sf-30/README.md) target, approved scope and
a verified public candidate. Prepare a clean pinned public Forge checkout,
an empty sibling called factory and a fresh private application state root.
Keep the binary and all evidence outside both directories. Disconnect the
trial from external services before invoking it. Use no private profile or
Forge-specific code path. These proposed commands require the future
onboarding implementation.

```sh
thingstead-forge init --workspace ./factory --name forge \
  --repo thingstead/thingstead-forge=./thingstead-forge --format json
thingstead-forge init --workspace ./factory --name forge \
  --repo thingstead/thingstead-forge=./thingstead-forge
```

1. **Reference.** The external assessor verifies [reference.json](reference.json)
   against clean commit 0e7a5f5 from #89. It contains 495 tracked entries,
   six Go modules declaring 1.26.12 and one .NET project. The root mise
   hint agrees. The manifest pins eight input files and five protected
   resources. It is a historical trial input. Review a separate fresh
   manifest and expected changes when testing a different revision.
   Never make the product consult this reference.
2. **Inspect.** Confirm only the selected root. The candidate may check
   the permitted workspace marker, never read the checkout-local project
   seed or theme. The external assessor independently compares the entire
   tree including new files, modes and bytes. Preserve .tforge/project.yaml,
   .tforge/design.yaml, .tforge/nidavellir.yaml and both docs/brand SVGs.
3. **Review.** Compare canonical JSON and interactive plans at equal inputs.
   Inspect all local candidate bytes and ownership. Retain a redacted diff
   and actual readiness gaps. Never invent an override to force a third
   document. Do not run mise tasks, builds or package managers. Stop on
   unexpected scope or incomplete evidence.
4. **Adopt.** Approve the reviewed change only in the terminal. Verify the
   local receipt and fresh baseline. Restart, rebind explicitly and repeat.
   Require unchanged and zero new writes. Compare checked-out bytes again.
5. **Reverse.** Use the separately reviewed SF-28 inverse for unchanged
   owned outputs. Prove the initially empty destination is restored and
   protected audit history retained. On another copy, edit one output
   and require refusal. Never clean up by recursively removing user files.
6. **Reproduce.** A fresh maintainer repeats the public path on another
   clean copy with independent controls. Compare portable files, logical
   plans and readiness reasons. Explain environmental differences. Stop on
   private prerequisites or special-case handling. Deliver all 24 records,
   the SF-30 assessment binding and redacted evidence for review.

Keep issues open until independent implementation acceptance. The 24 cases
supplement the 416 prior definitions. This document makes no runtime claim.
