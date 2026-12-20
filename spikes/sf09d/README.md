# SF-09D · Isolation and qualification

This experiment is confined to fixed repository fixtures. No command loads third-party code.
Use the [frozen expectations](../../docs/bootstrap/sf-09/cases.json) and
[qualification rules](../../docs/bootstrap/sf-09/README.md) to interpret each run.

## Reproduce

From a clean checkout, prepare Go 1.26.12 and the locked inputs as in
[the read-only workflow](../../.github/workflows/sf09c.yml). After preparation use
`GOTOOLCHAIN=local GOWORK=off GOPROXY=off GONOPROXY=none` and the separate catalog cache.

```sh
uv run --frozen python -m unittest spikes.sf09d.test_admission spikes.sf09d.test_isolation
uv run --frozen python -m spikes.sf09d.run
python3 spikes/sf09d/linux/check.py --self-test
```

The portable run replaces a pinned peer before dispatch (E01), then removes the
backend and network guarantee separately (E07). A callback counts launches.
Both refusals must preserve the real CLI's discovery and explanation bytes (E08).
These are injected preflight conditions. A successful portable run leaves native
status unverified. Never set runner flags to force a local native run.

## Reading a candidate run

| Target | Core and catalog | Peers and isolation |
|---|---|---|
| macOS ARM64 | tar.gz, A/B measurements. Clean image and connection telemetry pending | Require C parity, D supervision and E controls on a disposable host |
| Linux x64 | tar.gz, A/B measurements plus [scratch checks](linux/README.md) | Simulated C and portable refusals only. No approved native peer backend |
| Windows x64 | zip, core and both drivers pending | No native replay or verified refusal yet |

The workflow records the revision and artifact hashes. A01–08 and B01–08 use
[the packaging harness](../sf09a/README.md) with separate pure Go and CGO builds.
Runner caches may be warm. The Linux scratch and packaged CLI builds both disable CGO. CI requires
the scratch digest to match the extracted CLI before combining observations. C01–08 retain
[the simulated transport](../sf09b/README.md) on both systems. D01–08 use
[the fixed fault responder](../sf09c/README.md) with an independent observer.

On hosted macOS, require the native flag. E02–06 use a fresh trusted Python
bootstrap, a kernel policy query against its live PID, synthetic secrets, a
private descriptor, a controlled loopback listener and process-group observation.
Any missing control or survivor stops replay. Only then do the two fixed peers
exchange the golden frames and reject unavailable handles in fresh sessions.
The Python bootstrap installs the profile before peer source runs. The Go
test build installs the same profile in package initialization after trusted
runtime startup. Both refuse an incomplete policy. The host mutates replies
for C04 and C07–08. C05 is a descriptor check. These mutations and the D
responder do not demonstrate faults inside each language runtime.

## Decision

Keep external launch disabled. A private staged copy and verified snapshots
assume a trusted host and same-user directory. Production needs an OS-specific
binding from verified identity to execution and independent per-runtime tests.
Retain the bounded supervisor as a reference until tree ownership and denial
are verified per backend. Compare modernc's compiler-free deployment with
mattn's native build and archive costs before selecting a driver. Neither is
added to the CLI. Publish measured results and gaps on [#9](https://github.com/Thingstead/thingstead-forge/issues/9).
No target advances to SF-08 without complete native evidence and review.
Revert this increment to remove the probes and restore the supervision-only job.
