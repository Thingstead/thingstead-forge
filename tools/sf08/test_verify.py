"""Synthetic offline acceptance controls. No production credentials or targets."""
import io
from pathlib import Path
from tempfile import TemporaryDirectory
import tarfile
import unittest

from spikes.sf09a.run import ROOT
from tools.sf08 import packaging, verify as v


class Integrity(unittest.TestCase):
    def test_offline_evidence_includes_approval(self):
        prefix = "ok\tgithub.com/Thingstead/thingstead-forge/internal/"
        others = [f"{prefix}{name}\t0.100s" for name in v.PACKAGES if name != "approval"]
        approval = f"{prefix}approval\t0.100s"
        with self.assertRaisesRegex(RuntimeError, "missing or repeated"):
            v.test_evidence(others)
        v.test_evidence([*others, approval])
        with self.assertRaisesRegex(RuntimeError, "missing or repeated"):
            v.test_evidence([*others, approval, approval])

    def test_s05_verify_before_unpack(self):
        payload = packaging.pack("root", {"file": (0o644, b"hello")})
        self.assertEqual(v.members(payload, v.sha(payload), "root"), {"file": (0o644, b"hello")})
        with self.assertRaisesRegex(RuntimeError, "digest"):
            v.members(b"corrupt", v.sha(payload), "root")

    def test_s05_unsafe_inventory(self):
        for name, kind in [("alt/x", b"0"), ("root/../x", b"0"), ("root//x", b"0"),
                           ("root/X", b"0"), ("root/x", b"0"), ("root/y", b"2"),
                           ("root/y", b"1"), ("root/y", b"3"), ("/root/x", b"0")]:
            with self.subTest(name=name, kind=kind):
                data = io.BytesIO()
                with tarfile.open(fileobj=data, mode="w:gz") as out:
                    out.addfile(tarfile.TarInfo("root/x"))
                    extra = tarfile.TarInfo(name)
                    extra.type = kind
                    out.addfile(extra)
                with self.assertRaises(RuntimeError):
                    v.members(data.getvalue(), v.sha(data.getvalue()), "root")

    def test_s06_s07_empty_caches_and_controls(self):
        flags = v.source_flags()
        for flag in ("--network=none", "--cap-drop=ALL", "--read-only", "--user=65532:65532"):
            self.assertIn(flag, flags)
        self.assertTrue(any(f.startswith("/tmp:") for f in flags))
        self.assertNotIn("--privileged", flags)
        v.missing_package(1, b"-mod=vendor: cannot find module providing package " + v.PACKAGE)
        for code, message in [(0, v.PACKAGE), (1, b"other"), (137, v.PACKAGE)]:
            with self.assertRaises(RuntimeError):
                v.missing_package(code, message)

    def test_v01_wrong_header(self):
        header = b"\x7fELF\x02\x01\x01" + bytes(9) + b"\x02\x00\x3e\x00" + bytes(44)
        v.header(header)
        for data in (b"", header[:20], header[:18] + b"\xb7\x00" + header[20:]):
            with self.assertRaises(RuntimeError):
                v.header(data)

    def test_v01_v08_exact_file_pins(self):
        with TemporaryDirectory() as tmp:
            root = Path(tmp)
            file = root / "sample"
            file.write_bytes(b"original")
            pins = v.snapshot(root)
            self.assertEqual(v.read(root, pins), {"sample": b"original"})
            file.write_bytes(b"transformed")
            with self.assertRaises(RuntimeError):
                v.read(root, pins)
            file.unlink()
            file.symlink_to("not-present")
            with self.assertRaises(RuntimeError):
                v.snapshot(root)

    def test_v07_s08_control_mismatch(self):
        for output in (b"", b"ok\n", b"SIGSYS"):
            with self.assertRaises(RuntimeError):
                v.controls(lambda args: output)
        self.assertEqual(v.controls(lambda args: b"SIGSYS\n"), ["socket", "connect"])


