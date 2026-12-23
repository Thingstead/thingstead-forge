"""Static checks for M1.5 design vectors. Never materialize or execute fixture files."""
import copy
import hashlib
import json
from pathlib import Path

import jsonschema

ROOT = Path(__file__).resolve().parent
SIZES = {21: (5, 8), 22: (4, 8), 23: (4, 8), 24: (4, 10), 25: (4, 8), 26: (4, 8),
         27: (4, 10), 28: (5, 10), 29: (4, 10), 30: (5, 10), 31: (4, 6)}
OUTCOMES = {
    30: {"ready", "blocked", "failed", "review", "refused", "verified", "recovered"},
    31: {"ready", "blocked", "failed", "review", "refused", "verified"},
    27: {"review", "cancel", "planned", "refuse"},
    28: {"commit", "refuse", "recover", "hold"},
    29: {"unchanged", "review", "propose", "blocked"},
    21: {"unsafe", "complete", "incomplete", "diagnostic"},
    22: {"observed", "proposed", "review", "blocked", "invalid"},
    23: {"projected", "review", "invalid"},
    25: {"resolved", "review", "blocked", "invalid"},
    24: {"invalid", "blocked", "ambiguous", "unknown", "resolved"},
    26: {"invalid", "eligible", "blocked", "unavailable"},
}


# Pin each lane's expected outcomes by case number independently of cases.json.
CASE_OUTCOMES = {
    21: {
        "complete": (1, 2, 8, 13, 14, 15, 17, 18, 21, 23, 24, 25, 26, 29, 33, 35, 37, 38, 39),
        "unsafe": (3, 4, 5, 6, 7, 40),
        "incomplete": (9, 10, 11, 12, 22, 32),
        "diagnostic": (16, 19, 20, 27, 28, 30, 31, 34, 36),
    },
    22: {
        "observed": (1, 2, 3, 5, 6, 8, 9, 12, 13, 15, 26, 30),
        "review": (4, 10, 11, 14, 20, 21, 23),
        "invalid": (7, 22, 27, 28),
        "blocked": (16, 19, 31),
        "proposed": (17, 18, 24, 25, 29, 32),
    },
    23: {
        "projected": (1, 2, 3, 4, 5, 9, 10, 11, 15, 27, 28, 32),
        "invalid": (6, 7, 8, 25, 26, 30),
        "review": (12, 13, 14, 16, 17, 18, 19, 20, 21, 22, 23, 24, 29, 31),
    },
    24: {
        "resolved": (1, 11, 14, 15, 17, 18, 20, 22, 23, 25, 27, 29, 31, 32, 34, 36, 37, 38),
        "invalid": (2, 3, 4, 5, 6, 7, 8, 9, 10, 40),
        "blocked": (12, 13, 19, 35),
        "ambiguous": (16, 21, 24, 26, 33, 39),
        "unknown": (28, 30),
    },
    25: {
        "resolved": (1, 2, 3, 4, 5, 6, 7, 9, 10, 11, 13, 14, 17, 18, 23, 28, 30),
        "invalid": (8, 24, 25, 26),
        "review": (12, 16, 29, 31),
        "blocked": (15, 19, 20, 21, 22, 27, 32),
    },
    26: {
        "eligible": (1, 10, 26, 30),
        "invalid": (2, 3, 29),
        "blocked": (4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 25, 31, 32),
        "unavailable": (24, 27, 28),
    },
    27: {
        "review": (1, 3, 4, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 24, 25, 28, 30, 32),
        "cancel": (2, 35, 36, 37),
        "refuse": (5, 6, 10, 29, 33, 38, 40),
        "planned": (22, 23, 26, 27, 31, 34, 39),
    },
    28: {
        "commit": (1, 11, 12, 21, 22, 23, 24, 30, 41, 42, 48),
        "refuse": (2, 3, 4, 5, 6, 7, 8, 9, 10, 13, 14, 15, 16, 17, 18, 19, 20, 25, 26, 43, 44, 45, 46),
        "hold": (27, 28, 29, 37, 38, 39),
        "recover": (31, 32, 33, 34, 35, 36, 40, 47),
    },
    29: {
        "unchanged": (1, 2, 4, 24, 35, 36, 39),
        "propose": (3, 6, 12, 15, 23, 25, 31, 40),
        "review": (5, 7, 8, 10, 11, 13, 14, 16, 18, 19, 20, 27, 29, 32, 37),
        "blocked": (9, 17, 21, 22, 26, 28, 30, 33, 34, 38),
    },
    30: {
        "ready": (1, 2, 3),
        "blocked": (4, 5, 6, 10, 42, 45, 47),
        "failed": (7, 8, 9, 43, 44, 46),
        "review": (11, 12, 13, 14, 15, 16, 17, 31, 32, 33, 34, 35),
        "refused": (18, 19, 20, 23, 24, 30, 39, 40),
        "verified": (21, 22, 36, 37, 38, 41, 48),
        "recovered": (25, 26, 27, 28, 29),
    },
    31: {
        "ready": (1, 2, 3),
        "blocked": (4, 5, 6, 23),
        "review": (7, 8, 9, 10),
        "verified": (11, 13, 14, 17, 19, 20, 24),
        "failed": (12, 15, 21, 22),
        "refused": (16, 18),
    },
}
SCOPE_CONTROLS = {"remote-v1": "isolation", "local-v1": "read"}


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
    total = 48 if issue in (28, 30) else count * width
    require(len(rows) == total and len(sections) == count, "coverage")
    require(len({row["setup"] for row in rows}) == len(rows), "duplicate stimulus")
    require({row["outcome"] for row in rows} == OUTCOMES[issue], "outcomes")
    expected = sorted(
        (f"SF-{issue}-{number:02}", outcome)
        for outcome, numbers in CASE_OUTCOMES[issue].items()
        for number in numbers
    )
    require([(row["id"], row["outcome"]) for row in rows] == expected, f"SF-{issue} case outcomes")
    for i, section in enumerate(sections):
        key = f"{issue}{chr(65+i)}"
        require(section.startswith(f"SF-{key} · "), key)
        start = i * width
        require(f"SF-{issue}-{start+1:02} through SF-{issue}-{min(start+width,total):02}" in section, key)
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
        require(proof["control"] == SCOPE_CONTROLS[route["scope"]], "scope control")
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


