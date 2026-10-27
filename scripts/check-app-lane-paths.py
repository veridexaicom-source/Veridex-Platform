#!/usr/bin/env python3
"""Fail when a pull request marked for the app lane changes a path outside it.

Lean operating guide Section 2B (row O142). A pull request whose visible body
carries the exact marker is in the app lane, and every changed file must sit
under a lane path and outside every excluded path. A body that looks like an
attempt at the marker (any case, spacing, emphasis, hidden in a comment, or with
format characters) but is not the exact visible marker fails closed. With
--require-lane, used by the merging session from the main copy of this script, a
body without the exact visible marker also fails.

Usage: check-app-lane-paths.py BODY_FILE (--base SHA | --files FILE) [--require-lane]
Reads the repository only; standard library only.
"""

from __future__ import annotations

import argparse
import fnmatch
import re
import subprocess
import sys
import unicodedata
from pathlib import Path

MARKER = "App lane (operating guide 2B)"
ALLOWED_PREFIXES = ("apps/", "services/", "schemas/ingestion/")
# Matched with fnmatch against the lower-cased path, where "*" also crosses "/",
# so each pattern errs towards excluding.
EXCLUDED = (
    # Build and dependency inputs: a change here can swap what the image runs.
    "*dockerfile*",
    "*containerfile*",
    "*.dockerignore",
    "*makefile*",
    "*/go.mod",
    "*/go.sum",
    "*go.work*",
    "*/vendor/*",
    "*/package.json",
    "*/package-lock.json",
    "*/npm-shrinkwrap.json",
    "*/pnpm-lock.yaml",
    "*/yarn.lock",
    "*.npmrc",
    "*.yarnrc*",
    "*nginx*.conf",
    # Agent instruction files and harness directories at any depth.
    "*/agents.md",
    "*/agents.override.md",
    "*/claude.md",
    "*/claude.local.md",
    "*/gemini.md",
    "*/.claude/*",
    "*/.codex/*",
    "*/.kilo/*",
    "*/.kilocode/*",
    "*/.cursor/*",
    "*/.github/*",
    # Operator-run tools, privileged runners and other controls outside application code.
    "services/*/scripts/*",
    "services/*/cmd/hashpw/*",
    "services/*/cmd/generate-users/*",
    "services/*/cmd/migrate/*",
    "services/*/cmd/auditworm/*",
    "services/nats-jetstream/declarations/*",
    "schemas/ingestion/auth-claims/*",
    # Python test configuration that could reach governance tests.
    "*conftest.py",
    "*pytest.ini",
    "*setup.cfg",
    "*tox.ini",
    "*pyproject.toml",
)
COMMENT = re.compile(r"<!--.*?-->", re.DOTALL)
# What a marker attempt looks like once case, width, format characters, emphasis and spacing are removed.
ATTEMPT = re.compile(r"app\s*-?\s*lane\s*\(\s*(?:operating\s*)?guide\s*2b")


def normalize(text: str) -> str:
    text = unicodedata.normalize("NFKC", text).casefold()
    text = "".join(ch for ch in text if unicodedata.category(ch) != "Cf")
    text = re.sub(r"&nbsp;|&#160;|[*_`~\\]", " ", text)
    return re.sub(r"\s+", " ", text)


def exact_marker(body: str) -> bool:
    return MARKER in COMMENT.sub("", body)


def marker_attempt(body: str) -> bool:
    return bool(ATTEMPT.search(normalize(body)))


def problems(paths: list[str]) -> list[str]:
    found = []
    for path in paths:
        lower = path.lower()
        if not path.startswith(ALLOWED_PREFIXES):
            found.append(f"{path}: outside the app lane paths")
            continue
        hit = next((pattern for pattern in EXCLUDED if fnmatch.fnmatchcase(lower, pattern)), None)
        if hit:
            found.append(f"{path}: excluded from the app lane ({hit})")
    return found


def changed_files(base: str) -> list[str]:
    out = subprocess.run(
        ["git", "-c", "core.quotePath=true", "diff", "--name-only", "--no-renames", base, "HEAD"],
        check=True, capture_output=True, text=True,
    ).stdout
    return [line for line in out.splitlines() if line]


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("body_file", type=Path)
    source = parser.add_mutually_exclusive_group(required=True)
    source.add_argument("--base")
    source.add_argument("--files", type=Path)
    parser.add_argument("--require-lane", action="store_true")
    args = parser.parse_args()
    body = args.body_file.read_text(encoding="utf-8")
    exact, attempt = exact_marker(body), marker_attempt(body)
    if attempt and not exact:
        print(f"App lane path check failed: the body looks like an app lane marker but is not the exact visible line {MARKER!r}")
        return 1
    if not exact:
        if args.require_lane:
            print(f"App lane path check failed: the body does not carry the visible marker {MARKER!r}")
            return 1
        print("App lane path check: not an app lane pull request.")
        return 0
    try:
        paths = args.files.read_text(encoding="utf-8").splitlines() if args.files else changed_files(args.base)
    except (OSError, subprocess.CalledProcessError) as exc:
        print(f"App lane path check failed: cannot list changed files: {exc}")
        return 1
    paths = [path for path in paths if path]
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
