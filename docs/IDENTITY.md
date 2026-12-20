# Stead · Product identity

**Accepted · 19 December 2026 · [Decision D15](decisions/D15-identity.md)**

Thingstead is the publisher. **Stead** is the family name for its software engineering tools and practices. **Thingstead Forge** is the open-source, local-first software factory. It implements the **STEAD Method**. Developers use **SteadKit**, the extension SDK, to add providers, blueprints and workflow stages.

Use `~/thingstead-forge` as a visual signature. The mark belongs to Thingstead and evokes a developer's home directory. In a shell, `~/` expands to a path. Show proposed commands as `thingstead-forge init`, never as the visual signature. The primary command is `thingstead-forge`. The optional `tforge` shorthand invokes the same executable with identical arguments, configuration, permissions and exit status. Use the full command in scripts and installation examples. Offer the shorthand only by explicit opt-in and check for an existing executable, shell function or alias first. [Datadog also distributes a command named tforge](https://pkg.go.dev/github.com/DataDog/tforge/cmd/tforge). Leave existing commands untouched. The configuration directory name is independent of alias installation.

| Surface | Name |
|---|---|
| Product and organization Project | Thingstead Forge |
| Public repository | `Thingstead/thingstead-forge` |
| Product website | `forge.thingstead.io` |
| Workspace settings | `.tforge/` |
| Managed offering | Thingstead Forge Cloud |

The website and CLI are planned. The local demo accepts both spellings.

## Names in context

- **Product** — Use Thingstead Forge consistently, including search titles, integration listings and issue templates.
- **Method** — STEAD expands to Specify, Translate, Execute, Assess, Deliver. Use title case for the family name Stead. The method can be documented and adopted independently.
- **Interfaces** — Thingstead Forge Studio covers visual clients. Use Thingstead Forge CLI, Thingstead Forge Server and Thingstead Forge Runner for the corresponding distribution roles.
- **Extension authors** — SteadKit names the SDK and contract tooling. A plugin built with SteadKit still declares its own publisher, compatibility, capabilities and permissions.
- **Component names** — Pair each Nordic name with its function on first use. Search, navigation, help and accessible labels should work with everyday terms such as workspace, agents and verification.

## Component directory

| Name | User-facing function | Responsibility and boundary |
|---|---|---|
| Havn | Workspace | Registers repositories, component roots and local bindings. Resolves membership for the authorized workspace. |
| North | Strategy | Holds objectives, product principles and prioritization criteria. Optional for direct work. |
| Saga | Product planning | Links vision, roadmap, milestones and initiatives. Tracks progress against the objectives in North. |
| Fjord | Software catalog | Maps dependencies, ownership, deployment relationships, provenance and impact across repositories. |
| Rune | Configuration | Resolves profiles, locks, overrides and policy inputs. Enforcement remains with the authorization and execution boundaries. |
| Stave | Design system | Supplies design tokens, themes, components, patterns and approved screen references. |
| Keel | Core runtime | Persists workflow state, schedules tasks, issues leases and coordinates recovery. |
| Ravn | Agent execution | Runs an assigned role through a compatible adapter and returns progress, patches and evidence. |
| Varde | Verification | Connects independent checks and review evidence to acceptance criteria. Protected actions still require valid authorization. |
| Edda | Institutional memory | Preserves decisions, provenance and reviewed lessons. Proposed lessons have no automatic policy authority. |

These are product names inspired by Nordic language and imagery. Their responsibilities are architectural groupings. They do not require ten processes, repositories or separately installed packages.

## Usage example

A maintainer opens **Workspace · Havn**, checks **Impact · Fjord**, and asks Thingstead Forge to prepare a change. A status message might read “Assess · Two checks passed. Mobile review is pending.” The details show evidence from Varde and link to the applicable Edda decision. A first-time user can complete the review without knowing any component name.

## Nidavellir

Nidavellir is the default dark theme for Thingstead Forge. The [design configuration](../.tforge/design.yaml) selects the [initial token set](../.tforge/nidavellir.yaml). An explicit selection takes precedence. The default leaves light mode and the settings of managed repositories alone.

The proposed palette uses charcoal surfaces, ivory text, muted gold for focus and copper for attention. Communicate status in words as well as color. The theme name is agreed. The exact palette remains provisional. Keep the Thingstead Home Path mark as the publisher identity.

## Forge mark

**Contour** is the Thingstead Forge mark. A rounded border follows the silhouette of the S3C Rounded hammer. The left half of the T forms the tapered peen. The two straight arms of the F align to form the flat striking face. Preserve the 18° tilt, spacing between the border and hammer, rounded corners and open gap between the parallel handle strokes.

Use the [gold SVG](brand/forge-gold.svg) on dark backgrounds and the [ink SVG](brand/forge-ink.svg) on light backgrounds. Pair it with **Forge** when the Thingstead name is already visible. Give standalone uses the accessible name **Thingstead Forge**.

### Using the name and logo

Use the Forge mark to identify Thingstead Forge in documentation, articles and links. Keep the Thingstead publisher mark separate. For a fork, integration or hosted service, use your own name and icon as the primary identity. Describe compatibility in plain language and avoid implying that Thingstead operates or endorses the offering. See [governance](../GOVERNANCE.md) for stewardship and [the license](../LICENSE) for project terms.
