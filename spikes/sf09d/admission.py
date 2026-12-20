"""Test-only dispatch gate for a fixed, trusted image."""
from hashlib import sha256
from pathlib import Path

from spikes.sf09b.host import Descriptor, Refusal, admit

guarantees = frozenset({"backend", "network", "filesystem", "credentials", "process"})


def snapshot(image: Path):
    if image.is_symlink() or not image.is_file():
        raise Refusal("denied")
    return image.read_bytes()


def pin(image):
    return Descriptor((sha256(snapshot(image)).hexdigest(),))


def dispatch(descriptor, image, available, start):
    missing = guarantees - available
    if missing:
        raise Refusal("backend-unavailable " + ",".join(sorted(missing)))
    content = snapshot(image)
    admit(descriptor, (sha256(content).hexdigest(),))
    return start(content)
