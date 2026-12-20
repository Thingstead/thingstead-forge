"""Local SF-09A measurements. Run inside an externally network-denied host."""
import hashlib
import json
import os
from pathlib import Path
import platform
import shutil
import statistics
import subprocess
import sys
import tarfile
import tempfile
import threading
import time
import zipfile

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
FIX = ROOT / "docs/bootstrap/sf-04"
WINDOWS = sys.platform == "win32"
EXT = ".exe" if WINDOWS else ""
ENV = dict(os.environ, GOWORK="off", GOTOOLCHAIN="local", GOPROXY="off",
           GONOPROXY="none", GOFLAGS="", GOENV="off")


def check(ok, label):
    if not ok:
        raise RuntimeError(label)


def command(*args, cwd=ROOT, env=ENV, timeout=300):
    return subprocess.check_output(args, cwd=cwd, env=env, timeout=timeout).decode().strip()


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def archive(binary, dest):
    # Only unpack the single file just built by this process.
    dest.mkdir()
    extracted = dest / binary.name
    packed = dest.with_suffix(".zip" if WINDOWS else ".tar.gz")
    if WINDOWS:
        with zipfile.ZipFile(packed, "w", zipfile.ZIP_DEFLATED) as out:
            out.write(binary, binary.name)
        with zipfile.ZipFile(packed) as src:
            src.extract(binary.name, dest)
    else:
        with tarfile.open(packed, "w:gz") as out:
            out.add(binary, arcname=binary.name)
        with tarfile.open(packed) as src:
            src.extract(binary.name, dest, filter="data")
    check(digest(binary) == digest(extracted), "archive digest")
    return extracted, dict(sha256=digest(binary), archiveSHA256=digest(packed),
                           rawBytes=binary.stat().st_size, packedBytes=packed.stat().st_size)


def inspect(binary, metrics):
    # Read headers without running the image, including for the inert peer.
    if WINDOWS:
        text = command("dumpbin", "/headers", "/dependents", binary)
        check("machine (x64)" in text, "PE architecture")
        libs = [s.strip() for s in text.splitlines() if s.strip().lower().endswith(".dll")]
    elif sys.platform == "darwin":
        check(command("lipo", "-archs", binary) == "arm64", "Mach-O architecture")
        libs = [s.strip().split(" (")[0] for s in command("otool", "-L", binary).splitlines()[1:]]
    else:
        text = command("readelf", "-h", "-d", binary, env=dict(ENV, LC_ALL="C"))
        check("X86-64" in text, "ELF architecture")
        libs = [s.split("[")[1].split("]")[0] for s in text.splitlines() if "(NEEDED)" in s]
    metrics["directLibraries"] = libs


def mcp(binary, bindings, env, work):
    meta = {"io.modelcontextprotocol/protocolVersion": "2026-07-28",
            "io.modelcontextprotocol/clientInfo": {"name": "sf09a", "version": "1"},
            "io.modelcontextprotocol/clientCapabilities": {}}
    request = dict(jsonrpc="2.0", id=1, method="tools/call",
                   params=dict(_meta=meta, name="forge_explain", arguments={"subject": "git-shelf"}))
    with subprocess.Popen([binary, "mcp", "serve", *bindings], cwd=work, env=env,
                          stdin=subprocess.PIPE, stdout=subprocess.PIPE, stderr=subprocess.PIPE) as p:
        timer = threading.Timer(10, p.kill)
        timer.start()
        try:
            p.stdin.write(json.dumps(request).encode() + b"\n")
            p.stdin.flush()
            line = p.stdout.readline(65537)
            p.stdin.close()
            check(p.wait() == 0 and not p.stderr.read() and not p.stdout.read(), "MCP streams")
        finally:
            timer.cancel()
            if p.poll() is None:
                p.kill()
    frame = json.loads(line)
    check(frame["id"] == 1 and not frame["result"].get("isError"), "MCP response")
    return frame["result"]["structuredContent"]