def check_hint_paths():
    # Test schema boundaries separately from the exact rehearsal fixture.
    inventory = copy.deepcopy(vectors["inventory"])
    hint = inventory["hints"][0]
    for name in ("mise.toml", ".mise.toml"):
        for directory in ("", "web/", "apps/client.v2/"):
            hint["path"] = directory + name
            validator.validate(inventory)
    for invalid in ("", ".", "../mise.toml", "web/../.mise.toml", "./mise.toml",
                    "/mise.toml", "web//mise.toml", "web\\.mise.toml", ".git/.mise.toml",
                    ".mise.toml/mise.toml", "web/.env", "web/file.toml", "mise.toml\n",
                    "web/mise.toml.bak", "web/..mise.toml", "web/miseXtoml"):
        hint["path"] = invalid
        require(not validator.is_valid(inventory), "invalid hint path accepted")
    hint["path"] = "mise.toml"
    component = inventory["components"][0]
    for record in (component, component["sources"][0]):
        original = record["path"]
        record["path"] = "web/.mise.toml"
        require(not validator.is_valid(inventory), "hint exception escaped its field")
        record["path"] = original


check_hint_paths()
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


def check_package_evidence(files, expected):
    # These closed fixtures contain only npm and pnpm locks. Only web has an override.
    for directory, (manager, *tests) in expected.items():
        prefix = f"app/{directory}/"
        manifest = json.loads(files[prefix + "package.json"], object_pairs_hook=unique)
        locks = {name for filename, name in (("package-lock.json", "npm"), ("pnpm-lock.yaml", "pnpm"))
                 if prefix + filename in files}
        required = {"npm", "pnpm"} if directory == "web" else {"npm"}
        require(locks == required and manager in locks, f"{directory} locks")
        if "packageManager" in manifest:
            declaration = manifest["packageManager"]
            require(isinstance(declaration, str) and declaration.partition("@")[0] == manager,
                    f"{directory} manager evidence")
        observed = set()
        for section in ("dependencies", "devDependencies"):
            deps = manifest.get(section, {})
            require(isinstance(deps, dict), f"{directory} {section}")
            observed.update({"jest", "vitest"}.intersection(deps))
        require(sorted(observed) == tests, f"{directory} test evidence")


