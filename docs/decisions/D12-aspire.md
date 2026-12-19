# D12 · Optional Aspire development environment

**Accepted · 19 December 2026 · P01, P07, P11**

Use Aspire for local development of the shared platform. Start with a C# AppHost under `dev/aspire/` using [Aspire.Hosting.Go](https://aspire.dev/integrations/frameworks/go-apps/). The AppHost language is a contributor tooling choice. Go owns all application behavior.

A hand-written launch script would reduce prerequisites but also leave endpoint wiring, readiness and diagnostics to maintainers. Aspire adds a .NET toolchain and a container runtime for the database to this development path. Keep standalone use and core tests independent of both. Keep deployment ownership with the workspace infrastructure provider.

Validate by running the same recovery fixture under Aspire and in headless CI, then running discovery on a clean machine with the released binary alone. Revisit the host if it requires divergent service behavior or production credentials.

[Development topology and experiments](../SPIKES.md)
