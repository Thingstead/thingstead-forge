"""Private deterministic archives for the alpha preview. No install or publish."""
import gzip
from hashlib import sha256
import io
import os
from pathlib import Path
import platform
import re
import subprocess
import tarfile
import zlib

from spikes.sf09a.run import check, command, inspect
from spikes.sf09e.package import build, extract

PRODUCT = "thingstead-forge"
NOTICES = "THIRD_PARTY_NOTICES.md"
GO = "1.26.12"


def sha(data):
    return sha256(data).hexdigest()


def pack(root, files):
    raw = io.BytesIO()
    with gzip.GzipFile(filename="", mode="wb", fileobj=raw, mtime=0, compresslevel=9) as stream:
        with tarfile.open(fileobj=stream, mode="w", format=tarfile.PAX_FORMAT) as out:
            for name, (mode, data) in sorted(files.items()):
                check(re.fullmatch(r"[A-Za-z0-9_./+-]+", name) and
                      not set(name.split("/")).intersection({"", ".", "..", ".git"}), "unsafe path")
                member = tarfile.TarInfo(f"{root}/{name}")
                member.mode, member.size = mode, len(data)
                out.addfile(member, io.BytesIO(data))
    return raw.getvalue()


def inspect_archive(data, expected, root, files):
    """Read only fixed inventory entries from a digest-checked snapshot. Never extract."""
    check(sha(data) == expected, "archive digest")
    with tarfile.open(fileobj=io.BytesIO(data), mode="r:gz") as src:
        for name, (mode, content) in sorted(files.items()):
            member = src.next()
            check(member and member.name == f"{root}/{name}" and member.type == tarfile.REGTYPE
                  and member.mode == mode and member.size == len(content)
                  and (member.uid, member.gid, member.mtime, member.uname, member.gname)
                  == (0, 0, 0, "", ""), f"unexpected member or metadata at {name}")
            check(src.extractfile(member).read() == content, f"content mismatch at {name}")
        check(src.next() is None, "unexpected member")


def export(source):
    """Use only tracked regular blobs, validating each against the selected tree."""
    rows = command("git", "ls-tree", "-r", "HEAD", cwd=source).splitlines()
    objects = [line.split()[2] for line in rows]
    blobs = io.BytesIO(subprocess.check_output(
        ["git", "cat-file", "--batch"], cwd=source,
        input=("\n".join(objects) + "\n").encode(), timeout=60))
    tree = {}
    for line in rows:
        info, name = line.split("\t", 1)
        mode, kind, oid = info.split()
        check(kind == "blob" and mode in {"100644", "100755"} and not name.startswith("vendor/"),
              f"unsupported source entry {name}")
        actual, kind, size = blobs.readline().decode().split()
        check(actual == oid and kind == "blob", "unexpected git object")
        tree[name] = (int(mode[-3:], 8), blobs.read(int(size)))
        check(blobs.read(1) == b"\n", "truncated git object")
    return tree


def vendor(source, dest, tree):
    def unchanged():
        for name in ("go.mod", "go.sum"):
            check((source / name).read_bytes() == tree[name][1], f"drift in {name}")

    unchanged()
    command("go", "mod", "verify", cwd=source)
    command("go", "mod", "vendor", "-o", dest, cwd=source)
    unchanged()
    files = {}
    for path in dest.rglob("*"):
        check(not path.is_symlink(), "vendor symlink")
        if not path.is_dir():
            check(path.is_file(), "non-regular vendor file")
            files["vendor/" + path.relative_to(dest).as_posix()] = (0o644, path.read_bytes())
    check(files.get("vendor/modules.txt", (None, b""))[1], "missing module inventory")
    return files


