#!/usr/bin/env python3
"""Reject new or changed plans/phases that omit the canonical maturity model."""

from __future__ import annotations

import argparse
import re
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
# Only these Evidence Context fields may legitimately be N/A.
CONTEXT_NA_OK = {"image digest", "target identity"}
EMPTY_WORDS = {
    "", "n/a", "na", "none", "tbd", "tbc", "todo", "pending", "unknown", "placeholder", "later", "x", "xx", "-", "--",
}
LOOP_CHARTER_TERMS = (
    "frozen packet revision",
    "risk tier",
    "model classes",
    "protected gate tests",
    "path ownership",
    "loop caps",
    "reviewer tier",
    "stop codes",
    "authorization boundaries",
)
STANDARD_PATH = Path(__file__).resolve().parents[1] / "docs" / "plan-and-phase-standard.md"
DELIVERABLE_ID = re.compile(r"D1")


def norm(value: str) -> str:
    """Casefolded, NFKC-normalised text without invisible characters, edge punctuation or markup."""
    value = unicodedata.normalize("NFKC", value)
    value = "".join(ch for ch in value if unicodedata.category(ch) not in {"Cf", "Cc"} or ch in "\t ")
    value = value.replace(" ", " ")
    return value.strip().strip("`*_ \t.,;:!?").casefold()


def is_empty(value: str) -> bool:
    return norm(value) in EMPTY_WORDS or not re.search(r"[A-Za-z0-9]", norm(value))


def substantive(value: str) -> bool:
    """A reason with real words: not a placeholder, and at least one word of three or more letters."""
    return not is_empty(value) and any(len(w) >= 3 and w.isalnum() for w in norm(value).split())


def table_rows(text: str) -> list[list[str]]:
    """Every markdown table line as cells, tolerant of leading whitespace."""
    rows = []
    for line in text.splitlines():
        if re.match(r"^[ \t ]*\|", line):
            rows.append([c.strip() for c in line.strip(" \t ").strip("|").split("|")])
    return rows


def rows_of(text: str, label: str) -> list[list[str]]:
    """Every table row whose first cell, normalised, equals label."""
    return [row for row in table_rows(text) if row and norm(row[0]) == norm(label)]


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


def glob_regex(pattern: str) -> re.Pattern[str]:
    out, i = "", 0
    while i < len(pattern):
        if pattern.startswith("**/", i):
            out, i = out + "(?:.*/)?", i + 3
        elif pattern.startswith("**", i):
            out, i = out + ".*", i + 2
        elif pattern[i] == "*":
            out, i = out + "[^/]*", i + 1
        elif pattern[i] == "?":
            out, i = out + "[^/]", i + 1
        else:
            out, i = out + re.escape(pattern[i]), i + 1
    return re.compile(out + r"\Z", re.IGNORECASE)


def protected_patterns(standard_text: str | None = None) -> list[str]:
    """The Tier A presumption path globs, read from the standard's 'Protected path patterns' list."""
    if standard_text is None:
        try:
            standard_text = STANDARD_PATH.read_text(encoding="utf-8")
        except OSError:
            return []
    block = section_between(standard_text, "#### Protected path patterns", "#")
    return re.findall(r"(?m)^- `([^`]+)`", block)


def standard_is_active(standard_text: str | None = None) -> bool:
    if standard_text is None:
        try:
            standard_text = STANDARD_PATH.read_text(encoding="utf-8")
        except OSError:
            return False
    return bool(re.search(r"(?m)^\| Status \| `ACTIVE`", standard_text))


def path_tokens(cell: str) -> list[str]:
    """Path-like tokens of a table cell, normalised so separator and case tricks cannot dodge a glob."""
    cell = unicodedata.normalize("NFKC", cell).replace("\\", "/")
    cell = "".join(ch for ch in cell if unicodedata.category(ch) != "Cf")
    tokens = []
    for token in re.split(r"[\s,;()]+", cell):
        token = re.sub(r"^(?:\./|/)+", "", token.strip("`'\""))
        token = re.sub(r"/{2,}", "/", token)
        if "/" in token or "." in token:
            tokens.append(token)
    return tokens


