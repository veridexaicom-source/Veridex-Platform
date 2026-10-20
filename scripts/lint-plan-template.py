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
CANONICAL_TEMPLATE = REPO_ROOT / "docs/templates/plan-and-closure-template-v5.md"
# The standard is recognised by its exact path, never by its file name: a plan that
# merely carries the name is linted as an ordinary plan.
CANONICAL_STANDARD_PATH = (REPO_ROOT / "docs" / CANONICAL_STANDARD).resolve()
COMPATIBILITY_POINTERS = {"planning-standard.md"}
# Exact archived copies of earlier standards. They are historical records, not
# plans: the activation bundle validator pins each one by SHA-256, so the bytes
# cannot change without failing CI. Match the whole path under this repository,
# never a directory, a name pattern or a path tail, so this hides no other plan.
ARCHIVED_STANDARDS = {(REPO_ROOT / "docs/archive/plan-and-phase-standard-4.0.0.md").resolve()}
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
    opening = "\n".join(text.splitlines()[:60])
    return bool(re.search(r"(?im)^#(?:#)?\s+(?:phase\b|.*\bplan\b)", opening))


def check(path: Path, require_canonical: bool = False) -> list[str]:
    try:
        text = path.read_text(encoding="utf-8")
    except (OSError, UnicodeError) as exc:
        return [f"cannot read UTF-8 document: {exc}"]
    if not is_plan(path, text):
        return []

    text = validation_text(path, text)
    if not text:
        return ["canonical scaffold is missing or malformed"]

    errors: list[str] = []
    if require_canonical and "| Standard version |" not in text:
        errors.append("new plan must declare the canonical Standard version")
    heading_matches = list(re.finditer(r"(?m)^##\s+(?:\d+\.\s+)?(.+?)\s*$", text))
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

    canonical = "| Standard version |" in text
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
    return errors


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument(
        "--require-canonical",
        action="store_true",
        help="Require the canonical schema; use for newly added plan files",
    )
    parser.add_argument("paths", nargs="*", help="Changed files to inspect")
    args = parser.parse_args()

    failures: dict[Path, list[str]] = {}
    for raw in args.paths:
        path = Path(raw)
        if not path.is_file():
            continue
        errors = check(path, require_canonical=args.require_canonical)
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
        "Use the canonical scaffold in docs/templates/plan-and-closure-template-v5.md. Historical documents "
        "need not change unless they are modified or superseded.",
        file=sys.stderr,
    )
    return 1


if __name__ == "__main__":
    raise SystemExit(main())



