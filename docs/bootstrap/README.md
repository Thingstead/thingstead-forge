# Building Thingstead Forge with the STEAD Method

**Proposal for maintainer review · Handbook 0.10**

Our first customer is a Thingstead maintainer returning to a change after losing their agent session. They should be able to explain what depends on the change, why they believe it and which evidence needs refreshing. An individual should be able to do the same with two local checkouts and no hosted account.

## The first work cycle

Use one reviewed initiative, a short plan and the pull request as the work record. Record each decision once and link to it. Use a local review log for an offline contributor. Keep current authorization in the review system. A checked-in statement that work is approved cannot authorize a merge or release.

| STEAD stages | What happens on the first change | Who decides |
|---|---|---|
| 01–03 Specify | Ask what could break if Git Shelf changes its archive name. Inspect the two snapshots. Agree that a formula reference proves a consumer relationship and leaves installation unknown. | Maintainer owns intent and success criteria. |
| 04–06 Translate | Sketch the terminal output in [M1](M1.md), define the structured result, select fixture revisions and name the allowed files. | Maintainer opens the construction gate for this scope. |
| 07–08 Execute | Record the base commit. An implementer adds a failing fixture, the smallest reader and command, then checkpoints the diff and test instructions. | Agent can iterate within that scope. Changed authority, requirements or public contracts return to review. |
| 09–10 Assess | A fresh checkout runs trusted checks. A reviewer tries a misleading filename and a missing source. Attach the candidate revision, results and gaps. | Maintainer accepts the inspected revision. A changed candidate requires fresh evidence. |
| 11–12 Deliver | Merge a reviewed increment. At the milestone boundary separately approve a tagged preview, smoke-test its actual archive offline and record the digest and result. | A maintainer controls publishing. A merged PR alone cannot publish. |
| 13 Retrospective | If enabled, record one observed failure, its evidence, a proposed change and a way to evaluate or undo it. | Suggest only by default. A maintainer reviews changes to the method. |

An agent can fill multiple roles during a solo project. CI or a separately invoked verifier must reproduce the evidence. A solo maintainer can make the final decision. No extra subscription or second employee is required.

## Transfer responsibility gradually

1. **Manual.** The handbook, Git and human review run the process. An agent can work from the [handoff](handoff.md) alone.
2. **Observe in M1.** Compare Thingstead Forge's findings with a human inventory. Run it on its own checkout as a smoke test. Keep the two-repository fixture as the objective integration test.
3. **Assist in M2.** Let Keel checkpoint and resume one bounded change. Interrupt the worker deliberately. Compare the recovered candidate and approvals with the independent review log before relying on it.
4. **Delegate by capability.** Enable proposal creation, then scoped writes, then release requests separately. Require a passing recovery drill for each new authority. Keep publishing credentials outside the candidate and its workers.
5. **Improve.** Turn a repeated failure into a proposed fixture or convention. Track recurrence on subsequent comparable changes. Retire ineffective rules.

For changes to Thingstead Forge itself, the last trusted release or an external CI harness verifies the candidate. New checks can provide supplementary evidence. A candidate cannot make its own weaker policy authoritative. If Thingstead Forge breaks, continue with the manual checklist and direct Go commands. Preserve the failed run for diagnosis.

## Workspace discovery

[SF-05 specification](sf-05/README.md) · [Acceptance cases](sf-05/cases.json) · [Increment handoffs](sf-05/handoff.md)

## Planning records

[Product](Product.yaml) → [Milestone](Milestone.yaml) → [Discovery](Initiative.discovery.yaml), [explanation](Initiative.explain.yaml) and [recovery](Initiative.recover.yaml). These draft records use the existing alpha schemas and reference the [feature workflow](../factory-spec/examples/Workflow.yaml). The workflow names describe manual steps until handlers exist. Metadata versions identify document revisions.

[Engineering conventions](ENGINEERING.md) · [Milestone walkthrough](M1.md) · [Handbook](../README.md)

[SF-06 specification](sf-06/README.md) · [Acceptance cases](sf-06/cases.json) · [SDK review](sf-06/dependencies.md) · [Increment handoffs](sf-06/handoff.md)
