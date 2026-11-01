#!/usr/bin/env python3
"""Reject new or changed plans/phases that omit the canonical maturity model."""

from __future__ import annotations

import argparse
from datetime import datetime
import html
import re
import subprocess
import sys
import unicodedata
from pathlib import Path


MATURITY_LINES = (
    "**Specified:** present in the architecture.",
    "**Coded:** substantive source exists.",
    "**Declared:** GitOps manifests exist and are reachable from a parent application.",
    "**Reconciled:** an Argo CD `Application` exists in the target cluster.",
    "**Running:** desired workloads are available and Services have ready EndpointSlices.",
    "**Verified:** the unit-specific functional and failure tests pass with retained evidence.",
)
MATURITY_STATES = ("Specified", "Coded", "Declared", "Reconciled", "Running", "Verified")

REQUIRED_HEADINGS = (
    "Objective",
    "Preconditions and Dependencies",
    "Scope",
    "Processes Activated",
    "Invariants",
    "Deliverables",
    "Capability Maturity",
    "Technical Detail",
    "Failure Model",
    "Observability and SLOs",
    "Security and Privacy",
    "Migration and Compatibility",
    "Exit Gates",
    "Rollback",
    "Residual Risks and Deferred Work",
    "Evidence Manifest",
)

EXCLUDED_PARTS = {"evidence", "templates", "incidents"}
CANONICAL_STANDARD = "plan-and-phase-standard.md"
REPO_ROOT = Path(__file__).resolve().parents[1]
CANONICAL_TEMPLATE = REPO_ROOT / "docs/templates/plan-and-closure-template-v6.md"
# The standard is recognised by its exact path, never by its file name: a plan that
# merely carries the name is linted as an ordinary plan.
CANONICAL_STANDARD_PATH = (REPO_ROOT / "docs" / CANONICAL_STANDARD).resolve()
COMPATIBILITY_POINTERS = {"planning-standard.md"}
# Exact archived copies of earlier standards. They are historical records, not
# plans: the activation bundle validator pins each one by SHA-256, so the bytes
# cannot change without failing CI. Match the whole path under this repository,
# never a directory, a name pattern or a path tail, so this hides no other plan.
ARCHIVED_STANDARDS = {
    (REPO_ROOT / f"docs/archive/plan-and-phase-standard-{version}.md").resolve() for version in ("4.0.0", "5.0.0", "6.0.0", "7.0.0")
}
CANONICAL_MARKERS = (
    "| Plan ID and revision |",
    "| Standard version |",
    "| ID | Outcome | Owner/layer/path | Dependencies | Risk/auth | Gate-test owner | Tests | Maturity | Exit Gate | Evidence | IIR | Repair | Closure |",
    "| Capability | Specified | Coded | Declared | Reconciled | Running | Verified | Required | Effective | Evidence |",
    "### 8.6 IIR Delivery",
    "### 8.7 Agent-Team Charter",
    "| ID | Assertion | D/invariant | Maturity | Method | Proof class | Protected? / owner | Threshold | Evidence | Revalidation | Result |",
    "| Evidence | D/EG | Packet rev | Proof | Commit/image | Target | UTC | Captured by | Invocation | Hash/ID | Retention | Result | Limits |",
    "### Closure readiness",
)
# Standard 6.0.0 Section 1. A plan that declares 6.0.0 must also carry these; one that
# declares 5.0.0 is linted as before. A newly added plan must declare 6.0.0.
CURRENT_VERSION = "`VERIDEX-PLAN-STANDARD` 6.0.0"
V6_MARKERS = (
    "| Planner / model |",
    "| Created / revised |",
    "### Open Decisions",
    "### Closed Decisions",
)
PLANNER_MODEL = "claude-opus-5-5"
# The whole cell: an identity, then exactly the model. Review proves the model actually used.
PLANNER_VALUE = re.compile(r"[^|/\[\]`]*[^\s|/\[\]`][^|/\[\]`]* / `?claude-opus-5-5`?(?: \(Claude Opus 5\.5\))?")
UTC_TIME = r"\d{4}-\d{2}-\d{2} \d{2}:\d{2} UTC"
CREATED_REVISED = re.compile(rf"({UTC_TIME}) / ({UTC_TIME})")
DECISION_ID = re.compile(r"^PD-[1-9]\d*$")
OPTIONS_HEADER = ["Option", "What it means", "Ramifications (benefits, costs, risks, reversibility)"]
CLOSED_HEADER = ["ID", "Decision", "Chosen option", "Decided by / binding record", "Closed (UTC)"]
DELIMITER = re.compile(r":?-{3,}:?")
PLACEHOLDER = re.compile(r"\[[^\[\]\n]*\](?!\()")  # a bracketed template placeholder, not a Markdown link
TABLE_LINE = re.compile(r"^ {0,3}\|")  # GFM renders a row with up to three leading spaces
# Lines the 6.0.0 checks rely on. visible() is not CommonMark, so a line it drops may still
# render; such a plan is refused rather than linted on less than a reader sees.
V6_LINE = re.compile(
    r"^ {0,3}(?:\|[ \t]*(?:Planner[ \t]+/[ \t]+model|Created[ \t]+/[ \t]+revised|Standard[ \t]+version|PD-)"
    r"|#{2,4}[ \t]+(?:Decisions|Open Decisions|Closed Decisions|PD-)"
    r"|- (?:Decider|Needed by|Recommended):"
    r"|None (?:open|closed)\.)"
)
MAX_PLANNER_CELL = 200  # bounds the planner regex on hostile input
MAX_LINE = 2000  # a 6.0.0 field or decision line longer than this is refused before any regex
MAX_FILE = 2_000_000  # characters; a larger plan is refused before any regex runs


