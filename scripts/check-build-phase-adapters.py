#!/usr/bin/env python3
"""Validate that every supported harness delegates to the universal workflow.

Adapters are discovery layers only, so each is pinned to an exact canonical
text instead of being screened for forbidden words: any byte of drift (extra
rule, synonym, look-alike character, hidden comment, changed link) fails. The
workflow doc and AGENTS.md are pinned by SHA-256, and no other harness or
instruction file may mention build-phase. An intentional change to any pinned
file must update the pin below in the same reviewed change, which is the point.
"""

from __future__ import annotations

import hashlib
import os
from pathlib import Path
import re
import subprocess
import sys
import unicodedata


ROOT = Path(__file__).resolve().parents[1]
STANDARD = "docs/plan-and-phase-standard.md"
WORKFLOW = "docs/build-workflow.md"
AGENTS = "AGENTS.md"
CODEX_ADAPTER = ".codex/skills/build-phase/SKILL.md"
CLAUDE_ADAPTER = ".claude/commands/build-phase.md"
ADAPTERS = (CODEX_ADAPTER, CLAUDE_ADAPTER, ".kilocode/workflows/build-phase.md", ".kilo/command/build-phase.md")
# The Codex skill directory may hold nothing but its SKILL.md.
CODEX_SKILL_FILES = ("SKILL.md",)

WORKFLOW_SHA256 = "a89780d1453ad70a540dda84da269e6f58ae77da18e56244507f23c597d157fc"

STATES = (
    "- **Specified:** present in the architecture.",
    "- **Coded:** substantive source exists.",
    "- **Declared:** GitOps manifests exist and are reachable from a parent application.",
    "- **Reconciled:** an Argo CD `Application` exists in the target cluster.",
    "- **Running:** desired workloads are available and Services have ready EndpointSlices.",
    "- **Verified:** the unit-specific functional and failure tests pass with retained evidence.",
)

STANDARD_SHA256 = "ef9e624fb9f2f06acd8e7a4b3964257c979528d7c301c48871c5de002da861b3"
AGENTS_SHA256 = "fa919c43068a18252b94bc454d88a0129c49c9539655285a984a282cab113f70"
CHECKER_NAME = "scripts/check-build-phase-adapters.py"
HARNESS_DIRECTORIES = (".claude", ".codex", ".kilo", ".kilocode")
# Skipped only outside the harness directories; .git is skipped everywhere.
SKIPPED_DIRECTORIES = {"node_modules", ".worktrees", "__pycache__", ".venv", ".pytest_cache"}
# Compared case-folded. AGENTS.override.md replaces AGENTS.md for Codex, so it is forbidden outright.
INSTRUCTION_FILES = {"agents.md", "claude.md", "claude.local.md", "gemini.md"}
FORBIDDEN_FILES = {"agents.override.md"}
STRICT = False  # --strict (used by CI): a failed git ls-files is an error, not a warning
REPARSE_POINT = 0x400  # Windows junctions and other reparse points
BUILD_PHASE = re.compile(r"build[-_ ]?phase", re.IGNORECASE)
MAX_SCANNED_BYTES = 1_000_000  # larger files are an error, never skipped
STATE_SECTIONS = (
    ("lifecycle section 5", "## 5. Mandatory capability maturity", "## 6. Numbering, dependency, and register rules"),
    ("scaffold section 7", "## 7. Capability Maturity", "## 8. Technical Detail"),
)

