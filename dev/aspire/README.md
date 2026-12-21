# SF-08D X1 · Disposable launchers

[Integration contract](../../docs/bootstrap/approval-store/integration/README.md) ·
[STEAD handoff](../../docs/bootstrap/approval-store/integration/handoff.md) ·
[Fixtures](../../docs/bootstrap/approval-store/integration/cases.csv)

This developer-only Linux ARM64 lab exercises startup and teardown with
synthetic data. D25 remains proposed. No GitHub access, publisher, real
identity, database, persistent objects or release rights participate.
The local and shared labels exercise separate scoped routes. Both use an
inert schema file until X2. This sandbox is for trusted fixed probes only.

## Reproduce from a clean reviewed commit

Use a local ARM64 Docker engine without proxy injection, Go 1.26.12,
Python 3.11+ and a clean shell. Keep the receipt file outside the checkout.
Review the build context and pins before preparation. Only Docker build
requires external access to MCR, NuGet and the Microsoft Aspire release.
Run from this directory.

```sh
set -eu
export GOTOOLCHAIN=local GOWORK=off GOPROXY=off
(
  cd lab
  test "$(go env GOVERSION)" = go1.26.12
  test -z "$(gofmt -l .)"
  go vet ./...
  go test -race -count=1 ./...
  CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -buildvcs=false -o ../probe .
)
python3 -m unittest -v
out=$(mktemp -d)
docker build --platform linux/arm64 --iidfile "$out/image" .
docker image inspect "$(cat "$out/image")" --format '{{.Id}} {{.Architecture}}'
```

An assessor reviews the resulting local image ID and build log separately.
Supply that exact sha256 ID as X1_IMAGE. A tag or a digest supplied by a
fixture is insufficient. From the same shell, run the offline phase.

```sh
python3 verify.py "${X1_IMAGE:?review the local image ID first}" > "$out/x1.jsonl"
wc -l "$out/x1.jsonl"
```

Require exit zero, all 36 distinct trials and matching evidence across
launchers. Keep the image ID, commit, tool versions and sanitized receipts
together. Rebuild after any change. Failed or partial output cannot qualify.
An interruption during container creation or loss of the Docker daemon may
require manual inspection of the exact run name with prefix `forge-x1-`.
Never remove unrelated resources. Revert this directory and its documentation
link to withdraw the lab. Discard the local image and ignored probe after use.

## Resource graph and controls

The Python supervisor creates a fresh unprivileged container by immutable ID,
checks its configuration before starting it, and owns cleanup. No pulls, host
mounts, ports, runtime socket or external routes. The root filesystem is
read-only. Two non-executable tmpfs mounts hold receipts and Aspire state.
The supervisor checks loopback and the kernel's no-route response to a
reserved test address. The Go processes reject extra network interfaces.

Both launchers use the same static Go binary and fixed arguments. The C#
AppHost uses AddGoApp, overrides the command and clears the Go tool prefix.
The dashboard is disabled. Readiness gates use WaitFor with scoped HTTP
health checks. Headless uses direct child processes with a minimal environment.
Storage on loopback port 18081 reads the synthetic schema on each request.
The peer on 18082 requires storage readiness. The driver rechecks both.
Each trial has its own network namespace, so the fixed endpoints never need
host port allocation. These processes share a trust boundary and Unix user.

| Case | Evidence required for each launcher and profile |
|---|---|
| X1-01 | Three live processes, v1 schema, ready receipts and successful lookup |
| X1-02 | Missing isolation declaration rejected before any Docker call |
| X1-03 | Unlisted command and changed image each rejected before creation |
| X1-04 | External override rejected by literal comparison before resolution |
| X1-05 | v0 schema, live storage returning 503, three-second hold and no peer or driver |
| X1-06 | Both namespaces readable by their own callers and empty 403 responses in both foreign directions |
| X1-07 | Parent marker absent from probes, mandatory request marker absent from response, resource and container logs |
| X1-08 | Interrupt the container at the armed driver barrier and independently check absence twice |

X1-02 through X1-04 test the shared preflight function. Unit tests replace
Docker with a call recorder and require zero invocations. Other trials inspect
actual container state, process inventory and receipts. The startup wait is
bounded at 120 seconds, cleanup at 60 and total trial at 300. A supervisor
failure aborts the matrix. No retries or skipped cases count as success.

## Dependency assessment

- Go 1.26.12 uses only the standard library in a separate module. The Python
  supervisor also uses only the standard library. No change to Forge dependencies.
- The [SDK image](https://mcr.microsoft.com/en-us/product/dotnet/sdk/about)
  and [Aspire 17.0.2 ARM64 archive](https://github.com/microsoft/aspire/releases/tag/v17.0.2)
  are digest-pinned in the Dockerfile. Locked NuGet restore covers the AppHost
  and Go hosting packages and transitive content hashes. Compilation runs
  without networking. The CLI bundle supplies the local DCP orchestrator.
- Aspire is MIT licensed. Reviewed NuGet metadata includes MIT, Apache-2.0,
  BSD-3-Clause and a bundled redistribution license for Fractions. Retain
  upstream licenses and notices. The SDK image and tool bundle include
  separately licensed components. No image or binary is distributed here.
- Aspire's launch-tool callback is experimental. The diagnostic suppression
  covers that call only. Recheck child arguments, offline behavior, licenses
  and cleanup on upgrades. Never accept a fallback to runtime compilation.
  The image includes build tools, which is why inputs must be trusted.

Continue to the [X2 persistent service lab](X2.md) for disposable SQLite and
PostgreSQL trials. The default Docker target still builds only X1.