def cells(line: str) -> list[str]:
    return [cell.strip() for cell in line.strip().strip("|").split("|")]


def is_delimiter(row: list[str]) -> bool:
    return all(DELIMITER.fullmatch(cell) for cell in row)


def tables(block: str) -> list[tuple[list[str], list[list[str]]]]:
    """Every table in the block as (header, data rows); a table is consecutive '|' lines."""
    found: list[tuple[list[str], list[list[str]]]] = []
    run: list[list[str]] = []
    for line in [*block.splitlines(), ""]:
        if TABLE_LINE.match(line):
            run.append(cells(line))
            continue
        if len(run) >= 2 and is_delimiter(run[1]):
            found.append((run[0], [row for row in run[2:] if not is_delimiter(row)]))
        run = []
    return found


def visible(text: str) -> str:
    """The text a reader sees: HTML comments and backtick or tilde fences removed."""
    text = re.sub(r"(?s)<!--.*?(?:-->|\Z)", "", text)
    return re.sub(r"(?ms)^ {0,3}(`{3,}+|~{3,}+)[^\n]*+\n.*?(?:^ {0,3}\1[ \t]*$|\Z)", "", text)


def utc_time(value: str) -> datetime | None:
    try:
        return datetime.strptime(value, "%Y-%m-%d %H:%M UTC")
    except ValueError:
        return None


def control_values(text: str, field: str) -> list[str]:
    name = r"[ \t]+".join(re.escape(word) for word in field.split())
    row = re.compile(rf"^ {{0,3}}\|[ \t]*{name}[ \t]*\|")
    rows = [cells(line) for line in text.splitlines() if row.match(line)]
    return ["|".join(row[1:]) for row in rows]


def subsections(block: str, heading: str) -> list[str]:
    """The body of every '### heading' in the block, each up to the next level-3 heading."""
    return re.findall(rf"(?ms)^###[ \t]+{re.escape(heading)}[ \t]*$(.*?)(?=^###[ \t]|\Z)", block)


