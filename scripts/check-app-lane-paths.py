#!/usr/bin/env python3
"""Fail when a pull request marked for the app lane changes a path outside it.

Lean operating guide Section 2B (row O142). A pull request whose body carries
the exact marker on a line of its own, outside HTML comments, quotes and code
blocks, is in the app lane. Every changed file must sit under a lane path and
outside every excluded path. No added line may name a CI runner file or a
//go:debug or //go:linkname directive, no added SQL (a .sql file or any file in
a migrations folder, comments removed) may change grants, roles, ownership or
RLS, and the change may add no symlink, submodule or binary
file other than an image or font. A body line that starts like the marker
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
    "*requirements*",
    "*pipfile*",
    "*.npmrc",
    "*.yarnrc*",
    "*nginx*",
    "*.conf",
    "*.conf.*",
    # Build, test and lint configuration that CI runs, and environment files.
    "*.config.*",
    "*.workspace.*",
    "*eslint*",
    "*prettier*",
    "*/.*rc",
    "*/.*rc.*",
    "*/.pnpmfile*",
    "*/.nvmrc",
    "*/.node-version",
    "*/.go-version",
    "*/.tool-versions",
    "*.golangci*",
    "*tsconfig*.json",
    "*.gitattributes",
    "*.gitmodules",
    "*/.env*",
    # Native code, assembly and prebuilt objects: go build links them and a binary cannot be reviewed.
    "*.c",
    "*.h",
    "*.cc",
    "*.cpp",
    "*.s",
    "*.syso",
    "*.o",
    "*.a",
    "*.so",
    "*.dll",
    "*.dylib",
    "*.cxx",
    "*.hxx",
    "*.for",
    "*.f90",
    "*.hpp",
    "*.hh",
    "*.m",
    "*.sx",
    "*.swig",
    "*.swigcxx",
    "*.f",
    "*.wasm",
    "*.node",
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
# Added SQL that changes grants, roles, ownership or RLS, all out of the lane under guide 2B.2.
SQL_ACCESS = (
    r"grant|revoke|bypassrls|superuser|security\s+definer|alter\s+default\s+privileges"
    r"|(?:create|alter|drop)\s+(?:role|user|group)|alter\s+policy"
    r"|set\s+(?:(?:local|session)\s+)?role|session\s+authorization|reassign\s+owned|owner\s+to"
)
# A down migration may undo the RLS that its own up migration added to a new table.
SQL_RLS_REMOVAL = r"drop\s+policy|disable\s+row\s+level\s+security|no\s+force\s+row\s+level\s+security"
SQL_OPEN_POLICY = r"|\b(?:using|with\s+check)\s*\(\s*true\s*\)"
FORBIDDEN_SQL = re.compile(rf"\b(?:{SQL_ACCESS}|{SQL_RLS_REMOVAL})\b{SQL_OPEN_POLICY}", re.I)
FORBIDDEN_SQL_DOWN = re.compile(rf"\b(?:{SQL_ACCESS})\b{SQL_OPEN_POLICY}", re.I)
# git file modes that point outside the change: a symlink can name an excluded path, a gitlink another repository.
LINK_MODES = {"120000": "symlink", "160000": "submodule (gitlink)"}
# Binary files a reviewer can judge by eye; any other binary fails.
BINARY_ALLOWED = (".png", ".jpg", ".jpeg", ".gif", ".webp", ".avif", ".ico", ".woff", ".woff2", ".ttf", ".otf")
COMMENT = re.compile(r"<!--.*?(?:-->|\Z)", re.DOTALL)
# CommonMark: a fence opens with at most three spaces of indent and closes only on a bare fence line.
FENCE_OPEN = re.compile(r"^ {0,3}(`{3,}|~{3,})")
FENCE_CLOSE = re.compile(r"^ {0,3}(`{3,}|~{3,})[ \t]*$")
# CommonMark HTML blocks of types 1 to 5, which run to their end marker and can hide text.
HTML_BLOCKS = (
    (re.compile(r"^ {0,3}<(?:script|pre|style|textarea)(?:[\s>]|$)", re.I), re.compile(r"</(?:script|pre|style|textarea)>", re.I)),
    (re.compile(r"^ {0,3}<!--"), re.compile(r"-->")),
    (re.compile(r"^ {0,3}<\?"), re.compile(r"\?>")),
    (re.compile(r"^ {0,3}<![A-Za-z]"), re.compile(r">")),
    (re.compile(r"^ {0,3}<!\[CDATA\["), re.compile(r"\]\]>")),
)
# A line that starts like the marker once case, width, format characters, emphasis and spacing are removed.
ATTEMPT = re.compile(r"^[\s<!>#*+\-]*app\s*-?\s*lane\s*[(\[]?\s*(?:operating\s*)?guide\s*2b\W*$")


def normalize(text: str) -> str:
    text = unicodedata.normalize("NFKC", text).casefold()
    text = "".join(ch for ch in text if unicodedata.category(ch) != "Cf")
    text = re.sub(r"&nbsp;|&#160;|[*_`~\\]", " ", text)
    return re.sub(r"\s+", " ", text).strip()


def body_lines(body: str) -> list[str]:
    # Markdown breaks lines at LF, CR LF and a lone CR only; str.splitlines would also break at U+2028.
    return re.split(r"\r\n|\r|\n", body)


def visible_lines(body: str) -> list[str]:
    """Lines outside HTML comments (an unclosed one runs to the end), fenced code and hiding HTML blocks."""
    lines, fence, html_end = [], "", None
    for line in body_lines(COMMENT.sub("", body)):
        if fence:
            match = FENCE_CLOSE.match(line)
            if match and match.group(1)[0] == fence[0] and len(match.group(1)) >= len(fence):
                fence = ""
            continue
        if html_end:
            if html_end.search(line):
                html_end = None
            continue
        match = FENCE_OPEN.match(line)
        if match:
            fence = match.group(1)
            continue
        block = next((end for start, end in HTML_BLOCKS if start.match(line)), None)
        if block:
            if not block.search(line):
                html_end = block
            continue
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
    # Bytes, decoded here: text mode would turn a lone CR into a line break and hide what follows it.
    return subprocess.run(
        ["git", "-c", "core.quotePath=true", *args], check=True, capture_output=True,
    ).stdout.decode("utf-8", "replace")


def changed_files(base: str) -> list[str]:
    return [line for line in git("diff", "--name-only", "--no-renames", base, "HEAD").split("\n") if line]


def object_problems(base: str) -> list[str]:
    """Symlinks, submodules and binary files other than images and fonts."""
    found = []
    for line in git("diff", "--raw", "--no-renames", "--no-abbrev", base, "HEAD").split("\n"):
        if not line.startswith(":"):
            continue
        meta, _, path = line.partition("\t")
        new_mode = meta.split()[1]
        if new_mode in LINK_MODES:
            found.append(f"{path}: adds or changes a {LINK_MODES[new_mode]}")
    for line in git("diff", "--numstat", "--no-renames", "--no-textconv", base, "HEAD").split("\n"):
        added, _, rest = line.partition("\t")
        removed, _, path = rest.partition("\t")
        if added == "-" and removed == "-" and not path.lower().endswith(BINARY_ALLOWED):
            found.append(f"{path}: adds or changes a binary file")
    return found


def content_problems(base: str) -> list[str]:
    # --text, --no-textconv and --no-ext-diff stop a .gitattributes "-diff", a diff driver or a binary
    # file from hiding added lines.
    out = git(
        "diff", "-U0", "--no-renames", "--no-color", "--no-ext-diff", "--no-textconv", "--text", base, "HEAD",
    )
    # File headers sit between "diff --git" and the first "@@"; every "+" line inside a hunk is content.
    found, path, in_header = [], "", False
    sql: dict[str, list[str]] = {}
    for line in out.split("\n"):
        if line.startswith("diff --git "):
            in_header = True
        elif line.startswith("@@"):
            in_header = False
        elif in_header:
            if line.startswith("+++ "):
                # git ends the header with a TAB when the path holds a space.
                path = (line[6:] if line.startswith("+++ b/") else line[4:]).rstrip("\t")
        elif line.startswith("+"):
            hit = next((token for token in FORBIDDEN_CONTENT if token in line), None)
            if hit:
                found.append(f"{path}: adds a line naming {hit}")
            if is_sql(path):
                sql.setdefault(path, []).append(line[1:])
    for sql_path, lines in sql.items():
        # All added lines of a file together, comments removed, so a token split over lines still matches.
        pattern = FORBIDDEN_SQL_DOWN if ".down." in sql_path.lower().rsplit("/", 1)[-1] else FORBIDDEN_SQL
        match = pattern.search(strip_sql_comments("\n".join(lines)))
        if match:
            found.append(f"{sql_path}: adds SQL with {' '.join(match.group(0).split()).upper()}")
    return found


def is_sql(path: str) -> bool:
    # golang-migrate loads any extension from a migrations folder, so every file there counts as SQL.
    lower = path.lower()
    return lower.endswith(".sql") or "/migrations/" in lower


def strip_sql_comments(text: str) -> str:
    """Removes -- and /* */ comments; string literals stay, so a word inside one still trips the check."""
    text = re.sub(r"/\*.*?(?:\*/|\Z)", " ", text, flags=re.S)
    return re.sub(r"--[^\n]*", " ", text)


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
        content = [] if args.files else content_problems(args.base) + object_problems(args.base)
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
