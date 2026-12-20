"""Collect one disposable runner's observations. Never promote a CI result."""
import json
import os
from pathlib import Path
import subprocess
import sys
from tempfile import TemporaryDirectory

from spikes.sf09a.run import EXT, WINDOWS, check, digest
from spikes.sf09e import matrix, package


def collect(revision, root):
    dest = root / "Forge Test"
    build = package.run(revision, dest)
    print(json.dumps(build), flush=True)
    cli = dest / ("thingstead-forge" + EXT)
    module = "spikes.sf09e.linux.check" if sys.platform == "linux" else "spikes.sf09e.platforms"
    check(digest(cli) == build["cliSHA256"], "changed extraction")
    result = subprocess.check_output([sys.executable, "-m", module, cli], timeout=420)
    runtime = json.loads(result)
    print(json.dumps(runtime), flush=True)
    check(digest(cli) == build["cliSHA256"], "changed CLI")
    return build, runtime


def main():
    revision = sys.argv[1]
    with TemporaryDirectory() as tmp:
        build, runtime = collect(revision, Path(tmp).resolve())
    pack = None if WINDOWS else json.loads((Path(os.environ["RUNNER_TEMP"]) / "pack.json").read_bytes())
    gates = matrix.correlate(build, runtime, pack)
    target = build["target"]
    row = dict(target=target, revision=revision, mode="standalone", gates=gates,
               event=os.environ["GITHUB_EVENT_NAME"], run=os.environ["GITHUB_RUN_ID"],
               attempt=os.environ["GITHUB_RUN_ATTEMPT"], cliSHA256=build["cliSHA256"],
               archiveSHA256=build["archiveSHA256"], status="pending", reviewed=False,
               evidence="native", observer=gates["Q08"] == "pass",
               control=gates["Q08"] == "pass", cleanup="ok",
               fixtures=matrix.coverage(target, gates))
    print(json.dumps(row, sort_keys=True))


if __name__ == "__main__":
    main()