def notices(tree, vendor_files):
    """Carry the relative path and complete text of each reviewed license in one member."""
    result = tree[NOTICES][1]
    inventory = vendor_files["vendor/modules.txt"][1].decode()
    modules = re.findall(r"^# (\S+) (\S+)$", inventory, re.M)
    listed = re.findall(r"^\| (\S+) \| (v\S+) \|", result.decode(), re.M)
    check(modules and sorted(modules) == sorted(listed), "third-party notice inventory")
    required = {f"vendor/{name}/LICENSE" for name, _ in modules}
    required.add("vendor/go.yaml.in/yaml/v4/NOTICE")
    required.update(f"vendor/golang.org/x/{mod}/PATENTS" for mod in ("sync", "sys", "time"))
    texts = {key: data for key, (_, data) in vendor_files.items()
             if key.rsplit("/", 1)[-1] in {"LICENSE", "NOTICE", "PATENTS"}}
    for key in sorted(required):
        check(texts.get(key), f"missing {key}")
    goroot = Path(command("go", "env", "GOROOT"))
    for name in ("LICENSE", "PATENTS", "NOTICE"):
        if name != "NOTICE" or (goroot / name).exists():
            texts[f"go/{name}"] = (goroot / name).read_bytes()
    for key, data in sorted(texts.items()):
        check(data.strip(), f"empty {key}")
        result += f"\n## {key}\n\n".encode() + data + b"\n"
    return result


def native(binary, license_text, third_party, version, target, prerequisites):
    guide = f"""# Thingstead Forge {version}

Tested platform requirement for {target} — {prerequisites}

Verify the release manifest and SHA256SUMS against independent trusted pins.
Check the archive digest before unpacking into an empty private directory.
Check the executable digest against the manifest before first use.
Run ./thingstead-forge --help from this directory. No toolchain is required.
This standalone preview has no third-party extensions or automatic updates.
Remove the extracted directory to uninstall.
"""
    check(license_text.strip(), "missing project license")
    return {PRODUCT: (0o755, binary), "LICENSE": (0o644, license_text),
            "README.md": (0o644, guide.encode()), NOTICES: (0o644, third_party)}


def recipe():
    target = command("go", "env", "GOOS", "GOARCH")
    cgo = command("go", "env", "CGO_ENABLED")
    check(target == command("go", "env", "GOHOSTOS", "GOHOSTARCH")
          and (target, cgo) in {("linux\namd64", "0"), ("darwin\narm64", "1")}, "native target")
    check(command("go", "env", "GOVERSION") == "go" + GO, "toolchain")
    compiler = "disabled" if cgo == "0" else command("go", "env", "CC")
    if cgo == "1":
        check(compiler in {"clang", "cc", "gcc"}, "unreviewed compiler")
        compiler = command(compiler, "--version").splitlines()[0]
    return dict(image=os.getenv("ImageOS", "local"), imageVersion=os.getenv("ImageVersion", platform.release()),
                target=target.replace("\n", "/"), go=GO, cgo=cgo, os=platform.platform(),
                git=command("git", "--version"), python=platform.python_version(),
                zlib=zlib.ZLIB_RUNTIME_VERSION, archive="sorted PAX, uid/gid/mtime=0, gzip -9",
                build="go build -trimpath -mod=readonly", compiler=compiler,
                dependencies="go mod verify + go mod vendor, GOPROXY=off", transform="unsigned")


def generation(folder, revision, version, tools):
    # SF-09E builds from a private full clone, checks the stamp and hashes the single-file archive.
    packed, archive_sha, cli_sha = build(revision, folder)
    staging = folder / "verified"
    staging.mkdir(mode=0o700)
    binary = extract(packed, staging, archive_sha, cli_sha)
    details = {}
    inspect(binary, details)
    prerequisites = tools["os"] + " / " + ", ".join(details["directLibraries"] or ["static"])
    source = folder / "src"
    tree = export(source)
    extra = vendor(source, folder / "vendor", tree)
    files = native(binary.read_bytes(), tree["LICENSE"][1], notices(tree, extra),
                   version, tools["target"], prerequisites)
    check(sha(files[PRODUCT][1]) == cli_sha, "executable digest")
    archives = {}
    for suffix, root, entries in [
        (tools["target"].replace("/", "_"), PRODUCT, files),
        ("source", PRODUCT + "-source", tree),
        ("source-offline", PRODUCT + "-offline-source", tree | extra),
    ]:
        data = pack(root, entries)
        inspect_archive(data, sha(data), root, entries)
        archives[suffix] = data
    result = dict(revision=revision, version=version, target=tools["target"],
                  cliSHA256=cli_sha, archiveSHA256=archive_sha, prerequisites=prerequisites,
                  vcsModified=False, archives={key: sha(data) for key, data in archives.items()})
    return result, archives
