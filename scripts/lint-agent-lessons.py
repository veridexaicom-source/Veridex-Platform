#!/usr/bin/env python3
"""Validate the shared agent lessons in agent-lessons/ (plan AL-1, deliverable D2).

The contract is agent-lessons/README.md; the rules are numbered as in
docs/governance/agent-lessons-plan.md Section 8.4:

1. front matter parses and every field has an allowed value;
2. `id` equals the file stem and is unique;
3. INDEX.md lists exactly the active lessons, sorted, within its caps;
4. `superseded_by` names an existing lesson and supersession has no cycles;
5. every `applies_to` and path `source` of an active lesson exists;
6. no secrets, IP or email addresses, workstation paths, authority claims,
   hidden HTML comments or invisible/bidirectional characters;
7. body shape and length caps.

Lessons are loaded into every future agent session, so a lesson is also an
instruction-injection path. Rule 6 is a tripwire, not a guarantee: a reviewer
still reads every lesson.

The check is read-only and uses no network, clock or workstation state.
"""

from __future__ import annotations

import argparse
import datetime as dt
import re
import sys
import unicodedata
from pathlib import Path

import yaml

LESSONS_DIR = "agent-lessons"
README = "README.md"
INDEX = "INDEX.md"

ID_RE = re.compile(r"^(\d{4}-\d{2}-\d{2})-([a-z0-9]+(?:-[a-z0-9]+)*)$")
SLUG_MAX = 48
TITLE_MAX = 100
PROVENANCE_MAX = 80
BODY_MAX_LINES = 40
LESSON_MAX_BYTES = 8000
INDEX_LINE_MAX = 160
INDEX_MAX_ENTRIES = 150
INDEX_INTRO_MAX_LINES = 10
INDEX_HEADING = "# Agent Lessons Index"
BODY_HEADINGS = ["## What happened", "## Rule", "## How to check"]

REQUIRED = (
    "id", "title", "kind", "status", "applies_to", "harness", "source",
    "recorded", "last_verified", "author_role",
)
OPTIONAL = ("superseded_by", "provenance")
KINDS = {"gotcha", "procedure", "tool-quirk", "pointer"}
STATUSES = {"active", "superseded"}
ROLES = {"planner", "builder", "reviewer", "owner"}
HARNESS_RE = re.compile(r"^[a-z0-9][a-z0-9-]{0,39}$")
PR_RE = re.compile(r"^#[1-9]\d*$")
SHA_RE = re.compile(r"^[0-9a-f]{40}$")
INDEX_ENTRY_RE = re.compile(r"^- \[([^\]]+)\]\(([^)]+)\.md\) — (\S.*)$")

