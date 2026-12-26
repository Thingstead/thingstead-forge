"""Independent, read-only SF-08B inventory and Linux rehearsal. Never publish."""
import argparse
import hashlib
import io
import json
import os
from pathlib import Path
import platform
import re
import tarfile
from tempfile import TemporaryDirectory
import zlib

from jsonschema import Draft202012Validator

from spikes.sf09a.run import check, command
from spikes.sf09d.linux.check import RESTRICTIONS
from spikes.sf09e.matrix import eligible
from spikes.sf09e.package import identity
from .candidate import MANIFEST, PRODUCT, SCHEMA, parse

MAX_BYTES = 128 << 20
PACKAGE = b"github.com/modelcontextprotocol/go-sdk/mcp"
TARGET = "linux/amd64"
CASES = [f"S0{i}" for i in range(5, 9)] + [f"V0{i}" for i in range(1, 9)]


def sha(data):
    return hashlib.sha256(data).hexdigest()


def snapshot(root):
    """For synthetic rehearsals only. Real pins arrive via a protected channel."""
    return {name: sha(data) for name, data in read(root, None).items()}


def read(root, pins):
    check(root.is_dir() and not root.is_symlink(), "candidate directory")
    files = {}
    total = 0
    for path in root.rglob("*"):
        key = path.relative_to(root).as_posix()
        check(not path.is_symlink(), "unexpected symlink")
        if key == "assets" and path.is_dir():
            continue
        check(path.is_file() and len(files) < 12, "unexpected entry")
        total += path.stat().st_size
        check(total <= MAX_BYTES, "oversize inventory")
        data = path.read_bytes()
        if pins is not None:
            check(pins.get(key) == sha(data), "stale evidence or asset digest")
        files[key] = data
    check(pins is None or files.keys() == pins.keys(), "missing pinned file")
    return files


def members(data, digest, root):
    check(sha(data) == digest, "archive digest")
    stream = zlib.decompressobj(wbits=31)
    payload = stream.decompress(data, MAX_BYTES)
    check(stream.eof and not stream.unused_data, "truncated, concatenated or oversize gzip")
    entries, seen = {}, set()
    with tarfile.open(fileobj=io.BytesIO(payload), mode="r:") as archive:
        for entry in archive:
            name = entry.name.removeprefix(root + "/")
            parts = name.split("/")
            check(name != entry.name and re.fullmatch(r"[A-Za-z0-9_./+-]+", name)
                  and not {"", ".", "..", ".git"}.intersection(parts)
                  and name.casefold() not in seen and len(entries) < 4096
                  and entry.type == tarfile.REGTYPE and entry.mode in (0o644, 0o755)
                  and (entry.uid, entry.gid, entry.mtime, entry.uname, entry.gname) == (0, 0, 0, "", "")
                  and set(entry.pax_headers) <= {"path"} and 0 <= entry.size <= MAX_BYTES,
                  "unsafe archive member")
            seen.add(name.casefold())
            entries[name] = entry.mode, archive.extractfile(entry).read()
        check(entries and list(entries) == sorted(entries) and not any(payload[archive.offset:]),
              "empty, unsorted or trailing inventory")
    return entries


def header(binary):
    check(len(binary) >= 64 and binary[:7] == b"\x7fELF\x02\x01\x01"
          and binary[16:20] == b"\x02\x00\x3e\x00", "expected Linux x64 ELF executable")


