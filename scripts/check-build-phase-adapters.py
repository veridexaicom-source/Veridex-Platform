#!/usr/bin/env python3
"""Validate that every supported harness delegates to the universal workflow."""

from __future__ import annotations

import os
from pathlib import Path
import sys


ROOT = Path(__file__).resolve().parents[1]
STANDARD = "docs/plan-and-phase-standard.md"
WORKFLOW = "docs/build-workflow.md"
ADAPTERS = (
    ".codex/skills/build-phase/SKILL.md",
    ".claude/commands/build-phase.md",
    ".kilocode/workflows/build-phase.md",
    ".kilo/command/build-phase.md",
)


def relative_target(path: str, target: str) -> str:
    """Return the POSIX relative path from an adapter's directory to target."""
    adapter_dir = (ROOT / path).parent
    return Path(os.path.relpath(ROOT / target, adapter_dir)).as_posix()


def main() -> int:
    errors: list[str] = []

    for required in ("AGENTS.md", STANDARD, WORKFLOW, *ADAPTERS):
        if not (ROOT / required).is_file():
            errors.append(f"missing required file: {required}")

    if errors:
        print("\n".join(errors), file=sys.stderr)
        return 1

    workflow = (ROOT / WORKFLOW).read_text(encoding="utf-8")
    if "[Canonical Plan, Phase, and Unit Build Standard](plan-and-phase-standard.md)" not in workflow:
        errors.append(f"{WORKFLOW}: missing direct link to {STANDARD}")
    if "exactly one phase or unit" not in workflow:
        errors.append(f"{WORKFLOW}: missing single-phase/unit constraint")

    for adapter in ADAPTERS:
        text = (ROOT / adapter).read_text(encoding="utf-8")
        for target in (STANDARD, WORKFLOW):
            expected = relative_target(adapter, target)
            if expected not in text:
                errors.append(f"{adapter}: missing direct relative link to {target}")
        if "authoritative" not in text.lower():
            errors.append(f"{adapter}: does not declare the standard authoritative")
        if len(text.splitlines()) > 40:
            errors.append(f"{adapter}: adapter is not thin (over 40 lines)")
        if "C:\\" in text or "C:/" in text:
            errors.append(f"{adapter}: contains a workstation-specific path")

    agents = (ROOT / "AGENTS.md").read_text(encoding="utf-8")
    for target in (STANDARD, WORKFLOW):
        if f"]({target})" not in agents:
            errors.append(f"AGENTS.md: missing direct link to {target}")

    if errors:
        print("\n".join(errors), file=sys.stderr)
        return 1

    print("build-phase adapters: PASS")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
