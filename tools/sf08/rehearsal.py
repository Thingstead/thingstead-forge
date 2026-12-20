"""Synthetic SF-08C exercise. No live inputs, publisher credentials or remote operations."""
from dataclasses import dataclass
from hashlib import sha256
import json
from pathlib import Path
from threading import Lock

from jsonschema import Draft202012Validator, ValidationError

SPEC = Path(__file__).resolve().parents[2] / "docs/bootstrap/sf-08"
SCHEMA = Draft202012Validator(json.loads((SPEC / "release-manifest.schema.json").read_bytes()))
REPO = "Thingstead/thingstead-forge"
MANIFEST = "assets/release-manifest.json"
QUALIFICATION = "linux_amd64-qualification.json"
BUILD = "linux_amd64-build.json"
NOW = 100  # Logical time for the deterministic local exercise.


def sha(data):
    return sha256(data).hexdigest()


def encode(value):
    return (json.dumps(value, sort_keys=True, separators=(",", ":"), allow_nan=False) + "\n").encode()


def encode_freeze(value):
    # SF-08B prints sorted JSON with default separators and one newline.
    return (json.dumps(value, sort_keys=True, allow_nan=False) + "\n").encode()


def parse(data, encoder=encode_freeze):
    value = json.loads(data)
    if encoder(value) != data:
        raise ValueError("noncanonical or duplicate input")
    return value


def sums(files):
    return b"".join(f"{sha(data)}  {name[7:]}\n".encode() for name, data in sorted(files.items())
                    if name.startswith("assets/") and name != "assets/SHA256SUMS")


@dataclass(frozen=True)
class Candidate:
    freeze: bytes
    evidence: bytes
    notes: bytes
    files: tuple[tuple[str, bytes], ...]


@dataclass(frozen=True)
class Inventory:
    repository: str
    revision: str
    tag: str
    targets: tuple[str, ...]
    recipe: str
    freeze: str
    evidence: str
    notes: str
    assets: tuple[tuple[str, int, str], ...]


@dataclass(frozen=True)
class Policy:
    revision: str = "synthetic-policy-1"
    maintainers: frozenset[str] = frozenset({"reviewer", "builder"})


@dataclass(frozen=True)
class Decision:
    inventory: Inventory
    policy: str = "synthetic-policy-1"
    identity: str = "synthetic-decision-1"
    approver: str = "reviewer"
    expires: int = NOW + 1


@dataclass(frozen=True)
class Request:
    # In production these facts would come from the protected execution context.
    event: str = "workflow_dispatch"
    repository: str = REPO
    fork: bool = False
    ref: str = "refs/heads/main"
    actor: str = "builder"
    decision: str = "synthetic-decision-1"
    policy: str = "protected"
    reference: str = "by-digest"
    rebuild: bool = False


def inspect(candidate):
    """Bind the exact SF-08B handoff, including confidential evidence pins."""
    files = dict(candidate.files)
    freeze = parse(candidate.freeze)
    manifest = parse(files[MANIFEST], encode)
    SCHEMA.validate(manifest)
    items = manifest["artifacts"]
    version = manifest["version"]
    source = manifest["source"]
    if (len(files) != len(candidate.files) or len(items) != 3 or not candidate.notes
            or source["repository"] != REPO or items[0]["os"] != "linux"
            or freeze["targets"] != ["linux/amd64"] or freeze["revision"] != source["revision"]
            or freeze["frozen"] is not True or freeze["publication"] is not False
            or set(freeze["excluded"]) != {"darwin/arm64", "windows/amd64"}
            or freeze["evidenceSha256"] != sha(candidate.evidence)
            or freeze["assets"] != {key: sha(data) for key, data in files.items()}
            or manifest["recipeSha256"] != sha(files["recipe.json"])
            or items[0]["qualificationSha256"] != sha(files[QUALIFICATION])):
        raise ValueError("unmatched handoff")
    expected = {MANIFEST, "assets/SHA256SUMS", "recipe.json", BUILD, QUALIFICATION}
    for item, suffix in zip(items, ("linux_amd64", "source", "source-offline")):
        name = f"thingstead-forge_{version}_{suffix}.tar.gz"
        key = "assets/" + name
        expected.add(key)
        if (item["filename"] != name or item["bytes"] != len(files[key])
                or item["sha256"] != sha(files[key])):
            raise ValueError("unmatched archive")
    if set(files) != expected or files["assets/SHA256SUMS"] != sums(files):
        raise ValueError("unmatched managed set")
    payload = tuple(sorted((name[7:], data) for name, data in files.items()
                           if name.startswith("assets/")))
    bound = Inventory(REPO, source["revision"], "v" + version, tuple(freeze["targets"]),
                      manifest["recipeSha256"], sha(candidate.freeze), sha(candidate.evidence),
                      sha(candidate.notes), tuple((name, len(data), sha(data)) for name, data in payload))
    return bound, payload


