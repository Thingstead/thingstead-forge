"""Validate checked-in examples, planning relationships and documentation."""
import copy
import csv
import json
import re
import runpy

import jsonschema
import yaml

from preview import BACKLOG, BLUEPRINT, ROOT, SEED, plan, preview

contracts = ROOT / "docs/factory-spec"
runpy.run_path(str(contracts / "validate.py"))
runpy.run_path(str(ROOT / "docs/bootstrap/sf-09/check.py"))
runpy.run_path(str(ROOT / "docs/bootstrap/sf-20/check.py"))
runpy.run_path(str(ROOT / "docs/bootstrap/m15-shared/check.py"))
runpy.run_path(str(ROOT / "docs/bootstrap/sf-30/check.py"))
runpy.run_path(str(ROOT / "docs/bootstrap/sf-08/check.py"))
runpy.run_path(str(ROOT / "docs/bootstrap/approval-store/check.py"))
runpy.run_path(str(ROOT / "docs/bootstrap/approval-store/integration/check.py"))
runpy.run_path(str(ROOT / "docs/bootstrap/approval-store/x6/check.py"))
for path in [*sorted((ROOT / "docs/bootstrap").glob("*.yaml")), BLUEPRINT / "Blueprint.yaml"]:
    doc = yaml.safe_load(path.read_text())
    schema = contracts / "schemas" / (doc["kind"] + ".schema.json")
    jsonschema.validate(doc, json.loads(schema.read_text()))

def check_dark_theme(design, theme):
    for obj, kind in [(design, "DesignSystem"), (theme, "Theme")]:
        schema = contracts / "schemas" / (kind + ".schema.json")
        jsonschema.validate(obj, json.loads(schema.read_text()))
    default = design["spec"]["defaultDarkTheme"]
    if default not in design["spec"]["themes"] or default != theme["metadata"]["name"]:
        raise ValueError("Unknown default dark theme")


design = yaml.safe_load((ROOT / ".tforge/design.yaml").read_text())
theme = yaml.safe_load((ROOT / ".tforge/nidavellir.yaml").read_text())
check_dark_theme(design, theme)
invalid_design = copy.deepcopy(design)
invalid_design["spec"]["defaultDarkTheme"] = "missing"
try:
    check_dark_theme(invalid_design, theme)
except ValueError:
    pass
else:
    raise AssertionError("Missing theme accepted")

assert SEED == ROOT / ".tforge/project.yaml"
seed = yaml.safe_load(SEED.read_text())
with BACKLOG.open(newline="") as stream:
    rows = list(csv.DictReader(stream))
result = preview()
assert result == plan(seed, rows)
assert len(result["issues"]) == 16
assert sum(bool(i["milestone"]) for i in result["issues"].values()) == 15
assert sum(bool(i["parent"]) for i in result["issues"].values()) == 4
assert sum(len(i["blockedBy"]) for i in result["issues"].values()) == 14
assert {k for k, i in result["issues"].items() if not i["milestone"]} == {"SF-10"}
assert all(result["issues"][f"SF-{i}"]["milestone"] for i in range(11, 17))
for column, value in [("Key", "SF-02"), ("Parent", "SF-04"), ("Depends on", "SF-99"),
                      ("Depends on", "SF-08"), ("Milestone", "M9"), ("Acceptance", "")]:
    invalid = copy.deepcopy(rows)
    invalid[0][column] = value
    try:
        plan(seed, invalid)
    except ValueError:
        continue
    raise AssertionError(column)
try:
    plan({**seed, "credential": "forbidden"}, rows)
except jsonschema.ValidationError:
    pass
else:
    raise AssertionError("Unexpected seed field accepted")
other = plan({**seed, "owner": "Example", "repository": "sample", "title": "Sample"}, rows)
assert list(other["inventory"]) == ["sample"] and other["project"]["title"] == "Sample"
board, table, roadmap = result["project"]["viewDefinitions"]
assert board["groupBy"] == "Status" and board["expectedSeedKeys"] == list(result["issues"])
assert set(table["expectedSeedKeys"]) == set(result["issues"]) - {"SF-10"}
assert roadmap["expectedSeedKeys"] == ["SF-01", "SF-02", "SF-03"]
assert roadmap["filter"] == "has:sub-issues-progress"
sample = plan({**seed, "milestone": {"key": "V2", "title": "Second release"}}, [
    {**rows[0], "Key": "APP-01", "Milestone": "V2", "Parent": "", "Depends on": ""}
])
_, release, empty = sample["project"]["viewDefinitions"]
assert release["name"] == "V2" and release["filter"] == 'milestone:"Second release"'
assert release["expectedSeedKeys"] == ["APP-01"] and empty["expectedSeedKeys"] == []
for folder in [ROOT, ROOT / "docs", ROOT / "blueprints", ROOT / ".github"]:
    for path in (folder.glob("*.md") if folder == ROOT else folder.rglob("*.md")):
        for link in re.findall(r'\]\(([^)]+)\)', path.read_text()):
            if "://" in link or link.startswith("#"):
                continue
            dest = (path.parent / link.split("#")[0]).resolve()
            assert dest.is_relative_to(ROOT) and dest.exists(), (path, link)
for path in (ROOT / ".github").rglob("*.yml"):
    yaml.safe_load(path.read_text())
print("Bootstrap contracts, project graph, seven rejection cases, alternative seed and local links passed")
