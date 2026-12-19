# The STEAD Method

**Specify · Translate · Execute · Assess · Deliver**

Thingstead Forge implements this method by default. An individual can use the same method with a checklist. The native workflow gives teams stable stage IDs, evidence requirements and replaceable implementations.

| Phase | Existing stage IDs | Exit question |
|---|---|---|
| **S · Specify** | 01 intake, 02 discovery, 03 specification | What user outcome is in scope, and how will we recognize it? |
| **T · Translate** | 04 experience, 05 architecture, 06 planning | Which screens, contracts, dependencies and tasks implement the outcome? |
| **E · Execute** | 07 preparation, 08 implementation | Is the candidate change checkpointed against a known baseline? |
| **A · Assess** | 09 verification, 10 acceptance | Does current evidence satisfy each requirement, and have the required reviewers accepted it? |
| **D · Deliver** | 11 release, 12 observation | Which artifact reached which environment, and what happened afterward? |

**13 · Retrospective** is a configurable feedback loop across the five phases. It can capture lessons, recommend an improvement or run an authorized trial. It cannot grant authority or silently weaken a check. Disabled retrospectives leave the release outcome intact.

## Example · Change a release artifact

1. **Specify.** Users must still be able to install Git Shelf from the Homebrew tap. Record a clean installation as an acceptance criterion.
2. **Translate.** Fjord identifies the downstream formula. The maintainer approves the packaging plan and its compatibility window.
3. **Execute.** Keel orders producer and consumer tasks. Ravn runs the appropriate agents in isolated checkouts.
4. **Assess.** Varde checks the candidate archive, checksum and clean installation against the selected revisions. A changed artifact invalidates the prior result.
5. **Deliver.** After the configured gate, publish the release, observe the distribution update and verify the installed version. A failed tap update leaves distribution incomplete.
6. **Retrospective, if enabled.** Edda records a proposal to check downstream consumers on future packaging changes.

## Adaptation

An isolated bugfix may enter directly without a roadmap. Combine lightweight stages or record why one does not apply. Return a failed check to the affected task. A scope change returns to Specify and invalidates only downstream evidence that relied on the previous scope. A SteadKit replacement must satisfy the same required outputs and authorization gates.

See the [workflow example](factory-spec/examples/Workflow.yaml) and [configuration reference](factory-spec/README.md).