def check_onboarding(data):
    for key, kind in (("catalog", "Catalog"), ("configured", "Workspace"), ("engineering", "Profile")):
        schema_path = ROOT.parents[1] / "factory-spec/schemas" / f"{kind}.schema.json"
        jsonschema.validate(data[key], read(schema_path))
    base = vectors["workspace"]
    config = data["configured"]["spec"]
    profile = data["engineering"]
    catalog = data["catalog"]
    require(config == dict(mode="local", repositories=sorted(base["bindings"]),
                           profile=profile["metadata"]["name"], catalog=catalog["metadata"]["name"]), "bindings")
    require(profile["spec"] == dict(practices=[], overrides=[dict(base["reviewOverlay"], tests=[])]), "override")
    nodes = []
    for item in vectors["inventory"]["components"]:
        repo, stack, path = (item[key] for key in ("repository", "stack", "path"))
        nodes.append(dict(id=digest([repo, stack, path]), repository=repo,
                          stack=stack, path=str(Path(path).parent)))
    require(catalog["spec"] == dict(components=nodes, relationships=[]), "catalog baseline")
    extra = data["onboarding"]
    require(set(extra) == {"kind", "version", "addFiles", "expected", "declaration",
                           "bundle", "pin", "restriction", "request"}, "extension keys")
    require(extra["kind"] == "OnboardingFixture" and extra["version"] == "internal/1", "extension version")
    edge = extra["declaration"]
    require(edge == dict(source=nodes[3]["id"], target=nodes[0]["id"],
                         relation="consumesApi", evidence="declared"), "edge orientation")
    linked = copy.deepcopy(catalog)
    linked["spec"]["relationships"].append(edge)
    jsonschema.validate(linked, read(ROOT.parents[1] / "factory-spec/schemas/Catalog.schema.json"))
    files = extra["addFiles"]
    require(set(files) == {"app/web/package.json", "app/admin/package.json",
                           "app/admin/package-lock.json"}, "extension scope")
    require(extra["expected"] == {"web": ["pnpm", "vitest"], "admin": ["npm", "jest"]}, "pairs")
    check_package_evidence(base["files"] | files, extra["expected"])
    bundle = extra["bundle"]
    require(extra["pin"] == dict(version=bundle["version"], digest=digest(bundle)), "bundle pin")
    require(set(bundle) == {"version", "base", "layers"} and bundle["version"] == "0.1.0", "bundle")
    require(bundle["layers"] == {
        "Personal": [],
        "Open Source": ["contributor-checks", "disclosure-review", "release-review"],
        "Team": ["shared-practices", "review-owners"],
        "Organization": ["policy-binding", "worker-proof", "approval-gates"],
    }, "layers")
    for flag in ("remote", "metered"):
        require(isinstance(bundle["base"].get(flag), bool), f"base {flag} type")
    require(bundle["base"] == dict(mode="local", method="STEAD", engineering="adaptive",
            remote=False, metered=False, publication="unconfigured", retrospective="advisory"), "base")
    require(set(extra["restriction"]) == set(extra["request"]) == {"remote"}, "policy keys")
    require(extra["restriction"]["remote"] is False and extra["request"]["remote"] is True, "policy")


extension = {key: read(ROOT / f"{key}.json") for key in ("configured", "engineering", "catalog", "onboarding")}
check_onboarding(extension)
for path, replacement in [
    (("engineering", "spec", "overrides", 0, "path"), "admin"),
    (("catalog", "spec", "components", 0, "id"), "wrong"),
    (("configured", "spec", "profile"), "missing"),
    (("onboarding", "declaration"), dict(extension["onboarding"]["declaration"],
        source=extension["onboarding"]["declaration"]["target"],
        target=extension["onboarding"]["declaration"]["source"])),
    (("onboarding", "pin", "digest"), "0" * 64),
    (("onboarding", "restriction", "remote"), True),
    (("onboarding", "expected", "admin"), ["pnpm", "vitest"]),
    (("onboarding", "addFiles", "private/canary"), ""),
]:
    altered = copy.deepcopy(extension)
    node = altered
    for key in path[:-1]:
        node = node[key]
    node[path[-1]] = replacement
    try:
        check_onboarding(altered)
    except (ValueError, jsonschema.ValidationError):
        continue
    raise AssertionError(path)