TEMPLATES = {
    ".codex/skills/build-phase/SKILL.md": """---
name: build-phase
description: Build exactly one Veridex phase or unit through its measured Exit Gates using the repository-owned universal workflow. Use when asked to build or complete a phase/unit or run the build-phase workflow.
---

# Build Phase

Act in the `Builder` role.

Read and follow, in order:

1. [`AGENTS.md`](../../../AGENTS.md)
2. [`docs/plan-and-phase-standard.md`](../../../docs/plan-and-phase-standard.md)
3. [`docs/build-workflow.md`](../../../docs/build-workflow.md)
4. The selected governing plan and phase/unit packet.

Validate that the request identifies exactly one phase or unit before changing
files. Treat `docs/plan-and-phase-standard.md` as authoritative and this file as
a thin Codex discovery adapter. Use equivalent Codex tools for the capabilities
named by the universal workflow, preserve unrelated work, and stop at every
authorization boundary.
""",
    ".claude/commands/build-phase.md": """# build-phase

Act in the `Builder` role and build exactly one phase or unit supplied in
`$ARGUMENTS`.

Read and follow, in order:

1. [`AGENTS.md`](../../AGENTS.md)
2. [`docs/plan-and-phase-standard.md`](../../docs/plan-and-phase-standard.md)
3. [`docs/build-workflow.md`](../../docs/build-workflow.md)
4. The selected governing plan and phase/unit packet.

Validate that `$ARGUMENTS` resolves to exactly one phase or unit before changing
files. The standard is authoritative; this command is only a Claude Code
discovery and argument-passing adapter. Preserve unrelated work and stop at
every authorization boundary.
""",
    ".kilocode/workflows/build-phase.md": """# build-phase

Act in the `Builder` role and build exactly one phase or unit named by the
workflow argument.

Read and follow, in order:

1. [`AGENTS.md`](../../AGENTS.md)
2. [`docs/plan-and-phase-standard.md`](../../docs/plan-and-phase-standard.md)
3. [`docs/build-workflow.md`](../../docs/build-workflow.md)
4. The selected governing plan and phase/unit packet.

Validate that the argument resolves to exactly one phase or unit before
changing files. The standard is authoritative; this workflow is only a Kilo
Code discovery and argument-passing adapter. Preserve unrelated work and stop
at every authorization boundary.
""",
    ".kilo/command/build-phase.md": """# build-phase

Act in the `Builder` role and build exactly one phase or unit named by the
command argument.

Read and follow, in order:

1. [`AGENTS.md`](../../AGENTS.md)
2. [`docs/plan-and-phase-standard.md`](../../docs/plan-and-phase-standard.md)
3. [`docs/build-workflow.md`](../../docs/build-workflow.md)
4. The selected governing plan and phase/unit packet.

Validate that the argument resolves to exactly one phase or unit before
changing files. The standard is authoritative; this compatibility command is
only a Kilo discovery and argument-passing adapter. Preserve unrelated work and
stop at every authorization boundary.
""",
}


class ContractError(Exception):
    """A contract file could not be read as UTF-8 text."""


def relative_target(path: str, target: str) -> str:
    """Return the POSIX relative path from an adapter's directory to target."""
    adapter_dir = (ROOT / path).parent
    return Path(os.path.relpath(ROOT / target, adapter_dir)).as_posix()


def read(path: str) -> str:
    try:
        return (ROOT / path).read_bytes().decode("utf-8").replace("\r\n", "\n")
    except UnicodeDecodeError as exc:
        raise ContractError(f"{path}: is not valid UTF-8") from exc


def sha256(path: str) -> str:
    return hashlib.sha256(read(path).encode("utf-8")).hexdigest()


def check_adapter(path: str, errors: list[str]) -> None:
    if (ROOT / path).is_symlink():
        errors.append(f"{path}: must be a regular file, not a symlink")
    if read(path) != TEMPLATES[path]:
        errors.append(f"{path}: differs from the pinned adapter template (adapters are discovery layers only)")
    # The templates themselves must keep the contract links resolving.
    for target in (AGENTS, STANDARD, WORKFLOW):
        if f"]({relative_target(path, target)})" not in TEMPLATES[path]:
            errors.append(f"{path}: pinned template does not link {target}")


def check_codex_directory(errors: list[str]) -> None:
    directory = (ROOT / CODEX_ADAPTER).parent
    present = sorted(p.relative_to(directory).as_posix() for p in directory.rglob("*"))
    if present != sorted(CODEX_SKILL_FILES):
        errors.append(f"{directory.relative_to(ROOT).as_posix()}: must contain only {list(CODEX_SKILL_FILES)}, found {present}")


