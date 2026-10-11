#!/usr/bin/env python3
"""Reject new or changed plans/phases that omit the canonical maturity model."""

from __future__ import annotations

import argparse
import re
import sys
import unicodedata
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from lint_plan_common import lint_view, parse_tables, section, sections, skeleton  # noqa: E402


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
PROOF_CLASSES = {"static", "unit", "integration", "isolated_runtime", "live_runtime"}
STATUSES = {"`DRAFT`", "`PROPOSED`", "`APPROVED`", "`ACTIVE`", "`COMPLETE`", "`SUPERSEDED`"}
GATE_RESULTS = {"`PENDING`", "`PASS`", "`FAIL`", "`BLOCKED`"}
EVIDENCE_RESULTS = {"`PASS`", "`FAIL`", "`PARTIAL`"}
EMPTY_WORDS = {
    "", "n/a", "na", "none", "tbd", "tbc", "todo", "pending", "unknown", "placeholder", "later", "x", "xx", "-", "--",
}
DEFERRAL = re.compile(
    r"\b(?:tbd|tbc|todo|later|pending|unlimited|see (?:chat|above|below|elsewhere|notes?)|as needed|to be (?:decided|determined|defined))\b"
)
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
ROOT = Path(__file__).resolve().parents[1]
STANDARD_PATH = ROOT / "docs" / "plan-and-phase-standard.md"
PLACEHOLDER = re.compile(r"\[[^\]\n]+\](?!\()")


def norm(value: str) -> str:
    """Folded text (look-alikes, invisibles, case) without edge punctuation or markup."""
    return skeleton(value).strip("`*_ \t.,;:!?")


def is_empty(value: str) -> bool:
    folded = norm(value)
    return folded in EMPTY_WORDS or not re.search(r"[A-Za-z0-9]", folded) or bool(DEFERRAL.search(folded))


def substantive(value: str) -> bool:
    """A reason with real words: not a placeholder or deferral, and a word of three or more letters."""
    return not is_empty(value) and bool(re.search(r"[A-Za-z]{3,}", norm(value)))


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
    return re.compile(out + r"(?:/.*)?\Z", re.IGNORECASE)


def _standard(standard_text: str | None) -> str:
    if standard_text is not None:
        return lint_view(standard_text)
    try:
        return lint_view(STANDARD_PATH.read_text(encoding="utf-8"))
    except OSError:
        return ""


def _bullets(standard_text: str | None, heading: str) -> list[str]:
    return re.findall(r"(?m)^- `([^`]+)`", section(_standard(standard_text), heading))


def protected_patterns(standard_text: str | None = None) -> list[str]:
    """The Tier A presumption path globs, read from the standard's 'Protected path patterns' list."""
    return _bullets(standard_text, "#### Protected path patterns")


def protected_keywords(standard_text: str | None = None) -> list[str]:
    """Words that mark a deliverable as Tier A even when no path matches, from 'Protected keywords'."""
    return _bullets(standard_text, "#### Protected keywords")


def standard_is_active(standard_text: str | None = None) -> bool:
    """True only when the Status row of the standard's own Document control table is `ACTIVE`."""
    control = section(_standard(standard_text), "## Document control")
    for _header, rows in parse_tables(control):
        for row in rows:
            if row and skeleton(row[0]) == "status" and len(row) > 1:
                return row[1].startswith("`ACTIVE`")
    return False


def path_tokens(cell: str) -> list[str]:
    """Path-like tokens of a table cell, normalised so separator and case tricks cannot dodge a glob."""
    cell = unicodedata.normalize("NFKC", cell).replace("\\", "/")
    cell = "".join(ch for ch in cell if unicodedata.category(ch) != "Cf")
    tokens = []
    for token in re.split(r"[\s,;()\[\]<>]+", cell):
        token = re.sub(r"^(?:\./|/)+", "", token.strip("`'\""))
        token = re.sub(r"/{2,}", "/", token)
        if "/" in token or "." in token:
            tokens.append(token)
    return tokens


