"""Host observations against the verified extraction. Never infer a clean machine."""
import json
import os
from pathlib import Path
import platform
import re
import shutil
import subprocess
import sys
from tempfile import TemporaryDirectory
from time import monotonic

from spikes.sf09a.run import ENV, FIX, HERE, check, digest
from spikes.sf09b.run import refused
from spikes.sf09d.admission import dispatch, guarantees, pin
from spikes.sf09e.linux.session import decode, mcp

REFUSAL = {
    "discover": b"Cannot safely read the selected repositories or profile.\n",
    "explain": b"Cannot safely read the selected repositories or formula.\n",
    "recall": b"Cannot safely read knowledge.\n",
    "mcp": b"Cannot safely read the selected repositories or formula.\n",
}


def check_refusal(command, observation):
    check(observation == (3, b"", REFUSAL[command]), "unsafe or unexpected " + command + " response")


def medium(groups):
    # The mandatory integrity label is a stable SID across Windows locales.
    return re.findall(rb"\bS-1-16-[0-9]+\b", groups) == [b"S-1-16-8192"]


def unprivileged(windows):
    if not windows:
        return os.geteuid() != 0
    try:
        whoami = Path(os.environ["SystemRoot"]) / "System32/whoami.exe"
        groups = subprocess.check_output([whoami, "/groups", "/fo", "csv", "/nh"],
                                         timeout=10, stderr=subprocess.DEVNULL)
        return medium(groups)
    except (KeyError, OSError, subprocess.SubprocessError):
        return False


def catalogs():
    """Run independent native tests where the pinned Windows build tools exist."""
    outcomes = {}
    for name, tags in (("modernc", "modernc"), ("mattn", "mattn,sqlite_omit_load_extension")):
        if not os.environ.get("CATALOG_CACHE") or (name == "mattn" and not shutil.which("gcc")):
            outcomes[name] = "pending prerequisites"
            continue
        env = dict(ENV, CGO_ENABLED=str(int(name == "mattn")), GOMODCACHE=os.environ["CATALOG_CACHE"])
        result = subprocess.run(["go", "test", "-mod=readonly", "-count=1", "-tags", tags, "."],
                                cwd=HERE / "catalog", env=env, capture_output=True, timeout=300)
        outcomes[name] = "unit tests passed" if result.returncode == 0 else "failed"
    return outcomes


def fallback(root, observe, baseline):
    image = root / "peer.py"
    source = (HERE.parent / "sf09b/peer.py").read_bytes()
    image.write_bytes(source)
    descriptor = pin(image)
    launches = []
    replacement = root / "replacement"
    replacement.write_bytes(b"changed")
    replacement.replace(image)
    refused("denied", dispatch, descriptor, image, guarantees, launches.append)
    image.write_bytes(source)
    for missing in ("backend", "network"):
        refused("backend-unavailable " + missing, dispatch, descriptor, image,
                guarantees - {missing}, launches.append)
        check(observe() == baseline, "E08 changed observation")
    check(not launches, "unexpected dispatch")


def snapshot(root):
    return {p.relative_to(root): digest(p) if p.is_file() else None for p in root.rglob("*")}


