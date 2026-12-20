# SF-08D · Local release fault simulation

[Architecture](PUBLICATION.md) · [Cases](../../docs/bootstrap/sf-08/cases.json) · [Handoff](../../docs/bootstrap/sf-08/handoff.md)

## Specify and translate

A retry must never overwrite a conflicting asset or spend an approval
twice. A user must receive the reviewed bytes even if the download and
its adjacent checksum file are replaced together. Use C's fixed fixture,
logical clock and single-use decision. The fake repository is in memory.
Its links use the reserved `.invalid` domain and never go to a network.

## Execute

From a prepared checkout with the frozen Python environment run

```sh
uv run --offline --frozen python -m tools.sf08.publication
uv run --offline --frozen python -m unittest -v tools.sf08.test_publication
```

The first command accepts no release inputs. Its receipt describes inert
markers. No executable, approval, release or real callback is generated.

```json
{"downloads": 5, "markerReplay": "verified", "publication": false, "simulatedEffects": 8, "synthetic": true}
```

The simulator journals an intent before draft creation, each of five
uploads, tag creation and visibility. It compares the full remote state
with the last confirmed prefix and the outstanding intent before resuming.
The fake service has synchronous effects and fixed IDs. A before-effect
interruption means demonstrable absence. An after-effect interruption
loses the response. Unknown readback blocks progress. A lock serializes
workers inside one process. Ending the process loses all state.

## Assess

| Case | Evidence |
|---|---|
| O01 | Reject changed names, inventory, contents, notes, target, owner or tag before visibility. |
| O02 | Interrupt both sides of all eight effects. Race two workers, replace IDs and inject partial upload, revocation, expiry, policy drift, main drift and unavailable reads. |
| O03 | Fetch five fresh copies by synthetic URL, checking names, lengths and independent hashes. Keep sidecars private. |
| O04 | Replace an archive and checksums together. Reject before replay. |
| O05 | Inject each V01–V08 failure. The Linux job also repeats real native demonstrations on disposable rehearsal bytes. |
| O06 | Inject each S05–S08 failure. Linux repeats the empty-cache offline build, missing dependency control and tests. |
| O07 | Preserve the receipt and observed hashes. Simulate a warning, reject reuse of the tag and require new review for another version. |
| O08 | Compare receipts with retrospective off and on. Lessons cannot edit policy or grant approval. |

The marker loop tests failure routing only. In the existing read-only Linux
job, `roundtrip` validates A/B's disposable rehearsal, copies its five
assets through the fake download interface into fresh storage and restores
the three unprefixed rehearsal records separately. B runs again with the
original rehearsal pins. Both test lists must pass independently. Compare
all other report fields exactly. No artifact upload or real network
download is added. This remains synthetic even when the CLI executes.
Live observation needs the independently frozen pins and target-prefixed
evidence specified in the architecture.

## Deliver

Retain the CI run and synthetic results separately from any publication
receipt. No O-series simulation grants live acceptance. Next review the
[protected store and repository controls](STORE.md). Revert the simulator,
tests, guides and two CI calls together to withdraw the experiment. No
remote state needs repair.
