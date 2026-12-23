# Parser assessment · SF-21C and D

No dependency is added or approved here. Candidates are for a later pinned
review. Reuse the existing passive Node and .NET readers. A narrow reader
may report an unsupported construct. It must never guess at an invalid file.

| Input | Candidate | Comparison and disposition |
| --- | --- | --- |
| Go module and workspace files | [golang.org/x/mod/modfile](https://pkg.go.dev/golang.org/x/mod/modfile) (BSD-3-Clause) | Prefer reviewing the upstream grammar over a line scanner that mishandles comments, quoting or blocks. Parse supplied bytes only. No resolver callbacks or Go subprocess. Test new directives and malformed files. |
| mise configuration | [go-toml/v2](https://pkg.go.dev/github.com/pelletier/go-toml/v2) (MIT) | Evaluate strict TOML decoding followed by an allowlisted literal projection. A regex risks confusing multiline strings with tool tables. Never invoke mise or evaluate decoded content. Keep presence-only behavior when richer parsing cannot be approved. |

Before adoption compare precise candidate versions, Go compatibility,
transitives, licenses and notices, advisories, allocations, depth limits,
duplicate keys, hostile inputs and parser failure behavior. Require synthetic
benchmarks and fuzz seeds, no raw diagnostics, no network or execution and
the [D19 offline bundle checks](../../decisions/D19-hybrid-dependencies.md).
Review module pins and sums separately. Defer an affected reader if the
limits cannot be enforced. SF-24 and SF-26 require no additional runtime
library for their proposed pure evaluation steps.

## SF-21D dependency decision

Use a Go standard library subset reader in a pure discovery leaf. No new
parser module, transitive package, license or offline bundle change. The
full TOML candidate remains unapproved. Avoid matching fragments of
unknown syntax by checking the entire file before releasing hints.

Bound each file to 1 MiB, 4096 bytes per line and 4096 statements.
Allow bare keys, tables up to two segments deep and one level of arrays.
Check duplicate declarations and key/table collisions. Reject multiline
and escaped basic strings, nested arrays and unknown grammar with no
partial hints. Only copy bounded numeric versions and fixed codes to
results. Probe duplicate keys, oversized inputs, hostile strings, allocation
cost and invalid suffixes before considering broader grammar support.