def inspect(files, revision, rehearsal):
    """Resolve exact byte pins before permitting any staging or command."""
    prefix = "" if rehearsal else "linux_amd64-"
    row_name = prefix + "qualification.json"
    build_name = prefix + "build.json"
    raw = files["assets/" + MANIFEST]
    doc = parse(raw)
    Draft202012Validator(SCHEMA).validate(doc)
    check(raw == (json.dumps(doc, separators=(",", ":"), sort_keys=True) + "\n").encode()
          and doc["source"]["revision"] == revision, "manifest encoding or revision")
    items = doc["artifacts"]
    check(len(items) == 3 and items[0]["os"] == "linux", "requires exact Linux-only inventory")
    row = parse(files[row_name])
    build = parse(files[build_name])
    recipe = build["recipe"]
    check(sha(files["recipe.json"]) == doc["recipeSha256"]
          and parse(files["recipe.json"]) == [recipe] and recipe["target"] == TARGET
          and recipe["go"] == doc["toolchain"]["go"] and recipe["cgo"] == "0"
          and recipe["transform"] == "unsigned", "unverified recipe or transformation")
    first, second = build["generations"]
    check(first == second and first["revision"] == revision and first["target"] == TARGET
          and first["version"] == doc["version"] and first["vcsModified"] is False
          and sha(files[row_name]) == items[0]["qualificationSha256"]
          and items[0]["executableSha256"] == first["cliSHA256"]
          and all(row[k] == first[k] for k in ("target", "revision", "cliSHA256",
                                               "archiveSHA256", "prerequisites")), "evidence mismatch")
    if rehearsal:
        check(row["evidence"] == "simulation" and row["reviewed"] is False
              and row["status"] == "pending", "expected synthetic evidence")
    else:
        pair = first["cliSHA256"], first["archiveSHA256"]
        check(row["cleanup"] == "ok" and eligible([row], revision, {TARGET: pair}) == [TARGET],
              "unqualified D22 row")
    sums = {MANIFEST: sha(raw)}
    for item, suffix in zip(items, ("linux_amd64", "source", "source-offline")):
        name = f"{PRODUCT}_{doc['version']}_{suffix}.tar.gz"
        check(item["filename"] == name, "version or target mismatch")
        data = files["assets/" + name]
        check(len(data) == item["bytes"] and sha(data) == item["sha256"] == first["archives"][suffix],
              "final artifact mismatch")
        sums[name] = item["sha256"]
    expected = b"".join(f"{sums[name]}  {name}\n".encode() for name in sorted(sums))
    check(files["assets/SHA256SUMS"] == expected and set(files) ==
          {row_name, build_name, "recipe.json", "assets/SHA256SUMS", *("assets/" + k for k in sums)},
          "checksum list or inventory mismatch")
    native, source, offline = [
        members(files["assets/" + item["filename"]], item["sha256"], root)
        for item, root in zip(items, (PRODUCT, PRODUCT + "-source", PRODUCT + "-offline-source"))
    ]
    check(set(native) == {PRODUCT, "LICENSE", "README.md", "THIRD_PARTY_NOTICES.md"}
          and all(data and mode == (0o755 if key == PRODUCT else 0o644)
                  for key, (mode, data) in native.items()), "native members")
    binary = native[PRODUCT][1]
    check(sha(binary) == first["cliSHA256"], "executable mismatch")
    header(binary)
    check_source(source, offline, native)
    return binary, offline


def check_source(source, offline, native):
    tracked = command("git", "ls-tree", "-r", "HEAD").splitlines()
    check(len(tracked) == len(source) and native["LICENSE"] == source["LICENSE"], "source inventory")
    for line in tracked:
        info, name = line.split("\t", 1)
        mode, kind, oid = info.split()
        perm, blob = source[name]
        check(kind == "blob" and not name.startswith("vendor/") and perm == int(mode[-3:], 8)
              and hashlib.sha1(f"blob {len(blob)}\0".encode() + blob).hexdigest() == oid
              and offline[name] == source[name], "source differs from Git or offline copy")
    extra = offline.keys() - source.keys()
    check(all(name.startswith("vendor/") and offline[name][0] == 0o644 for name in extra),
          "unexpected offline files")
    notices = native["THIRD_PARTY_NOTICES.md"][1]
    modules = re.findall(rb"^# (\S+) (\S+)$", offline["vendor/modules.txt"][1], re.M)
    reviewed = source["THIRD_PARTY_NOTICES.md"][1]
    check(modules and sorted(modules) == sorted(re.findall(rb"^\| (\S+) \| (v\S+) \|", reviewed, re.M))
          and notices.startswith(reviewed), "module inventory")
    for mod, _ in modules:
        check(offline["vendor/" + mod.decode() + "/LICENSE"][1].strip(), "missing module license")
    for name in extra:
        if name.rsplit("/", 1)[-1] in ("LICENSE", "NOTICE", "PATENTS"):
            check(offline[name][1] in notices, "missing redistribution text")


def controls(call):
    probes = ["socket", "connect"]
    for probe in probes:
        check(call([probe]) == b"SIGSYS\n", "network control failed")
    return probes


def source_flags():
    return [f for f in RESTRICTIONS if not f.startswith(("--memory=", "--pids-limit="))] + [
        "--memory=4g", "--pids-limit=256", "--tmpfs", "/tmp:exec,nosuid,nodev,size=3g,mode=1777"]


def missing_package(code, stderr):
    check(code == 1 and PACKAGE in stderr and b"-mod=vendor" in stderr, "missing vendor control")


CONTROLS = ["socket SIGSYS", "connect SIGSYS", "missing vendor rejected"]


PACKAGES = ("approval", "catalog", "cli", "conventions", "discovery", "discovery/goreader",
            "discovery/misereader",
            "engineering", "explain", "fjord/homebrew", "knowledge", "ravn/readiness",
            "recovery", "transport/mcp", "workspace")
PACKAGES += ("onboarding", "presets", "reconciliation", "review", "rune", "terminal", "transaction")
DEMO = dict(helpForms=6, discovery="mixed and override", explanation="matched and unrelated",
            mcp="legacy and modern parity and sibling refusal",
            recall=["unbound", "confirmed", "changed", "missing"])


