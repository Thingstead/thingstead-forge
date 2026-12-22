"""Exercise the CI validator against disposable copies of tracked files."""
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

import yaml

ROOT = Path(__file__).resolve().parents[1]


def expect_failure(root, expected):
    result = subprocess.run(
        [sys.executable, "tools/check.py"], cwd=root, capture_output=True, text=True
    )
    if result.returncode == 0 or expected not in result.stderr:
        raise AssertionError(
            f"Expected validation failure containing {expected!r}, got exit "
            f"{result.returncode}:\n{result.stderr}"
        )
    print(f"Rejected as expected: {expected}")


with tempfile.TemporaryDirectory() as directory:
    root = Path(directory)
    tracked = subprocess.check_output(["git", "ls-files", "-z"], cwd=ROOT)
    for name in tracked.decode().split("\0"):
        if name:
            if (ROOT / name).is_symlink():
                raise ValueError(f"Unexpected tracked symlink: {name}")
            target = root / name
            target.parent.mkdir(parents=True, exist_ok=True)
            shutil.copyfile(ROOT / name, target, follow_symlinks=False)

    page = root / "docs/sf-15-negative.md"
    with page.open("x") as stream:
        stream.write("[Missing guide](sf-15-missing.md#setup)\n")
    expect_failure(root, "sf-15-missing.md#setup")
    page.unlink()

    example = root / "docs/factory-spec/examples/Workspace.minimal.yaml"
    workspace = yaml.safe_load(example.read_text())
    workspace["spec"]["mode"] = "sf-15-invalid-mode"
    invalid = example.with_name("Workspace.sf-15.yaml")
    with invalid.open("x") as stream:
        yaml.safe_dump(workspace, stream)
    expect_failure(root, "ValidationError: 'sf-15-invalid-mode'")
    invalid.unlink()

    subprocess.run([sys.executable, "tools/check.py"], cwd=root, check=True)
