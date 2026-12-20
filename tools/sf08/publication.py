"""SF-08D fault simulator. No GitHub adapter, credential or release authority."""
from dataclasses import dataclass, field
import json
from pathlib import Path
from tempfile import TemporaryDirectory
from threading import Lock

from . import rehearsal as c
from . import retention, verify


class Interrupted(Exception):
    """Injected loss of the worker before or after a remote effect."""


class Halt(Exception):
    """Conflicting or insufficient evidence. No further writes."""


def require(ok, reason):
    if not ok:
        raise Halt(reason)


def inventory(files):
    return tuple(sorted((name, len(data), c.sha(data)) for name, data in files.items()))


@dataclass
class FakeRelease:
    release_id: str = ""
    asset_ids: dict = field(default_factory=dict)
    owner: str = ""
    target: str = ""
    notes: bytes = b""
    assets: dict = field(default_factory=dict)
    tag: str = ""
    visible: bool = False
    readable: bool = True
    writes: list = field(default_factory=list)
    reads: list = field(default_factory=list)

    def download(self, url):
        self.reads.append(url)
        require(self.readable and self.visible, "unavailable")
        return self.assets[url.rsplit("/", 1)[1]]


def links(tag, approved):
    return tuple(f"https://releases.invalid/{tag}/{name}" for name, _, _ in approved)


def fetch(remote, tag, approved, folder):
    """Resolve only synthetic links and pin every file before any replay."""
    require(set(remote.assets) == {name for name, _, _ in approved}, "inventory")
    assets = folder / "assets"
    assets.mkdir()
    for url, (name, size, digest) in zip(links(tag, approved), approved, strict=True):
        require(Path(name).name == name and name not in ("", ".", ".."), "name")
        data = remote.download(url)
        require(len(data) == size and c.sha(data) == digest, "digest")
        with (assets / name).open("xb") as out:
            out.write(data)


def replay(folder, pins, fail):
    """Marker-only fault model. The hosted roundtrip runs the actual B cases."""
    verify.read(folder, pins)
    for case in verify.CASES:
        require(case != fail, case)
    return tuple(verify.CASES)


