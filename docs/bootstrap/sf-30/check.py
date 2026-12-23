"""Static evidence examples only. No candidate execution or qualification."""
import hashlib
import json
from io import BytesIO
from pathlib import Path

import jsonschema

ROOT = Path(__file__).resolve().parent
MAX_EVIDENCE_BYTES = 64 * 1024


def require(ok, message):
    if not ok:
        raise ValueError(message)


def unique(pairs):
    result = dict(pairs)
    require(len(result) == len(pairs), "duplicate key")
    return result


def read(path):
    return json.loads(path.read_text(encoding="utf-8"), object_pairs_hook=unique)


def digest(value):
    encoded = json.dumps(value, sort_keys=True, separators=(",", ":")).encode()
    return hashlib.sha256(encoded).hexdigest()


def read_evidence(stream):
    raw = stream.read(MAX_EVIDENCE_BYTES + 1)
    require(len(raw) <= MAX_EVIDENCE_BYTES, "evidence exceeds 64 KiB")
    return json.loads(raw.decode("utf-8"), object_pairs_hook=unique)


def validator(name):
    schema = read(ROOT / f"{name}.schema.json")
    jsonschema.Draft202012Validator.check_schema(schema)
    return jsonschema.Draft202012Validator(schema)


run_schema = validator("run")
record_schema = validator("record")


def check_matrix(run, records):
    run_schema.validate(run)
    cases = prior if run["suite"] == "SF-30" else adoption
    require(run["definitions"] == digest(cases), "wrong suite digest")
    expected = {case["id"]: digest(case) for case in cases}
    require(len(expected) == len(cases) == len(records), "incorrect coverage")
    binding = digest(run)
    for row in records:
        record_schema.validate(row)
        require(row["runDigest"] == binding, "foreign run")
        require(row["expectation"] == expected.pop(row["caseId"], None), "unknown or duplicate case")
    require(not expected, "missing cases")


def reject(function, *args):
    try:
        function(*args)
    except (ValueError, jsonschema.ValidationError):
        return
    raise AssertionError("unexpectedly accepted invalid example")


with (ROOT / "sample-run.json").open("rb") as stream:
    sample = read_evidence(stream)
with (ROOT / "sample-record.json").open("rb") as stream:
    example = read_evidence(stream)

# Legal JSON padding changes byte length without changing the evidence or its pins.
for document in (sample, example):
    padded = json.dumps(document, separators=(",", ":")).encode().ljust(65536)
    require(read_evidence(BytesIO(padded)) == document, document["kind"])
    reject(read_evidence, BytesIO(padded + b" "))

reference = read(ROOT.parent / "sf-31/reference.json")
require(digest(reference) == "787b9d9bd840a3d64756c75f6a6fe146ada1f76614db1b0896c523901cff0161",
        "review historical reference changes separately")
require(reference["revision"] == sample["source"] and reference["tracked"] == 495, "source pin")
require(set(reference["protected"]) == {
    ".tforge/project.yaml", ".tforge/design.yaml", ".tforge/nidavellir.yaml",
    "docs/brand/forge-gold.svg", "docs/brand/forge-ink.svg",
}, "protected paths")
require(len(reference["manifests"]) == 8, "reference input count")
for pin in [*reference["protected"].values(), *reference["manifests"].values()]:
    require(len(pin) == 64 and bytes.fromhex(pin).hex() == pin, "reference digest")

prior = [item for n in range(20, 31) for item in read(ROOT.parent / f"sf-{n}/cases.json")]
adoption = read(ROOT.parent / "sf-31/cases.json")
require(len(prior) == 416 and len(adoption) == 24, "qualification counts")
require(len({c["id"] for c in prior + adoption}) == 440, "duplicate definition")
require(sample["definitions"] == digest(prior) and sample["suite"] == "SF-30", "sample suite")
require(example["verdict"] == "not_run" and example["caseId"] == prior[-1]["id"], "sample only")

for cases, run in [
    (prior, sample),
    (adoption, dict(sample, suite="SF-31", definitions=digest(adoption),
                    runId="2" * 32, prerequisite=digest("synthetic prerequisite"))),
]:
    rows = [dict(example, caseId=c["id"], expectation=digest(c), runDigest=digest(run)) for c in cases]
    if run["suite"] == "SF-30":
        require(rows[-1] == example, "stale sample")
    check_matrix(run, rows)
    reject(check_matrix, run, rows[:-1])
    reject(check_matrix, run, [rows[1]] + rows[1:])
    reject(check_matrix, dict(run, target=dict(run["target"], filesystem="other")), rows)
    reject(check_matrix, run, [dict(rows[0], expectation=digest("wrong"))] + rows[1:])

reject(check_matrix, dict(sample, suite="SF-31", prerequisite=digest("other")), rows)
reject(run_schema.validate, dict(sample, suite="SF-31"))
reject(run_schema.validate, dict(sample, version="future"))
reject(record_schema.validate, dict(example, rawPath="untrusted"))
reject(record_schema.validate, dict(example, verdict="passed", reason="matched"))
reject(record_schema.validate, dict(example, verdict="not_applicable", reason="excluded"))
artifacts = {k: digest(k) for k in ("observation", "before", "after", "trace", "review")}
for verdict, reason in [("passed", "matched"), ("blocked", "missing_control"),
                        ("failed", "unexpected_access")]:
    record_schema.validate(dict(example, verdict=verdict, reason=reason, artifacts=artifacts))
record_schema.validate(dict(example, verdict="not_applicable", reason="excluded", exclusion=digest("scope")))
print("SF-30/31 static evidence checks passed: 416 + 24 IDs, 16 rejection controls, no runtime verdict")
