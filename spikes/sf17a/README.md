# SF-17A · macOS ARM64 runtime preflight

[Contract](../../docs/bootstrap/sf-17/README.md) · [M01–M04](../../docs/bootstrap/sf-17/cases.json) · [Handoff](../../docs/bootstrap/sf-17/handoff.md) · [D24](../../docs/decisions/D24-macos-qualification.md)

This preflight exercises one fixed native control. It never launches Forge,
a discovered tool or a plugin. Success leaves standalone qualification pending.
Keep the [SF-09 checks](../sf09e/README.md) and their own evidence separate.

## Reproduce

Run the tests with the frozen environment from the repository root.

```sh
uv run --offline --frozen python -m unittest spikes.sf17a.test_runtime spikes.sf09e.test_package
```

The native run requires a clean checkout on an expendable, non-root
GitHub-hosted Apple Silicon runner with the [workflow](../../.github/workflows/sf09c.yml)
inputs already prepared. Supply an expected full commit and image tuple.
Use the exact main revision for handoff. PR observations are provisional.

```sh
export GOTOOLCHAIN=local GOWORK=off GOPROXY=off GONOPROXY=none CGO_ENABLED=1
.venv/bin/python -m spikes.sf17a.run "$EXPECTED_SHA" "$EXPECTED_IMAGE" "$EXPECTED_IMAGE_VERSION"
```

When CI passes its own ImageOS and ImageVersion, this records the current
image for discovery. Only an independent reviewer can match it to an approved
image. For a replay, supply the previously reviewed tuple independently.
Check OS build, architecture, dynamic dependencies, recipe and code hashes
against the complete record. Do not infer a supported minimum macOS version.

## Evidence and limits

- **M01** uses the [single-member recipe](../sf09e/package.py) twice from
  independent local clones with shared prepared caches. Require the native
  host and toolchain, clean Go stamps, identical hashes, wrong-digest
  rejection, verified extractions, thin ARM64 headers and recognized system
  libraries. No release archive is created.
- **M02** uses the disposable runner account. The builder and probe share
  its numeric UID. The probe gets its own process group and deny-by-default
  [policy](runtime.sb) before its first instruction. Only the fixed binary,
  system loader and runtime dependencies, read-only synthetic workspace,
  private home and writable scratch are in scope. Loader bootstrap permits
  literal reads of the root directory and OS cryptex ancestors. No recursive
  root access or additional executable is allowed. There are no extra mounts.
  HOME, TMPDIR and an empty PATH replace the parent environment. Check the
  live fixture read and write policy from the parent while the probe waits.
- **M03** checks that absolute tool paths remain accessible to the parent
  with PATH empty. Test all six inert executable sentinels and installed
  tools found by name. The parent checks denied reads through the kernel.
  The [control](control.c) must read the fixture and fail to open or access
  the excluded files as executables. No tool is invoked.
- **M04** plants a random synthetic credential in the parent environment
  and a separate file. Prove the matching high descriptor is inheritable
  in the parent. Pass only standard I/O pipes to the child. Require the
  variable to be absent, the handle closed and the path denied. No marker
  value, child output or private filesystem path belongs in the report.

Any missing prerequisite or inconclusive control stops the command with a
nonzero exit and no admission. Treat observed violations as failures.
Quarantine a runner if process-group or filesystem cleanup is uncertain.
Preserve the sanitized failure category. If the host cannot enforce the
policy, request a separate review for a clean disposable ARM64 VM with a
dedicated unprivileged identity and an external observer.

Before admitting Forge, SF-17B must demonstrate complete independent
observation, including attempted traffic and teardown. SF-17C must bind
the entry point to the verified extracted CLI, repeat the controls on the
same policy and complete Q01–Q12 on main. Revert the preflight and its CI
step together to withdraw this experiment. No persistent installation,
release authority or support claim changes.
