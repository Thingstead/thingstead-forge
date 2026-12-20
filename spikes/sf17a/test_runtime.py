"""SF-17A controls. Native enforcement needs the disposable macOS runner."""
import os
from pathlib import Path
from tempfile import TemporaryDirectory
import unittest
from unittest.mock import patch

from spikes.sf17a import run


class RuntimeTests(unittest.TestCase):
    def test_m01_native_host_and_image(self):
        host = dict(system="Darwin", machine="arm64", translated=0,
                    runner="github-hosted", image="macos26", version="1.2.3",
                    uid=501, euid=501, gid=20, egid=20)
        run.require(host, "macos26", "1.2.3")
        for key, value in (("image", "other"), ("version", "1.2.4"),
                           ("machine", "x86_64"), ("system", "Linux"),
                           ("translated", 1), ("translated", None),
                           ("runner", "self-hosted"), ("uid", 0), ("euid", 0),
                           ("egid", 0), ("euid", 502)):
            with self.subTest(key=key), self.assertRaises(RuntimeError):
                run.require(dict(host, **{key: value}), "macos26", "1.2.3")
        with self.assertRaises(RuntimeError):
            run.require(dict(host, version=""), "macos26", "")

    def test_m01_stale_or_dirty_source(self):
        with self.assertRaisesRegex(RuntimeError, "stale revision"):
            run.identity("0" * 40)
        for metadata in ("", "build\tvcs.revision=" + "a"*40 + "\nbuild\tvcs.modified=true"):
            with self.assertRaises(RuntimeError):
                run.verify_stamp(metadata, "a"*40)

    def test_m01_library_allowlist(self):
        run.libraries(["/usr/lib/libSystem.B.dylib"])
        for bad in ([], ["/tmp/custom"], ["/usr/lib/custom.dylib"], ["@rpath/custom"], ["/usr/lib/../../bin/custom"]):
            with self.assertRaises(RuntimeError):
                run.libraries(bad)

    def test_m01_reproducibility(self):
        result = dict(archive="a", executable="b", libraries=["system"])
        run.compare(result, result.copy())
        for key in result:
            with self.assertRaises(RuntimeError):
                run.compare(result, dict(result, **{key: "different"}))

    def test_m02_private_view(self):
        with TemporaryDirectory(prefix="test session ") as temp:
            root = Path(temp).resolve()
            with patch.dict(os.environ, {"SF17_PRIVATE": "parent", "SSH_AUTH_SOCK": "private"}):
                env = run.prepare(root)
            self.assertEqual(set(env), {"PATH", "HOME", "TMPDIR"})
            self.assertEqual(env["PATH"], "")
            self.assertNotEqual(env["HOME"], env["TMPDIR"])
            for path in (Path(env["HOME"]), Path(env["TMPDIR"])):
                self.assertTrue(path.is_relative_to(root))
                self.assertEqual(path.stat().st_mode & 0o777, 0o700)
                self.assertFalse(list(path.iterdir()))
            self.assertIn(" ", str(root / "workspace"))
            with self.assertRaises(FileExistsError):
                run.prepare(root)

    def test_m03_empty_path_is_insufficient(self):
        with TemporaryDirectory() as temp:
            root = Path(temp)
            run.prepare(root)
            paths = run.tool_controls(root)
            self.assertTrue({"go", "python3", "node", "mise", "thingstead-forge", "plugin"}
                            <= {path.name for path in paths})
            self.assertTrue(all(path.is_absolute() for path in paths))
            self.assertTrue(all(os.access(path, os.X_OK) for path in paths))

    def test_m03_m04_host_audit(self):
        called = []
        def audit(pid, op, *args):
            called.append((pid, op))
            if args[0] and args[1].value == b"/inputs/fixture" and op == b"file-read-data":
                return 0
            return 1

        run.audit(audit, 501, Path("/inputs"), [Path("/tool"), Path("/private")])
        self.assertIn((501, b"network-outbound"), called)
        self.assertEqual(called.count((501, b"file-read-data")), 3)
        for value in (0, -1):
            with self.assertRaises(RuntimeError):
                run.audit(lambda *args: value, 501, Path("/inputs"), [Path("/tool")])

    def test_m04_inheritable_private_descriptor_control(self):
        with TemporaryDirectory() as temp:
            path = Path(temp) / "private"
            with run.private(path) as fd:
                self.assertTrue(os.get_inheritable(fd))
                self.assertEqual(os.read(fd, 128), path.read_bytes())
                self.assertEqual(path.read_text(), os.environ["SF17_PRIVATE"])
            with self.assertRaises(OSError):
                os.fstat(fd)

    def test_startup_diagnostics_are_sanitized(self):
        for raw, category in [(b"dyld: /private/sentinel", "loader"),
                              (b"/private/sentinel", "launcher or control"),
                              (b"", "no diagnostic")]:
            message = str(run.startup_error(-6, raw))
            self.assertIn(category, message)
            self.assertNotIn("sentinel", message)

    def test_no_admission_on_missing_host(self):
        with patch.dict(os.environ, {}, clear=True), patch.object(run, "build") as build:
            with self.assertRaises(RuntimeError):
                run.run("0"*40, "", "")
            build.assert_not_called()