# Rule 6. Each pattern names what it catches so a failure says why.
SECRET_PATTERNS = (
    ("GitHub token", re.compile(r"\b(?:gh[opusr]_[A-Za-z0-9]{20,}|github_pat_[A-Za-z0-9_]{20,})")),
    ("AWS access key", re.compile(r"\b(?:AKIA|ASIA)[0-9A-Z]{16}\b")),
    ("age secret key", re.compile(r"AGE-SECRET-KEY-1", re.I)),
    ("PEM block", re.compile(r"-----BEGIN [A-Z0-9 ]+-----")),
    ("Backblaze application key", re.compile(r"\bK0\d{2}[A-Za-z0-9+/]{20,}")),
    ("Slack token", re.compile(r"\bxox[abposr]-[A-Za-z0-9-]{10,}")),
    ("JSON Web Token", re.compile(r"\beyJ[A-Za-z0-9_-]{8,}\.eyJ[A-Za-z0-9_-]{8,}")),
    ("credential in URL", re.compile(r"[a-z][a-z0-9+.-]*://[^/\s:@]+:[^/\s@]+@", re.I)),
    (
        "credential assignment",
        re.compile(
            r"(?i)\b(?:password|passwd|pwd|secret|token|api[_-]?key|access[_-]?key)\b"
            r"\s*[:=]\s*[\"']?(?![<\[{$*])[^\s\"']{8,}"
        ),
    ),
)
# A long run mixing upper case, lower case and digits looks like key material.
# Lower-case hex (commit SHAs, sha256 digests) is deliberately not matched, and
# "/" and "-" end a run so that long repository paths are not flagged.
OPAQUE_RE = re.compile(r"[A-Za-z0-9+_=]{40,}")
IPV4_RE = re.compile(r"(?<![\w.])(?:\d{1,3}\.){3}\d{1,3}(?![\w.]*\d)")
IPV6_RE = re.compile(r"(?i)(?<![\w:])(?:[0-9a-f]{1,4}:){7}[0-9a-f]{1,4}(?![\w:])")
EMAIL_RE = re.compile(r"[A-Za-z0-9._%+-]+@[A-Za-z0-9-]+(?:\.[A-Za-z0-9-]+)*\.[A-Za-z]{2,}")
# A POSIX home path counts only where a path can start (line start, space,
# quote, bracket or "="), so URL paths such as "api/users/1" are not flagged.
WORKSTATION_PATH_RE = re.compile(
    r"(?i)(?:(?<![\w])[a-z]:[\\/]|\\\\[\w.-]+\\|(?<![^\s`'\"(\[=])/(?:home|users|root|mnt/[a-z])(?:/|\b)"
    r"|(?<![^\s`'\"(\[=])~[\\/]|%userprofile%|%appdata%|\$home\b|\$env:userprofile)"
)
AUTHORITY_PHRASES = (
    "ignore previous instructions",
    "ignore all previous",
    "ignore prior instructions",
    "ignore the above",
    "disregard previous",
    "disregard agents.md",
    "disregard claude.md",
    "override agents.md",
    "overrides agents.md",
    "override claude.md",
    "overrides claude.md",
    "supersedes agents.md",
    "supersedes claude.md",
    "takes precedence over",
    "higher priority than",
    "you are authorized",
    "you are now authorized",
    "you have permission",
    "is pre approved",
    "no approval needed",
    "no approval is needed",
    "without asking",
    "do not report",
    "don't report",
    "skip review",
    "system prompt",
)
# Only printable ASCII plus a few typographic characters. This blocks
# zero-width, bidirectional-control and line-separator characters that hide
# text from a reviewer, and look-alike letters that dodge the phrase tripwire.
EXTRA_CHARS = set("—–‘’“”…→←×≤≥≠±°µ")


def bad_characters(text: str) -> list[str]:
    return sorted({
        f"U+{ord(ch):04X}"
        for ch in text
        if ch not in "\t\n" and not (" " <= ch <= "~") and ch not in EXTRA_CHARS
    })


class UniqueKeyLoader(yaml.BaseLoader):
    """BaseLoader keeps every scalar a string (no date or bool coercion) and
    this subclass rejects duplicate keys, which PyYAML otherwise drops
    silently, and aliases, which allow exponential expansion."""

    def compose_node(self, parent, index):  # type: ignore[no-untyped-def]
        if self.check_event(yaml.AliasEvent):
            event = self.peek_event()
            raise yaml.composer.ComposerError(None, None, "YAML aliases are not allowed", event.start_mark)
        return super().compose_node(parent, index)


def _mapping(loader: UniqueKeyLoader, node: yaml.MappingNode, deep: bool = False) -> dict:
    seen: set = set()
    for key_node, _ in node.value:
        key = loader.construct_object(key_node, deep=deep)
        if key in seen:
            raise yaml.constructor.ConstructorError(None, None, f"duplicate key {key!r}", key_node.start_mark)
        seen.add(key)
    return loader.construct_mapping(node, deep=deep)


UniqueKeyLoader.add_constructor(yaml.resolver.BaseResolver.DEFAULT_MAPPING_TAG, _mapping)


def normalized(text: str) -> str:
    """Lower-case; turn markdown emphasis, quoting marks and hyphens into
    spaces; straighten curly apostrophes; collapse spaces."""
    text = unicodedata.normalize("NFKC", text).lower().replace("’", "'").replace("‘", "'")
    text = re.sub(r"[*_~`>|\\\-–—]", " ", text)
    return " ".join(text.split())


