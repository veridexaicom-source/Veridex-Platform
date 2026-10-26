#!/usr/bin/env python3
"""Audit Phase IS-0 of the ingestion plan: EG1-EG8 and EG63.

Reads the committed documents and reports PASS or FAIL per gate. It checks that
the evidence the gates name exists and says what the plan requires. It does not
judge whether a design is sound; that is the approver's job.

Run from the repository root:  python scripts/audit-ingestion-phase-is0.py
"""

from __future__ import annotations

import re
import subprocess
import sys
from pathlib import Path

PLAN = Path("docs/Engineering Documents/enterprise-ingestion-service-plan.md")
D1 = Path("docs/architecture/ingestion-service-architecture.md")
D2 = Path("docs/evidence/ingestion/reuse-matrix.md")
D3 = Path("docs/evidence/ingestion/source-provenance.md")
D4 = Path("docs/security/ingestion-threat-model.md")
D6 = Path("docs/architecture/ingestion-service-slos.md")
D7 = Path("docs/testing/ingestion-failure-matrix.md")
D8 = Path("docs/architecture/ingestion-migration.md")
D96 = Path("docs/architecture/ingestion-access-model.md")
MAP = Path("docs/architecture/ingestion-access-control-mapping.md")
C10 = Path("docs/security/ingestion-scanner-sandbox-design.md")
G3 = Path("docs/security/ingestion-model-egress-design.md")
SCHEMAS = sorted(Path("schemas/ingestion").rglob("*.schema.json"))


def text(path: Path) -> str:
    return path.read_text(encoding="utf-8") if path.is_file() else ""


def approved(path: Path) -> bool:
    status = re.search(r"(?m)^\| Status \|(.*)$", text(path))
    return bool(status and "`APPROVED`" in status.group(1))


def missing(*paths: Path) -> list[str]:
    return [str(p) for p in paths if not p.is_file()]


def eg1() -> list[str]:
    errs = [f"missing {m}" for m in missing(D2, D3)]
    for p in (D2, D3):
        if not approved(p):
            errs.append(f"{p.name} is not approved")
    if not re.search(r"Pinned commit \| `[0-9a-f]{40}`", text(D3)):
        errs.append("D3 does not pin a 40-character commit")
    rows = re.findall(r"(?m)^\| `[^`]+` \| \d+ \| `[0-9a-f]{12}` \| (\S+) \|", text(D3))
    allowed = {"ADAPT", "PORT-WITH-SUBJECT", "REJECT", "DEFER", "REFERENCE"}
    if len(rows) != 74 or not set(rows) <= allowed:
        errs.append(f"D3 inventory has {len(rows)} rows, expected 74 with known decisions")
    return errs


def eg2() -> list[str]:
    t = text(D1)
    errs = [f"missing {m}" for m in missing(D1)]
    if not approved(D1):
        errs.append("D1 is not approved")
    for needle in ("RESCAN_PENDING", "PROCESSING_FAILED", "Overlay flags", "its own outbox relay", "Restore rule"):
        if needle not in t:
            errs.append(f"D1 lacks '{needle}'")
    if "`UNKNOWN`" in t:
        errs.append("D1 still contains an UNKNOWN")
    return errs


def eg3() -> list[str]:
    t = text(D4)
    errs = [f"missing {m}" for m in missing(D4, C10, G3)]
    for p in (D4, C10, G3):
        if not approved(p):
            errs.append(f"{p.name} is not approved")
    rows = re.findall(r"(?m)^\| [A-KS]\d+ \|.*\| `([A-Z]+)`[^|]*\|$", t)
    # 90 threats is the v0.15 value from PR 754 (v0.14 had 86).
    if len(rows) != 90 or set(rows) - {"SPECIFIED", "ACCEPTED"}:
        errs.append(f"threat register has {len(rows)} rows with statuses {sorted(set(rows))}; expected 90 and no OPEN")
    if len(re.findall(r"(?m)^\| X\d \|", t)) != 5:
        errs.append("expected 5 rejected threats X1 to X5")
    return errs


def eg4() -> list[str]:
    if len(SCHEMAS) != 7:
        return [f"expected 7 schemas, found {len(SCHEMAS)}"]
    run = subprocess.run(
        [sys.executable, "-m", "pytest", "-q", "tests/test_ingestion_classification_schemas.py"],
        capture_output=True, text=True,
    )
    return [] if run.returncode == 0 else ["schema tests failed: " + run.stdout[-300:]]


