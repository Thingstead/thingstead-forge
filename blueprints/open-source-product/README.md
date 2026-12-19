# Thingstead open-source product blueprint

Use this when the repository and its planning board are intended to be public. The [blueprint](Blueprint.yaml) describes capabilities. A [project seed](../../.tforge/project.yaml) supplies names and a milestone. The [schema](ProjectSeed.schema.json) is an experimental companion to the core contracts. The [backlog](../../docs/bootstrap/BACKLOG.csv) supplies issue content and relationships.

Copy the two inputs for another project. Replace owner, repository, description, topics, title and milestone. Issue keys must be unique, for example APP-01. Leave Milestone empty for work beyond the first milestone. Run from the root.

```sh
uv run --frozen python tools/preview.py --seed /path/to/project.yaml --backlog /path/to/backlog.csv
```

This produces a desired inventory entry, Project settings, issue bodies, relations and one possible completion order. An empty Component option list means the operator supplies project-specific components. The preview cannot read live drift or grant approval. Public visibility is intrinsic to this blueprint. Never feed it private work or credentials.

## Apply contract for an operator or future adapter

| Stage | Owner | Preconditions and result |
|---|---|---|
| Discover | Read-only operator | Confirm owner, resource access, inherited rules, existing IDs and public-safe content. Treat permission errors as unknown. Stop on ambiguous names. |
| Provision | Infrastructure owner | Compare the inventory entry and submit a minimal PR. Review a one-create plan on the merged revision. Apply only the approved digest. Record repository ID and URL. Skip a matching managed repository. Reconcile unmanaged repositories before adoption. |
| Initialize | Repository maintainer | Seed a verified empty repository once. For existing content propose a reviewable diff. Run CI before requiring named checks. Enable private reporting and verify reviewer access. |
| Organize | Project administrator | Resolve the organization Project by saved ID or reviewed selection. Check public visibility separately. Link the repository. Add missing fields, views and repository milestone. Preserve user edits. |
| Seed | Issue maintainer | Search open and closed issues for exact body markers in the target repository. Verify ownership and identity before reuse. Create parents first, then remaining issues, then relations. Add each issue once to the Project. Preserve progress, assignees, closed work and edits. |
| Observe | Independent reviewer | Compare expected keys, parent links, blockers and milestone membership. Verify public pages as a signed-out visitor. Record gaps and follow-up work. |

Persist remote IDs, reviewed input digests and receipts in an operator-controlled ledger outside the public tree. Serialize writers per project. After an interrupted request, query for the result before retrying. Stop on duplicate markers, missing visibility or ambiguous outcomes. Never delete resources on omission. An unchanged second pass must propose zero writes. A title edit in GitHub must survive. An attempted cycle must fail before any write.

The preview implements local validation and planning only. Use a separate authorized integration for each provider. [Tracking conventions](../../docs/bootstrap/TRACKING.md) describe the first adoption.

## Verify a GitHub Project

Check repository issue access and organization Project access separately. Confirm the exact owner and repository in the import picker. Link the repository and verify the link from its Projects tab. Review ongoing auto-add rules separately from the initial import.

Use `project.viewDefinitions` for layouts and filters. The original `views` list remains available for display. Save each filter for everyone and reopen the view. Compare stable keys against `expectedSeedKeys` after expanding nested rows. Treat unrelated items as observations and preserve existing status, assignments and dates.

The roadmap selects issues with children. An initiative without children appears on the board until it gains a child. Review any unexpected parents. Keep the roadmap unscheduled until dates are agreed. Confirm signed-out access to the intended public items before recording success.