def measure(binary, env, cwd):
    elapsed, peaks = [], []
    for _ in range(10):
        start = time.monotonic_ns()
        with subprocess.Popen([binary, "--help"], env=env, cwd=cwd, stdout=subprocess.DEVNULL,
                              stderr=subprocess.DEVNULL) as p:
            if hasattr(os, "wait4"):
                while True:
                    pid, status, usage = os.wait4(p.pid, os.WNOHANG)
                    if pid:
                        break
                    if time.monotonic_ns() - start > 10_000_000_000:
                        p.kill()
                        raise TimeoutError("A06 launch")
                    time.sleep(0.0005)
                p.returncode = os.waitstatus_to_exitcode(status)
                peaks.append(usage.ru_maxrss * (1 if sys.platform == "darwin" else 1024))
            check(p.wait(timeout=10) == 0, "A06 launch")
        elapsed.append((time.monotonic_ns() - start) / 1e6)
    return dict(firstMs=elapsed[0], medianNextNineMs=statistics.median(elapsed[1:]),
                elapsedMs=elapsed, peakRSSBytes=max(peaks, default=None))


def exercise(tmp, cli, offline, peer, drivers, report):
    work = tmp / "Forge Test"
    app, tap = work / "git-shelf", work / "homebrew-tap"
    formula = tap / "Formula/git-shelf.rb"
    app.mkdir(parents=True)
    formula.parent.mkdir(parents=True)
    fixture = next(c for c in json.loads((FIX / "cases.json").read_bytes()) if c["id"] == "matching")
    formula.write_bytes(fixture["formula"].encode())
    expected = json.loads((FIX / "matched.json").read_bytes())
    marker = work / "hook-fired"
    (app / ".envrc").write_text('printf fired > "$SF09_MARKER"\n')
    home = tmp / "empty-home"
    home.mkdir()
    env = dict(HOME=str(home), USERPROFILE=str(home), PATH=str(home),
               SF09_MARKER=str(marker), TMPDIR=str(home), TEMP=str(home), TMP=str(home))
    if WINDOWS:
        env["SystemRoot"] = os.environ["SystemRoot"]
    binding = ["git-shelf", "--repo", f"git-shelf={app}", "--repo",
               f"homebrew-tap={tap}", "--source", "Thingstead/git-shelf"]

    def snapshot():
        return {p: digest(p) if p.is_file() else None for p in work.rglob("*")}

    initial = snapshot()

    def call(*args):
        proc = subprocess.run(args, cwd=work, env=env, capture_output=True, timeout=10)
        check(proc.returncode == 0 and not proc.stderr, "CLI exit/diagnostics")
        check(snapshot() == initial, "fixture changed")
        return proc.stdout

    help_text = call(cli, "--help")
    check(all(name in help_text for name in (b"explain", b"discover", b"mcp serve", b"recall")), "A01")
    discovery = ("discover", "--repo", f"demo/git-shelf={app}", "--repo",
                 f"demo/homebrew-tap={tap}", "--format", "json")
    explain = ("explain", *binding, "--format", "json")
    found, observed = call(cli, *discovery), call(cli, *explain)
    data = json.loads(found)
    check(data["complete"] and [r["id"] for r in data["repositories"]] ==
          ["demo/git-shelf", "demo/homebrew-tap"], "A02")
    check(json.loads(observed) == expected, "A03")
    check(call(cli, *discovery) == found and call(cli, *explain) == observed, "A04 repeat")
    check(mcp(cli, binding, env, work) == expected and snapshot() == initial, "A05")
    report["cli"].update(measure(cli, env, work))
    check(call(offline, *explain) == observed, "A07")
    peer.unlink()
    check(call(cli, *discovery) == found, "A08")
    payload = tmp / "archive"
    payload.write_bytes(b"git-shelf v1.0.0\n")
    for name, driver in drivers.items():
        db = tmp / (name + ".db")
        call(driver, "put", db, formula, payload)
        row = json.loads(call(driver, "read", db))
        check(row["relationship"] == expected["relationships"][0] and
              row["formulaSHA256"] == digest(formula) and
              row["payloadSHA256"] == digest(payload), "B03 " + name)
        report[name]["probe"] = json.loads(command(sys.executable, HERE / "catalog/probe.py", driver))
    check(not marker.exists() and snapshot() == initial, "startup hook or mutation")