def eg5() -> list[str]:
    t = text(D6)
    errs = [f"missing {m}" for m in missing(D6)]
    for needle in ("confirmed the capacity numbers", "confirmed them as provisional values", "## Retention", "Approved as provisional by Daniel Gessel"):
        if needle not in t:
            errs.append(f"D6 lacks '{needle}'")
    return errs


def eg6() -> list[str]:
    t = text(D7)
    errs = [f"missing {m}" for m in missing(D7)]
    if not approved(D7):
        errs.append("D7 is not approved")
    rows = {}
    for line in t.splitlines():
        m = re.match(r"^\| (F-\d+) \|", line)
        if m:
            cells = [c.strip() for c in line.strip().strip("|").split("|")]
            if len(cells) != 7 or not all(cells):
                errs.append(f"{m.group(1)} has an empty or missing column")
            rows[m.group(1)] = cells
    declared = re.findall(r"(?m)^\| ((?:W|TX)\d+) \|", t.split("## Boundaries")[1].split("## Kill points")[0])
    for b in declared:
        if not any(re.search(rf"\b{b}\b", c[1]) for c in rows.values() if len(c) > 1):
            errs.append(f"boundary {b} has no failure row")
    # 24 boundaries and 62 rows are the v0.15 values from PR 754 (v0.14 had 22 and 58).
    if len(declared) != 24 or len(rows) != 62:
        errs.append(f"expected 24 boundaries and 62 rows, found {len(declared)} and {len(rows)}")
    return errs


def eg7() -> list[str]:
    t = text(D8)
    errs = [f"missing {m}" for m in missing(D8)]
    if not approved(D8):
        errs.append("D8 is not approved")
    for needle in ("## Data preserved by every rollback", "## Rollback by layer", "## Mixed-version rules", "Temporal: workflows use versioning"):
        if needle not in t:
            errs.append(f"D8 lacks '{needle}'")
    for o in ("O1", "O2", "O3"):
        if not re.search(rf"(?m)^\| {o} \| Resolved", t):
            errs.append(f"D8 open decision {o} is not resolved")
    return errs


def eg63() -> list[str]:
    t = text(D96)
    errs = [f"missing {m}" for m in missing(D96, MAP)]
    nums = {int(n) for n in re.findall(r"(?m)^\| (\d+) \| ", t.split("## Approval record")[1])} if "## Approval record" in t else set()
    if not set(range(1, 22)) <= nums:
        errs.append(f"approval record lacks decisions {sorted(set(range(1, 22)) - nums)}")
    if "Verified titles" not in text(MAP) or "`DOCUMENTED`" not in text(MAP):
        errs.append("mapping is not verified")
    if "Executive Only reviewer #1" not in t or "Executive Only reviewer #2" not in t:
        errs.append("reviewer slots are not named")
    if "per-level key mechanism" not in t:
        errs.append("the key mechanism deferral is not recorded")
    return errs


def eg8() -> list[str]:
    errs = []
    t = text(PLAN)
    head = t.find("| Capability | Specified |")
    block = t[head:].split("\n\n", 1)[0].splitlines() if head >= 0 else []
    rows = [l for l in block[2:] if l.startswith("|")]
    if len(rows) != 10:
        errs.append(f"expected 10 maturity rows, found {len(rows)}")
    for line in rows:
        c = [x.strip() for x in line.strip().strip("|").split("|")]
        if c[0] == "Architecture and contracts":
            if c[3:6] != ["N/A", "N/A", "N/A"]:
                errs.append("architecture row claims Declared, Reconciled, or Running")
            if c[1:3] != ["Yes", "Yes"] or c[6] != "Yes":
                errs.append("architecture row should record Specified, Coded, and Verified for the contract schemas")
        else:
            if c[3:7] != ["No", "No", "No", "No"]:
                errs.append(f"{c[0]} claims a state beyond Specified and Coded")
    ids = [f"D{n}" for n in (*range(1, 9), 96, 97, 98)]
    for d in ids:
        if not re.search(rf"(?m)^\| {d} \|", t):
            errs.append(f"{d} is missing from the plan")
    return errs


GATES = [("EG1", eg1), ("EG2", eg2), ("EG3", eg3), ("EG4", eg4), ("EG5", eg5), ("EG6", eg6), ("EG7", eg7), ("EG63", eg63), ("EG8", eg8)]


def main() -> int:
    failed = 0
    for name, fn in GATES:
        errs = fn()
        if errs:
            failed += 1
            print(f"{name}: FAIL")
            for e in errs:
                print(f"  - {e}")
        else:
            print(f"{name}: PASS")
    print("Phase IS-0 audit: " + ("FAIL" if failed else "PASS"))
    return 1 if failed else 0


if __name__ == "__main__":
    raise SystemExit(main())
