"""SF-08A. Every review, pin and executable in these unit tests is synthetic."""
from copy import deepcopy
from functools import partial
import io
from pathlib import Path
import subprocess
import tarfile
from tempfile import TemporaryDirectory
import unittest
from unittest.mock import patch

from jsonschema import ValidationError

from spikes.sf09e.matrix import GATES
from spikes.sf09e.package import verify_stamp
from tools.sf08 import candidate as c
from tools.sf08 import packaging as p

SHA = "a" * 40
TAG = "v0.1.0-alpha.1"
LINUX, MAC = c.TARGETS
FILES = {"cli": (0o755, b"demo"), "NOTICE": (0o644, b"notice")}


def record(target=LINUX):
    return dict(target=target, cleanup="ok", revision=SHA, mode="standalone", event="push", status="qualified",
                evidence="native", reviewed=True, observer=True, control=True,
                gates=dict.fromkeys(GATES, "pass"), prerequisites="recorded OS and libraries",
                cliSHA256="1" * 64, archiveSHA256="2" * 64)


def review(*rows):
    return dict(main=SHA, tag=TAG, usedTags=[], frozen=False, targets={
        row["target"]: dict(qualification=c.sha(c.encode(row)), build="b" * 64,
                            cli=row["cliSHA256"], archive=row["archiveSHA256"])
        for row in rows})


class Selection(unittest.TestCase):
    def test_R01_clean_stamp(self):
        self.assertEqual(c.version(TAG), TAG[1:])
        verify_stamp(f"build\tvcs.revision={SHA}\nbuild\tvcs.modified=false", SHA)

    def test_R02_bad_tags(self):
        for tag in ("v00.1.0-alpha.1", "v0.1.0-alpha.0", "v0.1.0", TAG + "+build", TAG[1:], TAG + "\n"):
            with self.subTest(tag=tag), self.assertRaises(RuntimeError):
                c.version(tag)
        with self.assertRaises(RuntimeError):
            c.select(SHA, TAG, dict(review(record()), usedTags=[TAG]), [record()])

    def test_R03_revision(self):
        for output in [["b" * 40], [SHA, " M go.sum"]]:
            with patch("spikes.sf09e.package.command", side_effect=output), self.assertRaises(RuntimeError):
                c.identity(SHA)
        with self.assertRaises(RuntimeError):
            verify_stamp("build\tvcs.modified=false", SHA)

    def test_R04_stale_swapped(self):
        for changes in [dict(revision="b"*40), dict(cliSHA256="2"*64, archiveSHA256="1"*64)]:
            row = dict(record(), **changes)
            pins = review(record())
            pins["targets"][LINUX]["qualification"] = c.sha(c.encode(row))
            with self.assertRaises(RuntimeError):
                c.select(SHA, TAG, pins, [row])

    def test_R05_unsupported(self):
        for row in [record("windows/amd64"), dict(record(MAC), evidence="simulation")]:
            with self.assertRaises(RuntimeError):
                c.select(SHA, TAG, review(row), [row])

    def test_R06_empty_duplicate(self):
        for rows in [[], [record(), dict(record(), cliSHA256="3"*64)]]:
            with self.assertRaises(RuntimeError):
                c.select(SHA, TAG, review(*rows), rows)

    def test_R07_order(self):
        for rows in [[record()], [record(MAC), record()]]:
            self.assertEqual(c.select(SHA, TAG, review(*rows), rows), c.TARGETS[:len(rows)])

    def test_R08_frozen(self):
        rows = [record(), record(MAC)]
        with self.assertRaises(RuntimeError):
            c.select(SHA, TAG, dict(review(*rows), frozen=True), rows)


