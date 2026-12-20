"""Assemble private preview candidates. No network, credentials, tags or publication."""
import argparse
import json
from pathlib import Path
import re
from tempfile import TemporaryDirectory

from jsonschema import Draft202012Validator

from spikes.sf09a.run import ROOT, check, command
from spikes.sf09e.matrix import eligible
from spikes.sf09e.package import identity
from .packaging import GO, PRODUCT, generation, recipe, sha

SPEC = ROOT / "docs/bootstrap/sf-08"
TARGETS = ["linux/amd64", "darwin/arm64"]
MANIFEST = "release-manifest.json"
REPO = "Thingstead/thingstead-forge"


def encode(doc):
    return (json.dumps(doc, sort_keys=True, separators=(",", ":"), allow_nan=False) + "\n").encode()


def parse(raw):
    def unique(pairs):
        if len(pairs) != len(dict(pairs)):
            raise ValueError("duplicate key")
        return dict(pairs)

    def reject(value):
        raise ValueError(f"invalid number {value}")

    return json.loads(raw.decode("utf-8"), object_pairs_hook=unique, parse_constant=reject)


SCHEMA = parse((SPEC / "release-manifest.schema.json").read_bytes())


def version(tag):
    check(tag.startswith("v") and re.fullmatch(SCHEMA["properties"]["version"]["pattern"], tag[1:]),
          "expected vX.Y.Z-alpha.N")
    return tag[1:]


def filename(ver, suffix):
    return f"{PRODUCT}_{ver}_{suffix}.tar.gz"


def validate(doc):
    Draft202012Validator(SCHEMA).validate(doc)
    for item in doc["artifacts"]:
        suffix = item["kind"]
        if suffix == "binary":
            suffix = item["os"] + "_" + item["architecture"]
        check(item["filename"] == filename(doc["version"], suffix), "filename mismatch")


def checksums(assets):
    return b"".join(f"{sha(data)}  {name}\n".encode() for name, data in sorted(assets.items()))


def check_sums(assets, sums):
    check(sums == checksums(assets), "invalid SHA256SUMS")


def compare(results):
    check(len(results) == 2 and results[0] == results[1], "generation mismatch")
    return results[0]


def select(revision, tag, pins, rows):
    """Reject partial input. A pending optional target must be omitted before selection."""
    version(tag)
    check(pins["main"] == revision and pins["tag"] == tag and pins["frozen"] is False
          and isinstance(pins["usedTags"], list) and tag not in pins["usedTags"], "stale or frozen")
    targets = [target for target in TARGETS if target in pins["targets"]]
    check(targets and len(targets) == len(rows) == len(pins["targets"]), "missing or ambiguous target")
    pairs = {}
    for row in rows:
        target = row["target"]
        check(target in targets and target not in pairs, "unsupported or repeated target")
        pin = pins["targets"][target]
        check(sha(encode(row)) == pin["qualification"] and row["cleanup"] == "ok"
              and isinstance(row["prerequisites"], str) and row["prerequisites"].strip(),
              "incomplete qualification")
        pairs[target] = pin["cli"], pin["archive"]
    check(set(eligible(rows, revision, pairs)) == set(targets), "unqualified target")
    return targets


def inventory(revision, ver, stages):
    assets, items, recipes = {}, [], []
    for row, build, archives in stages:
        recipes.append(build["recipe"])
        suffix = row["target"].replace("/", "_")
        os_name, arch = row["target"].split("/")
        items.append(dict(kind="binary", os=os_name, architecture=arch,
                          filename=filename(ver, suffix), executableSha256=row["cliSHA256"],
                          qualificationSha256=sha(encode(row))))
        for key in (suffix, "source", "source-offline"):
            name = filename(ver, key)
            check(assets.setdefault(name, archives[key]) == archives[key], f"conflicting {key} archives")
    for key in ("source", "source-offline"):
        items.append(dict(kind=key, filename=filename(ver, key)))
    for item in items:
        data = assets[item["filename"]]
        item.update(bytes=len(data), sha256=sha(data))
    doc = dict(schemaVersion="v1alpha1", product=PRODUCT, version=ver, channel="alpha",
               source=dict(repository=REPO, revision=revision), toolchain=dict(go=GO),
               recipeSha256=sha(encode(recipes)), artifacts=items)
    validate(doc)
    assets[MANIFEST] = encode(doc)
    return assets, encode(recipes)