def squash(text: str) -> str:
    """Fold look-alike hyphens and drop invisible format characters before matching."""
    text = unicodedata.normalize("NFKC", text)
    text = "".join(ch for ch in text if unicodedata.category(ch) != "Cf")
    return re.sub("[\u2010-\u2015\u2212]", "-", text)


def mentions_build_phase(text: str) -> bool:
    return bool(BUILD_PHASE.search(squash(text)))


def is_link(path: Path) -> bool:
    """True for symlinks and Windows junctions, neither of which may be followed."""
    if path.is_symlink():
        return True
    try:
        return bool(getattr(os.lstat(path), "st_file_attributes", 0) & REPARSE_POINT)
    except OSError:
        return False


def git_listing(*args: str) -> set[str]:
    """Paths from `git ls-files`, so Git, not directory names, decides what is committed or ignored."""
    if not (ROOT / ".git").exists():
        return set()  # an export has no tracked files to miss
    try:
        out = subprocess.run(
            ["git", "-C", str(ROOT), "ls-files", "-z", *args], capture_output=True, check=True, timeout=60
        ).stdout
    except (OSError, subprocess.SubprocessError) as exc:
        if STRICT:
            raise ContractError(f"git ls-files failed ({exc.__class__.__name__}); cannot list tracked files") from exc
        print("warning: git ls-files failed; tracked and ignored paths were not consulted", file=sys.stderr)
        return set()
    return {entry for entry in out.decode("utf-8", errors="ignore").split(chr(0)) if entry}


def tracked_files() -> set[str]:
    """Git-tracked paths, so committed files inside skipped directories are still scanned."""
    return git_listing()


def ignored_directories() -> set[str]:
    """Wholly untracked, Git-ignored directories (trailing slash). A directory holding a tracked file is never listed.

    Git also applies .git/info/exclude and the user's global excludes, so a local run may skip more than CI,
    which has neither and stays the authoritative, stricter scan.
    """
    # The listing also names ignored untracked files (no trailing slash); only directories may hide a subtree.
    return {entry for entry in git_listing("--others", "--ignored", "--exclude-standard", "--directory") if entry.endswith("/")}


def check_shadow_adapters(errors: list[str]) -> None:
    """No other harness or instruction file may carry or shadow build-phase rules."""
    pinned = {(ROOT / a).resolve() for a in ADAPTERS}
    harness = {h.casefold() for h in HARNESS_DIRECTORIES}
    pinned_dirs = {parent for a in ADAPTERS for parent in (ROOT / a).resolve().parents}
    tracked = tracked_files()
    ignored = ignored_directories()
    for dirpath, dirnames, filenames in os.walk(ROOT):
        current = Path(dirpath)
        parts = current.relative_to(ROOT).parts
        in_harness = any(part.casefold() in harness for part in parts)
        kept = []
        for name in dirnames:
            directory = current / name
            relative = directory.relative_to(ROOT).as_posix()
            if name == ".git":
                continue
            under_harness = in_harness or name.casefold() in harness
            if is_link(directory):
                if under_harness:
                    errors.append(f"{relative}: symlinks and junctions are not allowed under a harness directory")
                continue  # never follow links
            if name in SKIPPED_DIRECTORIES and not under_harness and not any(
                t.startswith(relative + "/") for t in tracked
            ):
                continue
            # Ignored and untracked, so CI never sees it: a nested checkout (own .git, e.g. an agent worktree)
            # anywhere, or any such directory outside the harness directories (e.g. .tmp scratch copies).
            if (
                any((relative + "/").startswith(i) for i in ignored)
                and not any(t.startswith(relative + "/") for t in tracked)  # redundant with Git's listing, on purpose
                and (not under_harness or (directory / ".git").exists())
            ):
                continue
            if directory.resolve() not in pinned_dirs and under_harness and mentions_build_phase(relative):
                errors.append(f"{relative}: a second build-phase entry point is not allowed")
            kept.append(name)
        dirnames[:] = kept
        for name in filenames:
            candidate = current / name
            relative = candidate.relative_to(ROOT).as_posix()
            if relative == AGENTS:
                continue
            if name.casefold() in FORBIDDEN_FILES:
                errors.append(f"{relative}: this instruction file would replace or shadow the pinned AGENTS.md and is not allowed")
                continue
            is_instruction = name.casefold() in INSTRUCTION_FILES
            if not in_harness and not is_instruction:
                continue
            if is_link(candidate):
                errors.append(f"{relative}: symlinks are not allowed in harness directories or as instruction files")
                continue
            if candidate.resolve() in pinned:
                continue
            if in_harness and mentions_build_phase(relative):
                errors.append(f"{relative}: a second build-phase entry point is not allowed")
                continue
            try:
                if candidate.stat().st_size > MAX_SCANNED_BYTES:
                    errors.append(f"{relative}: larger than {MAX_SCANNED_BYTES} bytes, which cannot be scanned")
                    continue
                text = candidate.read_bytes().decode("utf-8", errors="ignore")
            except OSError as exc:
                errors.append(f"{relative}: cannot be read ({exc.__class__.__name__})")
                continue
            if mentions_build_phase(text):
                errors.append(f"{relative}: mentions build-phase; only the pinned adapters and AGENTS.md may")