def exercise(cli, root, windows, hook):
    work = root / "Forge Test"
    app, tap, knowledge = work / "git-shelf", work / "homebrew-tap", work / "knowledge"
    app.mkdir(parents=True)
    (tap / "Formula").mkdir(parents=True)
    fixture = next(c for c in json.loads((FIX / "cases.json").read_bytes()) if c["id"] == "matching")
    (tap / "Formula/git-shelf.rb").write_bytes(fixture["formula"].encode())
    shutil.copytree(FIX.parent / "sf-07/knowledge", knowledge)
    home, marker = work / "empty home", root / "startup"
    home.mkdir()
    if hook:
        (app / ".envrc").write_bytes(b'printf fired > "$SF09_MARKER"\n')
    env = dict(HOME=str(home), PATH="", USERPROFILE=str(home), SF09_MARKER=str(marker))
    if windows:
        env["SystemRoot"] = os.environ["SystemRoot"]
    before = snapshot(work)

    def unchanged():
        check(snapshot(work) == before and not marker.exists(), "changed fixture or startup hook")

    def call(*args):
        unchanged()
        p = subprocess.run([cli, *args], cwd=work, env=env, capture_output=True,
                           stdin=subprocess.DEVNULL, timeout=15)
        unchanged()
        if windows and args[-1] != "--help":
            check_refusal(args[0], (p.returncode, p.stdout, p.stderr))
            return p.stderr
        check(p.returncode == 0 and not p.stderr, args[0] + " diagnostics")
        return p.stdout

    forms = ("explain", "discover", "mcp serve", "recall", "init")
    lines = [call(*form.split(), "--help") for form in forms]
    for form, line in zip(forms, lines):
        check(line.startswith(f"Usage: thingstead-forge {form} ".encode()) and line.count(b"\n") == 1,
              "help " + form)
    check(call("--help") == b"".join(lines), "root help")
    bind = ["--repo", f"git-shelf={app}", "--repo", f"homebrew-tap={tap}",
            "--source", "Thingstead/git-shelf"]
    fmt = ["--format", "json"]

    def observe():
        found = call("discover", "--repo", f"demo/git-shelf={app}", "--repo",
                     f"demo/homebrew-tap={tap}", *fmt)
        explained = call("explain", "git-shelf", *bind, *fmt)
        if not windows:
            data = decode(found)
            check(data["complete"] and [r["id"] for r in data["repositories"]] ==
                  ["demo/git-shelf", "demo/homebrew-tap"], "discovery")
            check(decode(explained) == json.loads((FIX / "matched.json").read_bytes()), "explain")
        return found, explained

    baseline = observe()
    check(observe() == baseline, "unstable query")
    for expected, flags in (("unbound", []), ("confirmed", bind)):
        output = call("recall", "D-001", "--knowledge", knowledge, *flags, *fmt)
        if not windows:
            check(decode(output) == json.loads((FIX.parent / f"sf-07/{expected}.json").read_bytes()),
                  "recall " + expected)
    serve = ["mcp", "serve", "git-shelf", *bind]
    if windows:
        call(*serve)
    else:
        unchanged()
        with subprocess.Popen([cli, *serve], stdin=subprocess.PIPE, stdout=subprocess.PIPE,
                              stderr=subprocess.PIPE, env=env, cwd=work) as child:
            mcp(child)
        unchanged()
    fallback(root, observe, baseline)


def run(cli, windows):
    start = monotonic()
    gates = {f"Q{i:02}": "pending" for i in range(4, 10)}
    row = dict(host=platform.platform(), cliSHA256=digest(cli), gates=gates,
               cleanRuntime=False, networkMonitor=False)
    if not unprivileged(windows):
        return dict(row, reason="unprivileged account not established", catalog={"modernc": "pending", "mattn": "pending"})
    for hook in (False, True):
        with TemporaryDirectory() as temp:
            exercise(cli, Path(temp).resolve(), windows, hook)
    check(digest(cli) == row["cliSHA256"], "changed executable")
    if windows:
        for name in ("Q05", "Q06", "Q07"):
            gates[name] = "unsupported"
        row.update(catalog=catalogs(), refusal="exit 3, empty stdout, exact diagnostics")
    gates["Q09"] = "pass"
    return dict(row, helpForms=6, hookVariants=2, launches=0, unchanged=True,
                fallback="same-refusal" if windows else "byte-identical",
                functional="safe refusal" if windows else "help, queries and MCP passed",
                durationMs=round((monotonic() - start) * 1000, 3))


if __name__ == "__main__":
    binary = Path(sys.argv[1])
    check(binary.is_absolute() and binary.is_file() and not binary.is_symlink(), "expected extracted CLI")
    check(sys.platform in ("darwin", "win32"), "requires macOS or Windows")
    result = run(binary, sys.platform == "win32")
    print(json.dumps(result, sort_keys=True))
    check("failed" not in result.get("catalog", {}).values(), "catalog test failure")
