"""Check a disposable rehearsal directory before public Actions retention."""
from pathlib import Path
import re
import sys

from . import verify

FIELDS = {"revision", "target", "assets", "distribution", "contributor", "tests", "demo",
          "variants", "cases", "controls", "cleanup", "rehearsal", "frozen", "publication"}


def validate(root, revision):
    report = root / "observation.json"
    candidate = root / "candidate"
    verify.check(not root.is_symlink() and set(root.iterdir()) == {report, candidate}
                 and not report.is_symlink() and report.is_file() and report.stat().st_size < 65536,
                 "unexpected retention contents")
    raw = report.read_bytes()
    observation = verify.parse(raw)
    verify.check(set(observation) == FIELDS and observation["revision"] == revision
                 and observation["target"] == verify.TARGET and observation["rehearsal"] is True
                 and observation["frozen"] is False and observation["publication"] is False
                 and observation["cleanup"] == "ok" and observation["cases"] == verify.CASES
                 and observation["controls"] == verify.CONTROLS and observation["demo"] == verify.DEMO
                 and observation["variants"] == ["clean", "hooks", "rebuilt"]
                 and re.fullmatch("[a-f0-9]{64}", observation["contributor"]),
                 "expected complete Linux rehearsal")
    verify.test_evidence(observation["tests"])
    pins = observation["assets"]
    verify.check(isinstance(pins, dict) and len(pins) == 8, "incomplete snapshot")
    files = verify.read(candidate, pins)
    binary, _ = verify.inspect(files, revision, True)
    verify.check(verify.sha(binary) == observation["distribution"], "distribution changed")
    return verify.sha(raw)


if __name__ == "__main__":
    print("Unsigned rehearsal observation SHA-256", validate(Path(sys.argv[1]), sys.argv[2]))
