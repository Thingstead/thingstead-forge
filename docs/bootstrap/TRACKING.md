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

Start with one public organization Project named Thingstead Forge, one repository milestone named M1 — Understand and Recover and three views. Use a board grouped by Status, an M1 table filtered to the milestone and a roadmap filtered to parent initiatives. Suggested statuses are Inbox, Ready, In progress, In review and Done. Use a blocked label with a linked dependency. Keep dates empty until forecastable.

[Seed backlog](BACKLOG.csv) is a planning worksheet. IDs are local keys. It has no GitHub issue numbers or live links. Create parent issues first, then resolve parent keys and dependencies to actual links. The file is not a native GitHub import format. Keep the Keel experiment outside M1. Close parents after acceptance evidence is linked. Convert the worksheet to a historical snapshot once seeded.

**Example.** A maintainer agrees in chat to restrict the first reader to literal archive references. Update the M1 acceptance example in a reviewed commit. Link it from SF-04, summarize the decision and mark the item Ready. A contributor opens a PR with the fixture evidence. Close SF-04 on merge. Keep the initiative open until its remaining acceptance cases pass.

A future GitHub adapter can read issues by stable external ID, preview changes and detect conflicts before enabling scoped writes. Avoid building synchronization for M1. A local contributor can use the same [handoff](handoff.md) with a Git review log.

[GitHub Projects](https://docs.github.com/en/issues/planning-and-tracking-with-projects/learning-about-projects/about-projects) · [Milestones](https://docs.github.com/en/issues/using-labels-and-milestones-to-track-work/about-milestones) · [Sub-issues](https://docs.github.com/en/issues/tracking-your-work-with-issues/using-issues/adding-sub-issues)

## M1 coverage

Seed all 16 records in the product repository. Assign 15 to M1. Keep SF-10 in the Project for M2 preparation. SF-13 and SF-14 track the visible web experience. Avoid publishing private implementation links. Check the four parent links and fourteen explicit dependency edges after seeding.
