# Linux x64 standalone checks

Run from the checkout root with the locked test environment. These commands
exercise synthetic failure controls without Docker.

```sh
uv run --frozen python -m spikes.sf09e.linux.check --self-test
uv run --frozen python -m unittest spikes.sf09e.linux.test_session spikes.sf09e.linux.test_stage
```

On the disposable GitHub-hosted Ubuntu x64 job, pass the absolute path from
Q03 to `.venv/bin/python -m spikes.sf09e.linux.check "$verified_cli"`.
The caller must check the returned `cliSHA256` against the Q03 digest.
The observer stages those bytes in a scratch image and verifies the image
copy before running the probes. It uses the [SF-09D filter and restrictions](../../sf09d/linux/README.md).
The only other executable in the image is the static test observer.

Run the whole sequence first without a startup hook and then with the hook
planted. Each command starts a fresh non-root container. The observer requires two
SIGSYS controls, then five help forms, two pairs of discovery and explanation,
two recall variants and a legacy SF-06 MCP session. After injecting the
missing backend and missing network guarantee on the host, it repeats both
queries for each refusal. Replacement and missing controls must never reach
the launch callback. The host compares the fixture trees before and after
each command. The guard checks the hook marker and requires no children
after the CLI exits. The CLI and fixture paths contain spaces.

Each JSON duration array follows this invocation order and includes container
setup and teardown. The check removes its containers and image tag. Discard the
runner after the test. Results apply only to the verified standalone CLI.
The portable session oracle is also used for direct functional checks. Those
checks alone cannot qualify a clean runtime.