def tables_under(text: str, heading: str, first_header: str) -> list[list[str]]:
    """Body rows of every table under heading whose first header cell is first_header."""
    rows: list[list[str]] = []
    for header, body in parse_tables(section(text, heading)):
        if header and header[0] == first_header:
            rows.extend(body)
    return rows


def compact_errors(
    text: str,
    patterns: list[str] | None = None,
    active: bool | None = None,
    keywords: list[str] | None = None,
    root: Path | None = None,
) -> list[str]:
    errors: list[str] = []
    root = root or ROOT
    if not (standard_is_active() if active is None else active):
        errors.append(
            "compact profile is not available until standard 3.0.0 is ACTIVE "
            "(an owner ledger decision sets its Status to `ACTIVE`)"
        )
    tables = parse_tables(text)
    all_rows = [row for _header, body in tables for row in body]

    def rows_of(label: str, rows: list[list[str]] | None = None) -> list[list[str]]:
        return [row for row in (all_rows if rows is None else rows) if row and skeleton(row[0]) == skeleton(label)]

    placeholders = PLACEHOLDER.findall(text)
    if placeholders:
        errors.append(f"unfilled placeholder text remains: {placeholders[0]}")

    for label in (
        "Status", "Profile", "Standard version", "Risk tier", "Agent-Team profile", "Compact admission",
        "Protected-path review", "Owner", "Approver", "Created / revised", "Parent plan/register", "Parent identifiers",
    ):
        if len(rows_of(label)) != 1:
            errors.append(f"compact profile requires exactly one '{label}' row")
    status = rows_of("Status")
    if len(status) == 1 and (len(status[0]) < 2 or status[0][1] not in STATUSES):
        errors.append("Status must be exactly one of DRAFT, PROPOSED, APPROVED, ACTIVE, COMPLETE, SUPERSEDED")
    version = re.search(r"(?m)^\| Standard version \| `VERIDEX-PLAN-STANDARD` (\d+)\.\d+\.\d+", text)
    if not version or int(version.group(1)) < 3:
        errors.append("compact profile requires a Standard version row naming VERIDEX-PLAN-STANDARD 3.0.0 or later")

    admission = rows_of("Compact admission")
    if len(admission) == 1:
        cell = admission[0][1] if len(admission[0]) > 1 else ""
        match = re.fullmatch(r"`PASS` — (.+)", cell)
        if not match or not substantive(match.group(1)) or re.search(r"\bfail(?:ed|s|ure)?\b", norm(match.group(1))):
            errors.append("compact profile requires a PASS admission decision with its checklist evidence")

    checklist_rows = [row for _h, body in parse_tables(section(text, "### Compact Admission Checklist")) for row in body]
    for condition, expected in COMPACT_ADMISSION.items():
        total, inside = rows_of(condition), rows_of(condition, checklist_rows)
        if len(total) != 1 or len(inside) != 1:
            errors.append(f"compact admission requires exactly one {condition} row inside the checklist")
            continue
        row = inside[0]
        if len(row) != 3 or row[1] != f"`{expected}`":
            errors.append(f"compact admission requires {condition} = {expected}")
        elif not substantive(row[2]):
            errors.append(f"compact admission requires concrete evidence for {condition}")

    tier = rows_of("Risk tier")
    risk_tier = tier[0][1].strip("`") if len(tier) == 1 and len(tier[0]) > 1 else ""
    if risk_tier not in {"B", "C"} or (len(tier) == 1 and tier[0][1] != f"`{risk_tier}`"):
        errors.append("compact profile requires Risk tier `B` or `C`; Tier A requires the full profile")

    agent = rows_of("Agent-Team profile")
    mode = agent[0][1] if len(agent) == 1 and len(agent[0]) > 1 else ""
    if mode not in {"`Used`", "`Not used`"}:
        errors.append("Agent-Team profile must be exactly `Used` or `Not used`")
    charter = section(text, "### Compact Loop Charter").strip()
    if mode == "`Used`":
        for term in LOOP_CHARTER_TERMS:
            value = re.search(rf"(?im)^[-*]?\s*{re.escape(term)}\s*[:=]\s*(.+)$", charter)
            if term == "risk tier":
                if not value or not re.search(rf"\b{risk_tier or 'B'}\b", value.group(1)):
                    errors.append("Compact Loop Charter risk tier must equal the Document Control Risk tier")
            elif not value or not substantive(value.group(1)):
                errors.append(f"Compact Loop Charter is missing a value for '{term}'")
            elif term == "loop caps" and not re.search(r"\d", value.group(1)):
                errors.append("Compact Loop Charter loop caps must state a number")
    elif mode == "`Not used`" and not (charter.startswith("Not applicable") and substantive(charter[len("Not applicable"):])):
        errors.append("Compact Loop Charter must read 'Not applicable' with a reason when the Agent-Team profile is not used")

    # Deliverables: exactly one row, D1, fully filled, no protected path.
    deliverables = tables_under(text, "## 3. Deliverables", "ID")
    if sections(text, "## 3. Deliverables") != 1 or len(deliverables) != 1 or deliverables[0][0] != "D1":
        errors.append("compact profile must contain exactly one deliverable row, with ID D1, in the Deliverables table")
    for row in deliverables[:1]:
        if len(row) != 11 or any(is_empty(cell) for i, cell in enumerate(row) if i != 4) or not row[4].strip():
            errors.append("the D1 row needs 11 non-empty, non-placeholder cells")

    protected = rows_of("Protected-path review")
    decision = protected[0][1].strip("`") if len(protected) == 1 and len(protected[0]) > 1 else ""
    match = re.fullmatch(r"(Independent|N/A): (.+)", decision)
    if not match:
        errors.append("protected-path compact admission requires 'Independent: <reference>' or 'N/A: <reason>'")
    else:
        kind, detail = match.group(1), match.group(2).strip()
        lowered = norm(detail)
        if kind == "Independent":
            reference = re.fullmatch(r"(?:(docs/\S+\.md)|PR #\d+|#\d+|https://\S+)", detail)
            if not reference or re.search(r"self|author|not independent", lowered):
                errors.append("protected-path review 'Independent:' must cite a docs/ review record, PR number, or https URL")
            elif reference.group(1) and not (root / reference.group(1)).is_file():
                errors.append(f"protected-path review cites {reference.group(1)}, which does not exist")
        elif not substantive(detail) or len(detail.split()) < 3 or re.search(r"not independent|self", lowered):
            errors.append("protected-path review 'N/A:' must give a reason of at least three words")
    pattern_list = protected_patterns() if patterns is None else patterns
    word_list = protected_keywords() if keywords is None else keywords
    if not pattern_list:
        errors.append("the standard's protected path pattern list is missing or empty")
    globs = [glob_regex(p) for p in pattern_list]
    for row in deliverables[:1]:
        touched = [t for cell in row for t in path_tokens(cell) if any(g.match(t) for g in globs)]
        named = [w for w in word_list if any(re.search(rf"\b{re.escape(w)}\b", skeleton(cell)) for cell in row)]
        if (touched or named) and kind_of(decision) != "Independent":
            errors.append(
                f"deliverable {'path ' + touched[0] if touched else 'text naming ' + named[0]} matches a Tier A "
                "protected pattern or keyword; the protected-path review must be 'Independent:'"
            )

    capabilities = tables_under(text, "## 4. Capability Maturity", "Capability")
    if not capabilities:
        errors.append("compact maturity table has no capability rows")
    for row in capabilities:
        if len(row) != 6:
            errors.append(f"compact maturity row must have 6 columns: {row[0] if row else ''}")
            continue
        name, chain_cell, required, effective, omitted_cell, evidence_cell = row
        chain = [t.strip() for t in re.split(r"\s*(?:,|→|->)\s*", chain_cell)]
        positions = [STATES.index(t) for t in chain if t in STATES]
        if not chain or any(t not in STATES for t in chain) or len(set(chain)) != len(chain) or positions != sorted(positions):
            errors.append(f"{name}: applicable chain must list distinct applicable states in order, using exact state names")
            continue
        omitted = [state for state in STATES if state not in chain]
        if omitted:
            seen: dict[str, str] = {}
            for item in (i.strip() for i in omitted_cell.split(";") if i.strip()):
                head, _, reason = item.partition(":")
                if head.strip() in STATES and head.strip() not in seen and re.search(rf"\b(?:{'|'.join(STATES)})\s*:", reason) is None:
                    seen[head.strip()] = reason
                else:
                    errors.append(f"{name}: N/A states and reason has a malformed or repeated item: {item}")
            for state in omitted:
                if state not in seen or not substantive(seen[state]) or len(norm(seen[state]).split()) < 2:
                    errors.append(f"{name}: N/A states and reason must name omitted state {state} with a reason of two or more words")
            for state in seen:
                if state not in omitted:
                    errors.append(f"{name}: N/A states and reason names {state}, which is in the applicable chain")
        elif omitted_cell.strip("` ") != "None":
            errors.append(f"{name}: N/A states and reason must be `None` when every state applies")
        for label, value in (("Required state", required), ("Effective maturity", effective)):
            if value.strip("` ") not in chain:
                errors.append(f"{name}: {label} must be one applicable state in the chain (an N/A is not proof)")
        if is_empty(evidence_cell):
            errors.append(f"{name}: maturity row needs concrete evidence")

    gates = tables_under(text, "## 6. Exit Gates", "ID")
    if not gates:
        errors.append("compact packet has no Exit Gate rows")
    for row in gates:
        if len(row) != 10 or not re.fullmatch(r"EG\d+", row[0]) or any(is_empty(cell) for cell in row[1:9]):
            errors.append(f"Exit Gate row needs EG<n> and 10 non-empty, non-placeholder cells: {row[0] if row else ''}")
        elif row[5] not in PROOF_CLASSES or row[9] not in GATE_RESULTS:
            errors.append(f"{row[0]}: proof class must be one of {sorted(PROOF_CLASSES)} and Result one of PENDING, PASS, FAIL, BLOCKED")

    evidence = section(text, "## 7. Evidence Manifest")
    contexts = re.findall(r"(?m)^Evidence Context:.*$", text)
    context_id = ""
    if len(contexts) != 1 or len(re.findall(r"(?m)^Evidence Context:.*$", evidence)) != 1:
        errors.append("compact profile requires exactly one single-line 'Evidence Context:' declaration in the Evidence Manifest")
    else:
        body = contexts[0][len("Evidence Context:") :].strip()
        head, _, fields = body.partition(" — ")
        context_id = head.strip().strip("`")
        if not context_id or is_empty(context_id):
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
            if blank:
                errors.append(f"Evidence Context is missing a value for {key}")
        for field in CONTEXT_FIELDS:
            if counts.get(field, 0) == 0:
                errors.append(f"Evidence Context is missing a value for {field}")
            elif counts[field] > 1:
                errors.append(f"Evidence Context repeats {field}")
    evidence_rows = tables_under(text, "## 7. Evidence Manifest", "Evidence")
    if not evidence_rows:
        errors.append("compact evidence manifest has no evidence rows")
    for row in evidence_rows:
        if len(row) != 8 or any(is_empty(cell) for cell in row[:7]):
            errors.append("compact evidence row needs 8 cells with concrete, non-placeholder values")
        elif context_id and row[2].strip("` ") != context_id:
            errors.append(f"evidence row cites unresolved context '{row[2]}' (declared: {context_id})")
        elif row[3] not in PROOF_CLASSES or row[6] not in EVIDENCE_RESULTS or not re.fullmatch(r"D\d+/EG\d+", row[1]):
            errors.append(f"evidence row has an invalid D/EG, proof class or Result: {row[0]}")
    return errors


def kind_of(decision: str) -> str:
    return decision.split(":", 1)[0] if ":" in decision else ""


def without_fenced_code(text: str) -> str:
    return lint_view(text)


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
    return "compact" if re.search(r"(?m)^ {0,3}\| Profile \| `Compact` \|\s*$", text) else "full"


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



