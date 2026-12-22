# Tracking Thingstead Forge development

**Accepted operating model** · Use GitHub for public collaboration, Git for portable specifications and chat for design. Self-hosters can use local files or another tracker.

| Information | Authority | How to avoid drift |
|---|---|---|
| Product intent, acceptance criteria, architecture, method | Reviewed files in Git | Issues point to stable IDs and a specific revision for approval. Revise the files when scope changes. |
| Work status, owner, discussion, blockers | GitHub Issues | One issue per meaningful deliverable. Pull requests link the issue. Keep task checklists small. |
| Target release and completion | Repository milestone | One M1 milestone for the product repository. Add parent issues and delivery issues. Counts include parents. |
| Cross-repository views | Organization Project | Show the same issues. Keep status here and use open/closed as the issue lifecycle. Avoid duplicating status in YAML. |
| Review and release | PR review, checks and published artifact evidence | A board move or chat agreement cannot grant release permission. |
| Private operations or vulnerabilities | Restricted workspace or security channel | No private titles, credentials or incident details in public fields. |

The [delivery board](https://github.com/orgs/Thingstead/projects/5/views/1) groups issues by Status. The [M1 table](https://github.com/orgs/Thingstead/projects/5/views/2) follows the [repository milestone](https://github.com/Thingstead/thingstead-forge/milestone/1). Expand parent rows to see child issues. The [initiative roadmap](https://github.com/orgs/Thingstead/projects/5/views/3) shows issues with children. Use native dependencies to record blockers. Keep dates empty until forecastable.

[Seed backlog](BACKLOG.csv) is the historical launch snapshot. Match its keys to issue body markers. Use GitHub for subsequent tracking and close parents after linking acceptance evidence.

**Example.** A maintainer agrees in chat to restrict the first reader to literal archive references. Update the M1 acceptance example in a reviewed commit. Link it from SF-04, summarize the decision and mark the item Ready. A contributor opens a PR with the fixture evidence. Close SF-04 on merge. Keep the initiative open until its remaining acceptance cases pass.

A future GitHub adapter can read issues by stable external ID, preview changes and detect conflicts before enabling scoped writes. Avoid building synchronization for M1. A local contributor can use the same [handoff](handoff.md) with a Git review log.

[GitHub Projects](https://docs.github.com/en/issues/planning-and-tracking-with-projects/learning-about-projects/about-projects) · [Milestones](https://docs.github.com/en/issues/using-labels-and-milestones-to-track-work/about-milestones) · [Sub-issues](https://docs.github.com/en/issues/tracking-your-work-with-issues/using-issues/adding-sub-issues)

## M1 coverage

The initial import contained 16 issues, four parent links and fourteen blocker relationships. Fifteen issues entered M1. [SF-10](https://github.com/Thingstead/thingstead-forge/issues/10) remained outside M1 for the Keel experiment ahead of M2. SF-13 and SF-14 cover the web experience.

## M1.5 coverage

[Configure Your Factory](M1.5.md) has its own [milestone](https://github.com/Thingstead/thingstead-forge/milestone/2).
Find SF-20 through SF-31 on the same project by filtering for
`milestone:"M1.5 — Configure Your Factory"`. Track prerequisites with native
blockers. The original M1 seed and its preview remain historical fixtures.