def check_open_decisions(body: str, seen: dict[str, str], errors: list[str]) -> None:
    preamble, *entries = re.split(r"(?m)^####[ \t]+", body)
    none_open = re.search(r"(?m)^None open\.[ \t]*$", preamble) is not None
    if none_open == bool(entries):
        errors.append("Open Decisions must hold either the line 'None open.' or '#### PD-<n>: question' entries, not both")
    for entry in entries:
        title, _, rest = entry.partition("\n")
        title = title.rstrip()
        match = re.fullmatch(r"(PD-[1-9]\d*):[ \t]*(\S.*)", title)
        if not match:
            errors.append(f"open decision heading must be 'PD-<n>: question': {title.strip()}")
            continue
        decision = match.group(1)
        if decision in seen:
            errors.append(f"decision {decision} appears more than once")
        seen[decision] = "open"
        if PLACEHOLDER.search(entry):
            errors.append(f"open decision {decision} still holds a template placeholder such as {PLACEHOLDER.search(entry).group(0)}")
        for field in ("Decider", "Needed by"):
            if not re.search(rf"(?m)^- {field}:[ \t]*\S", rest):
                errors.append(f"open decision {decision} must state '- {field}: ...'")
        options = [rows for header, rows in tables(rest) if header == OPTIONS_HEADER]
        if len(options) != 1:
            errors.append(f"open decision {decision} must have one options table headed | {' | '.join(OPTIONS_HEADER)} |")
            continue
        labels = [row[0] for row in options[0]]
        if len(labels) < 2:
            errors.append(f"open decision {decision} must list at least two options")
        if len(set(labels)) != len(labels):
            errors.append(f"open decision {decision} repeats an option label")
        for row in options[0]:
            if len(row) != 3 or not all(row):
                errors.append(f"open decision {decision}: option {row[0] or '?'} must fill what it means and its ramifications")
        recommended = re.findall(r"(?m)^- Recommended: Option (\S+) (?:—|--) (\S.*)$", rest)
        if len(recommended) != 1:
            errors.append(f"open decision {decision} must have one line '- Recommended: Option <label> — <reason>'")
        elif recommended[0][0] not in labels:
            errors.append(f"open decision {decision} recommends option {recommended[0][0]}, which its options table does not list")


def check_closed_decisions(body: str, seen: dict[str, str], errors: list[str]) -> None:
    if re.search(r"(?m)^####[ \t]", body):
        errors.append("Closed Decisions must not hold '####' entries; an open decision belongs under Open Decisions")
    closed = [rows for header, rows in tables(body) if header == CLOSED_HEADER]
    rows = [row for table in closed for row in table]
    none_closed = re.search(r"(?m)^None closed\.[ \t]*$", body) is not None
    if len(closed) > 1 or none_closed == bool(rows):
        errors.append(f"Closed Decisions must hold either the line 'None closed.' or one table headed | {' | '.join(CLOSED_HEADER)} | with rows, not both")
    for row in rows:
        if len(row) != 5 or not all(row):
            errors.append(f"closed decision row must fill exactly five cells: {' | '.join(row)}")
            continue
        if any(PLACEHOLDER.search(cell) for cell in row):
            errors.append(f"closed decision row still holds a template placeholder: {' | '.join(row)}")
        if not DECISION_ID.match(row[0]):
            errors.append(f"closed decision ID must be PD-<n>: {row[0]}")
        elif row[0] in seen:
            state = "as both open and closed" if seen[row[0]] == "open" else "more than once"
            errors.append(f"decision {row[0]} is listed {state}")
        seen[row[0]] = "closed"
        if utc_time(row[4]) is None:
            errors.append(f"closed decision {row[0]} must give its closed time as YYYY-MM-DD HH:MM UTC")


FIELD_FORMS = {"standard version": "Standard version", "planner / model": "Planner / model", "created / revised": "Created / revised"}
HEADING_FORMS = {
    "document control": "## Document Control",
    "decisions": "## Decisions",
    "open decisions": "### Open Decisions",
    "closed decisions": "### Closed Decisions",
}
LIST_FORMS = {"decider": "- Decider:", "needed by": "- Needed by:", "recommended": "- Recommended:"}
PLAIN_SECTIONS = ("## Document Control", "## Decisions")
HEADING_LINE = re.compile(r"^ {0,3}(#{1,6})[ \t]+([^\n]*)$")
LIST_LINE = re.compile(r"^ {0,3}[-*+][ \t]+([^\n]*)$")
SETEXT_UNDERLINE = re.compile(r"^ {0,3}(?:=+|-+)[ \t]*$")
FENCE_LINE = re.compile(r"^ {0,3}(?:`{3,}|~{3,})")
ENTITY = re.compile(r"&(?:#[0-9]+|#[xX][0-9a-fA-F]+|[A-Za-z][A-Za-z0-9]*);")


def norm(text: str) -> str:
    """What a reader takes a short piece of Markdown to say: markup, entities and spacing removed."""
    text = re.sub(r"<!--.*?-->", "", text[:MAX_LINE])
    text = unicodedata.normalize("NFKC", html.unescape(text))
    text = "".join(c for c in text if unicodedata.category(c) != "Cf")  # invisible format characters
    return " ".join(re.sub(r"[*_`\\]", "", text).split()).casefold()


