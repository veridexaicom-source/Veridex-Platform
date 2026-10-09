#!/usr/bin/env python3
"""Validate that every supported harness delegates to the universal workflow.

Adapters are discovery layers only. The checks are structural: links must be
real Markdown links outside comments and code, adapters may not carry rule
vocabulary (maturity states, approval, merge, gate definitions), and the single
phase/unit rule must be stated positively.
"""

from __future__ import annotations

import os
from pathlib import Path
import re
import sys


ROOT = Path(__file__).resolve().parents[1]
STANDARD = "docs/plan-and-phase-standard.md"
WORKFLOW = "docs/build-workflow.md"
AGENTS = "AGENTS.md"
ADAPTERS = (
    ".codex/skills/build-phase/SKILL.md",
    ".claude/commands/build-phase.md",
    ".kilocode/workflows/build-phase.md",
    ".kilo/command/build-phase.md",
)
CODEX_ADAPTER = ADAPTERS[0]
CLAUDE_ADAPTER = ADAPTERS[1]

BOM = chr(0xFEFF)
MAX_ADAPTER_LINES = 40
MAX_ADAPTER_CHARS = 1500
MAX_DESCRIPTION_CHARS = 300

STATES = ("Specified", "Coded", "Declared", "Reconciled", "Running", "Verified")
# Rule vocabulary an adapter must never carry: it would redefine the standard.
ADAPTER_FORBIDDEN = re.compile(
    r"\b(?:" + "|".join(STATES) + r")\b"
    r"|maturity|approv|merg|closure|exit\s+gate|\bEG\d|\bD\d|proof\s+class"
    r"|\b(?:not|never|ignore|override|skip|waive|instead|unless|except|infer\w*|"
    r"all|any|range)\b",
    re.IGNORECASE,
)
SINGLE_UNIT = "exactly one phase or unit"
LINK = re.compile(r"\[[^\]\n]+\]\(([^)\s]+)\)")
# Workstation-specific paths: any drive letter, UNC, MSYS/WSL drive mounts,
# home directories, and user-profile variables.
LOCAL_PATH = re.compile(
    r"(?i)(?:^|[^a-z0-9])[a-z]:[\\/]"
    r"|\\\\[^\s\\]"
    r"|(?:^|[\s`(\"'])/(?:mnt/)?[a-z]/(?:users|documents)\b"
    r"|(?:^|[\s`(\"'])/(?:home|users)/"
    r"|(?:^|[\s`(\"'])~[\\/]"
    r"|%userprofile%|\$home\b|\$env:userprofile"
)
WORKFLOW_REQUIRED = (
    SINGLE_UNIT,
    "Do not accept a range, `all`, or an implicit collection of phases.",
    "`Specified`, `Coded`, `Declared`, `Reconciled`, `Running`, and `Verified`.",
    "Repository inspection and local tests cannot prove `Reconciled`, `Running`, or live `Verified`.",
    "Merge remains an owner action and requires separate authorization.",
    "must not copy or redefine the lifecycle, maturity states, evidence rules, gates, or closure semantics.",
)
WORKFLOW_FORBIDDEN = re.compile(
    r"local tests (?:may|can) prove|may be inferred|(?<!not )accept(?:s|ed)? (?:a )?ranges?",
    re.IGNORECASE,
)
AGENTS_HEADING = "## Universal Build Phase"
AGENTS_REQUIRED = (
    "act in the **Builder** role",
    "The request must identify exactly one phase or unit.",
    "must not redefine lifecycle, maturity, evidence, review, authorization, or closure requirements.",
)


def relative_target(path: str, target: str) -> str:
    """Return the POSIX relative path from an adapter's directory to target."""
    adapter_dir = (ROOT / path).parent
    return Path(os.path.relpath(ROOT / target, adapter_dir)).as_posix()


def read(path: str) -> str:
    return (ROOT / path).read_bytes().decode("utf-8").replace("\r\n", "\n")


def visible(text: str) -> str:
    """Drop HTML comments and fenced code: nothing there is binding."""
    text = re.sub(r"<!--.*?-->", " ", text, flags=re.DOTALL)
    text = re.sub(r"^(```|~~~).*?^\1[^\n]*$", " ", text, flags=re.DOTALL | re.MULTILINE)
    return text


def normalize(text: str) -> str:
    return re.sub(r"\s+", " ", text)


def split_frontmatter(text: str) -> tuple[dict[str, str] | None, str]:
    if not text.startswith("---\n"):
        return None, text
    end = text.find("\n---\n", 4)
    if end == -1:
        return None, text
    fields: dict[str, str] = {}
    for line in text[4:end].splitlines():
        key, sep, value = line.partition(":")
        if sep:
            fields[key.strip()] = value.strip()
    return fields, text[end + 5 :]


