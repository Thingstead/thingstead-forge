# SF-09E · STEAD handoff for standalone qualification

Read [AGENTS.md](../../../AGENTS.md), [the method](../../METHOD.md),
[D22](../../decisions/D22-native-preview.md), the [specification](README.md)
and the [A–D handoffs](../sf-09/handoff.md). This is the implementation brief.
A merged specification alone grants no execution or publication authority.

## Specify · Maintainer and implementation agent

Confirm live [#9](https://github.com/Thingstead/thingstead-forge/issues/9),
the merged specification SHA, authorized runners and target scope. The user
outcome is offline inspection from a verified native archive. Linux x64 and
macOS ARM64 are candidates. Windows x64 needs a native disposition including
safe refusal. Record the expected result for every Q gate before coding.

## Translate · Implementation agent

Create an isolated branch. Record external hashes for D16–D22, SF-04 through
SF-09E and the starting harness. Map gates to commands, host observers, control
failures and sanitized evidence. Plan these checkpoints in order.

1. **Identity and packaging** — exact PR and main revisions, independent archives,
   digest rejection and evidence collection.
2. **Standalone execution** — use the same fixture and expected outputs on
   Linux and macOS. Run Windows checks independently so a missing prerequisite
   cannot suppress other rows.
3. **Disposition** — assemble the gate results, original case mapping, measured
   driver comparison, supervisor decision and proposed SF-08 target list.

Keep changes in the spike harness, reviewed qualification workflow and evidence
documentation. Preserve the original assertions. Stop for new dependencies,
privileges, additional infrastructure, production code changes or public
contract changes. A failed inner sandbox permits only safe refusal and built-in
checks within their approved boundary.

## Execute · Implementation agent

Show a failing assertion before each fix. Test changed archive bytes, changed
executable bytes, stale checkout, absent observer and a false positive control.
Require each to block promotion. Build twice, run Q01–Q10 and capture the
actual exit, streams, process and filesystem observations. Run all 40 original
cases in their applicable modes. Do not start an unconfined peer to fill a gap.
Record unavailable modes explicitly. Keep artifacts disposable and credentials
out of the runner's test environment.

## Assess · Independent verifier

Use a separate clean checkout of the exact candidate. Verify the frozen hashes,
then run the baseline after locked dependency preparation.

```sh
export GOWORK=off GOTOOLCHAIN=local GOPROXY=off GONOPROXY=none
uv run --frozen python tools/check.py
uv run --frozen python tools/preview.py
uv run --frozen python docs/bootstrap/sf-09/check.py
go mod verify
go vet ./...
go test -count=1 ./...
go test -race -count=1 ./...
```

Use a supported host for the baseline. Follow the [existing replay procedure](../../../spikes/sf09d/README.md)
and the candidate's documented native recipes on the authorized runners.
Independently compare the archive members, hashes, command outputs, transcript,
endpoint controls and cleanup records. Check Q11–Q12 by removing one required
observation at a time. Ensure a failed optional backend cannot promote itself
or exclude a separately qualified core. Return discrepancies to Execute.

## Deliver · Maintainer

Submit a focused implementation PR referencing #9 and #8 with the complete
matrix, run links, limitations and reversal instructions. After merge, repeat
on the exact main SHA and refresh every affected row before approving the
report. Record the reviewed disposition on #9. With at least one qualified
core, send its evidence and exclusions to #8 for separate release work.
If none qualifies, retain the blocker and name the missing evidence.

Revert the implementation and remove only disposable test outputs to withdraw
the experiment. Preserve historical evidence and invalidate affected support
claims. No tagging, signing of releases, uploads or deployment in this handoff.

## Optional retrospective

Compare elapsed time, repeated work and missing evidence between PR and main.
Propose improvements for review. Never change policy or suppress a failing
gate automatically.
