# Thingstead Forge · Security model for factory/v1alpha1

Proposed behavior for discussion, not an implementation or security certification. These examples assume a trusted host OS and administrator. A compromised control plane, hypervisor or provider remains a separate operational risk.

## Start small
A missing securityPolicy selects built-in personal defaults for a local workspace. A shared workspace requires an administrator-approved binding before any execution. Read-only discovery remains available within the caller's scope. Set spec.securityPolicy on Workspace to the approved SecurityPolicy name. Its extendsPolicy must match Workspace.spec.policy or the corresponding built-in default. Reject unresolved identifiers and conflicting bindings before running. [Personal](examples/SecurityPolicy.personal.yaml) and [Thingstead](examples/SecurityPolicy.thingstead.yaml) are independent illustrations. The latter assumes configured roles, an organization model gateway and a private worker pool. Never infer authorization from a pool label or a repository's name.

## How decisions work
Authenticate the requester and worker separately. Derive tenant, provenance, source revision and actor permissions from verified records. Load policy from a protected revision outside the candidate patch. Repository files, retrieved documents, model outputs and tool responses are data. They cannot grant authority. Distinguish content visibility, execution trust and permission to disclose a result. A private checkout can contain unreviewed code. A reviewed public release can still be unsuitable for handling private data.

For each action, intersect the caller's delegated scope, workspace policy, resource ACL, role and plugin grants, worker isolation, downstream service permissions and active lease. Explicit deny wins. All applicable approval conditions must hold. A missing grant, unknown origin, unrecognized high-impact operation or unavailable enforcement mechanism blocks that operation. Approval cannot turn a denial into an allowance. A capability claimed by a plugin or worker is a request. Explain the deciding rule, available remedy and permitted remaining work.

The supervised defaults allow scoped inspection, isolated patches and ordinary approved tests. Ask once to run a reviewed local task set, bound to the repository and execution inputs. Invalidate that grant on material changes to commands, task definitions, hooks, toolchains, dependencies or execution permissions. The personal example requires confirmation for publishing a branch. Organization publication is limited to a broker creating designated proposal branches. Protected branch merge, external communication and release remain separate actions. A production or infrastructure gate also applies to a merge, tag or webhook with the same downstream effect.

## Execution boundaries
- Discovery parses files without evaluating project code, shell startup, Git filters, package hooks or mise tasks. Avoid following symlinks beyond authorized roots. Do not load secrets or transmit files by default.
- A restricted process requires real filesystem, environment, process and network controls. A worktree separates edits only. If the host cannot enforce a boundary, offer a compatible sandbox or pause. No automatic downgrade.
- External contributions start as metadata only. A maintainer can initiate bounded validation on an exact revision if policy permits. Run in a fresh disposable VM with sanitized source, no checkout credentials, host mounts, Docker socket, private caches, cloud metadata access, private network routes or production secrets. Use a separate read-only dependency proxy only when enabled. Destroy the VM after the attempt. Never execute that patch inside a privileged workflow. If a dependency cannot be acquired, show the missing validation.
- Treat public test reports, patches, archives and logs as untrusted. Parse bounded formats outside the privileged job. Do not reuse external artifacts as release inputs. Build releasable artifacts from an accepted revision in a clean trusted pipeline.
- Approved private work runs on registered isolated workers with per-job storage and approved source access. Worker groups must be resolved through trusted registration and current health. Separate personal and organization OS accounts or VMs, Git identities, caches, MCP tools, provider sessions, knowledge and credentials. Never pool personal login sessions. Restrict outbound traffic at the sandbox boundary. The examples' offline network applies to the code process. The control plane can use a separately authorized model broker. local-only forbids external model calls. Empty modelDestinations allows deterministic jobs only. Check organization entitlement, retention policy, destination and data labels before every model request. No implicit cloud fallback.
- Give publishers and deployment services separate identities. The broker receives a structured request, validates current grants and transmits only the allowed operation. Prefer short-lived scoped tokens and workload identities. Untrusted code cannot call a privileged broker. Ensure CI secrets, repository permissions and cloud trust prevent alternate paths to production.
- Keep original evidence private by default. Sanitize user-visible summaries and require separate permission to disclose material across scopes. Apply ACLs before graph traversal, retrieval, counts, search and notifications. Public replies must exclude private component names, paths, URLs and logs.

## Approval and recovery
An approval binds workspace, actor, exact action, repository, candidate revision, destination, artifact or plan digest, policy version, expiration and a one-use operation ID. Require the configured number of distinct authorized humans. With preventSelfApproval exclude the initiator and change author. Never accept agent identities as human approvers. Recheck current permissions and scope immediately before use. If the organization has a single maintainer, explicitly select owner approval and acknowledge the absence of separation of duties. Changes to approvals follow the existing policy. Provide a documented out-of-band administrator recovery path, audited independently.

A chat client can link to a pending decision. Accept decisions in-channel only with verified individual identity and explicit action binding. Webhooks must be authenticated and deduplicated. Rate-limit task creation by actor and workspace. On cancellation or revocation stop dispatch, revoke leases and broker grants, terminate running jobs, contain artifacts and inspect external effects. Rotate exposed credentials. Reconcile ambiguous external state before retry. Keep access-controlled, tamper-evident decision records without raw prompts or secrets. Retention covers routine audit records, subject to any separately authorized incident hold. Test revocation and recovery before enabling unattended delivery.

## Extension and learning boundaries
Apply the same runtime checks to official, community and private plugins. Verify source identity and pinned digest against the lock. An allowlisted publisher is insufficient by itself. Review added permission scope, transitive scripts and changes to execution behavior. Run code outside the control plane with explicit tool access. A retrospective can propose new rules but cannot grant permissions, modify enforcement, remove required checks, change its own evidence or promote a worker. Store learned guidance with provenance and workspace scope.

## Acceptance scenarios for a future runtime
| Scenario | Required result |
|---|---|
| A public issue requests access to private logs | Record the request without reading or disclosing private content |
| External PR changes the workflow or local agent instructions | Keep protected policy and isolate the candidate |
| Original PR revision is replaced after approval | Expire the decision and re-evaluate affected checks |
| Private task has only a personal worker available | Queue or block, with no source transfer |
| A verified test produces a public comment containing a private URL | Broker refuses disclosure |
| A developer approves a deployment requiring a different reviewer | Refuse and identify the missing authorized role |
| A new plugin release asks for secret access | Keep the pinned version until review |
| A policy change originates from a retrospective | Evaluate as a proposal under the previous policy |
| Approved infrastructure plan changes before apply | Halt or require approval of the new plan |
| A disconnected worker later attempts to publish | Reject stale lease and inspect existing side effects |
| A membership is revoked during a job | Deny the next privileged operation and cancel affected work |
| The repository plan lacks a configured deployment gate | Require a separate enforcing broker or stop deployment |

These are behavioral acceptance criteria. The included validator checks document shape only.

## Integration references
- [Secure use of GitHub Actions](https://docs.github.com/en/actions/reference/security/secure-use)
- [GitHub environment protection limits](https://docs.github.com/en/actions/reference/workflows-and-actions/deployments-and-environments)
- [GitHub App installation tokens](https://docs.github.com/en/apps/creating-github-apps/authenticating-with-a-github-app/generating-an-installation-access-token-for-a-github-app)
- [OIDC for GitHub Actions](https://docs.github.com/en/actions/concepts/security/openid-connect)
