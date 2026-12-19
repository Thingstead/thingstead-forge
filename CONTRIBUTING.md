# Contributing to Thingstead Forge

Start with a reproducible example or a user outcome. For a public contract or permission change, open a proposal first. Agree on scope, examples and acceptance evidence with a maintainer. A documentation correction can go directly to a pull request.

Use Python 3.11+ and uv for the bootstrap tools. Run these commands from the root of a trusted checkout.

```sh
uv run --frozen python tools/check.py
uv run --frozen python tools/preview.py
```

The optional mise aliases are `mise run check` and `mise run preview`. The future runtime is Go. No Go compiler, agent account or GitHub token is needed for these checks.

Use a focused branch and a Conventional Commit PR title. Include the user effect, evidence, limitations and reversal instructions. Explain any changed contract and update the docs and examples with it. Link the issue if one exists.

By signing off each commit with `git commit -s`, you certify the [Developer Certificate of Origin 1.1](https://developercertificate.org/). Only sign if you can make that certification. Check your Git author address before pushing. Contributors retain responsibility for agent-assisted work. Review the generated diff, verify redistribution rights and describe material assistance without sharing private prompts. Contributions use the [project license](LICENSE).

Follow the [code of conduct](CODE_OF_CONDUCT.md) and [private reporting guidance](SECURITY.md).
