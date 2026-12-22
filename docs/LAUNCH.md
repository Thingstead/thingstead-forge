# Landing page and documentation

## Copy for forge.thingstead.io

**Thingstead Forge · In development**

# Know what a change touches before you hand it to an agent.

A release archive gets a new name. Somewhere else, a Homebrew formula still expects the old one. Thingstead Forge starts with a simple question. Which repositories depend on this change, and what evidence connects them?

Our first milestone follows that link across two local checkouts. The goal is to let you inspect the source, save the reasoning and spot stale evidence on another machine. From there, the STEAD Method guides work from collaborative design through verification and delivery, with approval points you choose.

Open source under Apache-2.0. Designed for local use and self-hosting.

[Explore the source](https://github.com/Thingstead/thingstead-forge) · [Read the STEAD Method](METHOD.md) · [Follow the first milestone](bootstrap/M1.md)

## Publishing plan

Keep technical documentation beside the code. Publish at `forge.thingstead.io` and link from the Thingstead directory. The [static site](../website/index.html) lives in `website/` and deploys independently. Public builds must work without private package access. Confirm redistribution rights before including brand assets. Resolve Markdown links to public repository URLs when publishing. Verify the catalog entry before adding another card. Use the public repository as the primary destination until a release exists.

- **First public commit** — Verify README links, prerequisites, private reporting and the offline preview from a clean checkout. Include an explanation of what is still planned.
- **M1 development** — Change behavior and its docs in the same PR. Include a synthetic discovery walkthrough, supported platforms, filesystem access and explanations of unknown and stale evidence. Test the actual commands before publishing a quickstart.
- **M1 preview** — Add checksums, release-specific install and uninstall instructions, limitations and recovery steps. Link only tested downloads. Review the landing page on mobile and desktop, with keyboard navigation, accessible contrast and working links. Do not block CLI work on a marketing redesign.
- **Later** — Generate versioned documentation from release tags if navigation or version support warrants it. Keep one canonical source for each guide.

## M1 review direction

SF-13 pairs a simulated terminal with two spatial buildings. Show the role of each repository when selected. Accept `thingstead-forge explain git-shelf` and `tforge explain git-shelf`. The visitor can propose an archive rename, verify the stale reference and reset the example. Use synthetic data, no shell execution and no credentials. Support keyboard navigation, small viewports and reduced motion.

### Local verification

Open `website/index.html` directly in a browser. The four files in `website/` need no build, dependencies or server. Keep `website/forge.svg` identical to the [gold master](brand/forge-gold.svg).

1. Tab to the terminal. Run both command forms above and confirm the same Git Shelf → Homebrew tap relationship.
2. Choose **Verify** before a rename. The reference matches and installation remains unknown.
3. Use **Plan rename**, then focus each building with Tab and inspect it with Enter or Space. Git Shelf proposes `shelf.tar.gz` while the formula still names `git-shelf.tar.gz`.
4. **Verify** reports a blocked release. **Reset** clears the proposal and history. Verify again to confirm the match.
5. Repeat at a narrow viewport and with reduced motion enabled. Check visible focus, readable status messages, a stationary connector under reduced motion and working navigation.

Repeat these checks signed out at `forge.thingstead.io` before closing SF-13.

### Catalog integration

SF-14 verifies a single catalog entry leading to `forge.thingstead.io`, with accessible public source and documentation links. Verify as a signed-out visitor before announcing availability.

## Dark appearance

Preview the hybrid demo in [Nidavellir](IDENTITY.md). Keep the short Forge headline next to the Thingstead navigation. Use the [N3 hammer](IDENTITY.md#forge-mark) in the preview. Check its legibility at 16, 24 and 32 pixels before choosing the favicon. Keep alternate studies separate from the public package.
