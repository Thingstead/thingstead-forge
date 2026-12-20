"""Adversarial controls for the offline host oracle."""
import copy
import io
import unittest
from dataclasses import replace

from spikes.sf09b.host import Descriptor, Refusal, admit, decode, verify, GOLDEN, encode


class HostTest(unittest.TestCase):
    def test_preflight(self):
        pin = Descriptor(("a" * 64, "b" * 64))
        for change, reason in [
            ({"protocol": "steadkit/9"}, "incompatible"),
            ({"capabilities": ("release.inspect", "publish")}, "denied"),
            ({"digests": ("c" * 64, "b" * 64)}, "denied"),
            ({"digests": ("a" * 64, "c" * 64)}, "denied"),
            ({"digests": ()}, "denied"),
        ]:
            with self.subTest(change=change), self.assertRaisesRegex(Refusal, reason):
                admit(replace(pin, **change), pin.digests)
        with self.assertRaisesRegex(Refusal, "backend-unavailable"):
            admit(pin, pin.digests, external=True)

    def test_wire(self):
        line = encode(GOLDEN[1])
        for bad in [line[:-1], line[:-1] + b"\r\n", b"\xef\xbb\xbf" + line, b"\xff\n",
                    b"[]\n", b"NaN\n", b'{"id":"r1",' + line[1:],
                    b" " * 65537 + line, b"[" * 2000 + b"]" * 2000 + b"\n"]:
            with self.subTest(size=len(bad)), self.assertRaises(Refusal):
                decode(io.BytesIO(bad))

    def test_false_oracle(self):
        altered = copy.deepcopy(GOLDEN)
        altered[5]["result"]["checksum"] = "match"
        wire = b"".join(encode(f) for f in altered if "method" not in f)
        with self.assertRaises(Refusal):
            verify(altered, wire)

    def test_terminal(self):
        wire = b"".join(encode(f) for f in GOLDEN if "method" not in f)
        verify(GOLDEN, wire)
        for bad in [wire + encode(GOLDEN[-1]), wire[:-1], b"", wire.replace(b"r4", b"r5")]:
            with self.assertRaises(Refusal):
                verify(GOLDEN, bad)