def check_pinned(path: str, expected: str, errors: list[str]) -> None:
    if sha256(path) != expected:
        errors.append(f"{path}: differs from the pinned revision (update its SHA-256 in {CHECKER_NAME} in the same reviewed change)")


def section(text: str, start: str, end: str) -> str | None:
    """Return the text from the single line equal to start up to the single line equal to end."""
    lines = text.split("\n")
    if lines.count(start) != 1 or lines.count(end) != 1:
        return None
    first, last = lines.index(start), lines.index(end)
    return "\n".join(lines[first:last]) + "\n" if first < last else None


def check_standard(errors: list[str]) -> None:
    text = read(STANDARD)
    if "<!--" in text:
        errors.append(f"{STANDARD}: HTML comments are not allowed (they can hide or disable definitions)")
    block = "\n".join(STATES) + "\n"
    for label, start, end in STATE_SECTIONS:
        body = section(text, start, end)
        if body is None:
            errors.append(f"{STANDARD}: {label} must have exactly one '{start}' and one '{end}' heading, in order")
        elif body.count(block) != 1:
            errors.append(f"{STANDARD}: {label} must contain the six maturity-state definitions exactly once")
    for line in STATES:
        prefix = line.split(":**")[0] + ":**"
        if len(re.findall("^" + re.escape(prefix), text, re.MULTILINE)) != len(STATE_SECTIONS):
            errors.append(f"{STANDARD}: '{prefix}' must be defined exactly {len(STATE_SECTIONS)} times, found elsewhere or missing")


CHECKS = (
    lambda errors: check_pinned(WORKFLOW, WORKFLOW_SHA256, errors),
    lambda errors: check_pinned(AGENTS, AGENTS_SHA256, errors),
    lambda errors: check_pinned(STANDARD, STANDARD_SHA256, errors),
    check_standard,
    check_codex_directory,
    check_shadow_adapters,
    *[(lambda errors, a=a: check_adapter(a, errors)) for a in ADAPTERS],
)


def main(argv: list[str] | None = None) -> int:
    global STRICT
    args = [] if argv is None else argv
    if args not in ([], ["--strict"]):
        print("usage: check-build-phase-adapters.py [--strict]", file=sys.stderr)
        return 2
    STRICT = args == ["--strict"]
    errors: list[str] = []

    for required in (AGENTS, STANDARD, WORKFLOW, *ADAPTERS):
        if not (ROOT / required).is_file():
            errors.append(f"missing required file: {required}")

    if errors:
        print("\n".join(errors), file=sys.stderr)
        return 1

    for check in CHECKS:
        try:
            check(errors)
        except ContractError as exc:
            errors.append(str(exc))

    if errors:
        print("\n".join(errors), file=sys.stderr)
        return 1

    print("build-phase adapters: PASS")
    return 0


if __name__ == "__main__":
    raise SystemExit(main(sys.argv[1:]))
