"""Generate observations and filter separately reviewed records. Never approve in CI."""
from collections import Counter
import json
from pathlib import Path
import re
from statistics import median

from spikes.sf09a.run import check

TARGETS = ("linux/amd64", "darwin/arm64", "windows/amd64")
GATES = tuple(f"Q{i:02}" for i in range(1, 13))


def eligible(rows, revision, reviewed):
    """Return an empty list to block handoff. Review pins come from the maintainer."""
    if not isinstance(revision, str) or not re.fullmatch("[0-9a-f]{40}", revision):
        return []
    core = [row for row in rows if row.get("mode") == "standalone"]
    counts = Counter(row.get("target") for row in core)
    result = []
    for row in core:
        target = row.get("target")
        pair = (row.get("cliSHA256"), row.get("archiveSHA256"))
        if (target in TARGETS and counts[target] == 1 and row.get("revision") == revision
                and row.get("event") == "push" and row.get("status") == "qualified"
                and row.get("evidence") == "native" and row.get("reviewed") is True
                and row.get("observer") is True and row.get("control") is True
                and row.get("gates") == dict.fromkeys(GATES, "pass")
                and all(isinstance(h, str) and re.fullmatch("[0-9a-f]{64}", h) for h in pair)
                and reviewed.get(target) == pair):
            result.append(target)
    return sorted(result)


def correlate(build, runtime, pack):
    """Inputs are local outputs from this job, never user-supplied review data."""
    target = build["target"]
    check(target in TARGETS and build["cliSHA256"] == runtime["cliSHA256"]
          == build["secondCLI"] and build["archiveSHA256"] == build["secondArchive"],
          "artifact mismatch")
    gates = dict.fromkeys(GATES, "pending")
    for gate in GATES[:3]:
        check(build[gate] == "pass", "incomplete packaging")
        gates[gate] = "pass"
    linux = target == "linux/amd64"
    if linux:
        check(runtime["controls"] == {"socket": "SIGSYS", "connect": "SIGSYS"}
              and runtime["target"] == target and runtime["networkAttempts"] == 0
              and runtime["fixtureChanges"] == 0 and runtime["hookFired"] is False
              and runtime["cleanup"] == "ok" and runtime["refusedLaunchCount"] == 0
              and runtime["mcp"] == "parity" and runtime["helpForms"] == 6
              and runtime["recall"] == ["unbound", "confirmed"]
              and runtime["hookVariants"] == 2 and runtime["E01"] == "denied"
              and runtime["E07"] == ["backend-unavailable backend", "backend-unavailable network"]
              and runtime["E08"] == "byte-identical"
              and all(len(runtime["invocationMs"][key]) == 19
                      and min(runtime["invocationMs"][key]) > 0 for key in ("clean", "planted")), "missing clean-runtime controls")
    for gate in GATES[3:9]:
        status = (runtime if linux else runtime["gates"])[gate]
        check(status == "pass" if linux else status in {"pending", "unsupported", "pass"},
              "invalid runtime observation")
        gates[gate] = status
    if not linux:
        check(gates["Q08"] == "pending", "missing network observer")
    if target != "windows/amd64":
        metrics = pack["cli"]
        samples = metrics["elapsedMs"]
        check(len(samples) == 10 and samples[0] == metrics["firstMs"]
              and median(samples[1:]) == metrics["medianNextNineMs"]
              and metrics["peakRSSBytes"] > 0 and isinstance(metrics["directLibraries"], list),
              "incomplete A06 measurements")
        check(pack["revision"] == build["revision"] and "/".join(pack["target"]) == target
              and pack["cli"]["sha256"] == build["cliSHA256"]
              and pack["offlineSHA256"],
              "unrelated A-series measurements")
        # The A harness measures a separately packed copy of the same executable.
        gates["Q10"] = "pass" if linux else "pending"
    return gates


def coverage(target, gates):
    """Index the original experiments by evidence source, including missing modes."""
    cases = json.loads((Path(__file__).resolve().parents[2] /
                        "docs/bootstrap/sf-09/cases.json").read_bytes())
    sources = {case["id"]: "pending" for case in cases}
    check(set(sources) == {f"{group}0{i}" for group in "ABCDE" for i in range(1, 9)},
          "fixture inventory")
    if target != "windows/amd64":
        for i in range(1, 9):
            sources[f"A0{i}"] = "native build host"
            sources[f"B0{i}"] = "both catalog experiments"
            sources[f"C0{i}"] = "simulated wire and host checks"
        for key in ("A02", "A04"):
            sources[key] = "clean native" if gates["Q08"] == "pass" else "pending clean controls"
    if target == "darwin/arm64":
        for key in ("C01", "C02", "C03", "C06"):
            sources[key] = "confined Go and Python"
        for i in range(1, 9):
            sources[f"D0{i}"] = "fixed supervised responder"
        for i in range(2, 7):
            sources[f"E0{i}"] = "audited Python probe"
    if gates["Q09"] == "pass":
        for key in ("E01", "E07", "E08"):
            sources[key] = "injected gate and native CLI"
        if target == "windows/amd64":
            sources["E08"] = "unchanged refusal only"
    return sources
