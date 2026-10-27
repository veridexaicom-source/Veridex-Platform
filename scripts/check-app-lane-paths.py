#!/usr/bin/env python3
"""Fail when a pull request marked for the app lane changes a path outside it.

Lean operating guide Section 2B (row O142). A pull request whose body carries the
marker line is in the app lane, and every changed file must sit under a lane path
and outside every excluded path. A pull request without the marker is not checked
here: it is not in the lane, so an agent may not merge it under Section 2B.

Usage: check-app-lane-paths.py BODY_FILE (--base SHA | --files FILE)
Reads the repository only; standard library only.
"""

from __future__ import annotations

import argparse
import fnmatch
import re
import subprocess
import sys
from pathlib import Path

MARKER = "App lane (operating guide 2B)"
ALLOWED_PREFIXES = ("apps/", "services/", "schemas/ingestion/", "tests/")
# Matched with fnmatch, where "*" also crosses "/", so each pattern errs towards excluding.
EXCLUDED = (
    "*Dockerfile*",
    "*/go.mod",
    "*/go.sum",
    "*/package.json",
    "*/package-lock.json",
    "*/npm-shrinkwrap.json",
    "*/pnpm-lock.yaml",
    "*/yarn.lock",
    "services/*/scripts/*",
    "services/*/cmd/hashpw/*",
    "services/*/cmd/generate-users/*",
    "services/nats-jetstream/declarations/*",
    "schemas/ingestion/auth-claims/*",
    "*conftest.py",
    "*pytest.ini",
    "*setup.cfg",
    "*tox.ini",
    "*pyproject.toml",
    "tests/*__init__.py",
    "tests/fixtures/*",
    "tests/test_ingestion_classification_schemas.py",
)
COMMENT = re.compile(r"<!--.*?-->", re.DOTALL)


def in_lane(body: str) -> bool:
    """True when the visible body carries the marker; a marker inside an HTML comment does not count."""
    return MARKER in COMMENT.sub("", body)


def problems(paths: list[str]) -> list[str]:
    found = []
    for path in paths:
        if not path.startswith(ALLOWED_PREFIXES):
            found.append(f"{path}: outside the app lane paths")
        elif path.startswith("tests/") and not Path(path).name.startswith("test_"):
            found.append(f"{path}: only test_*.py files under tests/ are in the app lane")
        else:
            hit = next((pattern for pattern in EXCLUDED if fnmatch.fnmatchcase(path, pattern)), None)
            if hit:
                found.append(f"{path}: excluded from the app lane ({hit})")
    return found


def changed_files(base: str) -> list[str]:
    out = subprocess.run(
        ["git", "diff", "--name-only", "--no-renames", base, "HEAD"],
        check=True, capture_output=True, text=True,
    ).stdout
    return [line for line in out.splitlines() if line]


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("body_file", type=Path)
    source = parser.add_mutually_exclusive_group(required=True)
    source.add_argument("--base")
    source.add_argument("--files", type=Path)
    args = parser.parse_args()
    if not in_lane(args.body_file.read_text(encoding="utf-8")):
        print("App lane path check: not an app lane pull request.")
        return 0
    try:
        paths = args.files.read_text(encoding="utf-8").split() if args.files else changed_files(args.base)
    except (OSError, subprocess.CalledProcessError) as exc:
        print(f"App lane path check failed: cannot list changed files: {exc}")
        return 1
    if not paths:
        print("App lane path check failed: no changed files found")
        return 1
    errors = problems(paths)
    if errors:
        print("App lane path check failed:")
        for error in errors:
            print(f"- {error}")
        return 1
    print(f"App lane path check passed: {len(paths)} file(s).")
    return 0


if __name__ == "__main__":
    sys.exit(main())