def review_plan():
    reviewed = vectors["reviewed"]
    files = [
        ("catalog.yaml", "catalog", "catalog"),
        ("profiles/engineering.yaml", "practices", "engineering"),
        ("workspace.yaml", "workspace", "configured"),
    ]
    changes = [
        dict(path=".tforge/" + path, reason=reason, action="create", before=None,
             after=hashlib.sha256((ROOT / (source + ".json")).read_bytes()).hexdigest())
        for path, reason, source in files
    ]
    managers = [d for d in reviewed["decisions"] if d["practice"] == "manager"]
    ids = {c["id"]: c["repository"] for c in extension["catalog"]["spec"]["components"]}
    decisions = [
        dict(repository=ids[d["component"]], componentDigest=d["component"],
             observed=d["observed"], configured=next(iter(d["configured"]), None),
             effective=d["effective"][0], reason=d["reason"]) for d in managers
    ]
    payload = dict(apiVersion="factory/v1alpha1", kind="AdoptionPlan", workspace="demo",
                   layout="parent", repositories=sorted(vectors["workspace"]["bindings"]),
                   inputsDigest=digest(dict(inventory=vectors["inventory"], resolution=reviewed,
                                            pin=extension["onboarding"]["pin"])),
                   policyDigest=reviewed["policyDigest"], baselineDigest=digest(["absent"] * 3),
                   changes=changes, decisions=decisions, outcome="planned",
                   readiness={k: vectors["readiness"][k] for k in ("local", "deployment")})
    return dict(payload, planDigest=digest(payload))


expected_plan = review_plan()
plan_schema = read(ROOT.parent / "sf-20/plan.schema.json")


def check_lifecycle(plan, trials):
    jsonschema.validate(plan, plan_schema)
    require(plan == expected_plan, "reviewed bytes, decisions or digest")
    require(set(trials) == {"kind", "version", "review", "recovery", "drift"}, "trial keys")
    require(trials["kind"] == "LifecycleTrials" and trials["version"] == "internal/1", "trial type")
    choice = plan["decisions"][1]
    require(trials["review"] == ["scope", "inspect", "web", choice["effective"], "review", "approve"],
            "review ordering")
    total = len(plan["changes"])
    require(trials["recovery"] == [["intent", i, "restore"] for i in range(total + 1)] + [
        ["verified", total, "finish"], ["committed", total, "retire"], ["edited", 1, "hold"]
    ], "recovery boundaries")
    # JSON booleans compare equal to 0 and 1 in Python.
    require(all(not isinstance(step[1], bool) for step in trials["recovery"]), "recovery count type")
    removed = "web/pnpm-lock.yaml"
    require("app/" + removed in vectors["workspace"]["files"], "lock source")
    require(trials["drift"] == dict(repository=choice["repository"], path="web", removed=removed,
            remaining=["npm"], override=choice["configured"], outcome="review", automaticWrites=0),
            "drift preservation")
    require(not isinstance(trials["drift"]["automaticWrites"], bool), "automatic writes type")


lifecycle = [read(ROOT / name) for name in ("review-plan.json", "trials.json")]
check_lifecycle(*lifecycle)
for path, bad in [
    ((0, "planDigest"), "0" * 64),
    ((0, "changes", 1, "after"), "f" * 64),
    ((0, "decisions", 0, "effective"), "npm"),
    ((1, "review", 1), "approve"),
    ((1, "recovery", 6, 2), "restore"),
    ((1, "drift", "automaticWrites"), 1),
    ((1, "recovery", 0, 1), False),
    ((1, "recovery", 1, 1), True),
    ((1, "drift", "automaticWrites"), False),
]:
    candidate = copy.deepcopy(lifecycle)
    current = candidate
    for key in path[:-1]:
        current = current[key]
    current[path[-1]] = bad
    try:
        check_lifecycle(*candidate)
    except (ValueError, jsonschema.ValidationError):
        continue
    raise AssertionError(path)


