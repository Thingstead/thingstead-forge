# D27 · Bounded discovery for mixed repositories

**Proposed · 22 December 2026 · Thingstead Forge maintainers**

[Proposal and feedback](https://github.com/Thingstead/thingstead-forge/issues/74#issuecomment-7961778920)
· [SF-21](../bootstrap/sf-21/README.md) · [D26](D26-workspace-adoption.md)
· [Governance](../../GOVERNANCE.md)

Allow feedback through at least 2026-12-29 17:57:40 UTC. Record the
lead decision and dissent separately after considering D26. Neither a
specification merge nor elapsed time adopts this proposal.

## Problem

Forge contains multiple Go modules alongside a .NET project and mise configuration. Maintainers need evidence per component without evaluating repository code or inspecting unrelated siblings.

## Options and trade-offs

A single stack per repository loses nested modules. Invoking native tools could execute untrusted configuration. Extending the existing closed result enum in place could break clients.

## Proposed decision

Keep SF-05 traversal limits and explicit bindings. Use a separate internal inventory for onboarding. Read Go module declarations and literal mise tool hints from bounded bytes. Treat workspace and replacement paths as data. Never follow them to expand access, run tasks or infer installed versions. Support both D26 layouts.

## Compatibility and migration

Keep the Node and .NET discover result, profile inputs and MCP behavior unchanged. Existing consumers need no migration. Require separate review for any public inventory version or new parser dependency.

## Verification and review trigger

Verify no unselected directory was listed and no task ran. Reopen for a new ecosystem, wider traversal or tool execution.
Use the [acceptance cases](../bootstrap/sf-21/cases.json) and
[independent handoffs](../bootstrap/sf-21/handoff.md).

Which unsupported declarations should block a component, and which should remain diagnostics?