def check_field_forms(raw: str) -> list[str]:
    """Every plan: a row that reads as a 6.0.0 field is spelled exactly as the template spells it."""
    errors: list[str] = []
    for number, line in enumerate(raw.splitlines(), start=1):
        if not line.lstrip(" ").startswith("|"):
            continue
        row = cells(line[:MAX_LINE])
        if len(row) < 2:
            continue
        name = norm(row[0])
        if name in FIELD_FORMS and row[0] != FIELD_FORMS[name]:
            errors.append(f"line {number}: write the field name exactly as '{FIELD_FORMS[name]}': {row[0]!r}")
        value = "|".join(row[1:])
        if name == "standard version" and "6.0.0" in norm(value) and value != CURRENT_VERSION:
            errors.append(f"line {number}: write the version exactly as {CURRENT_VERSION}: {value!r}")
    return errors


def check_plain_region(raw: str) -> list[str]:
    """A 6.0.0 plan: exact headings and list markers, and plain Markdown in Document Control and Decisions."""
    errors: list[str] = []
    lines = raw.splitlines()
    in_region = False
    for index, line in enumerate(lines):
        number = index + 1
        heading = HEADING_LINE.match(line[:MAX_LINE])
        if heading:
            title = norm(heading.group(2).rstrip(" \t#"))
            if title in HEADING_FORMS and line != HEADING_FORMS[title]:
                errors.append(f"line {number}: write the heading exactly as '{HEADING_FORMS[title]}': {line!r}")
            if re.match(r"pd-\d", title) and not re.fullmatch(r"#### PD-[1-9]\d*: \S.*", line):
                errors.append(f"line {number}: an open decision heading is exactly '#### PD-<n>: question': {line!r}")
            if len(heading.group(1)) <= 2:
                in_region = line in PLAIN_SECTIONS
        elif index + 1 < len(lines) and line.strip() and SETEXT_UNDERLINE.match(lines[index + 1]):
            title = norm(line)
            if title in HEADING_FORMS or re.match(r"pd-\d", title):
                errors.append(f"line {number}: use the template's '#' heading, not an underlined one: {line!r}")
        item = LIST_LINE.match(line[:MAX_LINE])
        if item:
            text = norm(item.group(1))
            for key, form in LIST_FORMS.items():
                if text.startswith(key + ":") and not line.startswith(form):
                    errors.append(f"line {number}: write this line starting exactly '{form}': {line!r}")
        if in_region:
            odd = [c for c in line if c not in " \t" and unicodedata.category(c) in ("Zs", "Zl", "Zp", "Cf", "Cc", "Co", "Cn")]
            if "<!--" in line or "-->" in line or FENCE_LINE.match(line) or "\\" in line or ENTITY.search(line) or odd:
                errors.append(f"line {number}: Document Control and Decisions must be plain Markdown (no HTML comments, code fences, entities, backslash escapes or unusual spaces): {line[:120]!r}")
    return errors


def hidden_v6_lines(raw: str, shown: str) -> list[str]:
    """6.0.0 field or decision lines in the file that the linter's view does not contain."""
    remaining: dict[str, int] = {}
    for line in shown.splitlines():
        if V6_LINE.match(line):
            remaining[line] = remaining.get(line, 0) + 1
    hidden: list[str] = []
    for line in raw.splitlines():
        if V6_LINE.match(line):
            if remaining.get(line, 0):
                remaining[line] -= 1
            else:
                hidden.append(line.strip())
    return hidden


def decision_index(shown: str) -> dict[str, tuple[str, str]]:
    """Every PD-<n> in the Decisions sections as id -> (open or closed, question)."""
    index: dict[str, tuple[str, str]] = {}
    for block in re.findall(r"(?ms)^##[ \t]+Decisions[ \t]*$(.*?)(?=^##[ \t]|\Z)", shown):
        for body in subsections(block, "Open Decisions"):
            for match in re.finditer(r"(?m)^####[ \t]+(PD-[1-9]\d*):[ \t]*(\S.*)$", body):
                index[match.group(1)] = ("open", match.group(2).strip())
        for body in subsections(block, "Closed Decisions"):
            for header, rows in tables(body):
                if header == CLOSED_HEADER:
                    index.update({row[0]: ("closed", row[1]) for row in rows if len(row) == 5})
    return index


def created_revised(shown: str) -> tuple[datetime, datetime] | None:
    values = control_values(shown, "Created / revised")
    match = CREATED_REVISED.fullmatch(values[0].replace("`", "")) if values else None
    times = (utc_time(match.group(1)), utc_time(match.group(2))) if match else (None, None)
    return None if None in times else times  # type: ignore[return-value]


