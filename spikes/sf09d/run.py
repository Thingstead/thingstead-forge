"""Run portable refusals, optionally requiring the disposable macOS backend."""
import argparse
import json
import os
from pathlib import Path
import platform
import subprocess
from tempfile import TemporaryDirectory

from spikes.sf09a.run import FIX, EXT, WINDOWS, check, command
from spikes.sf09b.host import admit
from spikes.sf09b.run import HERE, refused
from spikes.sf09d.admission import dispatch, guarantees, pin


def builtin(tmp):
    cli = tmp / ("forge" + EXT)
    command("go", "build", "-trimpath", "-mod=readonly", "-o", cli, "./cmd/thingstead-forge")
    app, tap = tmp / "git-shelf", tmp / "homebrew-tap"
    app.mkdir()
    (tap / "Formula").mkdir(parents=True)
    fixture = next(c for c in json.loads((FIX / "cases.json").read_bytes()) if c["id"] == "matching")
    (tap / "Formula/git-shelf.rb").write_bytes(fixture["formula"].encode())
    expected = json.loads((FIX / "matched.json").read_bytes())
    env = dict(HOME=str(tmp), PATH="")
    if WINDOWS:
        env["SystemRoot"] = os.environ["SystemRoot"]

    def call(*args):
        result = subprocess.run([cli, *args, "--format", "json"], cwd=tmp, env=env,
                                capture_output=True, timeout=10)
        check(result.returncode == 0 and not result.stderr, "CLI diagnostics")
        return result.stdout

    def observe():
        found = call("discover", "--repo", f"demo/git-shelf={app}", "--repo", f"demo/homebrew-tap={tap}")
        detail = call("explain", "git-shelf", "--repo", f"git-shelf={app}", "--repo",
                      f"homebrew-tap={tap}", "--source", "Thingstead/git-shelf")
        data = json.loads(found)
        check(data["complete"] and [r["id"] for r in data["repositories"]] ==
              ["demo/git-shelf", "demo/homebrew-tap"], "discovery")
        check(json.loads(detail) == expected, "explanation")
        return found, detail
    return observe


def portable(tmp):
    launches = []
    image = tmp / "peer.py"
    image.write_bytes((HERE / "peer.py").read_bytes())
    descriptor = pin(image)
    admit(descriptor, pin(image).digests)
    other = tmp / "replacement"
    other.write_bytes(b"changed")
    other.replace(image)
    refused("denied", dispatch, descriptor, image, guarantees, launches.append)
    image.write_bytes((HERE / "peer.py").read_bytes())
    observe = builtin(tmp)
    baseline = observe()
    reasons = []
    for missing in ("backend", "network"):
        reason = "backend-unavailable " + missing
        refused(reason, dispatch, descriptor, image, guarantees - {missing}, launches.append)
        reasons.append(reason)
        check(observe() == baseline, "E08 changed output")
    check(not launches, "unexpected launch")
    return dict(E01="denied", E07=reasons, E08="byte-identical", refusedLaunchCount=len(launches))


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--require-native", action="store_true")
    args = parser.parse_args()
    with TemporaryDirectory() as directory:
        tmp = Path(directory).resolve()
        result = dict(revision=command("git", "rev-parse", "HEAD"), host=platform.platform(),
                      native="unverified", **portable(tmp))
        if args.require_native:
            from spikes.sf09d import isolation, native
            result.update(isolation.run(tmp))
            result["native"] = native.run(tmp)
        print(json.dumps(result, sort_keys=True))


if __name__ == "__main__":
    main()