def write(dest, revision, ver, stages, *, rehearsal=False):
    assets, recipes = inventory(revision, ver, stages)
    sums = checksums(assets)
    check_sums(assets, sums)
    dest.mkdir(mode=0o700)
    (dest / "assets").mkdir()
    for name, data in {**assets, "SHA256SUMS": sums}.items():
        (dest / "assets" / name).write_bytes(data)
    (dest / "recipe.json").write_bytes(recipes)
    for row, build, _ in stages:
        prefix = "" if rehearsal else row["target"].replace("/", "_") + "-"
        (dest / (prefix + "build.json")).write_bytes(encode(build))
        (dest / (prefix + "qualification.json")).write_bytes(encode(row))


def rehearse(revision, ver):
    tools = recipe()
    with TemporaryDirectory() as first, TemporaryDirectory() as second:
        one, archives = generation(Path(first).resolve(), revision, ver, tools)
        two, _ = generation(Path(second).resolve(), revision, ver, tools)
        compare([one, two])
    row = dict(one, evidence="simulation", reviewed=False, status="pending")
    return [(row, dict(recipe=tools, generations=[one, two]), archives)]


def read_record(path):
    raw = path.read_bytes()
    doc = parse(raw)
    check(encode(doc) == raw, "noncanonical record")
    return doc


def assemble(revision, tag, pin_bytes, pin_sha, folders):
    check(sha(pin_bytes) == pin_sha, "review pin digest")
    pins = parse(pin_bytes)
    rows = [read_record(folder / "qualification.json") for folder in folders]
    targets = select(revision, tag, pins, rows)
    inputs = {row["target"]: (row, folder) for row, folder in zip(rows, folders)}
    stages = []
    for target in targets:
        row, folder = inputs[target]
        build = read_record(folder / "build.json")
        check(sha(encode(build)) == pins["targets"][target]["build"], "unreviewed build")
        tools = build["recipe"]
        check(all(isinstance(tools.get(key), str) and tools[key].strip() for key in (
            "image", "imageVersion", "os", "git", "python", "zlib", "archive", "build",
            "compiler", "dependencies")) and tools["transform"] == "unsigned"
            and tools["cgo"] == ("0" if target == TARGETS[0] else "1"), "incomplete recipe")
        actual = compare(build["generations"])
        check(all(actual[key] == row[key] for key in (
            "revision", "target", "cliSHA256", "archiveSHA256", "prerequisites"))
            and actual["version"] == version(tag) and actual["vcsModified"] is False
            and build["recipe"]["target"] == target and build["recipe"]["go"] == GO, "build identity")
        archives = {}
        for suffix in (target.replace("/", "_"), "source", "source-offline"):
            path = folder / "assets" / filename(version(tag), suffix)
            check(path.is_file() and not path.is_symlink(), "missing regular archive")
            data = path.read_bytes()
            check(sha(data) == actual["archives"][suffix], "archive mismatch")
            archives[suffix] = data
        stages.append((row, build, archives))
    return stages


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("action", choices=("rehearse", "assemble"))
    parser.add_argument("revision")
    parser.add_argument("tag")
    parser.add_argument("dest", type=Path)
    parser.add_argument("--pins", type=Path)
    parser.add_argument("--sha256")
    parser.add_argument("--input", type=Path, action="append")
    args = parser.parse_args()
    ver = version(args.tag)
    identity(args.revision)
    check(not command("git", "tag", "--list", args.tag), "tag already exists")
    check(not args.dest.resolve().is_relative_to(ROOT), "output must be outside the checkout")
    rehearsal = args.action == "rehearse"
    if rehearsal:
        check(not (args.input or args.pins or args.sha256), "rehearsal cannot use reviewed inputs")
        stages = rehearse(args.revision, ver)
    else:
        check(args.input and args.pins and args.sha256, "reviewed inputs required")
        check(command("git", "rev-parse", "refs/remotes/origin/main") == args.revision, "main mismatch")
        stages = assemble(args.revision, args.tag, args.pins.read_bytes(), args.sha256, args.input)
    identity(args.revision)
    write(args.dest, args.revision, ver, stages, rehearsal=rehearsal)
    print("Synthetic rehearsal only, unqualified" if rehearsal else "Provisional only, requires SF-08B")
    for _, build, _ in stages:
        print(encode(build).decode().strip())


if __name__ == "__main__":
    main()
