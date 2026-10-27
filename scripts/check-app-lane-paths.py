#!/usr/bin/env python3
"""Fail when a pull request marked for the app lane changes a path outside it.

Lean operating guide Section 2B (row O142). A pull request whose body carries
the exact marker on a line of its own, outside HTML comments, quotes and code
blocks, is in the app lane. Every changed file must sit under a lane path and
outside every excluded path, and no added line may name a CI runner file or a
//go:debug or //go:linkname directive. A body line that starts like the marker
(any case, spacing, emphasis or format characters) but is not the exact marker
fails closed. With --require-lane, used for the readiness run from the main copy
of this script, a body without the exact marker also fails.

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
    "*.lock",
    "*.lockb",
    "*requirements*.txt",
    "*.npmrc",
    "*.yarnrc*",
    "*nginx*.conf",
    # Build, test and lint configuration that CI runs, and environment files.
    "*vite.config.*",
    "*vitest.config.*",
    "*playwright.config.*",
    "*eslint*",
    "*postcss.config.*",
    "*.golangci*",
    "*tsconfig*.json",
    "*.gitattributes",
    "*.gitmodules",
    "*/.env*",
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
    # Operator-run tools, the packages only they use, and other controls outside application code.
    "services/*/scripts/*",
    "services/*/cmd/hashpw/*",
    "services/*/cmd/generate-users/*",
    "services/*/cmd/migrate/*",
    "services/*/cmd/auditworm/*",
    "services/*/internal/wormjob/*",
    "services/*/internal/livecheck/*",
    "services/*/internal/testutil/*",
    "services/nats-jetstream/declarations/*",
    "services/nats-jetstream/internal/declarations/*",
    "schemas/ingestion/auth-claims/*",
    # Python test configuration that could reach governance tests.
    "*conftest.py",
    "*pytest.ini",
    "*setup.cfg",
    "*tox.ini",
    "*pyproject.toml",
)
# Added lines that can change another CI step's result or lower run-time or crypto behaviour.
FORBIDDEN_CONTENT = ("GITHUB_ENV", "GITHUB_PATH", "GITHUB_OUTPUT", "GITHUB_STEP_SUMMARY", "//go:debug", "//go:linkname")
COMMENT = re.compile(r"<!--.*?(?:-->|\Z)", re.DOTALL)
FENCE = re.compile(r"^\s*(`{3,}|~{3,})")
# A line that starts like the marker once case, width, format characters, emphasis and spacing are removed.
ATTEMPT = re.compile(r"^[\s<!>#*+\-]*app\s*-?\s*lane\s*[(\[]?\s*(?:operating\s*)?guide\s*2b\W*$")


def normalize(text: str) -> str:
    text = unicodedata.normalize("NFKC", text).casefold()
    text = "".join(ch for ch in text if unicodedata.category(ch) != "Cf")
    text = re.sub(r"&nbsp;|&#160;|[*_`~\\]", " ", text)
    return re.sub(r"\s+", " ", text).strip()


def body_lines(body: str) -> list[str]:
    # Markdown breaks lines only at LF (CR LF); str.splitlines would also break at U+2028 and others.
    return [line.rstrip("\r") for line in body.split("\n")]


def visible_lines(body: str) -> list[str]:
    """Lines outside HTML comments (an unclosed one runs to the end) and fenced code blocks."""
    lines, fence = [], ""
    for line in body_lines(COMMENT.sub("", body)):
        match = FENCE.match(line)
        if match:
            mark = match.group(1)
            if not fence:
                fence = mark
                continue
            if mark[0] == fence[0] and len(mark) >= len(fence):
                fence = ""
                continue
        if not fence:
            lines.append(line)
    return lines


def exact_marker(body: str) -> bool:
    # No leading whitespace, so an indented code block never counts.
    return any(line.rstrip() == MARKER for line in visible_lines(body))


def marker_attempt(body: str) -> bool:
    return any(ATTEMPT.search(normalize(line)) for line in body_lines(body))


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


def git(*args: str) -> str:
    return subprocess.run(
        ["git", "-c", "core.quotePath=true", *args], check=True, capture_output=True, text=True,
        encoding="utf-8", errors="replace",
    ).stdout


def changed_files(base: str) -> list[str]:
    return [line for line in git("diff", "--name-only", "--no-renames", base, "HEAD").splitlines() if line]


def content_problems(base: str) -> list[str]:
    # --text, --no-textconv and --no-ext-diff stop a .gitattributes "-diff", a diff driver or a binary
    # file from hiding added lines.
    out = git(
        "diff", "-U0", "--no-renames", "--no-color", "--no-ext-diff", "--no-textconv", "--text", base, "HEAD",
    )
    # File headers sit between "diff --git" and the first "@@"; every "+" line inside a hunk is content.
    found, path, in_header = [], "", False
    for line in out.split("\n"):
        if line.startswith("diff --git "):
            in_header = True
        elif line.startswith("@@"):
            in_header = False
        elif in_header:
            if line.startswith("+++ "):
                path = line[6:] if line.startswith("+++ b/") else line[4:]
        elif line.startswith("+"):
            hit = next((token for token in FORBIDDEN_CONTENT if token in line), None)
            if hit:
                found.append(f"{path}: adds a line naming {hit}")
    return found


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
        content = [] if args.files else content_problems(args.base)
    except (OSError, subprocess.CalledProcessError) as exc:
        print(f"App lane path check failed: cannot read the change: {exc}")
        return 1
    paths = [path for path in paths if path]
    if not paths:
        print("App lane path check failed: no changed files found")
        return 1
    errors = problems(paths) + content
    if errors:
        print("App lane path check failed:")
        for error in errors:
            print(f"- {error}")
        return 1
    print(f"App lane path check passed: {len(paths)} file(s).")
    return 0


if __name__ == "__main__":
    sys.exit(main())