class FinalBytes(unittest.TestCase):
    """Exercise the whole independent reader with known synthetic Linux bytes."""

    @classmethod
    def setUpClass(cls):
        from tools.sf08 import candidate

        with TemporaryDirectory() as temp:
            root = Path(temp)
            cls.revision = v.command("git", "rev-parse", "HEAD")
            source = packaging.export(ROOT)
            extra = packaging.vendor(ROOT, root / "vendor", source)
            cli = b"\x7fELF\x02\x01\x01" + bytes(9) + b"\x02\x00\x3e\x00" + bytes(44)
            notices = packaging.notices(source, extra)
            version = "0.1.0-alpha.1"
            native = packaging.native(cli, source["LICENSE"][1], notices, version, v.TARGET, "static")
            archives = dict(linux_amd64=packaging.pack(v.PRODUCT, native),
                            source=packaging.pack(v.PRODUCT + "-source", source))
            archives["source-offline"] = packaging.pack(v.PRODUCT + "-offline-source", source | extra)
            generation = dict(revision=cls.revision, version=version, target=v.TARGET, vcsModified=False,
                              archiveSHA256="a"*64, cliSHA256=v.sha(cli), prerequisites="static",
                              archives={k: v.sha(data) for k, data in archives.items()})
            row = dict(generation, evidence="simulation", reviewed=False, status="pending")
            recipe = dict(target=v.TARGET, go="1.26.12", cgo="0", transform="unsigned")
            build = dict(recipe=recipe, generations=[generation, generation])
            candidate.write(root / "demo", cls.revision, version, [(row, build, archives)], rehearsal=True)
            cls.files = v.read(root / "demo", None)

    def test_s05_v01_complete_and_corrupt(self):
        binary, offline = v.inspect(self.files, self.revision, True)
        self.assertTrue(binary.startswith(b"\x7fELF"))
        self.assertIn("vendor/modules.txt", offline)
        for key in self.files:
            with self.subTest(key=key), self.assertRaises((RuntimeError, ValueError)):
                v.inspect(dict(self.files, **{key: b"corrupt"}), self.revision, True)
        with self.assertRaises(RuntimeError):
            v.inspect(self.files, "b"*40, True)
        with self.assertRaises(RuntimeError):
            v.inspect(dict(self.files, extra=b"file"), self.revision, True)

    def test_v08_transformation_invalidates_evidence(self):
        from tools.sf08.candidate import encode
        files = self.files.copy()
        key = "assets/" + v.MANIFEST
        doc = v.parse(files[key])
        item = doc["artifacts"][0]
        name = "assets/" + item["filename"]
        files[name] += b"transformed"
        item.update(bytes=len(files[name]), sha256=v.sha(files[name]))
        files[key] = encode(doc)
        with self.assertRaisesRegex(RuntimeError, "final artifact mismatch"):
            v.inspect(files, self.revision, True)


class Freeze(unittest.TestCase):
    def test_detached_review_only(self):
        from tools.sf08.candidate import encode

        revision = "a"*40
        pins = {"assets/release-manifest.json": "b"*64}
        report = dict(revision=revision, target=v.TARGET, assets=pins, cleanup="ok",
                      rehearsal=False, frozen=False, publication=False, cases=v.CASES,
                      variants=["clean", "hooks", "rebuilt"], controls=v.CONTROLS,
                      tests=[f"ok  \tgithub.com/Thingstead/thingstead-forge/internal/{pkg}\t1.000s"
                             for pkg in v.PACKAGES], demo=v.DEMO, distribution="c"*64, contributor="d"*64)
        raw = encode(report)
        self.assertEqual(v.freeze(raw, v.sha(raw), revision, pins)["evidenceSha256"], v.sha(raw))
        with self.assertRaises(RuntimeError):
            v.freeze(raw, "0"*64, revision, pins)
        for change in [dict(revision="0"*40), dict(target="darwin/arm64"), dict(assets={}),
                       dict(cleanup="unknown"), dict(rehearsal=True), dict(cases=[]),
                       dict(tests=["ok"]), dict(tests=report["tests"][:-1]),
                       dict(tests=report["tests"] + ["FAIL"]),
                       dict(demo={"helpForms": 5}), dict(demo=dict(v.DEMO, mcp="incomplete"))]:
            altered = encode(dict(report, **change))
            with self.assertRaises(RuntimeError):
                v.freeze(altered, v.sha(altered), revision, pins)
