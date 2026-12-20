"""Admission is a pure gate. Refusal never touches the launch callback."""
import unittest
from pathlib import Path
from tempfile import TemporaryDirectory
from unittest.mock import Mock

from spikes.sf09b.host import Descriptor, Refusal
from spikes.sf09d.admission import dispatch, guarantees, pin


class AdmissionTests(unittest.TestCase):
    def test_denials(self):
        with TemporaryDirectory() as tmp:
            image = Path(tmp) / "peer"
            image.write_bytes(b"reviewed")
            descriptor = pin(image)
            start = Mock()
            for missing in guarantees:
                with self.subTest(missing=missing), self.assertRaisesRegex(Refusal, missing):
                    dispatch(descriptor, image, guarantees - {missing}, start)
            with self.assertRaisesRegex(Refusal, "incompatible"):
                dispatch(Descriptor(descriptor.digests, protocol="steadkit/9"), image, guarantees, start)
            image.write_bytes(b"replaced")
            with self.assertRaisesRegex(Refusal, "denied"):
                dispatch(descriptor, image, guarantees, start)
            start.assert_not_called()

    def test_bytes_are_bound(self):
        with TemporaryDirectory() as tmp:
            image = Path(tmp) / "peer"
            image.write_bytes(b"reviewed")
            def consume(snapshot):
                image.write_bytes(b"replaced")
                return snapshot
            self.assertEqual(dispatch(pin(image), image, guarantees, consume), b"reviewed")
