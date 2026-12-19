# D10 · SteadKit process protocol

**Accepted · 19 December 2026**

Use versioned JSON-RPC over standard input and output for external plugins, with capability-scoped handles and enforced OS isolation.

## Tradeoffs

Direct Go plugins restrict platform and build compatibility. MCP remains a client surface. A separate protocol needs framing, cancellation and compatibility fixtures.

## Acceptance test

Prove interoperability with two languages and verify negative permission cases using actual isolation.

[Technical review](../TECHNICAL.md) · [Repository strategy](../REPOSITORIES.md)
