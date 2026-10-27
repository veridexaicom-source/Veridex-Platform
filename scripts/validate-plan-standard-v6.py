#!/usr/bin/env python3
"""Fail closed when the Standard 9.0.0 activation bundle drifts.

The file name keeps -v6 from the 6.0.0 bundle so CI and CODEOWNERS paths stay unchanged.

Run it isolated (python3 -I) so a module in scripts/ cannot shadow the standard
library. The whole-file pins here move only in the reviewed change that edits
the pinned file, like the pins in scripts/check-build-phase-adapters.py.
"""

from __future__ import annotations

import argparse
import hashlib
import re
import sys
from pathlib import Path


FILES = {
    "standard": Path("docs/plan-and-phase-standard.md"),
    "archive_7": Path("docs/archive/plan-and-phase-standard-7.0.0.md"),
    "archive": Path("docs/archive/plan-and-phase-standard-6.0.0.md"),
    "archive_5": Path("docs/archive/plan-and-phase-standard-5.0.0.md"),
    "archive_4": Path("docs/archive/plan-and-phase-standard-4.0.0.md"),
    "template_5": Path("docs/templates/plan-and-closure-template-v5.md"),
    "profile_5": Path("docs/governance/agent-team-execution-profile-v5.md"),
    "template": Path("docs/templates/plan-and-closure-template-v6.md"),
    "profile": Path("docs/governance/agent-team-execution-profile-v6.md"),
    "workflow": Path("docs/build-workflow.md"),
    "agents": Path("AGENTS.md"),
    "ledger": Path("docs/evidence/gate-ledger.md"),
}
# The workflow and AGENTS.md are pinned in check-build-phase-adapters.py, which also pins the standard.
PINS = {
    "standard": "a042fcd4879d037904538a69266257e54cc574f9fe65b4dca01995db1ce10b5d",
    "archive_7": "f2cb8ffb12ee3654b486775b2327914f9b2067f00a984c174fec698cf1180dbd",
    "archive": "e1c2f98777fe67e6977213b3763e4ac5a8638c87026f676ffb57252264a9b360",
    "archive_5": "41d28f163bbf4d8ead007acceefac6e27b90a094a2fcb7fd013e69b7c54ca242",
    "archive_4": "a79aa368ac6f55ae9318d26a672d9626b551f5e92555e93e0a4ba0f73d91f3f3",
    "template_5": "e89cc33ec81140f6bdc1b251d8e0a74b2623497fcac60288bcd39c8b4ed27116",
    "profile_5": "be4606304b4ffae10cfe1440c0b4be5106cf82b1a8b5ebc1ffd2757ccf299409",
    "template": "863ad9a468679cb1a21a54f16b3913c748a5529fe9b2a7b1ec327f3c10c5d20b",
    "profile": "8d6874b5123797dc027e295a40f7140a465d1c7b78c7207caa172cbeda96653f",
}
# The 7.0.0 and 6.0.0 archives are the exact standards they name, so their pins are the old standard pins.
# The 5.0.0 archive, its template and profile, and the 4.0.0 archive are historical and never change.
# 7.0.0 and 9.0.0 keep the -v6 template and profile unchanged.
HISTORICAL = {"archive_7", "archive", "archive_5", "archive_4", "template_5", "profile_5"}
PACKET_HEADINGS = (
    "Objective", "Preconditions and Dependencies", "Scope", "Processes Activated",
    "Invariants", "Deliverables", "Capability Maturity", "Technical Detail",
    "Failure Model", "Observability and SLOs", "Security and Privacy",
    "Migration and Compatibility", "Exit Gates", "Rollback",
    "Residual Risks and Deferred Work", "Evidence Manifest",
)
STATES = ("Specified", "Coded", "Declared", "Reconciled", "Running", "Verified")
REQUIRED = {
    "standard": (
        "| Version | `9.0.0` |",
        "| Status | `ACTIVE` upon the repository owner's merge",
        "UTC committer time of the owner-merged activation pull request",
        "archive/plan-and-phase-standard-7.0.0.md",
        "States cannot be skipped.",
        "Every validator change includes a passing baseline and a mutation",
        "an agent MUST NOT merge this activation",
        "Tier B pass 4 or 5 needs a recorded owner-approved reason.",
        "Before that merge, this file has no authority and 7.0.0 remains active.",
        "each written `YYYY-MM-DD HH:MM UTC`.",
        "The Planner role MUST run on Claude Opus 5.5, model ID `claude-opus-5-5`.",
        "A packet planned on another model cannot be approved.",
        "Every packet has a `## Decisions` section with two parts:",
        "the ramifications of each option (benefits, costs, risks, and how hard it is to reverse), and the recommended option with its reason.",
        "A recommendation is advice: it never decides, binds, or authorizes.",
        "Work that an open decision blocks does not start until that decision closes.",
        "Write Document control and Decisions in plain Markdown with the template's exact field names, headings and list markers",
        "every closed decision cites a binding record that exists and binds",
        "Plan review, before approval: Tier A up to 3 review passes and 2 Planner revisions;",
        "Every Planner revision gets a review pass, so a plan is approved only at a revision that a pass reviewed.",
        "A finding about security, authorization, tenancy, secrets, data loss, or a Section 12 trigger is at least medium.",
        "an `UNCONFIRMED` finding rated high still blocks until the owner accepts it.",
        "An approval whose report lists an open material finding takes effect only when each acceptance row for it binds.",
        "Every finding carries one severity, set by the reviewer who raised it:",
        "only a material finding blocks.",
        "For a build candidate, before PR opening, the human owner acknowledges every Tier A material finding",
        "The Planner MUST put one owner report in the plan's pull request description",
        "One exception applies to plan review only.",
        "A plan that moves a pin never qualifies.",
        "Plans that together change one control are tiered as one plan,",
        "A plan with a Section 12 trigger never qualifies.",
        "A version may be activated at any time; there is no limit on how many activations happen in a month.",
        "keeps declaring `VERIDEX-PLAN-STANDARD` 6.0.0 there until a later version changes the template;",
    ),
    "template": (
        "`VERIDEX-PLAN-STANDARD` 6.0.0",
        "| Planner / model | [planner identity] / `claude-opus-5-5` (Claude Opus 5.5) |",
        "| Created / revised | [YYYY-MM-DD HH:MM UTC] / [YYYY-MM-DD HH:MM UTC] |",
        "### Open Decisions",
        "| Option | What it means | Ramifications (benefits, costs, risks, reversibility) |",
        "### Closed Decisions",
        "| ID | Decision | Chosen option | Decided by / binding record | Closed (UTC) |",
        "### Protected Gate Ownership",
        "### Execution authorization preflight",
        "## Separate closure record",
        "Approver: [human repository owner]",
    ),
    "profile": (
        "Status: `ACTIVE` and optional",
        "| Owner | Decisions, scoped authorization, merge and closure",
        "| Security Reviewer |",
        "| Integrator |",
        "BLOCKED_REVIEW_CAP",
        "BLOCKED_BUDGET",
        "runs on `claude-opus-5-5`",
        "no equal-or-stronger substitute applies to the Planner.",
    ),
    "workflow": (
        "Follow Section 2 of the standard in order:",
        "The Section 7 cap is cumulative per packet and change.",
        "Sections 5 and 9 of the standard.",
        "Stop if an open decision blocks the selected phase or unit, and confirm the binding record of each closed decision it relies on.",
        "A record that does not match the plan file at the named SHA is not an approval; `scripts/check-plan-approval.py` checks this in CI.",
        "Only the owner merges a pull request that adds or changes an approval record,",
    ),
    "agents": (
        "`docs/plan-and-phase-standard.md` Section 6",
        "`docs/plan-and-phase-standard.md` Section 10",
        "loop in Section 7 of `docs/plan-and-phase-standard.md`",
        "| Planner | Any approved agent running Claude Opus 5.5 (`claude-opus-5-5`) |",
        "except that the planner runs on Claude Opus 5.5 (the plan standard, Section 1).",
        "Replies such as \"yes\", \"approve\", \"go ahead\" or \"proceed\" never qualify, whatever question they answer,",
        "A record whose version, date and time, SHA or blob does not match the plan file at that SHA, or whose SHA is not reachable from main, is not an approval;",
        "The owner alone merges a pull request that adds or changes an approval record,",
        "The owner alone also merges a pull request that adds or changes a plan approval record",
        "An approval record approves the plan text only: it is not an owner authorization under Section 16",
        "The plan file is not edited at approval:",
    ),
}
# 9.0.0 removed the monthly activation limit; text that restores it fails closed.
FORBIDDEN_STANDARD = (
    "batched into at most one activation",
    "one activation per UTC calendar month",
)
# Earlier activation rows that still hold live terms (O90: exceptions B, C and D, which
# rows O107 and O126 carry forward; O107 activated 6.0.0). Each is pinned by its text and the hash of every cell,
# its ID included, and must stay a table row, so an edit, renumbering or move fails CI.
PRIOR_ACTIVATION_ROWS = {
    "Activate `VERIDEX-PLAN-STANDARD` 5.0.0 through pull request #694.": "5efbf7aa6941f948202fd987db8916ed16ca79f1bc79334f688a35ccf513a43f",
    "Activate `VERIDEX-PLAN-STANDARD` 6.0.0 through pull request #728.": "976543e1680a28fe6143cd2881a82bd2b8c02198bdf36a5efbfc6337a3a7d197",
    "Activate `VERIDEX-PLAN-STANDARD` 7.0.0 through pull request #740.": "5647c0319d35e25eb07d0e96580bc793e6826d512622e41ae857b54929f46999",
}
# The activation row is found by what it says, never by its ID: the ledger is
# append-only, so later rows follow it, and the row takes whichever ID is next
# when the owner merges. Its other cells are pinned, so an edit after review
# needs a reviewed change to this validator.
ACTIVATION_ROW_TEXT = "Activate `VERIDEX-PLAN-STANDARD` 9.0.0 through pull request #PRNUM."
ACTIVATION_ROW_PR = "https://github.com/veridexaicom-source/Veridex-Platform/pull/PRNUM"
ACTIVATION_ROW_END = "This is an owner-only activation decision; an agent must not merge it."
ACTIVATION_ROW_SHA256 = "880103f965eb64c3a5b64413647465a7b0ce5df6f3aeeab61003c63520ce25bf"
DECISION_ROW = re.compile(r"^ {0,3}\| (O\d+) \|")  # GFM allows up to three leading spaces before a table row


