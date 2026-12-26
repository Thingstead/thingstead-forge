<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/brand/forge-gold.svg">
  <img src="docs/brand/forge-ink.svg" width="72" height="72" alt="">
</picture>

# Thingstead Forge

**Thingstead Forge** is an open-source, self-hostable software factory in early development. It brings a workspace of repositories, engineering conventions and coding agents into one reviewable delivery process. You decide where a human needs to step in.

Start with a question a maintainer might ask before renaming a release archive.

> Which other repository depends on this filename, and how do we know?

Our [first milestone](docs/bootstrap/M1.md) will trace a Git Shelf archive to its Homebrew formula, show the evidence, and flag it when the source changes. A formula reference can explain the dependency. A successful install needs separate evidence.

The planned home is `forge.thingstead.io`. The CLI will use `thingstead-forge`, with `tforge` as an opt-in shorthand. The workspace configuration lives in [`.tforge/`](.tforge/project.yaml). See the [identity guide](docs/IDENTITY.md).

## Try the project preview today

Preview the project plan from the [seed](.tforge/project.yaml) and [backlog](docs/bootstrap/BACKLOG.csv). The Python tool reads local files and prints JSON. It needs no credentials and makes no changes on GitHub.

From the root of a trusted checkout with Python 3.11+ and uv installed, prepare the locked dependencies once. This step may need internet access.

```sh
uv sync --frozen
```

You can now run the preview offline.

```sh
uv run --offline --frozen python tools/preview.py
```

Look for `"mode": "offline-preview"`. The output describes the original project plan, so it won't reflect live issue status.

- `inventory` shows the proposed visibility, description and topics for `thingstead-forge`.
- `milestone` names **M1 — Understand and Recover**. Of the 16 entries in `issues`, 15 belong to M1. The SF-10 research spike has a null milestone.
- Find SF-05 in `issues`. Its `parent` is the SF-01 initiative. Its `blockedBy` list contains SF-04, a prerequisite. In `completionOrder`, SF-04 comes before SF-05, which in turn precedes SF-01.

To try the Go CLI, [build it from source](CONTRIBUTING.md#run-the-offline-go-slice) and use explicit repository paths. For a read-only adoption plan, see the [init preview](docs/bootstrap/sf-20/README.md). There is no released CLI yet. The [M1 demo](docs/bootstrap/M1.md#proposed-acceptance-demo) shows planned shortcuts such as `tforge discover .`.

See [how to adapt the blueprint](blueprints/open-source-product/README.md).

## Explore the design

- [The STEAD Method](docs/METHOD.md) covers Specify, Translate, Execute, Assess and Deliver.
- [Architecture](docs/ARCHITECTURE.md) describes local execution and shared workers.
- [Configuration reference](docs/factory-spec/README.md) includes alpha schemas and examples.
- [Roadmap](docs/ROADMAP.md) and [first contribution](docs/bootstrap/handoff.md) show what comes next.
- [Documentation index](docs/README.md) links the full handbook.

The complete factory is intended to run on infrastructure you control. Thingstead Forge Cloud is a planned optional managed service. Third-party providers can have their own terms and costs.

[Contribute](CONTRIBUTING.md) · [Governance](GOVERNANCE.md) · [Security](SECURITY.md) · [Apache-2.0](LICENSE)