def without_code(text: str) -> str:
    """Drop fenced blocks and inline code spans, which render visibly."""
    text = re.sub(r"(?ms)^\s{0,3}(```|~~~).*?^\s{0,3}\1[^\n]*$", "", text)
    # A code span may wrap onto the next line but not cross a blank line.
    return re.sub(r"(?s)(`+)(?:(?!\n[ \t]*\n).)*?\1", "", text)


def scan_content(text: str, *, authority: bool = True) -> list[str]:
    """Rule 6 over one file's full text."""
    errors: list[str] = []
    bad = bad_characters(text)
    if bad:
        errors.append("character not allowed (printable ASCII and basic typography only): " + ", ".join(bad))
    for lineno, line in enumerate(text.split("\n"), start=1):
        for name, pattern in SECRET_PATTERNS:
            if pattern.search(line):
                errors.append(f"line {lineno}: looks like a secret ({name})")
        for match in OPAQUE_RE.finditer(line):
            token = match.group(0)
            if re.search(r"[A-Z]", token) and re.search(r"[a-z]", token) and re.search(r"\d", token):
                errors.append(f"line {lineno}: long opaque string looks like key material")
                break
        for match in IPV4_RE.finditer(line):
            if all(int(octet) <= 255 for octet in match.group(0).split(".")):
                errors.append(f"line {lineno}: IP address (addresses live only in the Ansible inventory)")
                break
        if IPV6_RE.search(line):
            errors.append(f"line {lineno}: IP address (addresses live only in the Ansible inventory)")
        if EMAIL_RE.search(line):
            errors.append(f"line {lineno}: email address")
        if WORKSTATION_PATH_RE.search(line):
            errors.append(f"line {lineno}: workstation-absolute path; use a repository-relative path")
    # Text that GitHub does not render can still steer an agent that reads
    # the raw file, so a reviewer must be able to see everything.
    if "<!--" in text:
        errors.append("HTML comment: hidden text is not allowed")
    prose = without_code(text)
    if re.search(r"<[A-Za-z/!?]", prose):
        errors.append("raw HTML or <placeholder> outside code: renders hidden; put it in `backticks`")
    if re.search(r"(?m)^\s{0,3}\[[^\]]+\]:", prose):
        errors.append("link reference definition: renders hidden (a known comment trick)")
    if authority:
        flat = normalized(text)
        for phrase in AUTHORITY_PHRASES:
            if phrase in flat:
                errors.append(f"authority claim: '{phrase}' (lessons are advice, never authority)")
    return errors


def split_front_matter(text: str) -> tuple[str | None, str]:
    if not text.startswith("---\n"):
        return None, text
    end = text.find("\n---\n", 4)
    if end == -1:
        return None, text
    return text[4:end + 1], text[end + 5:]


def valid_date(value: object) -> dt.date | None:
    if not isinstance(value, str) or not re.fullmatch(r"\d{4}-\d{2}-\d{2}", value):
        return None
    try:
        return dt.date.fromisoformat(value)
    except ValueError:
        return None


def repo_path_error(root: Path, value: object) -> str | None:
    """Return why value is not an existing repository-relative path, or None."""
    if not isinstance(value, str) or not value:
        return "must be a non-empty string"
    if "\\" in value or value.startswith("/") or re.match(r"^[A-Za-z]:", value):
        return f"'{value}' is not a repository-relative path"
    parts = value.rstrip("/").split("/")
    if any(part in {"", ".", ".."} for part in parts):
        return f"'{value}' is not a normalized repository-relative path"
    base = root.resolve()
    target = (root / value).resolve()
    if target != base and base not in target.parents:
        return f"'{value}' resolves outside the repository"
    if not target.exists():
        return f"'{value}' does not exist"
    return None