class Recorder:
    """One simulated protected store. Reservation, consumption and recording are atomic."""

    def __init__(self, policy, *decisions, reserved=()):
        self._lock = Lock()
        self._policy = policy
        self._decisions = {}
        for decision in decisions:
            if decision is None:
                continue
            if not decision.identity or decision.identity in self._decisions:
                raise ValueError("missing or ambiguous decision identity")
            self._decisions[decision.identity] = decision
        self._revoked = set()
        self._consumed = set()
        self._reserved = set(reserved)
        self.records = {}
        self.audit = []

    def revoke(self, identity):
        with self._lock:
            self._revoked.add(identity)

    def attempt(self, request, candidate):
        with self._lock:
            result = self._promote(request, candidate)
            self.audit.append(result)
            return result

    def _promote(self, request, candidate):
        if (request.event != "workflow_dispatch" or request.repository != REPO
                or request.fork is not False or request.ref != "refs/heads/main"
                or request.policy != "protected" or request.actor != "builder"):
            return "untrusted request"
        if (request.reference != "by-digest" or request.rebuild is not False
                or type(candidate.files) is not tuple
                or any(type(data) is not bytes for data in
                       (candidate.freeze, candidate.evidence, candidate.notes))
                or any(type(pair) is not tuple or len(pair) != 2 or type(pair[0]) is not str
                       or type(pair[1]) is not bytes for pair in candidate.files)):
            return "mutable input"
        decision = self._decisions.get(request.decision)
        if decision is None:
            return "missing decision"
        if decision.approver not in self._policy.maintainers or decision.approver == request.actor:
            return "invalid approver"
        if (decision.policy != self._policy.revision or decision.expires <= NOW
                or decision.identity in self._revoked):
            return "stale decision"
        if decision.identity in self._consumed:
            return "decision consumed"
        try:
            bound, payload = inspect(candidate)
        except (KeyError, TypeError, ValueError, ValidationError):
            return "changed candidate"
        if bound != decision.inventory:
            return "changed candidate"
        key = bound.repository, bound.tag
        if key in self._reserved:
            return "version unavailable"
        self._reserved.add(key)
        self._consumed.add(decision.identity)
        self.records[key] = bound.revision, payload, candidate.notes
        return "recorded"


def fixture():
    """Use inert marker bytes in place of executable archives and accepted evidence."""
    manifest = json.loads((SPEC / "examples/linux.json").read_bytes())
    files = {name: encode({"synthetic": name}) for name in ("recipe.json", BUILD, QUALIFICATION)}
    manifest["recipeSha256"] = sha(files["recipe.json"])
    manifest["artifacts"][0]["qualificationSha256"] = sha(files[QUALIFICATION])
    for item in manifest["artifacts"]:
        data = b"synthetic " + item["kind"].encode()
        item.update(bytes=len(data), sha256=sha(data))
        files["assets/" + item["filename"]] = data
    files[MANIFEST] = encode(manifest)
    files["assets/SHA256SUMS"] = sums(files)
    evidence = b"synthetic observation"
    freeze = encode_freeze(dict(revision=manifest["source"]["revision"], targets=["linux/amd64"],
                         assets={key: sha(data) for key, data in files.items()},
                         evidenceSha256=sha(evidence), frozen=True, publication=False,
                         excluded={"darwin/arm64": "pending", "windows/amd64": "outside D23"}))
    return Candidate(freeze, evidence, b"synthetic notes", tuple(files.items()))


def review(candidate):
    """Stand-in for a detached reviewer. Only the fixture driver calls this."""
    return Decision(inspect(candidate)[0])


def rehearse():
    candidate = fixture()
    decision = review(candidate)
    recorder = Recorder(Policy(), decision)
    request = Request()
    if (recorder.attempt(request, candidate) != "recorded"
            or recorder.attempt(request, candidate) != "decision consumed"):
        raise RuntimeError("unexpected recording or replay")
    return dict(synthetic=True, publication=False, audit=recorder.audit,
                recordings=len(recorder.records), assetCount=len(decision.inventory.assets),
                targets=decision.inventory.targets, next="stop before live authorization")


if __name__ == "__main__":
    print(json.dumps(rehearse(), sort_keys=True))
