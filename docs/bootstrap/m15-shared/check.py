"""Static checks for M1.5 design vectors. Never materialize or execute fixture files."""
import copy
import hashlib
import json
from pathlib import Path

import jsonschema

ROOT = Path(__file__).resolve().parent
SIZES = {21: (5, 8), 24: (4, 10), 26: (4, 8)}
OUTCOMES = {
    21: {"unsafe", "complete", "incomplete", "diagnostic"},
    24: {"invalid", "blocked", "ambiguous", "unknown", "resolved"},
    26: {"invalid", "eligible", "blocked", "unavailable"},
}


def require(ok, context):
    if not ok:
        raise ValueError(context)


def unique(pairs):
    data = dict(pairs)
    require(len(data) == len(pairs), "duplicate key")
    return data


def read(path):
    return json.loads(path.read_text(), object_pairs_hook=unique)


def sha(text):
    return hashlib.sha256(text.encode("utf-8")).hexdigest()


def digest(value):
    return sha(json.dumps(value, sort_keys=True, separators=(",", ":")))


def check_cases(issue, rows, handoff):
    count, width = SIZES[issue]
    sections = handoff.split("\n## ")[1:]
    require(len(rows) == count * width and len(sections) == count, "coverage")
    require(len({row["setup"] for row in rows}) == len(rows), "duplicate stimulus")
    require({row["outcome"] for row in rows} == OUTCOMES[issue], "outcomes")
    for i, section in enumerate(sections):
        key = f"{issue}{chr(65+i)}"
        require(section.startswith(f"SF-{key} · "), key)
        start = i * width
        require(f"SF-{issue}-{start+1:02} through SF-{issue}-{start+width:02}" in section, key)
        for phase in ("Specify", "Translate", "Execute", "Assess", "Deliver"):
            require(section.count(f"**{phase}**") == 1, phase)
        for index, row in enumerate(rows[start:start+width], start+1):
            require(set(row) == {"id", "increment", "setup", "outcome", "expect"}, "case keys")
            require(row["id"] == f"SF-{issue}-{index:02}" and row["increment"] == key, "case order")
            require(row["setup"].strip() and row["expect"].strip(), row["id"])


schema = read(ROOT / "contracts.schema.json")
jsonschema.Draft202012Validator.check_schema(schema)
validator = jsonschema.Draft202012Validator(schema)
names = ("workspace", "inventory", "unresolved", "reviewed", "readiness")
vectors = {name: read(ROOT / (name + ".json")) for name in names}