def check_against_base(path: Path, raw: str, shown: str, base: str) -> list[str]:
    """Standard 6.0.0 Section 1 rules that need the previous revision of the same plan."""
    def git(*args: str) -> subprocess.CompletedProcess[str]:
        return subprocess.run(["git", "-C", str(REPO_ROOT), *args], capture_output=True, text=True, encoding="utf-8")

    try:
        git("--version")
    except OSError as exc:
        return [f"git is unavailable ({exc}); the 6.0.0 revision rules cannot be checked"]
    if git("rev-parse", "--verify", "--quiet", f"{base}^{{commit}}").returncode != 0:
        return [f"base revision {base} is not a commit; the 6.0.0 revision rules cannot be checked"]
    try:
        relative = path.resolve().relative_to(REPO_ROOT.resolve()).as_posix()
    except ValueError:
        return [f"{path} is outside the repository; the 6.0.0 revision rules cannot be checked"]
    if git("cat-file", "-e", f"{base}:{relative}").returncode != 0:
        return []  # added in this change: there is no earlier revision
    shown_file = git("show", f"{base}:{relative}")
    if shown_file.returncode != 0:
        return [f"cannot read {relative} at {base}: the 6.0.0 revision rules cannot be checked"]
    before = visible(without_fenced_code(shown_file.stdout))
    if not any(version == CURRENT_VERSION for version in control_values(before, "Standard version")):
        return []  # the earlier revision was not a 6.0.0 packet
    errors: list[str] = []
    versions = control_values(shown, "Standard version")
    if not versions or any(version != CURRENT_VERSION for version in versions):
        return [f"a plan that declared {CURRENT_VERSION} must keep declaring it, in visible Standard version rows only"]
    old, new = decision_index(before), decision_index(shown)
    for decision, (state, question) in old.items():
        if decision not in new:
            errors.append(f"decision {decision} was deleted; a decision moves from Open to Closed and is never removed")
        elif new[decision][1] != question:
            errors.append(f"decision {decision} changed its question; a new question needs a new PD ID")
        elif state == "closed" and new[decision][0] != "closed":
            errors.append(f"decision {decision} was closed and is open again; record a new decision instead")
    times_before, times_after = created_revised(before), created_revised(shown)
    if times_before and times_after and shown_file.stdout != raw:
        if times_after[0] != times_before[0]:
            errors.append("Created / revised: the created time must not change between revisions")
        if times_after[1] <= times_before[1]:
            errors.append("Created / revised: every revision must move the revised time forward")
    return errors


def v6_marker_present(text: str, marker: str) -> bool:
    if marker.startswith("|"):
        return bool(control_values(text, marker.strip("| ")))
    return re.search(rf"(?m)^{re.escape(marker)}[ \t]*$", text) is not None


def check_v6_values(text: str) -> list[str]:
    """Value checks for a real 6.0.0 packet; the template's placeholders get the marker checks only."""
    errors: list[str] = []
    for value in control_values(text, "Created / revised"):
        match = CREATED_REVISED.fullmatch(value.replace("`", ""))
        created, revised = (utc_time(match.group(1)), utc_time(match.group(2))) if match else (None, None)
        if created is None or revised is None:
            errors.append(f"Created / revised must be 'YYYY-MM-DD HH:MM UTC / YYYY-MM-DD HH:MM UTC' with real dates and times: {value}")
        elif revised < created:
            errors.append(f"Created / revised: the revised time is earlier than the created time: {value}")
    for value in control_values(text, "Planner / model"):
        if len(value) > MAX_PLANNER_CELL or not PLANNER_VALUE.fullmatch(value):
            errors.append(f"Planner / model must be '<planner identity> / `{PLANNER_MODEL}`' and nothing else: {value}")
    blocks = re.findall(r"(?ms)^##[ \t]+Decisions[ \t]*$(.*?)(?=^##[ \t]|\Z)", text)
    if not blocks:
        errors.append("missing required section: Decisions")
    seen: dict[str, str] = {}
    for block in blocks:
        open_parts, closed_parts = subsections(block, "Open Decisions"), subsections(block, "Closed Decisions")
        open_at = re.search(r"(?m)^###[ \t]+Open Decisions", block)
        closed_at = re.search(r"(?m)^###[ \t]+Closed Decisions", block)
        if len(open_parts) != 1 or len(closed_parts) != 1 or not open_at or not closed_at or open_at.start() > closed_at.start():
            errors.append("each Decisions section must have one Open Decisions part followed by one Closed Decisions part")
            continue
        check_open_decisions(open_parts[0], seen, errors)
        check_closed_decisions(closed_parts[0], seen, errors)
    return errors