def check_adapter(path: str, errors: list[str]) -> None:
    raw = read(path)
    if raw.startswith(BOM):
        errors.append(f"{path}: starts with a byte-order mark")
    frontmatter, body = split_frontmatter(raw)

    if path == CODEX_ADAPTER:
        expected_name = Path(path).parent.name
        if frontmatter is None:
            errors.append(f"{path}: missing '---' frontmatter on line 1")
        else:
            if frontmatter.get("name") != expected_name:
                errors.append(f"{path}: frontmatter name must be '{expected_name}'")
            description = frontmatter.get("description", "")
            if not description or len(description) > MAX_DESCRIPTION_CHARS:
                errors.append(f"{path}: frontmatter description must be 1-{MAX_DESCRIPTION_CHARS} characters")
    elif frontmatter is not None:
        errors.append(f"{path}: unexpected frontmatter")

    if len(raw.splitlines()) > MAX_ADAPTER_LINES:
        errors.append(f"{path}: adapter is not thin (over {MAX_ADAPTER_LINES} lines)")
    if len(raw) > MAX_ADAPTER_CHARS:
        errors.append(f"{path}: adapter is not thin (over {MAX_ADAPTER_CHARS} characters)")
    if LOCAL_PATH.search(raw):
        errors.append(f"{path}: contains a workstation-specific path")
    if (ROOT / path).is_symlink():
        errors.append(f"{path}: must be a regular file, not a symlink")

    # Links: real Markdown links, in the required order, resolving to the contract.
    expected = [relative_target(path, t) for t in (AGENTS, STANDARD, WORKFLOW)]
    found = LINK.findall(visible(body))
    if found != expected:
        errors.append(f"{path}: links must be exactly {expected} in order, found {found}")

    prose = normalize(visible(body))
    if SINGLE_UNIT not in prose:
        errors.append(f"{path}: missing single-phase/unit constraint")
    if not re.search(r"standard is authoritative|as authoritative", prose, re.IGNORECASE):
        errors.append(f"{path}: does not declare the standard authoritative")
    if "Builder" not in prose:
        errors.append(f"{path}: does not assign the Builder role")
    if path == CLAUDE_ADAPTER and "$ARGUMENTS" not in prose:
        errors.append(f"{path}: does not pass $ARGUMENTS")

    # Rule vocabulary is checked on the raw body so it cannot hide in a comment.
    # 'authoritative' sentence words are allowed; everything else is not.
    stripped = re.sub(r"\[[^\]\n]+\]\([^)\s]+\)", " ", body)
    stripped = re.sub(r"`[^`\n]*`", " ", stripped)
    hit = ADAPTER_FORBIDDEN.search(stripped)
    if hit:
        errors.append(f"{path}: carries rule vocabulary {hit.group(0)!r}; link to the standard instead")


def check_workflow(errors: list[str]) -> None:
    raw = read(WORKFLOW)
    prose = normalize(visible(raw))
    if "[Canonical Plan, Phase, and Unit Build Standard](plan-and-phase-standard.md)" not in prose:
        errors.append(f"{WORKFLOW}: missing direct link to {STANDARD} outside comments")
    for phrase in WORKFLOW_REQUIRED:
        if phrase not in prose:
            errors.append(f"{WORKFLOW}: missing required text: {phrase!r}")
    hit = WORKFLOW_FORBIDDEN.search(prose)
    if hit:
        errors.append(f"{WORKFLOW}: contains weakening text {hit.group(0)!r}")
    if LOCAL_PATH.search(raw):
        errors.append(f"{WORKFLOW}: contains a workstation-specific path")


def check_agents(errors: list[str]) -> None:
    visible_text = visible(read(AGENTS))
    start = visible_text.find(AGENTS_HEADING)
    if start == -1:
        errors.append(f"{AGENTS}: missing '{AGENTS_HEADING}' section outside comments")
        return
    rest = visible_text[start + len(AGENTS_HEADING) :]
    nxt = re.search(r"^## ", rest, re.MULTILINE)
    section = normalize(rest[: nxt.start()] if nxt else rest)
    found = LINK.findall(section)
    if found != [WORKFLOW, STANDARD]:
        errors.append(f"{AGENTS}: build section links must be {[WORKFLOW, STANDARD]}, found {found}")
    for phrase in AGENTS_REQUIRED:
        if phrase not in section:
            errors.append(f"{AGENTS}: build section missing required text: {phrase!r}")


def main() -> int:
    errors: list[str] = []

    for required in (AGENTS, STANDARD, WORKFLOW, *ADAPTERS):
        if not (ROOT / required).is_file():
            errors.append(f"missing required file: {required}")

    if errors:
        print("\n".join(errors), file=sys.stderr)
        return 1

    check_workflow(errors)
    check_agents(errors)
    for adapter in ADAPTERS:
        check_adapter(adapter, errors)

    if errors:
        print("\n".join(errors), file=sys.stderr)
        return 1

    print("build-phase adapters: PASS")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