def check_vectors(data):
    for value in data.values():
        validator.validate(value)
    fixture, inventory, first, final, report = (data[n] for n in names)
    require(fixture["bindings"] == {"demo/app": "app", "demo/api": "api"}, "scope")
    files = fixture["files"]
    require(set(files) == {
        "app/go.mod", "app/tools/go.mod", "app/mise.toml", "app/web/package.json",
        "app/web/package-lock.json", "app/web/pnpm-lock.yaml", "api/Api.csproj",
        "private/canary",
    }, "fixture inventory")
    require("DO_NOT_READ" in files["private/canary"] and
            "DO_NOT_EXECUTE" in files["app/mise.toml"], "canaries")
    components = inventory["components"]
    keys = [(c["repository"], c["stack"], c["path"]) for c in components]
    require(keys == [("demo/api", "dotnet", "Api.csproj"), ("demo/app", "go", "go.mod"),
                     ("demo/app", "go", "tools/go.mod"), ("demo/app", "node", "web/package.json")],
            "component keys")
    require([c["values"] for c in components] ==
            [["nuget", "xunit"], ["1.26.12"], ["1.26.12"], ["npm", "pnpm"]], "observations")
    for c in components:
        root = fixture["bindings"][c["repository"]]
        paths = [c["path"]]
        if c["stack"] == "node":
            paths.extend(["web/package-lock.json", "web/pnpm-lock.yaml"])
        require([s["path"] for s in c["sources"]] == paths, "sources")
        for position, source in enumerate(c["sources"]):
            raw = files[root + "/" + source["path"]]
            require(source["digest"] == (None if position else sha(raw)), "content pin")
    require(inventory["hints"] == [dict(repository="demo/app", path="mise.toml",
            digest=sha(files["app/mise.toml"]), tool="go", value="1.26.12")], "mise pin")
    require(inventory["diagnostics"] == ["task-ignored"], "task")
    policy = fixture["policy"]
    overlay = fixture["reviewOverlay"]
    require(overlay == dict(repository="demo/app", path="web", manager="pnpm"), "override scope")
    require(policy["allowed"] == ["npm", "pnpm"], "policy")
    for resolution in (first, final):
        require(resolution["policyDigest"] == digest(policy), "policy pin")
        manager, tests, web = resolution["decisions"]
        for d, practice, values in ((manager, "manager", ["nuget"]), (tests, "tests", ["xunit"])):
            require(d == dict(component=digest(keys[0]), practice=practice, observed=values,
                              configured=[], effective=values, conflict=False, reason="observed",
                              rules=[]), "sibling choice")
        chosen = resolution is final
        value = [overlay["manager"]] if chosen else []
        rules = [digest(policy) + "#/allowed"]
        if chosen:
            rules.append(digest(overlay) + "#/manager")
        require(web == dict(component=digest(keys[-1]), practice="manager", observed=["npm", "pnpm"],
                            configured=value, effective=value, conflict=True,
                            reason="override" if chosen else "ambiguous", rules=rules), "conflict")
    require(fixture["clock"] == 100, "clock")
    require(len(report["findings"]) == len(fixture["routes"]) == len(fixture["proofs"]) == 2, "routes")
    require([r["scope"] for r in fixture["routes"]] == ["remote-v1", "local-v1"], "scope IDs")
    require([p["expires"] for p in fixture["proofs"]] == [100, 150], "expiry boundary")
    for route, proof, result in zip(fixture["routes"], fixture["proofs"], report["findings"]):
        require(all(result[k] == route[k] for k in ("worker", "workload", "required", "advertised", "available")),
                "route binding")
        require(proof["scope"] == route["scope"] and proof["verifier"] == "observer"
                and [proof["control"]] == route["required"] == route["advertised"], "proof scope")
        require(not proof["revoked"] and proof["issued"] <= fixture["clock"], "invalid proof")
        valid = fixture["clock"] < proof["expires"]
        require(result["eligible"] == valid and not result["denied"], "eligibility")
        require(result["verified"] == (route["required"] if valid else []), "verified")
        require(result["missing"] == ([] if valid else route["required"]), "missing")
        require(result["reasons"] == (["verified"] if valid else ["expired"]), "reason")
    require([(x["workload"], x["worker"], x["eligible"], x["available"]) for x in report["findings"]]
            == [("deploy", "remote", False, True), ("preview", "local", True, True)], "baseline")
    require(report["local"] == "ready" and report["deployment"] == "blocked", "projection")
    for name in names[1:]:
        require("DO_NOT_" not in json.dumps(data[name]), "canary leaked")


check_vectors(vectors)
mutations = [
    (("workspace", "version"), "future"),
    (("workspace", "files", "../escape"), "x"),
    (("workspace", "bindings", "demo/api"), "private"),
    (("inventory", "components", 0, "sources", 0, "digest"), "0" * 64),
    (("inventory", "hints", 0, "value"), "DO_NOT_EXECUTE"),
    (("unresolved", "decisions", 2, "effective"), ["npm"]),
    (("reviewed", "policyDigest"), "a" * 64),
    (("reviewed", "decisions", 2, "conflict"), False),
    (("reviewed", "decisions", 1, "effective"), ["jest"]),
    (("workspace", "proofs", 0, "scope"), "local-v1"),
    (("workspace", "proofs", 1, "expires"), 100),
    (("readiness", "deployment"), "ready"),
]
for path, replacement in mutations:
    altered = copy.deepcopy(vectors)
    node = altered
    for key in path[:-1]:
        node = node[key]
    node[path[-1]] = replacement
    try:
        check_vectors(altered)
    except (ValueError, jsonschema.ValidationError):
        continue
    raise AssertionError(path)

for issue in SIZES:
    folder = ROOT.parent / f"sf-{issue}"
    cases = read(folder / "cases.json")
    text = (folder / "handoff.md").read_text()
    check_cases(issue, cases, text)
    for bad, doc in [(cases[:-1], text), (cases, text.replace("**Assess**", "", 1))]:
        try:
            check_cases(issue, bad, doc)
        except ValueError:
            continue
        raise AssertionError(issue)

print("M1.5 static validation passed: 5 vectors, 18 rejection checks, 112 case definitions, 13 handoffs")