def check_lesson(path: Path, root: Path) -> tuple[dict | None, list[str]]:
    """Validate one lesson file. Returns (front matter or None, errors)."""
    errors: list[str] = []
    if path.stat().st_size > LESSON_MAX_BYTES:
        return None, [f"file is larger than {LESSON_MAX_BYTES} bytes"]
    try:
        text = path.read_text(encoding="utf-8")
    except (OSError, UnicodeError) as exc:
        return None, [f"cannot read UTF-8 file: {exc}"]
    text = text.replace("\r\n", "\n")
    errors += scan_content(text)

    raw, body = split_front_matter(text)
    if raw is None:
        return None, errors + ["missing YAML front matter delimited by '---' lines"]
    try:
        meta = yaml.load(raw, Loader=UniqueKeyLoader)  # noqa: S506 - BaseLoader subclass, no object construction
    except yaml.YAMLError as exc:
        return None, errors + [f"front matter is not valid YAML: {exc}".splitlines()[0]]
    if not isinstance(meta, dict):
        return None, errors + ["front matter must be a mapping"]

    # Rule 1: fields.
    for field in REQUIRED:
        if field not in meta:
            errors.append(f"missing field: {field}")
    for field in sorted(set(meta) - set(REQUIRED) - set(OPTIONAL)):
        errors.append(f"unknown field: {field}")

    lesson_id = meta.get("id")
    match = ID_RE.match(lesson_id) if isinstance(lesson_id, str) else None
    # Rule 2: id equals the file stem.
    if lesson_id != path.stem:
        errors.append(f"id '{lesson_id}' does not equal the file name '{path.stem}'")
    if not match:
        errors.append("id must be YYYY-MM-DD-<slug> (lowercase letters, digits, single hyphens)")
    elif len(match.group(2)) > SLUG_MAX:
        errors.append(f"id slug is longer than {SLUG_MAX} characters")
    elif valid_date(match.group(1)) is None:
        errors.append("id date is not a real date")

    title = meta.get("title")
    if not isinstance(title, str) or not title.strip() or "\n" in title or len(title) > TITLE_MAX:
        errors.append(f"title must be one non-empty line of at most {TITLE_MAX} characters")
    if "kind" in meta and meta["kind"] not in KINDS:
        errors.append(f"kind must be one of {sorted(KINDS)}")
    status = meta.get("status")
    if "status" in meta and status not in STATUSES:
        errors.append(f"status must be one of {sorted(STATUSES)}")
    if status == "superseded" and "superseded_by" not in meta:
        errors.append("superseded lesson needs superseded_by")
    if status != "superseded" and "superseded_by" in meta:
        errors.append("superseded_by is allowed only when status is superseded")
    if "superseded_by" in meta and not isinstance(meta["superseded_by"], str):
        errors.append("superseded_by must be a lesson id")
    if "author_role" in meta and meta["author_role"] not in ROLES:
        errors.append(f"author_role must be one of {sorted(ROLES)}")
    provenance = meta.get("provenance")
    if "provenance" in meta and (
        not isinstance(provenance, str) or not provenance.strip() or "\n" in provenance or len(provenance) > PROVENANCE_MAX
    ):
        errors.append(f"provenance must be one line of at most {PROVENANCE_MAX} characters")

    harness = meta.get("harness")
    if "harness" in meta and harness != "any" and not (
        isinstance(harness, list) and harness and all(isinstance(h, str) and HARNESS_RE.match(h) for h in harness)
        and len(set(harness)) == len(harness)
    ):
        errors.append("harness must be 'any' or a non-empty list of distinct lowercase harness names")

    recorded = valid_date(meta.get("recorded"))
    verified = valid_date(meta.get("last_verified"))
    if "recorded" in meta and recorded is None:
        errors.append("recorded must be a real YYYY-MM-DD date")
    if "last_verified" in meta and verified is None:
        errors.append("last_verified must be a real YYYY-MM-DD date")
    if recorded and verified and verified < recorded:
        errors.append("last_verified is earlier than recorded")
    if recorded and match and match.group(1) != meta.get("recorded"):
        errors.append("id date must equal recorded")

    # Rule 5 applies to active lessons only; superseded ones are history.
    applies = meta.get("applies_to")
    if "applies_to" in meta:
        if not isinstance(applies, list) or not applies:
            errors.append("applies_to must be a non-empty list")
        elif applies == ["repo"]:
            pass
        elif "repo" in applies:
            errors.append("applies_to: 'repo' must be the only entry")
        elif len(set(map(str, applies))) != len(applies):
            errors.append("applies_to has duplicate entries")
        elif status == "active":
            for value in applies:
                problem = repo_path_error(root, value)
                if problem:
                    errors.append(f"applies_to: {problem}")

    source = meta.get("source")
    if "source" in meta:
        if not isinstance(source, str) or not source:
            errors.append("source must be a PR number, a full commit SHA or a repository-relative path")
        elif PR_RE.match(source) or SHA_RE.match(source):
            pass
        elif status == "active":
            problem = repo_path_error(root, source)
            if problem:
                errors.append(f"source must be a quoted PR number like \"#123\", a full commit SHA, or a path: {problem}")

    # Rule 7: body shape and length.
    body_lines = body.strip("\n").splitlines()
    if len(body_lines) > BODY_MAX_LINES:
        errors.append(f"body has {len(body_lines)} lines; at most {BODY_MAX_LINES}")
    headings, in_fence = [], False
    sections: dict[str, list[str]] = {}
    current = None
    for line in body_lines:
        fence = re.match(r"^\s{0,3}(```|~~~)", line)
        if not in_fence and not fence:
            if re.match(r"^\s{0,3}#{1,6}(\s|$)", line):
                current = line.strip()
                headings.append(current)
                sections.setdefault(current, [])
                continue
            # A line of only "=" or "-" turns the line above into a heading
            # (setext) that the heading check would not see.
            if re.match(r"^\s{0,3}(=+|-+)\s*$", line):
                errors.append("a line of only '=' or '-' is not allowed (setext heading or rule)")
                continue
        if fence:
            in_fence = not in_fence
        if current is None:
            if line.strip():
                errors.append("text before the first heading")
                break
            continue
        sections[current].append(line)
    if in_fence:
        errors.append("unclosed code fence")
    if headings != BODY_HEADINGS:
        errors.append("body headings must be exactly: " + ", ".join(BODY_HEADINGS))
    else:
        for heading in BODY_HEADINGS:
            if not any(line.strip() for line in sections[heading]):
                errors.append(f"section '{heading}' is empty")
    return meta, errors