def sha256(path: Path) -> str:
    return hashlib.sha256(path.read_bytes()).hexdigest()


def table_cells(line: str) -> list[str]:
    return [cell.strip() for cell in line.strip().strip("|").split("|")]


def section(text: str, heading: str) -> str:
    """The text from the heading line up to the next level-2 heading."""
    start = text.find(f"\n{heading}\n")
    if start == -1:
        return ""
    body = text[start + len(heading) + 2 :]
    end = body.find("\n## ")
    return body if end == -1 else body[:end]


def maturity_meanings(block: str) -> dict[str, list[str]]:
    meanings: dict[str, list[str]] = {state: [] for state in STATES}
    for line in block.splitlines():
        cells = table_cells(line) if line.startswith("|") else []
        if len(cells) >= 2 and cells[0] in meanings:
            meanings[cells[0]].append(cells[1])
    return meanings


def ledger_rows(text: str) -> tuple[list[str], list[tuple[int, str]], list[str]]:
    """Decision rows outside code fences and HTML comments, their line numbers and structural problems."""
    lines = text.splitlines()
    rows: list[tuple[int, str]] = []
    problems: list[str] = []
    in_fence = in_comment = False
    for number, line in enumerate(lines):
        if in_comment:
            in_comment = "-->" not in line
            continue
        if line.lstrip(" ").startswith(("```", "~~~")):
            in_fence = not in_fence
            continue
        if in_fence:
            continue
        if DECISION_ROW.match(line):
            if line.rfind("<!--") > line.rfind("-->"):  # a quoted marker is fine; an unclosed one hides later rows
                problems.append(f"line {number + 1}: a decision row must not leave an HTML comment open")
            rows.append((number, line))
        elif line.rfind("<!--") > line.rfind("-->"):
            in_comment = True
    hidden = sum(1 for line in lines if DECISION_ROW.match(line)) - len(rows)
    if hidden:  # this parser is not CommonMark; a row it skips may still render, so refuse the file
        problems.append(f"{hidden} decision row(s) sit inside a code fence or HTML comment")
    if in_fence:
        problems.append("the file ends inside an unclosed code fence")
    if in_comment:
        problems.append("the file ends inside an unclosed HTML comment")
    return lines, rows, problems