class Simulation:
    """One in-memory journal and one fake repository. No user-supplied authority."""

    def __init__(self):
        self.candidate = c.fixture()
        self.decision = c.review(self.candidate)
        self.policy = c.Policy()
        self.now, self.revoked = c.NOW, False
        self.recorder = c.Recorder(self.policy, self.decision)
        self.bound = self.decision.inventory
        self.main = self.bound.revision
        self.payload = dict(c.inspect(self.candidate)[1])
        self.steps = ("draft", *self.payload, "tag", "publish")
        self.urls = links(self.bound.tag, self.bound.assets)
        # Fixed service-issued identities make replacement observable in fault tests.
        self.release_id = "fake-release-1"
        self.asset_ids = {key: f"fake-asset-{i}" for i, key in enumerate(self.payload)}
        self.remote = FakeRelease()
        self.lock = Lock()
        self.intent = self.receipt = None
        self.completed = []
        self.observations, self.lessons = [], []

    def authorized(self):
        d = self.decision
        require(not self.revoked and self.now < d.expires and self.main == self.bound.revision
                and self.policy.revision == d.policy and d.approver in self.policy.maintainers
                and d.inventory == self.bound and c.inspect(self.candidate)[0] == self.bound
                and inventory(self.payload) == self.bound.assets, "authority")

    def matches(self, steps):
        """Read the complete expected prefix, independent of remote write history."""
        r = self.remote
        require(r.readable, "unknown remote state")
        draft = "draft" in steps
        return (r.release_id == (self.release_id if draft else "")
                and r.asset_ids == {k: self.asset_ids[k] for k in steps if k in self.payload}
                and r.owner == (self.decision.identity if draft else "")
                and r.target == (self.bound.revision if draft else "")
                and r.notes == (self.candidate.notes if draft else b"")
                and r.assets == {k: self.payload[k] for k in steps if k in self.payload}
                and r.tag == (self.bound.revision if "tag" in steps else "")
                and r.visible is ("publish" in steps))

    def apply(self, step):
        r = self.remote
        if step == "draft":
            r.release_id = self.release_id
            r.owner = self.decision.identity
            r.target = self.bound.revision
            r.notes = self.candidate.notes
        elif step == "tag":
            r.tag = self.bound.revision
        elif step == "publish":
            r.visible = True
        else:
            require(step not in r.assets, "duplicate")
            r.assets[step] = self.payload[step]
            r.asset_ids[step] = self.asset_ids[step]
        r.writes.append(step)

    def resume(self, interrupt=None):
        with self.lock:
            if self.receipt:
                return self.receipt
            if not self.recorder.records:
                self.authorized()
                require(self.matches([]), "occupied")
                require(self.recorder.attempt(c.Request(), self.candidate) == "recorded", "decision")
            for step in self.steps[len(self.completed):]:
                expected = [*self.completed, step]
                # Only a journaled intent can explain an extra remote effect.
                if not (self.intent == step and self.matches(expected)):
                    require(self.matches(self.completed), "conflict")
                    self.intent = step
                    if interrupt == ("before", step):
                        raise Interrupted
                    self.authorized()
                    self.apply(step)
                    if interrupt == ("after", step):
                        raise Interrupted
                    require(self.matches(expected), "readback")
                self.completed.append(step)
                self.intent = None
            self.receipt = (self.bound.repository, self.bound.tag, self.bound.revision,
                            self.bound.notes, self.bound.assets, self.release_id,
                            tuple(self.asset_ids.items()))
            return self.receipt

    def correction(self, tag):
        require(any(x["status"] == "warning" for x in self.observations), "no incident")
        return "version unavailable" if tag == self.bound.tag else "new review required"

    def observe(self, *, fail=None, retrospective=False):
        require(self.receipt is not None, "unpublished")
        report = dict(release=self.receipt, urls=self.urls, synthetic=True)
        start = len(self.remote.reads)
        try:
            r = self.remote
            require(r.release_id == self.release_id and r.asset_ids == self.asset_ids
                    and r.visible and r.tag == r.target == self.bound.revision
                    and r.owner == self.decision.identity and c.sha(r.notes) == self.bound.notes,
                    "release identity")
            with TemporaryDirectory() as tmp:
                folder = Path(tmp)
                fetch(r, self.bound.tag, self.bound.assets, folder)
                for name, data in self.candidate.files:
                    if name in ("recipe.json", c.BUILD, c.QUALIFICATION):
                        (folder / name).write_bytes(data)
                pins = c.parse(self.candidate.freeze)["assets"]
                cases = replay(folder, pins, fail)
            report.update(status="verified", cases=cases, downloads=self.bound.assets,
                          recommended=not any(x["status"] == "warning" for x in self.observations))
        except (Halt, OSError, RuntimeError, KeyError) as error:
            report.update(status="warning", recommended=False, newVersionRequired=True,
                          failed=str(error) if isinstance(error, Halt) else "readback",
                          warning="Do not install. Corrected bytes require a new version.")
        report["observed"] = inventory(r.assets) if r.readable else None
        report["attempted"] = tuple(r.reads[start:])
        self.observations.append(report)
        if retrospective:
            self.lessons.append(("review observation", report["status"]))
        return report


def roundtrip(root, revision):
    """Re-download the CI rehearsal in memory and repeat B on a fresh copy."""
    digest = retention.validate(root, revision)
    raw = (root / "observation.json").read_bytes()
    require(c.sha(raw) == digest, "report drift")
    baseline = verify.parse(raw)
    pins = baseline["assets"]
    files = verify.read(root / "candidate", pins)
    assets = {k[7:]: v for k, v in files.items() if k.startswith("assets/")}
    approved = inventory(assets)
    require(len(approved) == 5, "managed count")
    remote = FakeRelease(visible=True, assets=assets)
    with TemporaryDirectory() as tmp:
        folder = Path(tmp)
        fetch(remote, "synthetic", approved, folder)
        for key, data in files.items():
            if not key.startswith("assets/"):
                require(key in ("recipe.json", "build.json", "qualification.json"), "sidecar")
                (folder / key).write_bytes(data)
        observed = verify.run(revision, folder, pins, True)
        verify.test_evidence(observed["tests"])
        # Package test timings may differ. All other report fields must agree.
        require(dict(observed, tests=baseline["tests"]) == baseline, "B replay changed")
    return dict(synthetic=True, publication=False, downloads=len(remote.reads),
                replayed=observed["cases"])


def simulate():
    s = Simulation()
    s.resume()
    report = s.observe()
    require(report["status"] == "verified", "simulation")
    return dict(synthetic=True, publication=False, simulatedEffects=len(s.completed),
                downloads=len(report["downloads"]), markerReplay=report["status"])


if __name__ == "__main__":
    print(json.dumps(simulate(), sort_keys=True))
