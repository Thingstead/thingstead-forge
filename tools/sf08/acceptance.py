"""Stage a retained Linux rehearsal against separately reviewed technical inputs."""
import os
from pathlib import Path
import stat
import shutil
from zipfile import ZipFile

from . import candidate, retention, verify
from .candidate import check, encode, parse, sha

TAG = "v0.1.0-alpha.1"
NAMES = {"observation.json", "candidate/build.json", "candidate/qualification.json",
         "candidate/recipe.json", "candidate/assets/SHA256SUMS",
         "candidate/assets/release-manifest.json"} | {
    "candidate/assets/" + candidate.filename(TAG[1:], part)
    for part in ("linux_amd64", "source", "source-offline")
}


def origin(meta, run, revision, artifact, digest):
    source = meta["workflow_run"]
    check(str(meta["id"]) == artifact and meta["expired"] is False
          and meta["digest"] == "sha256:" + digest
          and run["id"] == source["id"] and run["conclusion"] == "success"
          and source["head_sha"] == run["head_sha"] == revision
          and source["head_branch"] == run["head_branch"] == "main"
          and run["path"] == ".github/workflows/retain-linux-preview.yml"
          and run["event"] == "workflow_dispatch"
          and meta["name"] == f"unsigned-linux-{revision}-{run['id']}-{run['run_attempt']}",
          "stale or unexpected retention run")


def unpack(path, digest, dest):
    check(path.stat().st_size <= verify.MAX_BYTES and sha(path.read_bytes()) == digest,
          "invalid transport")
    with ZipFile(path) as archive:
        entries = archive.infolist()
        check(len(entries) == len(NAMES) and set(archive.namelist()) == NAMES
              and sum(i.file_size for i in entries) <= verify.MAX_BYTES
              and all(stat.S_IFMT(i.external_attr >> 16) in (0, stat.S_IFREG)
                      and i.orig_filename == i.filename for i in entries), "unsafe inventory")
        dest.mkdir(mode=0o700)
        for entry in entries:
            path = dest / entry.filename
            path.parent.mkdir(parents=True, exist_ok=True)
            path.write_bytes(archive.read(entry))


def stage(root, revision, row, review, review_digest, pins, pins_digest):
    retained = root / "retained"
    retention.validate(retained, revision)
    reviewed = root / "reviewed"
    reviewed.mkdir(mode=0o700)
    (reviewed / "qualification.json").write_bytes(encode(row))
    for name in ("build.json", "assets"):
        source = retained / "candidate" / name
        if source.is_dir():
            shutil.copytree(source, reviewed / name)
        else:
            shutil.copyfile(source, reviewed / name)
    stages = candidate.assemble(revision, TAG, encode(review), review_digest, [reviewed])
    dest = root / "final"
    candidate.write(dest, revision, TAG[1:], stages)
    pins = encode(pins)
    check(sha(pins) == pins_digest, "final inventory differs from reviewer pins")
    verify.read(dest, parse(pins))
    (root / "pins.json").write_bytes(pins)


if __name__ == "__main__":
    env = os.environ
    root = Path(env["RUNNER_TEMP"]) / "acceptance"
    revision = env["GITHUB_SHA"]
    origin(parse((root / "meta").read_bytes()), parse((root / "run.json").read_bytes()),
           revision, env["ARTIFACT"], env["TRANSPORT"])
    unpack(root / "bundle.zip", env["TRANSPORT"], root / "retained")
    stage(root, revision, parse(env["QUALIFICATION"].encode()), parse(env["REVIEW"].encode()),
          env["REVIEW_SHA"], parse(env["PINS"].encode()), env["PINS_SHA"])