class Packaging(unittest.TestCase):
    def test_P01_both_generations(self):
        c.compare([{"cli": "x"}, {"cli": "x"}])
        with self.assertRaises(RuntimeError):
            c.compare([{"cli": "x"}, {"cli": "y"}])

    def test_P02_normalization(self):
        first = p.pack("root", FILES)
        self.assertEqual(first, p.pack("root", dict(reversed(FILES.items()))))
        with tarfile.open(fileobj=io.BytesIO(first)) as src:
            self.assertEqual([m.name for m in src], ["root/NOTICE", "root/cli"])
            for member in src:
                self.assertEqual((member.uid, member.gid, member.mtime), (0, 0, 0))

    def test_P03_native(self):
        files = p.native(b"cli", b"license", b"notices", TAG[1:], LINUX, "test image")
        self.assertEqual(set(files), {c.PRODUCT, "README.md", "THIRD_PARTY_NOTICES.md", "LICENSE"})
        data = p.pack(c.PRODUCT, files)
        p.inspect_archive(data, c.sha(data), c.PRODUCT, files)

    def test_P04_members(self):
        for name, kind in [("../bad", b"0"), ("/bad", b"0"), ("root/NOTICE", b"2"),
                           ("root/NOTICE", b"0"), ("root/extra", b"0")]:
            data = io.BytesIO()
            with tarfile.open(mode="w:gz", fileobj=data) as out:
                for key in ["root/NOTICE", name]:
                    member = tarfile.TarInfo(key)
                    member.type = kind if len(out.members) else b"0"
                    out.addfile(member)
            raw = data.getvalue()
            with self.subTest(name=name), self.assertRaises(RuntimeError):
                p.inspect_archive(raw, c.sha(raw), "root", {"NOTICE": (0o644, b"")})

    def test_P05_substitutions(self):
        data = p.pack("root", FILES)
        with self.assertRaises(RuntimeError):
            p.inspect_archive(b"x" + data[1:], c.sha(data), "root", FILES)
        with self.assertRaises(RuntimeError):
            p.inspect_archive(data, c.sha(data), "root", dict(FILES, cli=(0o755, b"swap")))

    def test_P06_examples(self):
        for name in ("linux", "linux-macos"):
            doc = c.parse((c.SPEC / f"examples/{name}.json").read_bytes())
            c.validate(doc)
            with self.assertRaises(RuntimeError):
                c.validate(dict(doc, version="0.1.0-alpha.2"))

    def test_P07_malformed(self):
        doc = c.parse((c.SPEC / "examples/linux.json").read_bytes())
        items = doc["artifacts"]
        for change in [dict(approved=True), dict(recipeSha256="broken"),
                       dict(artifacts=[items[0], *items]), dict(artifacts=items[:-1])]:
            with self.assertRaises(ValidationError):
                c.validate(dict(doc, **change))
        with self.assertRaises(ValueError):
            c.parse(b'{"a":1,"a":2}')

    def test_P08_sums(self):
        assets = {"b": b"one", "a": b"two"}
        sums = c.checksums(assets)
        self.assertEqual(sums, c.checksums(dict(reversed(assets.items()))))
        for wrong in (sums.splitlines(True)[0], sums + b"extra\n", sums + sums):
            with self.assertRaises(RuntimeError):
                c.check_sums(assets, wrong)