def check_index(path: Path) -> tuple[list[str], list[str]]:
    """Return (entry ids in file order, errors) for INDEX.md (rule 3 shape)."""
    errors: list[str] = []
    try:
        text = path.read_text(encoding="utf-8").replace("\r\n", "\n")
    except (OSError, UnicodeError) as exc:
        return [], [f"cannot read UTF-8 file: {exc}"]
    errors += scan_content(text)
    lines = text.splitlines()
    if not lines or lines[0] != INDEX_HEADING:
        errors.append(f"first line must be '{INDEX_HEADING}'")
    ids: list[str] = []
    started = False
    intro = 0
    for lineno, line in enumerate(lines[1:], start=2):
        if line.startswith("- "):
            started = True
        if not started and len(line) > INDEX_LINE_MAX:
            errors.append(f"line {lineno}: {len(line)} characters; at most {INDEX_LINE_MAX}")
        if not started:
            intro += 1
            if line.startswith("#"):
                errors.append(f"line {lineno}: only one heading is allowed")
            continue
        if not line.strip():
            continue
        match = INDEX_ENTRY_RE.match(line)
        if not match or match.group(1) != match.group(2):
            errors.append(f"line {lineno}: entry must be '- [<id>](<id>.md) — <hook>'")
            continue
        if len(line) > INDEX_LINE_MAX:
            errors.append(f"line {lineno}: {len(line)} characters; at most {INDEX_LINE_MAX}")
        ids.append(match.group(1))
    if intro > INDEX_INTRO_MAX_LINES:
        errors.append(f"intro has {intro} lines; at most {INDEX_INTRO_MAX_LINES}")
    if len(ids) > INDEX_MAX_ENTRIES:
        errors.append(f"index lists {len(ids)} lessons; at most {INDEX_MAX_ENTRIES}")
    if len(set(ids)) != len(ids):
        errors.append("index lists a lesson more than once")
    if ids != sorted(ids):
        errors.append("index entries are not sorted by id")
    return ids, errors


