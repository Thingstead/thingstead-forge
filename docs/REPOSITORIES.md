# Thingstead repository strategy

**Accepted strategy** · Begin with one new public product repository, plus private operational configuration when shared execution starts. Keep product contracts, examples and executable behavior in the same review while interfaces are changing. Proposed names do not imply availability or creation.

## First public repository · Thingstead/thingstead-forge

```text
thingstead-forge/
  cmd/thingstead-forge/          command wiring for CLI, MCP, daemon, server and worker
  internal/
    app/                   workspace commands, queries and authorization
    havn/                  workspace membership and root binding
    fjord/                 catalog, evidence and impact traversal
    rune/                  configuration resolution and locks
    keel/                  state transitions, scheduling and leases
    ravn/                  agent sessions and checkpoints
    varde/                 verification and requirement evidence
    edda/                  memory, provenance and export
    north/                 optional product strategy
    saga/                  optional product planning
    stave/                 design system resolution
    broker/                privileged effects and policy checks
    adapters/              git, GitHub, storage, runtime and isolation adapters
    transport/             CLI, HTTP and MCP translation
  contracts/
    config/                YAML schemas, fixture documents and validator
    plugin/                SteadKit protocol and conformance transcripts
    api/                   public HTTP and event schemas
  sdk/                     SteadKit language helpers, added as used
  plugins/                 executable reference integrations
  profiles/                portable defaults, no private bindings
  workflows/               native STEAD definitions
  migrations/              SQLite and PostgreSQL migrations by dialect
  dev/aspire/              optional C# AppHost for distributed development
  testdata/                synthetic multi-repo and recovery fixtures
  docs/                    product, architecture, security and decisions
  .github/workflows/       CI, compatibility and release pipelines
```

This is a target map. Create a package when its first behavior exists. Use one Go module initially. The Go command wires dependencies. Transport adapters invoke application commands. Domain code owns narrow interfaces. Storage and provider implementations depend inward. A plugin cannot import internal packages. Publish the SteadKit protocol, test transcripts and language bindings from the same contract revision. Test a release candidate against the previous supported plugin version.

## Other repositories and extraction triggers

| Repository | When | Scope |
|---|---|---|
| Thingstead/homebrew-tap | Existing | Keep Homebrew distribution here. Add a Thingstead Forge formula only once there are release artifacts and an installation test. |
| Thingstead/git-shelf | Existing | Read-only upstream for the two-repo discovery pilot. |
| Thingstead/style-check | Existing | Evaluate as a verification adapter for supported stacks. Keep its own release cycle. |
| Private operations workspace | Before real organizational operation | Private catalog bindings, workspace policy, runbooks and internal references. No raw secrets, database dumps or public-source dependency on this repo. Reuse an existing protected store if available. |
| Thingstead/steadkit | When SDK consumers need independent releases or maintainers | Move public SDK helpers and protocol ownership together, pin the consumed version and retain compatibility fixtures in Thingstead Forge. |
| Thingstead/stave | When multiple real consumers share components | Versioned design packages, token sources, examples and migration notes. Keep the resolver in Thingstead Forge. |
| Thingstead/engineering-profile | When Thingstead publishes its reusable practices | Public opinionated profile referencing reviewed versions. Keep basic defaults bundled for offline onboarding. |
| Thingstead/thingstead-forge-studio | If GUI releases and permissions diverge | Visual clients generated against the supported API. Start in the product tree if the release cycle is shared. |

The operator selects a reviewed infrastructure binding for the target organization. A product blueprint cannot grant itself organization access. Protect infrastructure credentials and production policies outside the candidate checkout.

## Contributions and releases

External contributions run bounded validation on isolated runners without publication secrets. Require reviewed changes for workflow policy, infrastructure effects and protocol compatibility. Build immutable release artifacts in a clean pipeline. Keep the Homebrew formula downstream of a verified release. Pin plugin and schema versions separately from the binary version. An incompatible protocol revision requires a migration note and explicit compatibility test.

A change affecting plugin behavior, for example, should include the capability schema, transcript, adapter, policy rejection test and documentation in one review. When split, publish the compatible contract first, upgrade the host and consumers next, then retire deprecated behavior after observing adoption.
