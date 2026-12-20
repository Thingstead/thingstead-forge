# Increment R · disposable recovery qualification

[Store contract](README.md) · [R01–R08](cases.json) · [STEAD handoff](handoff.md)

The [recovery harness](../../../spikes/approval_recovery/) exercises storage
failure boundaries with generated data. It runs separately from the CLI.
No database is selected for production. D25 remains proposed.

## Dependency review

| Component | Evaluation | Boundary |
|---|---|---|
| Python standard library sqlite3 | SQLite 3.53.1 with Python 3.14.9 in the assessment. Independent writer processes, foreign keys, full synchronization and a bounded busy wait. | Private local directory and one host. The topology test injects the storage and host facts. It does not detect network filesystems. |
| PostgreSQL and psql | 17.10 in the assessment. Two serializable sessions exercise commit failure and retry. Each trial owns a new schema. | External test prerequisite only. Supply a trusted absolute executable for a disposable database. The test role needs schema creation and ownership of its own objects. |
| Private object files | Exclusive staging, file sync, hard-link installation without replacement, directory sync and exact readback. | Requires a local filesystem supporting those operations. Random versions model a shared object service. Provider durability, retention and IAM remain untested. |
| Go fixture generator | Uses the existing internal approval package and the inert Python rehearsal files. | Builds from trusted source with the existing Go toolchain. No production driver, import of grants, new Go module or Python package. |

The Python approach lets the spike exercise both databases without putting
a driver or server in the distributed binary. A future application adapter
needs its own dependency review, migration plan and access controls.
The generated SQL is limited to synthetic records. Do not connect this
harness to a real approval store or accept external SQL or trace inputs.

## Reproduce

From a trusted checkout, use a private temporary parent directory and
fresh output names. Keep the output private. It includes complete synthetic
presentations, object bytes, database state and identifiers.

```sh
umask 077
trial=$(mktemp -d)
uv run --offline --frozen python -m spikes.approval_recovery.run local --output "$trial/local"
```

For the shared run, set `FORGE_TEST_PSQL` to the absolute path of a
maintainer-controlled wrapper. It must select the disposable database and
role, pass its arguments unchanged to psql, and forward stdin, stdout,
stderr and exit status without a terminal. Each invocation opens a new
session. Keep credentials out of command arguments and trial artifacts.
The harness drops only its newly created schemas. A missing wrapper leaves
shared qualification outstanding.

```sh
uv run --offline --frozen python -m spikes.approval_recovery.run shared --output "$trial/shared"
uv run --offline --frozen python -m unittest spikes.approval_recovery.test_recovery
```

Expect 16 local and 22 shared summaries across both modes. Check each
receipt against the catalog and the corresponding rows and audit events.
For R05 count the requesting tenant separately from the protected victim.
For R07 the restored database predates the spend. Its durable fence must
block dispatch while the independent history still shows one reservation
and eight effects. Never infer eligibility from an empty restored table.

## Limits and cleanup

The probes reopen database clients and restore SQLite backups or
PostgreSQL logical snapshots. They exercise neither server power loss nor
a physical replica promotion. Object sync failure uses injected ENOSPC.
SQLite page limits produce SQLITE_FULL without filling the host disk.
The independent audit and remote logs are synthetic local files. The
failover check withholds ownership when shutdown cannot be proven.
No remote API is called. After review, discard the private trial directory
and disposable database. Reverting the harness requires no live migration.
