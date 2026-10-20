#!/usr/bin/env python3
"""Fail closed when the Standard 5.0.0 activation bundle drifts."""

from __future__ import annotations

import argparse
import hashlib
import re
from pathlib import Path


FILES = {
    "standard": Path("docs/plan-and-phase-standard.md"),
    "archive": Path("docs/archive/plan-and-phase-standard-4.0.0.md"),
    "template": Path("docs/templates/plan-and-closure-template-v5.md"),
    "profile": Path("docs/governance/agent-team-execution-profile-v5.md"),
    "workflow": Path("docs/build-workflow.md"),
    "agents": Path("AGENTS.md"),
    "ledger": Path("docs/evidence/gate-ledger.md"),
}
ARCHIVE_SHA256 = "a79aa368ac6f55ae9318d26a672d9626b551f5e92555e93e0a4ba0f73d91f3f3"
CORE_HEADINGS = tuple(f"## {n}." for n in range(1, 13))
PACKET_HEADINGS = (
    "Objective", "Preconditions and Dependencies", "Scope", "Processes Activated",
    "Invariants", "Deliverables", "Capability Maturity", "Technical Detail",
    "Failure Model", "Observability and SLOs", "Security and Privacy",
    "Migration and Compatibility", "Exit Gates", "Rollback",
    "Residual Risks and Deferred Work", "Evidence Manifest",
)
REQUIRED = {
    "standard": (
        "| Version | `5.0.0` |",
        "| Status | `ACTIVE` upon the repository owner's merge",
        "UTC committer time of the owner-merged activation pull request",
        "archive/plan-and-phase-standard-4.0.0.md",
        "States cannot be skipped.",
        "Every validator change includes a passing baseline and a mutation",
        "an agent MUST NOT merge this activation",
    ),
    "template": (
        "`VERIDEX-PLAN-STANDARD` 5.0.0",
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
    ),
    "workflow": (
        "Follow Section 2 of the standard in order:",
        "The Section 7 cap is cumulative per packet and change.",
        "Sections 5 and 9 of the standard.",
    ),
    "agents": (
        "`docs/plan-and-phase-standard.md` Section 6",
        "`docs/plan-and-phase-standard.md` Section 10",
        "loop in Section 7 of `docs/plan-and-phase-standard.md`",
    ),
}
# The activation row is found by what it says, never by its ID or position: the
# ledger is append-only, so later rows follow it, and the row takes whichever ID
# is next when the owner merges.
ACTIVATION_ROW_TEXT = "Activate `VERIDEX-PLAN-STANDARD` 5.0.0 through pull request #694."
ACTIVATION_ROW_PR = "https://github.com/veridexaicom-source/Veridex-Platform/pull/694"
ACTIVATION_ROW_END = "This is an owner-only activation decision; an agent must not merge it. |"
DECISION_ROW = re.compile(r"^\| O\d+ \|")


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

    digest = hashlib.sha256((root / FILES["archive"]).read_bytes()).hexdigest()
    if digest != ARCHIVE_SHA256:
        errors.append(f"{FILES['archive']}: immutable 4.0.0 archive hash changed")

    for name, snippets in REQUIRED.items():
        for snippet in snippets:
            if snippet not in text[name]:
                errors.append(f"{FILES[name]}: missing required text: {snippet}")

    core = tuple(re.findall(r"(?m)^## (\d+)\.", text["standard"]))
    if core != tuple(str(n) for n in range(1, 13)):
        errors.append(f"{FILES['standard']}: core sections must be exactly 1 through 12")

    match = re.search(r"(?ms)^```markdown\s*$\n(.*?)^```\s*$", text["template"])
    if not match:
        errors.append(f"{FILES['template']}: packet template fence is missing")
    else:
        packet = match.group(1)
        headings = tuple(
            m.group(1) for m in re.finditer(r"(?m)^## \d+\. (.+?)\s*$", packet)
        )
        if headings != PACKET_HEADINGS:
            errors.append(f"{FILES['template']}: packet sections must be the exact 16-section scaffold")

    for state in ("Specified", "Coded", "Declared", "Reconciled", "Running", "Verified"):
        if f"| {state} |" not in text["standard"]:
            errors.append(f"{FILES['standard']}: missing maturity state {state}")

    if "PROPOSED" in text["standard"].split("## 1.", 1)[0]:
        errors.append(f"{FILES['standard']}: document control still marks the standard proposed")
    rows = [
        line
        for line in text["ledger"].splitlines()
        if DECISION_ROW.match(line) and ACTIVATION_ROW_TEXT in line
    ]
    if len(rows) != 1:
        errors.append(
            f"{FILES['ledger']}: exactly one decision row must activate Standard 5.0.0, found {len(rows)}"
        )
    elif len(rows[0].strip().strip("|").split(" | ")) != 5:
        errors.append(
            f"{FILES['ledger']}: the activation row must have the table's five cells "
            "(#, Date, Conflict, Decision, Decided by)"
        )
    else:
        if ACTIVATION_ROW_PR not in rows[0].rsplit("|", 2)[-2]:
            errors.append(f"{FILES['ledger']}: the activation row's Decided by cell must link pull request #694")
        if not rows[0].endswith(ACTIVATION_ROW_END):
            errors.append(f"{FILES['ledger']}: the activation row must state that it is owner-only")
    return errors


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--root", type=Path, default=Path(__file__).resolve().parents[1])
    args = parser.parse_args()
    errors = check(args.root.resolve())
    if errors:
        print("Standard 5.0.0 validation failed:")
        for error in errors:
            print(f"- {error}")
        return 1
    print("Standard 5.0.0 activation bundle passed.")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
