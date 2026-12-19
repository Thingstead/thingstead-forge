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

There is no released CLI yet. The Python preview reads the project blueprint and backlog, then shows the proposed repository settings, GitHub Project, milestone and issue dependencies. From a trusted checkout with Python 3.11+ and uv installed, run

```sh
uv run --frozen python tools/preview.py
```

The first run may download Python dependencies. The preview itself reads local files, prints JSON and needs no credentials. It does not create repositories or publish issues. See [how to adapt the blueprint](blueprints/open-source-product/README.md).

## Explore the design

- [The STEAD Method](docs/METHOD.md) covers Specify, Translate, Execute, Assess and Deliver.
- [Architecture](docs/ARCHITECTURE.md) describes local execution and shared workers.
- [Configuration reference](docs/factory-spec/README.md) includes alpha schemas and examples.
- [Roadmap](docs/ROADMAP.md) and [first contribution](docs/bootstrap/handoff.md) show what comes next.
- [Documentation index](docs/README.md) links the full handbook.

The complete factory is intended to run on infrastructure you control. Thingstead Forge Cloud is a planned optional managed service. Third-party providers can have their own terms and costs.

[Contribute](CONTRIBUTING.md) · [Governance](GOVERNANCE.md) · [Security](SECURITY.md) · [Apache-2.0](LICENSE)