def profile_roles(text: str) -> list[str]:
    block = section(text, "## 1. Roles")
    return [
        table_cells(line)[0]
        for line in block.splitlines()
        if line.startswith("| ") and not line.startswith(("| Role |", "| ---"))
    ]


def check_ledger(text: dict[str, str], errors: list[str]) -> None:
    ledger = FILES["ledger"]
    lines, rows, problems = ledger_rows(text["ledger"])
    errors.extend(f"{ledger}: {problem}" for problem in problems)
    seen: dict[str, int] = {}
    for _, line in rows:
        row_id = DECISION_ROW.match(line).group(1)  # type: ignore[union-attr]
        seen[row_id] = seen.get(row_id, 0) + 1
    errors.extend(f"{ledger}: decision row {row_id} appears {n} times" for row_id, n in seen.items() if n > 1)

    for prior_text, prior_sha in PRIOR_ACTIVATION_ROWS.items():
        prior = [(number, line) for number, line in rows if prior_text in line]
        if len(prior) != 1:
            errors.append(f"{ledger}: exactly one decision row must say '{prior_text}', found {len(prior)}")
            continue
        number, line = prior[0]
        if hashlib.sha256("\n".join(table_cells(line)).encode("utf-8")).hexdigest() != prior_sha:
            errors.append(f"{ledger}: the earlier activation row '{prior_text}' changed; its terms are pinned")
        if number == 0 or not lines[number - 1].lstrip(" ").startswith("|"):
            errors.append(f"{ledger}: the earlier activation row '{prior_text}' must follow the previous table row directly")

    found = [(number, line) for number, line in rows if ACTIVATION_ROW_TEXT in line]
    if len(found) != 1:
        errors.append(f"{ledger}: exactly one decision row must activate Standard 9.0.0, found {len(found)}")
        return
    number, row = found[0]
    if "<!--" in row:
        errors.append(f"{ledger}: the activation row must not contain an HTML comment")
    if number == 0 or not lines[number - 1].startswith("|"):
        errors.append(f"{ledger}: the activation row must follow the previous table row directly")
    cells = table_cells(row)
    if len(cells) != 5:
        errors.append(f"{ledger}: the activation row must have the table's five cells (#, Date, Conflict, Decision, Decided by)")
        return
    decision, decided_by = cells[3], cells[4]
    if ACTIVATION_ROW_TEXT not in decision:
        errors.append(f"{ledger}: the activation sentence must be in the Decision cell")
    if not re.search(re.escape(ACTIVATION_ROW_PR) + r"(?!\d)", decided_by):
        errors.append(f"{ledger}: the activation row's Decided by cell must link {ACTIVATION_ROW_PR}")
    if not decided_by.endswith(ACTIVATION_ROW_END):
        errors.append(f"{ledger}: the activation row must state that it is owner-only")
    roles = profile_roles(text["profile"])
    if not roles:
        errors.append(f"{FILES['profile']}: the role table in Section 1 is missing")
    for role in roles:
        if role not in decision:
            errors.append(f"{ledger}: the activation row does not name the profile role {role}")
    if hashlib.sha256("\n".join(cells[1:]).encode("utf-8")).hexdigest() != ACTIVATION_ROW_SHA256:
        errors.append(
            f"{ledger}: the activation row text changed; update ACTIVATION_ROW_SHA256 in "
            "scripts/validate-plan-standard-v6.py in the same reviewed change"
        )


