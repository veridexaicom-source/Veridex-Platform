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

FULL_REQUIRED_HEADINGS = (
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
REQUIRED_HEADINGS = FULL_REQUIRED_HEADINGS
COMPACT_REQUIRED_HEADINGS = (
    "Objective and Scope",
    "Preconditions and Invariants",
    "Deliverables",
    "Capability Maturity",
    "Failure, Security, Risks, and Rollback",
    "Exit Gates",
    "Evidence Manifest",
)

EXCLUDED_PARTS = {"evidence", "templates", "incidents"}
CANONICAL_STANDARD = "plan-and-phase-standard.md"
COMPATIBILITY_POINTERS = {"planning-standard.md", "plan-and-phase-template.md"}
FULL_CANONICAL_MARKERS = (
    "| Plan ID |",
    "| Standard version |",
    "| ID | Outcome | Type | Owner | Repository path | Depends on | Risk tier | Model class | Gate-test owner | Tests | Maturity transition | Exit Gate | Evidence | Rollback | Closure condition |",
    "| Capability | Specified | Coded | Declared | Reconciled | Running | Verified | Required state | Effective maturity | Evidence |",
    "### 8.6 Immutable, Idempotent, and Repeatable Delivery",
    "### 8.7 Agent-Team Loop Charter",
    "| ID | Assertion | D/invariant | Maturity transition | Method/command | Proof class | Pass threshold | Evidence | Validity/revalidation triggers | Result |",
    "| Evidence | D/EG | Plan revision | Proof class | Tested commit | Image digest | Target identity | UTC window | Captured by | Commands | SHA-256/immutable ID | Retention | Result | Limitations |",
    "### Closure Readiness and Verdict Reference",
)
CANONICAL_MARKERS = FULL_CANONICAL_MARKERS
COMPACT_CANONICAL_MARKERS = (
    "| Profile | `Compact` |",
    "| Compact admission | `PASS`",
    "| Risk tier |",
    "| Agent-Team profile |",
    "| Protected-path review |",
    "| Parent identifiers |",
    "### Compact Loop Charter",
    "### Compact Admission Checklist",
    "| ID | Outcome | Owner | Type/path | Dependencies | Tests | Maturity transition | Exit Gate | Evidence | Rollback | Closure condition |",
    "| Capability | Applicable chain | Required state | Effective maturity | N/A states and reason | Evidence |",
    "| ID | Assertion | D/invariant | Maturity transition | Method/command | Proof class | Pass threshold | Evidence | Validity/revalidation triggers | Result |",
    "Evidence Context:",
    "| Evidence | D/EG | Context | Proof class | Commands | SHA-256/immutable ID | Result | Limitations/overrides |",
)
COMPACT_ADMISSION = {
    "Deliverables": "One",
    "Rollback boundaries": "One",
    "New architecture": "No",
    "Trust-boundary change": "No",
    "Migration": "No",
    "Durable-state transition": "No",
    "Destructive operation": "No",
    "Material cross-service contract": "No",
    "Dependencies at required maturity": "Yes",
    "Tier A impact (Section 14)": "No",
}


STATES = ("Specified", "Coded", "Declared", "Reconciled", "Running", "Verified")
CONTEXT_FIELDS = (
    "plan revision",
    "tested commit",
    "image digest",
    "target identity",
    "UTC window",
    "captured by",
    "retention",
)
EMPTY_REASONS = {"", "n/a", "na", "none", "tbd", "todo", "-", "unknown"}


def rows_of(text: str, label: str) -> list[str]:
    """Every table line whose first cell is label."""
    return re.findall(rf"(?m)^\| {re.escape(label)} \|.*$", text)


def cell_of(row: str) -> str:
    return row.split("|")[2].strip()


def section_between(text: str, start: str, stop: str) -> str:
    """The text after the single heading line equal to start, up to the next line beginning with stop or the end."""
    match = re.search(rf"(?ms)^{re.escape(start)}[ \t]*$(.*?)(?=^{re.escape(stop)}|\Z)", text)
    return match.group(1) if match else ""


def table_cells(block: str, header_starts: str) -> list[list[str]]:
    lines = block.splitlines()
    for index, line in enumerate(lines):
        if line.startswith(header_starts):
            rows = []
            for row in lines[index + 2 :]:
                if not row.startswith("|"):
                    break
                rows.append([c.strip() for c in row.strip().strip("|").split("|")])
            return rows
    return []


def compact_errors(text: str) -> list[str]:
    errors: list[str] = []
    for label in ("Profile", "Standard version", "Risk tier", "Agent-Team profile", "Compact admission", "Protected-path review", "Parent identifiers"):
        if len(rows_of(text, label)) != 1:
            errors.append(f"compact profile requires exactly one '{label}' row")
    version = re.search(r"(?m)^\| Standard version \| `VERIDEX-PLAN-STANDARD` (\d+)\.\d+\.\d+", text)
    if not version or int(version.group(1)) < 3:
        errors.append("compact profile requires a Standard version row naming VERIDEX-PLAN-STANDARD 3.0.0 or later")
    admission = rows_of(text, "Compact admission")
    if len(admission) == 1 and not re.fullmatch(r"\| Compact admission \| `PASS`( — .+)? \|", admission[0]):
        errors.append("compact profile requires a PASS admission decision")
    checklist = section_between(text, "### Compact Admission Checklist", "#")
    for condition, expected in COMPACT_ADMISSION.items():
        total = rows_of(text, condition)
        inside = rows_of(checklist, condition)
        if len(total) != 1 or len(inside) != 1:
            errors.append(f"compact admission requires exactly one {condition} row inside the checklist")
        elif not re.match(rf"\| {re.escape(condition)} \| `{expected}` \|", inside[0]):
            errors.append(f"compact admission requires {condition} = {expected}")
    if not re.search(r"(?m)^\| Risk tier \| `[BC]` \|$", text):
        errors.append("compact profile requires Risk tier `B` or `C`; Tier A requires the full profile")
    protected = rows_of(text, "Protected-path review")
    if len(protected) == 1:
        decision = cell_of(protected[0]).strip("`")
        match = re.fullmatch(r"(Independent|N/A): (.+)", decision)
        if not match or "[" in decision or match.group(2).strip().lower().strip("`") in EMPTY_REASONS:
            errors.append("protected-path compact admission requires 'Independent: <reference>' or 'N/A: <reason>'")

    maturity = section_between(text, "## 4. Capability Maturity", "## ")
    capabilities = table_cells(maturity, "| Capability |")
    if not capabilities:
        errors.append("compact maturity table has no capability rows")
    for row in capabilities:
        if len(row) != 6:
            errors.append(f"compact maturity row must have 6 columns: {row[0] if row else ''}")
            continue
        name, chain_cell, required, effective, omitted_cell, _evidence = row
        chain = [state for state in STATES if re.search(rf"\b{state}\b", chain_cell)]
        positions = [chain_cell.index(state) for state in chain]
        listed = "(?:" + "|".join(STATES) + ")"
        if not re.fullmatch(listed + r"(?:\s*(?:,|→|->)\s*" + listed + ")*", chain_cell) or positions != sorted(positions):
            errors.append(f"{name}: applicable chain must list the applicable states in order")
        omitted = [state for state in STATES if state not in chain]
        if omitted:
            for state in omitted:
                reason = re.search(rf"\b{state}\b\s*:\s*([^;]*)", omitted_cell)
                if not reason or "[" in reason.group(1) or reason.group(1).strip().lower().strip("`") in EMPTY_REASONS:
                    errors.append(f"{name}: N/A states and reason must name omitted state {state} with a reason")
        elif omitted_cell.strip("` ") != "None":
            errors.append(f"{name}: N/A states and reason must be `None` when every state applies")
        for label, value in (("Required state", required), ("Effective maturity", effective)):
            used = [state for state in omitted if re.search(rf"\b{state}\b", value)]
            if used:
                errors.append(f"{name}: {label} cites {used[0]}, which is marked N/A (an N/A is not proof)")

    evidence = section_between(text, "## 7. Evidence Manifest", "## ")
    contexts = re.findall(r"(?m)^Evidence Context:.*$", text)
    context_id = ""
    if len(contexts) != 1:
        errors.append("compact profile requires exactly one single-line 'Evidence Context:' declaration")
    else:
        body = contexts[0][len("Evidence Context:") :].strip()
        head, _, fields = body.partition(" — ")
        context_id = head.strip().strip("`")
        if not context_id or "[" in context_id:
            errors.append("Evidence Context must declare a concrete context ID")
        for field in CONTEXT_FIELDS:
            value = re.search(rf"{re.escape(field)}=([^;]*)", fields)
            if not value or "[" in value.group(1) or value.group(1).strip().lower().strip("`") in EMPTY_REASONS - {"n/a", "na"}:
                errors.append(f"Evidence Context is missing a value for {field}")
    evidence_rows = table_cells(evidence, "| Evidence |")
    if not evidence_rows:
        errors.append("compact evidence manifest has no evidence rows")
    for row in evidence_rows:
        if len(row) != 8:
            errors.append("compact evidence row must have 8 columns")
        elif context_id and row[2].strip("` ") != context_id:
            errors.append(f"evidence row cites unresolved context '{row[2]}' (declared: {context_id})")
    return errors


def without_fenced_code(text: str) -> str:
    return re.sub(r"(?ms)^```[^\n]*\n.*?^```\s*$", "", text)


def scaffold_text(text: str, heading: str) -> str:
    section = text.split(heading, 1)
    if len(section) != 2:
        return ""
    match = re.search(r"(?ms)^```markdown\s*$\n(.*?)^```\s*$", section[1])
    return match.group(1) if match else ""


def validation_text(path: Path, text: str) -> str:
    if path.name != CANONICAL_STANDARD:
        return without_fenced_code(text)
    return scaffold_text(text, "### 12.1 Full canonical scaffold")


def profile(text: str) -> str:
    return "compact" if re.search(r"(?m)^\| Profile \| `Compact` \|$", text) else "full"


def is_plan(path: Path, text: str) -> bool:
    if path.suffix.lower() != ".md" or "docs" not in path.parts:
        return False
    if path.name in COMPATIBILITY_POINTERS:
        return False
    if path.name == CANONICAL_STANDARD:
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

    original = text
    text = validation_text(path, text)
    if not text:
        return ["canonical scaffold is missing or malformed"]

    errors: list[str] = []
    selected_profile = profile(text)
    required_headings = COMPACT_REQUIRED_HEADINGS if selected_profile == "compact" else FULL_REQUIRED_HEADINGS
    markers = COMPACT_CANONICAL_MARKERS if selected_profile == "compact" else FULL_CANONICAL_MARKERS
    if require_canonical and "| Standard version |" not in text:
        errors.append("new plan must declare the canonical Standard version")
    heading_matches = list(re.finditer(r"(?m)^##\s+(?:\d+\.\s+)?(.+?)\s*$", text))
    heading_counts: dict[str, int] = {}
    for match in heading_matches:
        heading = match.group(1).strip()
        heading_counts[heading] = heading_counts.get(heading, 0) + 1
    objective_heading = "Objective and Scope" if selected_profile == "compact" else "Objective"
    phase_count = heading_counts.get(objective_heading, 0)
    if phase_count == 0:
        errors.append(f"missing required section: {objective_heading}")
    if selected_profile == "compact" and phase_count > 1:
        errors.append("compact profile must contain exactly one unit")
    for heading in required_headings:
        count = heading_counts.get(heading, 0)
        if count == 0 and heading != objective_heading:
            errors.append(f"missing required section: {heading}")
        elif phase_count and count != phase_count:
            errors.append(
                f"section count mismatch: {heading} appears {count} times; Objective appears {phase_count} times"
            )

    maturity_number = "4" if selected_profile == "compact" else "7"
    canonical = "| Standard version |" in text
    if canonical:
        maturity_sections = re.findall(
            rf"(?ms)^##\s+{maturity_number}\.\s+Capability Maturity\s*$(.*?)(?=^##\s+|\Z)", text
        )
        for index, body in enumerate(maturity_sections, start=1):
            for line in MATURITY_LINES:
                if line not in body:
                    errors.append(f"Capability Maturity section {index} missing exact definition: {line}")
    else:
        # Plans that predate the canonical standard state the definitions once.
        for line in MATURITY_LINES:
            if line not in text:
                errors.append(f"missing exact maturity definition: {line}")

    if canonical:
        for marker in markers:
            if marker not in text:
                errors.append(f"canonical-standard plan missing required marker: {marker}")
    if selected_profile == "compact":
        deliverables = re.findall(r"(?m)^\|\s*D\d+\s*\|", text)
        if len(deliverables) != 1:
            errors.append("compact profile must contain exactly one deliverable row")
        errors.extend(compact_errors(text))
    if path.name == CANONICAL_STANDARD:
        compact = scaffold_text(original, "### 12.2 Compact canonical scaffold")
        if not compact:
            errors.append("compact canonical scaffold is missing or malformed")
        else:
            for marker in COMPACT_CANONICAL_MARKERS:
                if marker not in compact:
                    errors.append(f"compact canonical scaffold missing required marker: {marker}")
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
        "Use the canonical scaffold in docs/plan-and-phase-standard.md. Historical documents "
        "need not change unless they are modified or superseded.",
        file=sys.stderr,
    )
    return 1


if __name__ == "__main__":
    raise SystemExit(main())



