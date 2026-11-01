#!/usr/bin/env python3
"""Fail when a pull request marked for the app lane changes a path outside it.

Agents operating guide Section 9 (AGENTS.md, which replaced the lean operating guide Section 2B of
row O142). A pull request whose body carries
the exact marker on a line of its own, outside HTML comments, quotes and code
blocks, is in the app lane. Every changed file must sit under a lane path and
outside every excluded path. No added line may name a CI runner file or a
//go:debug, //go:linkname or cgo import line, no existing migration may change,
and no changed SQL file (read whole with PostgreSQL's quote and comment rules)
may hold a grant, role, ownership or RLS statement that its base version lacks, and the change may add no symlink, submodule or binary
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
FORBIDDEN_CONTENT = (
    "GITHUB_ENV", "GITHUB_PATH", "GITHUB_OUTPUT", "GITHUB_STEP_SUMMARY", "//go:debug", "//go:linkname",
)
# An added Go line that imports cgo, alone or in a grouped import.
CGO_IMPORT = re.compile(r'^\s*(?:import\s*\(?\s*)?"C"\s*\)?\s*(?://.*)?$')
# SQL that changes grants, roles, ownership, RLS or string parsing, all out of the lane under guide 9.4.
SQL_ACCESS = (
    r"grant|revoke|bypassrls|superuser|security\s+definer|alter\s+default\s+privileges|authorization"
    r"|(?:create|alter|drop)\s+(?:role|user|group)|alter\s+policy|to\s+public"
    r"|set\s+(?:(?:local|session)\s+)?role|session_authorization|reassign\s+owned|owner\s+to"
    r"|standard_conforming_strings|backslash_quote"
)
# A down migration may undo RLS; an up migration may not.
SQL_RLS_REMOVAL = r"drop\s+policy|disable\s+row\s+level\s+security|no\s+force\s+row\s+level\s+security"
SQL_OPEN = (
    r"|\bset_config\s*\(\s*'(?:role|session_authorization)'"
    r"|\b(?:using|with\s+check)\s*\(+\s*(?:true|1\s*=\s*1)\s*\)+"
)
FORBIDDEN_SQL = re.compile(rf"\b(?:{SQL_ACCESS}|{SQL_RLS_REMOVAL})\b{SQL_OPEN}", re.I)
FORBIDDEN_SQL_DOWN = re.compile(rf"\b(?:{SQL_ACCESS})\b{SQL_OPEN}", re.I)
# golang-migrate's file name rule (source/parse.go); the title is greedy, so the last direction wins.
MIGRATION_NAME = re.compile(r"^[0-9]+_.*\.(down|up)\..*$")
# PostgreSQL (scan.l) lets any non-ASCII character start or continue a dollar-quote tag or an identifier.
DOLLAR_TAG = re.compile(r"\$(?:[A-Za-z_\u0080-\U0010FFFF][A-Za-z0-9_\u0080-\U0010FFFF]*)?\$")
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
        if path.startswith('"'):
            found.append(f"{path}: git quotes this path (non-ASCII, quote or control character); rename it")
            continue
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
            elif path.lower().endswith(".go") and CGO_IMPORT.match(line[1:]):
                found.append(f"{path}: adds a line that imports cgo")
    return found


def is_sql(path: str) -> bool:
    # golang-migrate loads any extension from a migrations folder, so every file there counts as SQL.
    lower = path.lower()
    name = lower.rsplit("/", 1)[-1]
    return lower.endswith((".sql", ".pgsql", ".psql")) or ".sql." in name or "/migrations/" in lower


def is_down_migration(path: str) -> bool:
    match = MIGRATION_NAME.match(path.rsplit("/", 1)[-1])
    return "/migrations/" in path.lower() and bool(match) and match.group(1) == "down"


def is_word_char(ch: str) -> bool:
    return ch.isascii() and (ch.isalnum() or ch in "_$") or not ch.isascii()


def sql_code(text: str) -> str | None:
    """PostgreSQL text with comments blanked and string, identifier and dollar quotes kept as they are.

    Words inside quotes still count, so a quote cannot hide a comment marker or the reverse. Returns
    None for an unterminated quote or comment, which the caller treats as a failure.
    """
    out, i, n = [], 0, len(text)
    while i < n:
        ch, two = text[i], text[i:i + 2]
        word_before = i > 0 and is_word_char(text[i - 1])
        if two == "--":
            # PostgreSQL ends a line comment at LF or a lone CR.
            ends = [pos for pos in (text.find("\n", i), text.find("\r", i)) if pos >= 0]
            i = min(ends) if ends else n
            out.append(" ")
        elif two == "/*":
            depth, i = 1, i + 2
            while i < n and depth:
                if text[i:i + 2] == "/*":
                    depth, i = depth + 1, i + 2
                elif text[i:i + 2] == "*/":
                    depth, i = depth - 1, i + 2
                else:
                    i += 1
            if depth:
                return None
            out.append(" ")
        elif ch in "'\"":
            escapes = ch == "'" and i > 0 and text[i - 1] in "eE" and not (i > 1 and is_word_char(text[i - 2]))
            j = i + 1
            while True:
                if j >= n:
                    return None
                if escapes and text[j] == "\\":
                    j += 2
                elif text[j] == ch:
                    if text[j + 1:j + 2] == ch:
                        j += 2
                    else:
                        break
                else:
                    j += 1
            out.append(text[i:j + 1])
            i = j + 1
        elif ch == "$" and not word_before and (tag := DOLLAR_TAG.match(text, i)):
            end = text.find(tag.group(0), tag.end())
            if end < 0:
                return None
            out.append(text[i:end + len(tag.group(0))])
            i = end + len(tag.group(0))
        else:
            out.append(ch)
            i += 1
    return "".join(out)


def sql_statements(path: str, text: str) -> dict[str, tuple[str, int]] | None:
    """Each statement that holds a forbidden token, normalized, with its first token and its count."""
    code = sql_code(text)
    if code is None:
        return None
    pattern = FORBIDDEN_SQL_DOWN if is_down_migration(path) else FORBIDDEN_SQL
    found: dict[str, tuple[str, int]] = {}
    for statement in code.split(";"):
        match = pattern.search(statement)
        if match:
            key = " ".join(statement.split()).lower()
            token = " ".join(match.group(0).split()).upper()
            found[key] = (token, found.get(key, (token, 0))[1] + 1)
    return found


def show(rev: str, path: str) -> str | None:
    result = subprocess.run(["git", "show", f"{rev}:{path}"], capture_output=True)
    return result.stdout.decode("utf-8", "replace") if result.returncode == 0 else None


def sql_problems(base: str, paths: list[str]) -> list[str]:
    """Reads each changed SQL file whole at HEAD and at the base, so context lines count too.

    An existing file in a migrations folder may not change at all (released migrations are immutable,
    AGENTS.md 7.13 and the migration duty in section 1 of docs/governance/app-lane-procedures.md). In any other SQL file, every statement with a forbidden token must already
    exist, word for word, at the base, so rewriting or swapping a statement fails too.
    """
    found = []
    for path in paths:
        if path.startswith('"') or not is_sql(path):
            continue
        new, old = show("HEAD", path), show(base, path)
        if old is not None and "/migrations/" in path.lower():
            found.append(f"{path}: changes or deletes an existing migration; write a new one")
            continue
        if new is None:
            continue
        new_statements = sql_statements(path, new)
        old_statements = sql_statements(path, old or "") or {}
        if new_statements is None:
            found.append(f"{path}: SQL has an unterminated quote or comment")
            continue
        for key, (token, count) in new_statements.items():
            if count > old_statements.get(key, (token, 0))[1]:
                found.append(f"{path}: adds SQL with {token}")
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
        content = [] if args.files else (
            content_problems(args.base) + object_problems(args.base) + sql_problems(args.base, paths)
        )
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