# Keep all reports consistent with each other while changing the control
# under the original proof scope.
altered = copy.deepcopy(vectors)
route = altered["workspace"]["routes"][1]
finding = altered["readiness"]["findings"][1]
for record in (route, finding):
    record["required"] = ["isolation"]
    record["advertised"] = ["isolation"]
finding["verified"] = ["isolation"]
altered["workspace"]["proofs"][1]["control"] = "isolation"
missed = []
try:
    check_vectors(altered)
except ValueError as exc:
    require(str(exc) == "scope control", str(exc))
else:
    missed.append("local-v1 control substitution")


def change_manifest(data, directory, **fields):
    files = data["onboarding"]["addFiles"]
    path = f"app/{directory}/package.json"
    manifest = json.loads(files[path], object_pairs_hook=unique)
    files[path] = json.dumps(manifest | fields)


def expect_onboarding_rejection(data, reason):
    try:
        check_onboarding(data)
    except ValueError as exc:
        require(str(exc) == reason, str(exc))
    else:
        missed.append(reason)


altered = copy.deepcopy(extension)
change_manifest(altered, "admin", packageManager="pnpm@9.0.0")
expect_onboarding_rejection(altered, "admin manager evidence")
altered = copy.deepcopy(extension)
change_manifest(altered, "admin", dependencies={"vitest": "1.0.0"})
expect_onboarding_rejection(altered, "admin test evidence")

# SF-22-06 retains both web frameworks without changing the admin observation.
altered = copy.deepcopy(extension)
change_manifest(altered, "web", dependencies={"jest": "29.0.0"})
check_package_evidence(vectors["workspace"]["files"] | altered["onboarding"]["addFiles"],
                       {"web": ["pnpm", "jest", "vitest"], "admin": ["npm", "jest"]})

# Refresh the bundle pin so the type check must reject the numeric value.
for flag in ("remote", "metered"):
    altered = copy.deepcopy(extension)
    fixture = altered["onboarding"]
    fixture["bundle"]["base"][flag] = 0
    fixture["pin"]["digest"] = digest(fixture["bundle"])
    expect_onboarding_rejection(altered, f"base {flag} type")


def check_principles(lines):
    require(len(lines) == 10, "ten ordered principles")
    for number, line in enumerate(lines, 1):
        ordinal, separator, body = line.partition(".")
        require(ordinal == str(number) and separator and body.strip(), f"principle {number}")


terminal = (ROOT.parent / "sf-27/terminal.md").read_text()
principles = terminal.split("## Ten design principles")[1].split("## Anatomy")[0]
lines = [line for line in principles.splitlines() if line.strip()]
check_principles(lines)
for number, replacement in [(2, "2."), (7, "7."), (3, "3.   ")]:
    altered = lines.copy()
    altered[number - 1] = replacement
    try:
        check_principles(altered)
    except ValueError:
        continue
    missed.append(f"blank principle {number}")

# Swap valid outcomes without changing aggregate coverage.
swaps = {
    21: (1, 3), 22: (17, 19), 23: (1, 6), 24: (1, 5), 25: (1, 19), 26: (1, 9),
    27: (2, 22), 28: (1, 2), 29: (1, 9), 30: (41, 43), 31: (1, 5),
}
for issue in SIZES:
    folder = ROOT.parent / f"sf-{issue}"
    cases = read(folder / "cases.json")
    text = (folder / "handoff.md").read_text()
    check_cases(issue, cases, text)
    swapped = copy.deepcopy(cases)
    first, other = (swapped[number - 1] for number in swaps[issue])
    first["outcome"], other["outcome"] = other["outcome"], first["outcome"]
    try:
        check_cases(issue, swapped, text)
    except ValueError as exc:
        require(str(exc) == f"SF-{issue} case outcomes", str(exc))
    else:
        missed.append(f"SF-{issue} outcome swap")
    for bad, doc in [(cases[:-1], text), (cases, text.replace("**Assess**", "", 1))]:
        try:
            check_cases(issue, bad, doc)
        except ValueError:
            continue
        raise AssertionError(issue)

require(not missed, f"accepted invalid fixtures: {missed}")
print("M1.5 static validation passed: 11 vectors, 70 rejection checks, 408 case definitions, 47 handoffs")