def test_evidence(lines):
    """Require a fresh passing result for every package with tests."""
    check(isinstance(lines, list), "missing test results")
    names = []
    for line in lines:
        if re.fullmatch(r"\?\s+github\.com/Thingstead/thingstead-forge/cmd/thingstead-forge\s+\[no test files\]", line):
            continue
        match = re.fullmatch(r"ok\s+github\.com/Thingstead/thingstead-forge/internal/(\S+)\s+[0-9]+\.[0-9]+s", line)
        check(match, "unexpected or cached test result")
        names.append(match[1])
    check(sorted(names) == sorted(PACKAGES), "missing or repeated test package")


def run(revision, folder, pins, rehearsal):
    from . import linux

    check(platform.system() == "Linux" and platform.machine() == "x86_64" and os.getuid() != 0
          and os.getenv("RUNNER_ENVIRONMENT") == "github-hosted", "requires disposable Linux x64")
    check(command("docker", "info", "--format", "{{.OSType}}/{{.Architecture}}")
          in ("linux/x86_64", "linux/amd64"), "Docker platform")
    check(command("go", "env", "GOVERSION", "GOHOSTOS", "GOHOSTARCH") ==
          "go1.26.12\nlinux\namd64", "native pinned Go required")
    start = identity(revision)
    files = read(folder, pins)
    binary, offline = inspect(files, revision, rehearsal)
    with TemporaryDirectory() as work:
        tmp = Path(work).resolve()
        rebuilt, tests = linux.source(tmp, offline, source_flags, controls, missing_package, PACKAGE)
        test_evidence(tests)
        header(rebuilt)
        results = []
        for name, cli, planted in [("clean", binary, False), ("hooks", binary, True),
                                   ("rebuilt", rebuilt, False)]:
            results.append(linux.exercise(tmp / name, cli, planted, controls))
        check(results[0] == results[1] == results[2] == DEMO, "hook or contributor parity")
    check(not tmp.exists() and identity(revision) == start and snapshot(folder) == pins, "input drift")
    return dict(revision=revision, target=TARGET, assets=pins, distribution=sha(binary),
                contributor=sha(rebuilt), tests=tests, demo=results[0], variants=["clean", "hooks", "rebuilt"],
                cases=CASES, controls=CONTROLS,
                cleanup="ok", rehearsal=rehearsal, frozen=False, publication=False)


def freeze(raw, accepted_digest, revision, pins):
    """Require the exact independently accepted, non-rehearsal report."""
    check(sha(raw) == accepted_digest, "independent acceptance digest")
    report = parse(raw)
    test_evidence(report["tests"])
    check(report["revision"] == revision and report["target"] == TARGET
          and report["assets"] == pins and pins and report["cleanup"] == "ok"
          and report["rehearsal"] is False and report["frozen"] is False
          and report["publication"] is False and report["cases"] == CASES
          and report["variants"] == ["clean", "hooks", "rebuilt"]
          and report["controls"] == CONTROLS and report["demo"] == DEMO
          and all(re.fullmatch("[0-9a-f]{64}", report[key]) for key in ("distribution", "contributor")),
          "unaccepted observation")
    return dict(revision=revision, targets=[TARGET], assets=pins, evidenceSha256=accepted_digest,
                excluded={"darwin/arm64": "requires SF-17C and final native acceptance",
                          "windows/amd64": "outside D23"}, frozen=True, publication=False)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("revision")
    parser.add_argument("folder", type=Path)
    mode = parser.add_mutually_exclusive_group(required=True)
    mode.add_argument("--rehearse", action="store_true")
    mode.add_argument("--pins", type=Path)
    parser.add_argument("--sha256")
    parser.add_argument("--freeze-report", type=Path)
    parser.add_argument("--accepted-sha256")
    args = parser.parse_args()
    check(bool(args.freeze_report) == bool(args.accepted_sha256), "incomplete freeze request")
    if args.rehearse:
        check(not args.sha256 and not args.freeze_report, "unexpected approval")
        pins = snapshot(args.folder)
    else:
        raw = args.pins.read_bytes()
        check(sha(raw) == args.sha256, "untrusted pins")
        pins = parse(raw)
        check(command("git", "rev-parse", "refs/remotes/origin/main") == args.revision, "stale main")
    if args.freeze_report:
        identity(args.revision)
        files = read(args.folder, pins)
        binary, _ = inspect(files, args.revision, False)
        raw = args.freeze_report.read_bytes()
        result = freeze(raw, args.accepted_sha256, args.revision, pins)
        check(parse(raw)["distribution"] == sha(binary), "different executable")
    else:
        result = run(args.revision, args.folder, pins, args.rehearse)
    print(json.dumps(result, sort_keys=True))


if __name__ == "__main__":
    main()