def without_fenced_code(text: str) -> str:
    return re.sub(r"(?ms)^```[^\n]*\n.*?^```\s*$", "", text)


def scaffold_fence(template: str) -> str:
    match = re.search(r"(?ms)^```markdown\s*$\n(.*?)^```\s*$", template)
    return match.group(1) if match else ""


def is_template(path: Path) -> bool:
    # Exact path, like the standard: a plan that carries the template's name is an ordinary plan.
    return path.resolve() == CANONICAL_TEMPLATE.resolve()


def validation_text(path: Path, text: str) -> str:
    if is_template(path):
        return scaffold_fence(text)  # the scaffold is linted whenever the template itself changes
    if path.resolve() != CANONICAL_STANDARD_PATH:
        return without_fenced_code(text)
    try:
        template = CANONICAL_TEMPLATE.read_text(encoding="utf-8")
    except (OSError, UnicodeError):
        return ""
    return scaffold_fence(template)


def is_plan(path: Path, text: str) -> bool:
    if path.suffix.lower() == ".md" and path.name != "README.md" and path.resolve().parent == (REPO_ROOT / "docs" / "plans").resolve():
        return True
    if path.suffix.lower() != ".md" or "docs" not in path.parts:
        return False
    if path.name in COMPATIBILITY_POINTERS:
        return False
    if path.resolve() in ARCHIVED_STANDARDS:
        return False
    if path.resolve() == CANONICAL_STANDARD_PATH or is_template(path):
        return True
    if any(part.lower() in EXCLUDED_PARTS for part in path.parts):
        return False
    name = path.name.lower()
    if "plan" in name or "phase" in name:
        return True
    if any(line.lstrip(" ").startswith("|") and norm(cells(line[:MAX_LINE])[0]) == "standard version" for line in text[:MAX_FILE].splitlines()):
        return True
    opening = "\n".join(text.splitlines()[:60])
    return bool(re.search(r"(?im)^#{1,2}[ \t]++(?:phase\b|[^\n]*\bplan\b)", opening))


