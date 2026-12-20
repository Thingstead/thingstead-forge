"""Identity and archive controls for the standalone spike."""
from pathlib import Path
import tarfile
from tempfile import TemporaryDirectory
import unittest
import zipfile

from spikes.sf09a.run import digest
from spikes.sf09e.package import create, extract, identity, verify_stamp


class ArchiveTests(unittest.TestCase):
    def test_wrong_revision(self):
        with self.assertRaisesRegex(RuntimeError, "revision"):
            identity("0" * 40)

    def test_embedded_identity(self):
        revision = "a" * 40
        clean = f"build\tvcs.revision={revision}\nbuild\tvcs.modified=false"
        verify_stamp(clean, revision)
        for data in ("", clean.replace(revision, "b"*40), clean.replace("false", "true")):
            with self.assertRaises(RuntimeError):
                verify_stamp(data, revision)

    def test_two_recipes(self):
        for ext, suffix in [("", ".tar.gz"), (".exe", ".zip")]:
            with self.subTest(suffix=suffix), TemporaryDirectory() as folder:
                root = Path(folder)
                binary = root / ("thingstead-forge" + ext)
                binary.write_bytes(b"verified")
                a, b = [root / (name + suffix) for name in ("a", "b")]
                create(binary, a)
                binary.chmod(0o700)
                create(binary, b)
                self.assertEqual(a.read_bytes(), b.read_bytes())
                dest = root / "clean"
                dest.mkdir()
                for archive_hash, cli_hash in [("0"*64, digest(binary)), (digest(a), "0"*64)]:
                    with self.assertRaises(RuntimeError):
                        extract(a, dest, archive_hash, cli_hash)
                    self.assertFalse(list(dest.iterdir()))
                path = extract(a, dest, digest(a), digest(binary))
                self.assertEqual(path.read_bytes(), binary.read_bytes())
                with self.assertRaises(FileExistsError):
                    extract(a, dest, digest(a), digest(binary))

    def test_unexpected_members(self):
        with TemporaryDirectory() as folder:
            root = Path(folder)
            for name in ("../outside", "other", "thingstead-forge"):
                archive = root / "bad.tar.gz"
                with tarfile.open(archive, "w:gz") as out:
                    entry = tarfile.TarInfo(name)
                    entry.type = tarfile.SYMTYPE
                    entry.linkname = "../outside"
                    out.addfile(entry)
                with self.assertRaises(RuntimeError):
                    extract(archive, root, digest(archive), "0"*64)
            archive = root / "bad.zip"
            with zipfile.ZipFile(archive, "w") as out:
                out.writestr("thingstead-forge.exe", b"ok")
                out.writestr("../outside", b"bad")
            with self.assertRaises(RuntimeError):
                extract(archive, root, digest(archive), "0"*64)
