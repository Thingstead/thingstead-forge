"""Validate the SF-20 proposal and test vectors without running a workspace."""
import copy
import hashlib
import json
from pathlib import Path

import jsonschema
import yaml

ROOT = Path(__file__).resolve().parent
EXAMPLES = ROOT / "examples"


def unique(pairs):
    result = dict(pairs)
    if len(result) != len(pairs):
        raise ValueError("duplicate JSON key")
    return result


def read(path):
    return json.loads(path.read_text(), object_pairs_hook=unique)


def digest(value):
    return hashlib.sha256(json.dumps(value, sort_keys=True, separators=(",", ":")).encode()).hexdigest()


# SF-05 identities for the package-manager decisions in these synthetic plans.
FIXTURE_COMPONENTS = {
    (repo, digest([repo, stack, manifest]))
    for repo, stack, manifest in [("demo/app", "node", "package.json")]
}

schema = read(ROOT / "plan.schema.json")
jsonschema.Draft202012Validator.check_schema(schema)
validator = jsonschema.Draft202012Validator(schema)


def validate(plan):
    validator.validate(plan)
    payload = plan.copy()
    expected = payload.pop("planDigest")
    if digest(payload) != expected:
        raise ValueError("plan digest")
    ids = plan["repositories"]
    changes = plan["changes"]
    decisions = plan["decisions"]
    paths = [c["path"] for c in changes]
    keys = [(d["repository"], d["componentDigest"]) for d in decisions]
    for group in (ids, paths, keys):
        if group != sorted(set(group)):
            raise ValueError("order or duplicate")
    if any(repo not in ids for repo, _ in keys):
        raise ValueError("unselected repository")
    if not FIXTURE_COMPONENTS.issuperset(keys):
        raise ValueError("unknown repository component")
    for change in changes:
        if change["before"] == change["after"]:
            raise ValueError("unchanged update")
    for choice in decisions:
        observed = choice["observed"]
        if observed != sorted(set(observed)):
            raise ValueError("observation order")
        if choice["reason"] == "observed" and observed != [choice["effective"]]:
            raise ValueError("unsupported observation")
        if choice["reason"] == "override" and choice["configured"] != choice["effective"]:
            raise ValueError("inconsistent override")


workspace = (EXAMPLES / "workspace.yaml").read_bytes()
doc = yaml.safe_load(workspace)
jsonschema.validate(doc, read(ROOT.parents[1] / "factory-spec/schemas/Workspace.schema.json"))
plans = {}
for name in ("parent", "independent", "ambiguous", "unchanged"):
    plan = plans[name] = read(EXAMPLES / (name + ".json"))
    validate(plan)
    assert plan["workspace"] == doc["metadata"]["name"]
    assert plan["repositories"] == doc["spec"]["repositories"]
    assert plan["layout"] == ("independent" if name == "independent" else "parent")
    assert plan["outcome"] == {"ambiguous": "needs_decision", "unchanged": "unchanged"}.get(name, "planned")
    assert plan["policyDigest"] == digest(["fixture-policy"])
    assert plan["inputsDigest"] == digest(["fixture-conflict" if name == "ambiguous" else "fixture-original"])
    assert plan["baselineDigest"] == digest([hashlib.sha256(workspace).hexdigest() if name == "unchanged" else "absent"])
    assert plan["decisions"], "expected a package-manager decision"
    if name != "unchanged":
        assert plan["changes"][0]["after"] == hashlib.sha256(workspace).hexdigest()
assert plans["parent"]["changes"] == plans["independent"]["changes"]
assert plans["parent"]["planDigest"] != plans["independent"]["planDigest"]

negative = [
    (["apiVersion"], "factory/v2"), (["extra"], True), (["layout"], "auto"),
    (["repositories"], ["demo/app", "demo/api"]), (["repositories"], ["demo/app"] * 2),
    (["changes", 0, "path"], ".tforge/../app"), (["changes", 0, "path"], "/private"),
    (["changes", 0, "before"], "a" * 64), (["changes"], []),
    (["outcome"], "needs_decision"), (["outcome"], "unchanged"),
    (["decisions", 0, "repository"], "demo/other"), (["decisions", 0, "effective"], "pnpm"),
    (["decisions", 0, "reason"], "override"), (["readiness", "deployment"], "ready"),
    (["planDigest"], "f" * 64),
]
for path, value in negative:
    candidate = copy.deepcopy(plans["parent"])
    target = candidate
    for part in path[:-1]:
        target = target[part]
    target[path[-1]] = value
    if path != ["planDigest"]:
        del candidate["planDigest"]
        candidate["planDigest"] = digest(candidate)
    try:
        validate(candidate)
    except (jsonschema.ValidationError, ValueError):
        continue
    raise AssertionError(path)

# Both mutations keep a selected repository and a valid plan digest.
identity_mismatches = [("repository", "demo/api"), ("componentDigest", "0" * 64)]
for field, value in identity_mismatches:
    candidate = copy.deepcopy(plans["parent"])
    candidate["decisions"][0][field] = value
    del candidate["planDigest"]
    candidate["planDigest"] = digest(candidate)
    try:
        validate(candidate)
    except ValueError as exc:
        if str(exc) != "unknown repository component":
            raise
    else:
        raise AssertionError(f"accepted mismatched {field}")

cases = read(ROOT / "cases.json")
groups = ["scope", "ownership", "planning", "review", "approval", "recovery"]
expected = [group for group, count in zip(groups, [6, 6, 6, 5, 5, 4]) for _ in range(count)]
assert [case["group"] for case in cases] == expected
assert len({case["setup"] for case in cases}) == 32
assert [case["exit"] for case in cases] == [
    0, 0, 2, 3, 3, 3, 0, 0, 3, 3, 3, 0, 0, 0, 0, 0,
    5, 4, 130, 130, 5, 5, 2, 0, 6, 3, 6, 6, 2, 2, 7, 6,
]
for index, case in enumerate(cases, 1):
    assert case["id"] == f"I{index:02}"
    assert case["setup"].strip() and case["expect"].strip()

sections = (ROOT / "handoff.md").read_text().split("\n## ")[1:]
assert len(sections) == 4
for section, bounds in zip(sections, ["I01–I12", "I13–I18", "I19–I23", "I24–I32"]):
    assert bounds in section.splitlines()[0]
    for phase in ("Specify", "Translate", "Execute", "Assess", "Deliver"):
        assert section.count(f"**{phase}**") == 1
rejections = len(negative) + len(identity_mismatches)
print(f"SF-20 specification validated: 4 plans, {rejections} rejection checks, 32 case definitions, 4 handoffs")
