# Stewardship and commercial model

[Full self-hosting](decisions/D13-open.md) is accepted. [D14](decisions/D14-stewardship.md) settles the licensing, governance, catalog and Thingstead Forge Cloud direction. Detailed rollout and pricing remain open. This document grants no license and makes no service commitment.

## License boundary

Adopt [Apache-2.0](https://www.apache.org/licenses/LICENSE-2.0) for the complete first-party codebase, SDK, examples, configuration, blueprints, method text and documentation authored for the project. Keep the public contribution terms consistent. Document attribution, retained notices and third-party exceptions. Inspect assets, fonts, generated templates and dependencies before publishing. Provide a separate trademark and logo policy for accurate attribution, forks and hosted services. Do not assume the project name has legal clearance.

Apache permits commercial reuse and closed modifications subject to its conditions. We considered [AGPL-3.0](https://opensource.org/license/agpl-3.0) for the runtime only if network source sharing for modified versions matters more than a single permissive license. Section 13 concerns users interacting remotely with a modified program. It does not guarantee upstream contributions or prevent commercial hosting. [MPL-2.0](https://www.mozilla.org/en-US/MPL/2.0/FAQ/) offers file-level reciprocity on distribution. Select terms before inviting contributions. Have counsel review licensing boundaries and rights to existing materials.

## Who decides

| Decision | Proposed owner and record |
|---|---|
| Bug fix within an existing contract | Area maintainer reviews a PR with regression evidence. |
| Public API, schema, security model or method change | Open a short proposal with alternatives and migration impact. Follow the [feedback and solo-maintainer rules](../GOVERNANCE.md). Thingstead lead records the decision and dissent in an ADR. |
| Maintainer appointment or removal | Lead publishes scope, rationale and a review date. Grant only needed privileges. Document a release backup before promising service continuity. |
| Vulnerability | Private reporting channel and restricted triage. Permit expedited fixes with a public advisory and follow-up record after coordination. |
| License, brand or release trust changes | Thingstead steward documents impacts and obtains any required rights and legal review. Publish a migration plan. |

Start with one named human steward. Mark solo reviews explicitly and require independent automated evidence. Add a second human reviewer for high-impact changes as the team grows. An agent cannot approve its own authority. Use a code of conduct, private conduct contact, contribution guide, security policy and [DCO](https://developercertificate.org/) sign-off. A human verifies rights to submit agent-assisted changes. Document tool provenance when relevant without publishing private prompts. Invite contributors to challenge decisions with new evidence. Record the outcome publicly when safe.

## Extension distribution

Start with a versioned archive per platform on the publisher's release page. Include the [manifest](factory-spec/examples/Plugin.yaml), license, compatibility, requested permissions, checksums and a signature over the bundle digest. Supply a local archive path and offline verification bundle. Later add OCI mirrors when organizations need them. A searchable public index can be a reviewed Git catalog of metadata and immutable references. A private index can be a local folder or operator-hosted mirror. Keep private names out of public lookup requests.

1. Resolve an explicit source and publisher. Never fall back from a missing private name to a public package. Treat repository-supplied configuration as untrusted.
2. Verify the bytes against the digest and signer against configured trust roots before extraction. Refuse unsafe paths and incompatible versions. Show the permission difference before enabling. The workspace grants only the allowed subset. Reject missing required capabilities.
3. Pin the source, version and digest using the [extension lock](factory-spec/examples/ExtensionLock.yaml). Keep signer rules in trusted policy. Define catalog and signature metadata separately before release. The current lock alone cannot prove publisher identity.
4. Install without running hooks. Invoke under the worker sandbox. Enforce the same boundary for Thingstead, community and private publishers. An index entry establishes discoverability. It confers no execution rights.
5. Review updates as lockfile changes. On compromise publish a signed advisory, disable the affected digest, stop dispatch and offer a permitted known-good version. Offline operators import updated revocation data. Show its age and honor the workspace freshness policy.

Publish first-party extensions as open source. Respect independent authors' licenses. Keep workspace-specific plugins private when desired. No essential feature depends on a closed plugin. Defer payments and marketplace operations until actual demand.

## Thingstead services

Start with paid deployment assistance, migration, training and incident support for self-hosted operators. Use the same public release to operate Thingstead's own workspace. Later pilot a managed coordinator with customer-run workers. Document which prompts, logs, repository metadata and artifacts cross the boundary. Explicitly authorize model spend. A local worker alone does not guarantee local data residency.

Offer managed compute separately with hard budgets. Consider dedicated environments and contracted recovery targets only after performing measured recovery drills. Charge for hosting, resources and support. Keep SSO, audit exports, policy controls and private registries available to self-hosters. Keep customer billing and fleet administration outside the factory's dependency graph.

**Exit test.** Export reviewed knowledge, configuration, pinned dependencies, a consistent state snapshot and evidence. Restore to an independent instance. Rotate credentials, invalidate leases, reconcile pending effects and demonstrate a fresh authorized run. Publish migration limitations before enrolling paying customers.

[Where project work lives](bootstrap/TRACKING.md)