def compact_errors(text: str, patterns: list[str] | None = None, active: bool | None = None) -> list[str]:
    errors: list[str] = []
    if not (standard_is_active() if active is None else active):
        errors.append(
            "compact profile is not available until standard 3.0.0 is ACTIVE "
            "(an owner ledger decision sets its Status to `ACTIVE`)"
        )
    for label in (
        "Profile", "Standard version", "Risk tier", "Agent-Team profile", "Compact admission",
        "Protected-path review", "Parent plan/register", "Parent identifiers",
    ):
        if len(rows_of(text, label)) != 1:
            errors.append(f"compact profile requires exactly one '{label}' row")
    version = re.search(r"(?m)^\| Standard version \| `VERIDEX-PLAN-STANDARD` (\d+)\.\d+\.\d+", text)
    if not version or int(version.group(1)) < 3:
        errors.append("compact profile requires a Standard version row naming VERIDEX-PLAN-STANDARD 3.0.0 or later")

    admission = rows_of(text, "Compact admission")
    if len(admission) == 1:
        cell = admission[0][1] if len(admission[0]) > 1 else ""
        match = re.fullmatch(r"`PASS` — (.+)", cell)
        if not match or "[" in cell or is_empty(match.group(1)):
            errors.append("compact profile requires a PASS admission decision with its checklist evidence")

    checklist = section_between(text, "### Compact Admission Checklist", "#")
    for condition, expected in COMPACT_ADMISSION.items():
        total, inside = rows_of(text, condition), rows_of(checklist, condition)
        if len(total) != 1 or len(inside) != 1:
            errors.append(f"compact admission requires exactly one {condition} row inside the checklist")
            continue
        row = inside[0]
        if len(row) != 3 or row[1] != f"`{expected}`":
            errors.append(f"compact admission requires {condition} = {expected}")
        elif "[" in row[2] or is_empty(row[2]):
            errors.append(f"compact admission requires concrete evidence for {condition}")

    tier = rows_of(text, "Risk tier")
    if len(tier) == 1 and (len(tier[0]) < 2 or tier[0][1] not in {"`B`", "`C`"}):
        errors.append("compact profile requires Risk tier `B` or `C`; Tier A requires the full profile")

    agent = rows_of(text, "Agent-Team profile")
    mode = agent[0][1] if len(agent) == 1 and len(agent[0]) > 1 else ""
    if mode not in {"`Used`", "`Not used`"}:
        errors.append("Agent-Team profile must be exactly `Used` or `Not used`")
    charter = section_between(text, "### Compact Loop Charter", "#").strip()
    if mode == "`Used`":
        for term in LOOP_CHARTER_TERMS:
            value = re.search(rf"(?im)^[-*]?\s*{re.escape(term)}\s*[:=]\s*(.+)$", charter)
            if not value or "[" in value.group(1) or is_empty(value.group(1)):
                errors.append(f"Compact Loop Charter is missing a value for '{term}'")
    elif mode == "`Not used`" and not (charter.startswith("Not applicable") and not is_empty(charter[len("Not applicable"):])):
        errors.append("Compact Loop Charter must read 'Not applicable' with a reason when the Agent-Team profile is not used")

    # Protected paths: a deliverable path matching the Tier A presumption list needs independent review.
    deliverables = table_cells(section_between(text, "## 3. Deliverables", "## "), "| ID |")
    if len(deliverables) != 1 or not deliverables[0] or not DELIVERABLE_ID.fullmatch(deliverables[0][0]):
        errors.append("compact profile must contain exactly one deliverable row, with ID D1, in the Deliverables table")
    protected = rows_of(text, "Protected-path review")
    decision = protected[0][1].strip("`") if len(protected) == 1 and len(protected[0]) > 1 else ""
    match = re.fullmatch(r"(Independent|N/A): (.+)", decision)
    if not match or "[" in decision:
        errors.append("protected-path compact admission requires 'Independent: <reference>' or 'N/A: <reason>'")
    else:
        kind, detail = match.group(1), match.group(2)
        lowered = norm(detail)
        if kind == "Independent":
            reference = re.fullmatch(r"(?:docs/\S+\.md|PR #\d+|#\d+|https://\S+)", detail.strip())
            if not reference or re.search(r"self|author|not independent", lowered):
                errors.append("protected-path review 'Independent:' must cite a docs/ review record, PR number, or https URL")
        elif not substantive(detail) or len(detail.split()) < 3 or re.search(r"not independent|self", lowered):
            errors.append("protected-path review 'N/A:' must give a reason of at least three words")
    globs = [glob_regex(p) for p in (protected_patterns() if patterns is None else patterns)]
    for row in deliverables[:1]:
        touched = [t for cell in row for t in path_tokens(cell) if any(g.match(t) for g in globs)]
        if touched and kind_of(decision) != "Independent":
            errors.append(
                f"deliverable path {touched[0]} matches a Tier A protected path pattern; "
                "the protected-path review must be 'Independent:'"
            )

    maturity = section_between(text, "## 4. Capability Maturity", "## ")
    capabilities = table_cells(maturity, "| Capability |")
    if not capabilities:
        errors.append("compact maturity table has no capability rows")
    for row in capabilities:
        if len(row) != 6:
            errors.append(f"compact maturity row must have 6 columns: {row[0] if row else ''}")
            continue
        name, chain_cell, required, effective, omitted_cell, evidence_cell = row
        chain = [t.strip() for t in re.split(r"\s*(?:,|→|->)\s*", chain_cell)]
        if not chain or any(t not in STATES for t in chain) or len(set(chain)) != len(chain) or [
            STATES.index(t) for t in chain if t in STATES
        ] != sorted(STATES.index(t) for t in chain if t in STATES):
            errors.append(f"{name}: applicable chain must list distinct applicable states in order, using exact state names")
            continue
        omitted = [state for state in STATES if state not in chain]
        if omitted:
            items = [item.strip() for item in omitted_cell.split(";") if item.strip()]
            seen: dict[str, str] = {}
            for item in items:
                head, _, reason = item.partition(":")
                if head.strip() in STATES and head.strip() not in seen and re.search(rf"\b(?:{'|'.join(STATES)})\s*:", reason) is None:
                    seen[head.strip()] = reason
                else:
                    errors.append(f"{name}: N/A states and reason has a malformed or repeated item: {item}")
            for state in omitted:
                if state not in seen or "[" in seen[state] or not substantive(seen[state]) or len(norm(seen[state]).split()) < 2:
                    errors.append(f"{name}: N/A states and reason must name omitted state {state} with a reason of two or more words")
            for state in seen:
                if state not in omitted:
                    errors.append(f"{name}: N/A states and reason names {state}, which is in the applicable chain")
        elif omitted_cell.strip("` ") != "None":
            errors.append(f"{name}: N/A states and reason must be `None` when every state applies")
        for label, value in (("Required state", required), ("Effective maturity", effective)):
            if value.strip("` ") not in chain:
                errors.append(f"{name}: {label} must be one applicable state in the chain (an N/A is not proof)")
        if "[" in evidence_cell or is_empty(evidence_cell):
            errors.append(f"{name}: maturity row needs concrete evidence")

    evidence = section_between(text, "## 7. Evidence Manifest", "## ")
    contexts = re.findall(r"(?m)^Evidence Context:.*$", text)
    context_id = ""
    if len(contexts) != 1:
        errors.append("compact profile requires exactly one single-line 'Evidence Context:' declaration")
    else:
        body = contexts[0][len("Evidence Context:") :].strip()
        head, _, fields = body.partition(" — ")
        context_id = head.strip().strip("`")
        if not context_id or "[" in context_id or is_empty(context_id):
            errors.append("Evidence Context must declare a concrete context ID")
        counts: dict[str, int] = {}
        for part in (p.strip() for p in fields.split(";") if p.strip()):
            key, equals, value = part.partition("=")
            key = key.strip()
            if not equals or key not in CONTEXT_FIELDS or "=" in value:
                errors.append(f"Evidence Context has a malformed or unknown field: {part}")
                continue
            counts[key] = counts.get(key, 0) + 1
            blank = is_empty(value) and not (key in CONTEXT_NA_OK and norm(value) in {"n/a", "na"})
            if "[" in value or blank:
                errors.append(f"Evidence Context is missing a value for {key}")
        for field in CONTEXT_FIELDS:
            if counts.get(field, 0) == 0:
                errors.append(f"Evidence Context is missing a value for {field}")
            elif counts[field] > 1:
                errors.append(f"Evidence Context repeats {field}")
    evidence_rows = table_cells(evidence, "| Evidence |")
    if not evidence_rows:
        errors.append("compact evidence manifest has no evidence rows")
    for row in evidence_rows:
        if len(row) != 8:
            errors.append("compact evidence row must have 8 columns")
        elif context_id and row[2].strip("` ") != context_id:
            errors.append(f"evidence row cites unresolved context '{row[2]}' (declared: {context_id})")
    return errors


def kind_of(decision: str) -> str:
    return decision.split(":", 1)[0] if ":" in decision else ""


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


def check(path: Path, require_canonical: bool = False, standard_active: bool | None = None) -> list[str]:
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
        errors.extend(compact_errors(text, active=standard_active))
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



