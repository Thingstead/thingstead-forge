# First implementation handoff · M1 / PR 01

**Status** · Draft for construction review. No approval or execution is implied.

**Outcome** · Given two explicitly selected synthetic checkouts, explain why a Git Shelf release change could affect the Homebrew tap. Follow the [terminal sketch](M1.md) and [engineering conventions](ENGINEERING.md).

**Inputs** · Record the base revision, approved scope and fixture digests. Use one matching formula, a misleading filename with an unrelated archive URL, a missing formula and a planted hook that would leave a marker if invoked.

**Allowed work** · Add the Go module, command, focused reader, synthetic fixtures, tests and contributor instructions. Propose minimal read-only CI for separate review. No network access during discovery, repository script execution, managed checkout writes, release workflow, account credentials or database dependency.

**Acceptance** · Only the matching fixture produces the distribution claim. Include its evidence path and keep installation unknown. Neither checkout changes. No hook marker appears. A fresh checkout reproduces the result. Report unsupported syntax as unknown.

**Return** · Candidate revision, changed files, exact reproduction commands, test results, known limitations and the smallest revert. Stop for a changed public contract, broader file access or a missing decision. Leave merge and release to the maintainer.