def check(path: Path, require_canonical: bool = False, base: str | None = None) -> list[str]:
    if path.is_symlink() and path.suffix.lower() == ".md" and "docs" in path.parts:
        return ["a document under docs/ must be a regular file, not a symbolic link"]
    try:
        text = path.read_text(encoding="utf-8")
    except (OSError, UnicodeError) as exc:
        return [f"cannot read UTF-8 document: {exc}"]
    if len(text) > MAX_FILE and path.suffix.lower() == ".md" and "docs" in path.parts:
        return [f"document is longer than {MAX_FILE} characters; split it"]
    if not is_plan(path, text):
        return check_against_base(path, text, visible(without_fenced_code(text)), base) if base else []

    scaffold = is_template(path) or path.resolve() == CANONICAL_STANDARD_PATH
    raw = text
    text = validation_text(path, text)
    if not text:
        return ["canonical scaffold is missing or malformed"]

    errors: list[str] = []
    shown = visible(text)  # 6.0.0 fields count only where a reader sees them
    versions = control_values(shown, "Standard version")
    current = bool(versions) and all(version == CURRENT_VERSION for version in versions)
    canonical = bool(control_values(text, "Standard version"))  # spelled as control_values reads it
    if require_canonical and not canonical:
        errors.append("new plan must declare the canonical Standard version")
    elif require_canonical and not current:
        errors.append(f"new plan must declare {CURRENT_VERSION} in every Standard version row")
    heading_matches = list(re.finditer(r"(?m)^##[ \t]+(?:\d+\.[ \t]+)?(\S(?:[^\n]*\S)?)[ \t]*$", text))
    heading_counts: dict[str, int] = {}
    for match in heading_matches:
        heading = match.group(1).strip()
        heading_counts[heading] = heading_counts.get(heading, 0) + 1
    phase_count = heading_counts.get("Objective", 0)
    if phase_count == 0:
        errors.append("missing required section: Objective")
    for heading in REQUIRED_HEADINGS:
        count = heading_counts.get(heading, 0)
        if count == 0 and heading != "Objective":
            errors.append(f"missing required section: {heading}")
        elif phase_count and count != phase_count:
            errors.append(
                f"section count mismatch: {heading} appears {count} times; Objective appears {phase_count} times"
            )

    if canonical:
        maturity_sections = re.findall(
            r"(?ms)^##\s+7\.\s+Capability Maturity\s*$(.*?)(?=^##\s+|\Z)", text
        )
        for index, body in enumerate(maturity_sections, start=1):
            rows = [
                [cell.strip() for cell in line.strip().strip("|").split("|")]
                for line in body.splitlines()
                if line.lstrip().startswith("|")
            ]
            if not any(row[:7] == ["Capability", *MATURITY_STATES] for row in rows):
                errors.append(
                    f"Capability Maturity section {index} must have a table whose header lists "
                    f"Capability and the six states in order: {', '.join(MATURITY_STATES)}"
                )
    else:
        # Plans that predate the canonical standard state the definitions once.
        for line in MATURITY_LINES:
            if line not in text:
                errors.append(f"missing exact maturity definition: {line}")

    if canonical:
        for marker in CANONICAL_MARKERS:
            if marker not in text:
                errors.append(f"canonical-standard plan missing required marker: {marker}")
    if not scaffold:
        errors.extend(check_field_forms(raw))
    for version in versions:
        if "6.0.0" in norm(version) and (not version.isascii() or unicodedata.normalize("NFKC", version) != version):
            errors.append(f"Standard version must use plain ASCII characters only: {version!r}")
    loose = [version for version in versions if "6.0.0" in version and version != CURRENT_VERSION]
    if loose:
        errors.append(f"Standard version must be exactly {CURRENT_VERSION} for a 6.0.0 plan: {loose[0]}")
    if canonical and any("6.0.0" in version for version in versions):
        for marker in V6_MARKERS:
            if not v6_marker_present(shown, marker):
                errors.append(f"6.0.0 plan missing required marker: {marker}")
        if not scaffold:
            long_lines = [line for line in raw.splitlines() if len(line) > MAX_LINE and V6_LINE.match(line[:MAX_LINE])]
            if long_lines:
                errors.append(f"6.0.0 field or decision line is longer than {MAX_LINE} characters")
                return errors
            errors.extend(check_plain_region(raw))
            for line in hidden_v6_lines(raw, shown):
                errors.append(f"6.0.0 field or decision line is hidden by an HTML comment or code fence; move it out: {line}")
            errors.extend(check_v6_values(shown))
    if base and not scaffold:
        errors.extend(check_against_base(path, raw, shown, base))
    return errors


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument(
        "--require-canonical",
        action="store_true",
        help="Require the canonical schema; use for newly added plan files",
    )
    parser.add_argument(
        "--allow-empty",
        action="store_true",
        help="Accept an empty path list (for a CI step whose changed-file list may be empty)",
    )
    parser.add_argument(
        "--base",
        default=None,
        help="Earlier revision for the 6.0.0 revision rules; CI passes the pull request base, or HEAD^ on a push",
    )
    parser.add_argument("paths", nargs="*", help="Changed files to inspect")
    args = parser.parse_args(argv)

    # A run that names no file checks nothing and would print "passed"; refuse it.
    if not args.paths and not args.allow_empty:
        print("Plan template check: no path given, so nothing was checked. "
              "Pass the file(s), or --allow-empty from a CI step whose list may be empty.",
              file=sys.stderr)
        return 2
    missing = [raw for raw in args.paths if not Path(raw).exists()]
    if missing:
        print(f"Plan template check: path not found: {', '.join(missing)}", file=sys.stderr)
        return 2

    failures: dict[Path, list[str]] = {}
    for raw in args.paths:
        path = Path(raw)
        if not path.is_file():
            continue
        errors = check(path, require_canonical=args.require_canonical, base=args.base)
        if errors:
            failures[path] = errors

    if not failures:
        print("Plan template check passed.")
        return 0

    print("Plan template check failed:", file=sys.stderr)
    for path, errors in failures.items():
        print(f"- {path}", file=sys.stderr)
        for error in errors:
            print(f"  - {error}", file=sys.stderr)
    print(
        "Use the canonical scaffold in docs/templates/plan-and-closure-template-v6.md. Historical documents "
        "need not change unless they are modified or superseded.",
        file=sys.stderr,
    )
    return 1


if __name__ == "__main__":
    raise SystemExit(main())