def build_catalog(tmp, name, report):
    src = HERE / "catalog"
    stage = tmp / ("src-" + name)
    stage.mkdir()
    for file in ("main.go", "catalog_test.go", name + ".go"):
        shutil.copyfile(src / file, stage / file)
    # Only mattn has no transitive modules. Partition the reviewed lock by
    # module name, then let readonly vendoring reject missing requirements.
    mattn = name == "mattn"
    lock = json.loads(command("go", "mod", "edit", "-json", cwd=src))
    pins = {m["Path"]: m["Version"] for m in lock["Require"]
            if (m["Path"] == "github.com/mattn/go-sqlite3") == mattn}
    command("go", "mod", "init", lock["Module"]["Path"], cwd=stage)
    command("go", "mod", "edit", *(f"-require={m}@{v}" for m, v in pins.items()), cwd=stage)
    sums = (src / "go.sum").read_text().splitlines(keepends=True)
    (stage / "go.sum").write_text("".join(s for s in sums if s.split()[0] in pins))
    env = dict(ENV, CGO_ENABLED=str(int(mattn)), GOMODCACHE=os.environ["CATALOG_CACHE"])
    tags = "mattn,sqlite_omit_load_extension" if mattn else "modernc"
    command("go", "mod", "verify", cwd=stage, env=env)
    command("go", "mod", "vendor", cwd=stage, env=env)
    vendor = stage / "vendor"
    notices = {}
    for line in (vendor / "modules.txt").read_text().splitlines():
        if line.startswith("# "):
            folder = vendor / line.split()[1]
            check((folder / "LICENSE").is_file(), "missing notice " + line)
            for notice in folder.glob("LICENSE*"):
                notices[notice.relative_to(vendor).as_posix()] = digest(notice)
    check({str(Path(p).parent.as_posix()) for p in notices} == set(pins), "notice inventory drift")
    if not mattn:
        for suffix in ("-SQLITE", "-SQLITE_VEC", "-3RD-PARTY.md"):
            check("modernc.org/sqlite/LICENSE" + suffix in notices, "missing embedded notice")
    binary = tmp / (name + EXT)
    env["GOMODCACHE"] = str(stage / "empty")
    command("go", "vet", "-mod=vendor", "-tags", tags, ".", cwd=stage, env=env)
    command("go", "test", "-mod=vendor", "-count=1", "-tags", tags, ".", cwd=stage, env=env)
    command("go", "build", "-mod=vendor", "-trimpath", "-tags", tags, "-o", binary, ".",
            env=env, cwd=stage)
    executable, metrics = archive(binary, tmp / ("unpacked-" + name))
    inspect(executable, metrics)
    metrics.update(modules=pins, notices=notices, vendorBytes=sum(p.stat().st_size for p in vendor.rglob("*") if p.is_file()))
    report[name] = metrics
    return executable


def run(tmp):
    target = command("go", "env", "GOHOSTOS", "GOHOSTARCH").splitlines()
    check(target in [["darwin", "arm64"], ["linux", "amd64"], ["windows", "amd64"]], "native target")
    check(command("go", "env", "GOOS", "GOARCH").splitlines() == target, "cross build")
    check(command("go", "env", "GOVERSION") == "go1.26.12", "toolchain")
    check(not command("git", "status", "--porcelain"), "use a clean committed checkout")
    report = dict(revision=command("git", "rev-parse", "HEAD"), host=platform.platform(),
                  target=target, go=command("go", "version"), compiler=command("go", "env", "CC"))
    cli_build = tmp / ("thingstead-forge" + EXT)
    peer_build = tmp / ("inert" + EXT)
    command("go", "build", "-mod=readonly", "-trimpath", "-o", cli_build, "./cmd/thingstead-forge")
    command("go", "build", "-trimpath", "-o", peer_build, ".", cwd=HERE / "peer")
    cli, report["cli"] = archive(cli_build, tmp / "Forge Test CLI")
    peer, report["peer"] = archive(peer_build, tmp / "peer")
    inspect(cli, report["cli"])
    inspect(peer, report["peer"])
    drivers = {n: build_catalog(tmp, n, report) for n in ("modernc", "mattn")}
    # The D19 producer uses mktemp. Place its working tree inside our cleanup boundary.
    bundle = command("sh", "tools/offline-source.sh", env=dict(ENV, TMPDIR=str(tmp)))
    with tarfile.open(bundle) as src:
        src.extractall(tmp, filter="data")
    offline = tmp / ("offline" + EXT)
    cold = dict(ENV, GOCACHE=str(tmp / "cold-build"), GOMODCACHE=str(tmp / "cold-modules"))
    command("go", "build", "-mod=vendor", "-trimpath", "-o", offline, "./cmd/thingstead-forge",
            env=cold, cwd=tmp / "thingstead-forge-offline-source")
    report["offlineSHA256"] = digest(offline)
    report["status"] = "local observations only, native qualification pending"
    exercise(tmp, cli, offline, peer, drivers, report)
    return report


if __name__ == "__main__":
    with tempfile.TemporaryDirectory() as scratch:
        print(json.dumps(run(Path(scratch).resolve()), indent=2))
