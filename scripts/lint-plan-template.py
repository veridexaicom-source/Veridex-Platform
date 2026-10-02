#!/usr/bin/env python3
"""Reject new or changed plans/phases that omit the canonical maturity model."""

from __future__ import annotations

import argparse
import re
import sys
from pathlib import Path


MATURITY_LINES = (
    "**Specified:** present in the architecture.",
    "**Coded:** substantive source exists.",
    "**Declared:** GitOps manifests exist and are reachable from a parent application.",
    "**Reconciled:** an Argo CD `Application` exists in the target cluster.",
    "**Running:** desired workloads are available and Services have ready EndpointSlices.",
    "**Verified:** the unit-specific functional and failure tests pass with retained evidence.",
)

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


def is_plan(path: Path, text: str) -> bool:
    if path.suffix.lower() != ".md" or "docs" not in path.parts:
        return False
    if path.name == "planning-standard.md":
        return False
    if path.name == "plan-and-phase-template.md":
        return True
    if any(part.lower() in EXCLUDED_PARTS for part in path.parts):
        return False
    name = path.name.lower()
    if "plan" in name or "phase" in name:
        return True
    opening = "\n".join(text.splitlines()[:60])
    return bool(re.search(r"(?im)^#(?:#)?\s+(?:phase\b|.*\bplan\b)", opening))


def check(path: Path) -> list[str]:
    try:
        text = path.read_text(encoding="utf-8")
    except (OSError, UnicodeError) as exc:
        return [f"cannot read UTF-8 document: {exc}"]
    if not is_plan(path, text):
        return []

    errors: list[str] = []
    for line in MATURITY_LINES:
        if line not in text:
            errors.append(f"missing exact maturity definition: {line}")

    headings = {
        match.group(1).strip()
        for match in re.finditer(r"(?m)^##\s+(?:\d+\.\s+)?(.+?)\s*$", text)
    }
    for heading in REQUIRED_HEADINGS:
        if heading not in headings:
            errors.append(f"missing required section: {heading}")
    return errors


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("paths", nargs="*", help="Changed files to inspect")
    args = parser.parse_args()

    failures: dict[Path, list[str]] = {}
    for raw in args.paths:
        path = Path(raw)
        if not path.is_file():
            continue
        errors = check(path)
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
        "Use docs/templates/plan-and-phase-template.md. Historical documents "
        "need not change unless they are modified or superseded.",
        file=sys.stderr,
    )
    return 1


if __name__ == "__main__":
    raise SystemExit(main())