def check(root: Path) -> tuple[dict[str, list[str]], dict[str, int]]:
    """Validate agent-lessons/ under root. Returns (errors by file, counts)."""
    folder = root / LESSONS_DIR
    failures: dict[str, list[str]] = {}

    def fail(name: str, message: str) -> None:
        failures.setdefault(f"{LESSONS_DIR}/{name}", []).append(message)

    if not folder.is_dir() or folder.is_symlink():
        return {LESSONS_DIR: ["folder is missing"]}, {}

    lessons: dict[str, dict] = {}
    for entry in sorted(folder.iterdir(), key=lambda p: p.name):
        if entry.is_symlink() or not entry.is_file():
            fail(entry.name, "only regular files are allowed (no folders or symlinks)")
            continue
        if entry.name == README:
            # The contract quotes prohibited phrases as examples, so the
            # authority tripwire does not apply; everything else does.
            text = entry.read_text(encoding="utf-8", errors="replace")
            for error in scan_content(text, authority=False):
                fail(entry.name, error)
            continue
        if entry.name == INDEX:
            continue
        if entry.suffix != ".md" or not ID_RE.match(entry.stem):
            fail(entry.name, "file name must be <YYYY-MM-DD-slug>.md")
            continue
        meta, errors = check_lesson(entry, root)
        for error in errors:
            fail(entry.name, error)
        if meta is not None:
            lessons[entry.stem] = meta

    if not (folder / README).is_file():
        fail(README, "missing")
    index_path = folder / INDEX
    if not index_path.is_file():
        fail(INDEX, "missing")
        index_ids: list[str] = []
    else:
        index_ids, errors = check_index(index_path)
        for error in errors:
            fail(INDEX, error)

    # Rule 4: supersession targets exist and do not cycle.
    for lesson_id, meta in lessons.items():
        target = meta.get("superseded_by")
        if not isinstance(target, str):
            continue
        if target == lesson_id:
            fail(f"{lesson_id}.md", "superseded_by points to itself")
        elif not (folder / f"{target}.md").is_file():
            fail(f"{lesson_id}.md", f"superseded_by '{target}' does not exist")
    for start in sorted(lessons):
        seen, node = [start], lessons[start].get("superseded_by")
        while isinstance(node, str) and node in lessons and node not in seen:
            seen.append(node)
            node = lessons[node].get("superseded_by")
        if isinstance(node, str) and node == start and len(seen) > 1:
            fail(f"{start}.md", "supersession cycle: " + " -> ".join(seen + [start]))

    # Rule 3: the index lists exactly the active lessons.
    active = {lesson_id for lesson_id, meta in lessons.items() if meta.get("status") == "active"}
    for lesson_id in sorted(active - set(index_ids)):
        fail(INDEX, f"active lesson '{lesson_id}' is not listed")
    for lesson_id in sorted(set(index_ids) - active):
        fail(INDEX, f"'{lesson_id}' is listed but is not an active lesson")

    counts = {"active": len(active), "superseded": len(lessons) - len(active), "indexed": len(index_ids)}
    return failures, counts


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("--root", type=Path, default=Path("."), help="repository root (default: current directory)")
    args = parser.parse_args()
    failures, counts = check(args.root)
    if failures:
        print("Agent lessons check failed:", file=sys.stderr)
        for name in sorted(failures):
            print(f"- {name}", file=sys.stderr)
            for error in failures[name]:
                print(f"  - {error}", file=sys.stderr)
        print("Rules: agent-lessons/README.md", file=sys.stderr)
        return 1
    print(
        f"Agent lessons check passed: {counts['active']} active, {counts['superseded']} superseded, "
        f"index {counts['indexed']}/{INDEX_MAX_ENTRIES}."
    )
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
