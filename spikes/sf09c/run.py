"""Recover the committed SF-09A catalog after every supervised fault."""
import argparse
import json
import os
from pathlib import Path
import platform
import sys
from tempfile import TemporaryDirectory

from spikes.sf09a.run import ROOT, FIX, ENV, command, digest, check
from spikes.sf09b.host import A
from spikes.sf09c.containment import CASES, Unavailable, settings
from spikes.sf09c.observer import observe
from spikes.sf09c.supervisor import supervise


def discovery(cli, root):
    data = command(cli, "discover", "--repo", f"demo/git-shelf={root}", "--format", "json",
                   cwd=root, env={"HOME": str(root), "PATH": ""}, timeout=5)
    parsed = json.loads(data)
    check(parsed["complete"] and [r["id"] for r in parsed["repositories"]] ==
          ["demo/git-shelf"], "core fallback")
    return data


def catalogs(tmp):
    formula = tmp / "git-shelf.rb"
    case = next(c for c in json.loads((FIX / "cases.json").read_bytes()) if c["id"] == "matching")
    formula.write_bytes(case["formula"].encode())
    payload = tmp / "archive"
    payload.write_bytes(A)
    result = []
    for driver, tags in [("modernc", "modernc"), ("mattn", "mattn,sqlite_omit_load_extension")]:
        exe = tmp / driver
        db = tmp / (driver + ".db")
        build_env = dict(ENV, GOMODCACHE=os.environ["CATALOG_CACHE"],
                         CGO_ENABLED="1" if driver == "mattn" else "0")
        command("go", "build", "-mod=readonly", "-trimpath", "-tags", tags, "-o", exe, ".",
                cwd=ROOT / "spikes/sf09a/catalog", env=build_env)
        row = json.loads(command(exe, "put", db, formula, payload))
        check(row["generation"] == 1 and row["integrity"] == "ok" and
              row["payloadSHA256"] == digest(payload) and row["formulaSHA256"] == digest(formula),
              "catalog baseline")
        result.append((exe, db, row, digest(db)))
    return result


def trial(scenario, tmp):
    with TemporaryDirectory(dir=tmp) as folder:
        report = observe(scenario, Path(folder), supervise)
    case, expected = CASES[scenario]
    check(report["reason"] == expected, f"{case} {scenario} expected {expected}, got {report['reason']}")
    check(report["frames"] == (12 if expected == "ok" else 0), "partial evidence")
    if scenario.startswith("stderr-"):
        check(report["stderrBytes"] == (8192 if scenario == "stderr-max" else 8193), "stderr")
    if scenario == "late":
        check(report["phase"] == "cancel" and report["cancelSent"], "late success")
    # Never publish PIDs, raw diagnostics, input paths or pipe contents.
    report.pop("pid")
    return dict(report, case=case, scenario=scenario)


def run(tmp):
    cli = tmp / "forge"
    app = tmp / "git-shelf"
    app.mkdir()
    command("go", "build", "-mod=readonly", "-trimpath", "-o", cli, "./cmd/thingstead-forge")
    baseline = discovery(cli, app)
    print(json.dumps(dict(revision=command("git", "rev-parse", "HEAD"),
                          host=platform.platform(), python=platform.python_version(),
                          go=command("go", "version"), cli=digest(cli),
                          fixture=digest(Path(__file__).with_name("fault.py")))), flush=True)
    with TemporaryDirectory(dir=tmp) as probe:
        for fork in (False, True):
            settings(Path(probe), fork)
    if os.environ.get("RUNNER_ENVIRONMENT") != "github-hosted":
        raise Unavailable("requires a disposable GitHub-hosted runner")
    saved = catalogs(tmp)
    for scenario in CASES:
        report = trial(scenario, tmp)
        for exe, db, row, before in saved:
            actual = json.loads(command(exe, "read", db, timeout=5))
            check(actual == row and digest(db) == before, "catalog changed")
        check(discovery(cli, app) == baseline, "discovery changed")
        report["recovered"] = True
        print(json.dumps(report), flush=True)
    # D08 is the last fault. Start a fresh session with new pipes and no old evidence.
    print(json.dumps(dict(trial("golden", tmp), case="D08", scenario="restart")), flush=True)


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("--require-native", action="store_true")
    args = parser.parse_args()
    try:
        with TemporaryDirectory() as temp:
            run(Path(temp).resolve())
    except Unavailable as error:
        print(f"backend-unavailable ({error}). Native fault cases pending.", file=sys.stderr)
        sys.exit(1 if args.require_native else 3)