def check_maturity_states(text: dict[str, str], errors: list[str]) -> None:
    contract = maturity_meanings(section(text["agents"], "## Maturity Register"))
    standard = maturity_meanings(section(text["standard"], "## 4. Capability maturity"))
    for state in STATES:
        if len(contract[state]) != 1:
            errors.append(f"{FILES['agents']}: the Maturity Register must define {state} exactly once")
        elif standard[state] != contract[state]:
            errors.append(
                f"{FILES['standard']}: Section 4 must define {state} exactly once, word for word as "
                f"{FILES['agents']} does ({contract[state][0]})"
            )


def check_no_stdlib_shadow(root: Path, errors: list[str]) -> None:
    for directory in (".", "scripts", "tests"):
        for entry in sorted((root / directory).glob("*")):
            name = entry.name.split(".")[0]  # also catches hashlib.abi3.so and tagged extension modules
            if name in sys.stdlib_module_names:
                errors.append(f"{directory}/{entry.name}: shadows the standard library module {name}")


def check(root: Path) -> list[str]:
    errors: list[str] = []
    text: dict[str, str] = {}
    for name, relative in FILES.items():
        path = root / relative
        try:
            text[name] = path.read_text(encoding="utf-8")
        except (OSError, UnicodeError) as exc:
            errors.append(f"{relative}: unreadable UTF-8 file: {exc}")
    if errors:
        return errors

    for name, expected in PINS.items():
        if sha256(root / FILES[name]) != expected:
            label = f"immutable historical {name}" if name in HISTORICAL else f"pinned {name}"
            errors.append(
                f"{FILES[name]}: {label} hash changed; move the pin in scripts/validate-plan-standard-v6.py "
                "only in the reviewed change that edits the file"
            )

    for name, snippets in REQUIRED.items():
        squashed = re.sub(r"\s+", " ", text[name])  # a rewrap must not hide or fake a rule
        for snippet in snippets:
            if re.sub(r"\s+", " ", snippet) not in squashed:
                errors.append(f"{FILES[name]}: missing required text: {snippet}")

    standard_squashed = re.sub(r"\s+", " ", text["standard"])
    for phrase in FORBIDDEN_STANDARD:
        if phrase in standard_squashed:
            errors.append(f"{FILES['standard']}: removed rule restored: {phrase}")

    core = tuple(re.findall(r"(?m)^## (\d+)\.", text["standard"]))
    if core != tuple(str(n) for n in range(1, 13)):
        errors.append(f"{FILES['standard']}: core sections must be exactly 1 through 12")
    check_maturity_states(text, errors)

    match = re.search(r"(?ms)^```markdown\s*$\n(.*?)^```\s*$", text["template"])
    if not match:
        errors.append(f"{FILES['template']}: packet template fence is missing")
    else:
        headings = tuple(
            m.group(1) for m in re.finditer(r"(?m)^## \d+\. (.+?)\s*$", match.group(1))
        )
        if headings != PACKET_HEADINGS:
            errors.append(f"{FILES['template']}: packet sections must be the exact 16-section scaffold")
        order = re.findall(r"(?m)^## (Document Control|Decisions|1\. Objective)\s*$", match.group(1))
        if order != ["Document Control", "Decisions", "1. Objective"]:
            errors.append(f"{FILES['template']}: the Decisions section must sit between Document Control and section 1")

    if "PROPOSED" in text["standard"].split("## 1.", 1)[0]:
        errors.append(f"{FILES['standard']}: document control still marks the standard proposed")
    check_ledger(text, errors)
    check_no_stdlib_shadow(root, errors)
    return errors


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--root", type=Path, default=Path(__file__).resolve().parents[1])
    args = parser.parse_args()
    errors = check(args.root.resolve())
    if errors:
        print("Standard 9.0.0 validation failed:")
        for error in errors:
            print(f"- {error}")
        return 1
    print("Standard 9.0.0 activation bundle passed.")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