class Source(unittest.TestCase):
    def test_S01_committed_only(self):
        tree = p.export(c.ROOT)
        self.assertIn("go.mod", tree)
        self.assertFalse(any(key.startswith((".git/", "vendor/", ".env")) for key in tree))

    def test_S02_vendor_only(self):
        with TemporaryDirectory() as work:
            tree = p.export(c.ROOT)
            vendor = p.vendor(c.ROOT, Path(work) / "vendor", tree)
            self.assertTrue(all(name.startswith("vendor/") for name in vendor))
            self.assertTrue(p.notices(tree, vendor))

    def test_S03_pin_drift(self):
        for name in ("go.mod", "go.sum"):
            tree = p.export(c.ROOT)
            tree[name] = (0o644, b"changed")
            with TemporaryDirectory() as work, self.assertRaises(RuntimeError):
                p.vendor(c.ROOT, Path(work) / "vendor", tree)

    def test_changed_module_checksum(self):
        tree = p.export(c.ROOT)
        with TemporaryDirectory() as work:
            source = Path(work)
            for key, (_, data) in tree.items():
                if key.startswith(("cmd/", "internal/")) or key in ("go.mod", "go.sum"):
                    path = source / key
                    path.parent.mkdir(parents=True, exist_ok=True)
                    path.write_bytes(data)
            changed = tree["go.sum"][1].replace(b"h1:", b"h1:A", 1)
            (source / "go.sum").write_bytes(changed)
            tree["go.sum"] = (0o644, changed)
            capture = partial(subprocess.check_output, stderr=subprocess.PIPE)
            with patch("subprocess.check_output", capture), self.assertRaises(subprocess.CalledProcessError) as failure:
                p.vendor(source, source / "vendor", tree)
            self.assertIn(b"checksum mismatch", failure.exception.stderr)
            self.assertEqual((source / "go.sum").read_bytes(), changed)

    def test_S04_license_and_notice(self):
        with TemporaryDirectory() as work:
            tree = p.export(c.ROOT)
            vendor = p.vendor(c.ROOT, Path(work) / "vendor", tree)
            without = tree.copy()
            without[p.NOTICES] = (0o644, b"missing table")
            with self.assertRaisesRegex(RuntimeError, "notice inventory"):
                p.notices(without, vendor)
            for name in ("LICENSE", "NOTICE"):
                bad = vendor.copy()
                del bad["vendor/go.yaml.in/yaml/v4/" + name]
                with self.assertRaisesRegex(RuntimeError, "go.yaml.in/yaml/v4"):
                    p.notices(tree, bad)


class Handoff(unittest.TestCase):
    def test_review_required(self):
        for changes in [dict(cleanup="failed"), dict(observer=False), dict(reviewed=False),
                        dict(gates={"Q12": "pass"}), dict(prerequisites="")]:
            row = dict(record(), **changes)
            with self.assertRaises(RuntimeError):
                c.select(SHA, TAG, review(row), [row])

    def test_assemble_and_reject_stale_inputs(self):
        with TemporaryDirectory() as tmp:
            folder = Path(tmp) / "input"
            row = record()
            archives = {key: p.pack("test", FILES) for key in ("linux_amd64", "source", "source-offline")}
            result = dict(row, version=TAG[1:], vcsModified=False,
                          archives={key: c.sha(data) for key, data in archives.items()})
            build = dict(recipe=dict(p.recipe(), target=LINUX, cgo="0", compiler="disabled"),
                         generations=[result, deepcopy(result)])
            c.write(folder, SHA, TAG[1:], [(row, build, archives)], rehearsal=True)
            pins = review(row)
            pins["targets"][LINUX]["build"] = c.sha(c.encode(build))
            raw = c.encode(pins)

            def assemble():
                return c.assemble(SHA, TAG, raw, c.sha(raw), [folder])

            out = Path(tmp) / "provisional"
            c.write(out, SHA, TAG[1:], assemble())
            assets = {path.name: path.read_bytes() for path in (out / "assets").iterdir()}
            self.assertEqual(assets.pop("SHA256SUMS"), c.checksums(assets))
            doc = c.parse(assets[c.MANIFEST])
            self.assertEqual(doc["artifacts"][0]["qualificationSha256"], c.sha(c.encode(row)))
            self.assertEqual(doc["recipeSha256"], c.sha((out / "recipe.json").read_bytes()))
            with self.assertRaises(FileExistsError):
                c.write(out, SHA, TAG[1:], assemble())
            with self.assertRaises(RuntimeError):
                c.assemble(SHA, TAG, raw, "0" * 64, [folder])
            path = folder / "assets" / doc["artifacts"][0]["filename"]
            path.write_bytes(b"swapped")
            with self.assertRaisesRegex(RuntimeError, "archive mismatch"):
                assemble()
            (folder / "qualification.json").write_bytes(c.encode(dict(row, cleanup="failed")))
            with self.assertRaisesRegex(RuntimeError, "incomplete qualification"):
                assemble()
