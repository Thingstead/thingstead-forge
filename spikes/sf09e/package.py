"""Disposable native archive experiment. No release or installation operations."""
import gzip
from hashlib import sha256
import io
import json
import os
from pathlib import Path
import platform
import re
import stat
import sys
import tarfile
from tempfile import TemporaryDirectory
from time import monotonic
import zipfile
import zlib

from spikes.sf09a.run import EXT, ROOT, WINDOWS, check, command, digest, inspect


def identity(revision):
    check(re.fullmatch("[0-9a-f]{40}", revision) and
          command("git", "rev-parse", "HEAD") == revision, "stale revision")
    check(not command("git", "status", "--porcelain"), "dirty checkout")
    return command("git", "rev-parse", "HEAD^{tree}")


def create(binary, archive):
    # A single canonical member. No source paths, host ownership or wall clock.
    data = binary.read_bytes()
    if archive.suffix == ".zip":
        info = zipfile.ZipInfo("thingstead-forge.exe", (1980, 1, 1, 0, 0, 0))
        info.create_system = 3
        info.external_attr = (stat.S_IFREG | 0o755) << 16
        with zipfile.ZipFile(archive, "x") as out:
            out.writestr(info, data, compress_type=zipfile.ZIP_DEFLATED, compresslevel=9)
    else:
        entry = tarfile.TarInfo("thingstead-forge")
        entry.size = len(data)
        entry.mode = 0o755
        with archive.open("xb") as raw, gzip.GzipFile(filename="", mode="wb", fileobj=raw,
                                                      mtime=0, compresslevel=9) as stream:
            with tarfile.open(fileobj=stream, mode="w", format=tarfile.USTAR_FORMAT) as out:
                out.addfile(entry, io.BytesIO(data))


def extract(archive, dest, archive_sha, cli_sha):
    # Verify and decode the same snapshot. Never extract a path from the archive.
    data = archive.read_bytes()
    check(sha256(data).hexdigest() == archive_sha, "archive digest")
    if archive.suffix == ".zip":
        name = "thingstead-forge.exe"
        with zipfile.ZipFile(io.BytesIO(data)) as src:
            check(src.namelist() == [name], "ZIP members")
            info = src.getinfo(name)
            check(info.orig_filename == name and stat.S_ISREG(info.external_attr >> 16), "ZIP type")
            payload = src.read(info)
    else:
        name = "thingstead-forge"
        with tarfile.open(fileobj=io.BytesIO(data), mode="r:gz") as src:
            members = src.getmembers()
            check(len(members) == 1 and members[0].name == name and
                  members[0].type == tarfile.REGTYPE, "tar member")
            payload = src.extractfile(members[0]).read()
    check(sha256(payload).hexdigest() == cli_sha, "executable digest")
    path = dest / name
    with path.open("xb") as out:
        out.write(payload)
    path.chmod(0o555)
    return path


def verify_stamp(metadata, revision):
    fields = {line.strip() for line in metadata.splitlines()}
    check(f"build\tvcs.revision={revision}" in fields and "build\tvcs.modified=false" in fields,
          "missing, dirty or stale Go VCS stamp")


def build(revision, folder):
    # Go can omit VCS stamps when .git is a worktree pointer. Use independent
    # Git directories like the A-series Actions checkout. Never fetch a remote.
    source = folder / "src"
    binary = folder / ("thingstead-forge" + EXT)
    archive = folder / ("cli.zip" if WINDOWS else "cli.tar.gz")
    command("git", "clone", "--quiet", "--local", "--no-hardlinks", "--no-checkout", ROOT, source)
    command("git", "checkout", "--quiet", "--detach", revision, cwd=source)
    check(command("git", "rev-parse", "HEAD", cwd=source) == revision and
          not command("git", "status", "--porcelain", cwd=source), "build checkout")
    command("go", "build", "-trimpath", "-mod=readonly", "-o", binary,
            "./cmd/thingstead-forge", cwd=source)
    verify_stamp(command("go", "version", "-m", binary), revision)
    create(binary, archive)
    return archive, digest(archive), digest(binary)


def run(revision, dest):
    start = monotonic()
    tree = identity(revision)
    target = command("go", "env", "GOOS", "GOARCH")
    check(target == command("go", "env", "GOHOSTOS", "GOHOSTARCH")
          and target in ("linux\namd64", "darwin\narm64", "windows\namd64"), "native target")
    check(command("go", "env", "GOVERSION") == "go1.26.12", "toolchain")
    dest.mkdir(mode=0o700)
    with TemporaryDirectory() as first, TemporaryDirectory() as second:
        archive, packed, cli = build(revision, Path(first).resolve())
        _, other_packed, other_cli = build(revision, Path(second).resolve())
        check((packed, cli) == (other_packed, other_cli), "non-reproducible build")
        for bad_archive, bad_cli in (("0"*64, cli), (packed, "0"*64)):
            try:
                extract(archive, dest, bad_archive, bad_cli)
            except RuntimeError as error:
                check(str(error) in ("archive digest", "executable digest")
                      and not list(dest.iterdir()), "digest control")
            else:
                raise RuntimeError("accepted wrong digest")
        executable = extract(archive, dest, packed, cli)
        check(digest(executable) == cli, "staged digest")
        result = dict(revision=revision, vcsRevision=revision, vcsModified=False, tree=tree, target=target.replace("\n", "/"),
                      image=os.getenv("ImageOS", "local"), imageVersion=os.getenv("ImageVersion"),
                      host=platform.platform(), cpu=platform.machine(), go=command("go", "version"),
                      cgo=command("go", "env", "CGO_ENABLED"), compiler=command("go", "env", "CC"),
                      flags=["-trimpath", "-mod=readonly"], python=platform.python_version(),
                      zlib=zlib.ZLIB_RUNTIME_VERSION, archive=archive.name,
                      rawBytes=executable.stat().st_size, packedBytes=archive.stat().st_size,
                      cliSHA256=cli, archiveSHA256=packed, secondCLI=other_cli,
                      secondArchive=other_packed, Q01="pass", Q02="pass", Q03="pass")
        inspect(executable, result)
    check(identity(revision) == tree, "checkout changed")
    return dict(result, durationMs=round((monotonic() - start)*1000, 2), cleanup="ok")


if __name__ == "__main__":
    print(json.dumps(run(sys.argv[1], Path(sys.argv[2]).resolve())))
