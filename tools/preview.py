"""Offline desired-state preview. No network, subprocesses or credentials."""
import argparse
import csv
import json
from graphlib import TopologicalSorter
from pathlib import Path
import re

import jsonschema
import yaml

ROOT = Path(__file__).resolve().parents[1]
BLUEPRINT = ROOT / "blueprints/open-source-product"
SEED = ROOT / ".tforge/project.yaml"
BACKLOG = ROOT / "docs/bootstrap/BACKLOG.csv"


def plan(seed, rows):
    jsonschema.validate(seed, json.loads((BLUEPRINT / "ProjectSeed.schema.json").read_text()))
    milestone = seed["milestone"]
    repo = seed["repository"]
    issues = {}
    for row in rows:
        if set(row) != {"Key", "Type", "Title", "Parent", "Depends on", "Milestone", "Acceptance"}:
            raise ValueError("Unexpected backlog columns")
        if any(v is None for v in row.values()):
            raise ValueError("Incomplete backlog row")
        key = row["Key"]
        if not re.fullmatch(r"[A-Z][A-Z0-9]*-[0-9]+", key) or key in issues:
            raise ValueError(f"Invalid or duplicate key {key}")
        if row["Milestone"] not in ("", milestone["key"]):
            raise ValueError(f"Unknown milestone on {key}")
        if not all(row[f].strip() for f in ("Type", "Title", "Acceptance")):
            raise ValueError(f"Missing issue content on {key}")
        issues[key] = {
            "title": row["Title"], "type": row["Type"],
            "body": f'<!-- project-seed:{key} -->\n\n## Acceptance\n\n{row["Acceptance"]}',
            "parent": row["Parent"] or None, "blockedBy": row["Depends on"].split(),
            "milestone": milestone["title"] if row["Milestone"] else None,
        }
    if not issues:
        raise ValueError("Empty backlog")
    graph = TopologicalSorter()
    for key, issue in issues.items():
        parent = issue["parent"]
        deps = issue["blockedBy"]
        if set(deps) - issues.keys() or len(set(deps)) != len(deps):
            raise ValueError(f"Unknown or duplicate dependency on {key}")
        graph.add(key, *deps)
        if parent:
            if parent not in issues or issues[parent]["type"] != "Initiative":
                raise ValueError(f"Invalid parent on {key}")
            graph.add(parent, key)
    parents = {i["parent"] for i in issues.values() if i["parent"]}
    views = [
        {"name": "Delivery board", "layout": "board", "groupBy": "Status",
         "expectedSeedKeys": list(issues)},
        {"name": milestone["key"], "layout": "table",
         "filter": "milestone:" + json.dumps(milestone["title"], ensure_ascii=False),
         "expectedSeedKeys": [k for k, i in issues.items() if i["milestone"]]},
        {"name": "Initiative roadmap", "layout": "roadmap",
         "filter": "has:sub-issues-progress",
         "expectedSeedKeys": [k for k in issues if k in parents]},
    ]
    return {
        "mode": "offline-preview", "owner": seed["owner"], "blueprint": seed["blueprint"],
        "inventory": {repo: {"description": seed["description"], "visibility": "public",
                             "has_projects": True, "topics": seed["topics"]}},
        "project": {"title": seed["title"], "visibility": "public", "link": repo,
                    "fields": {"Status": ["Inbox", "Ready", "In progress", "In review", "Done"],
                               "Priority": ["P0", "P1", "P2", "P3"],
                               "STEAD phase": ["Specify", "Translate", "Execute", "Assess", "Deliver"],
                               "Component": [], "Size": ["XS", "S", "M", "L", "XL"],
                               "Risk": ["Low", "Moderate", "High", "Critical"]},
                    "viewDefinitions": views,
                    "views": ["Board by Status", "Table for " + milestone["title"], "Initiative roadmap"]},
        "milestone": milestone, "issues": issues,
        "completionOrder": list(graph.static_order()),
        "reviews": ["inventory PR", "production digest", "public seed and visibility", "release"],
    }


def preview(seed=SEED, backlog=BACKLOG):
    with backlog.open(encoding="utf-8-sig", newline="") as stream:
        return plan(yaml.safe_load(seed.read_text()), csv.DictReader(stream))


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--seed", type=Path, default=SEED)
    parser.add_argument("--backlog", type=Path, default=BACKLOG)
    args = parser.parse_args()
    print(json.dumps(preview(args.seed, args.backlog), indent=2, ensure_ascii=False))
