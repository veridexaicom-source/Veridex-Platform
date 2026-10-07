#!/usr/bin/env python3
"""Validate the pull-request contract and evidence-backed maturity claims."""

from __future__ import annotations

import argparse
import re
from pathlib import Path

REQUIRED = ("Outcome and scope", "Authority", "Verification", "Capability maturity claims", "Risk and rollback", "Independent review")
HIGH = {"Reconciled", "Running", "Verified"}


def section(text: str, name: str) -> str:
    match = re.search(rf"(?ms)^##\s+{re.escape(name)}\s*$(.*?)(?=^##\s+|\Z)", text)
    return match.group(1).strip() if match else ""


def table_rows(block: str) -> list[list[str]]:
    rows = []
    for line in block.splitlines():
        if not line.lstrip().startswith("|"):
            continue
        cells = [cell.strip() for cell in line.strip().strip("|").split("|")]
        if len(cells) == 4 and cells[0] not in {"Capability", "---"} and not set(cells[0]) <= {"-", ":"}:
            rows.append(cells)
    return rows


def evidence_path(cell: str) -> Path | None:
    match = re.search(r"(?:\[.*?\]\()?`?((?:docs/evidence)/[^`)\s]+)", cell)
    return Path(match.group(1)) if match else None


def check(text: str, root: Path = Path(".")) -> list[str]:
    errors = [f"missing required section: {name}" for name in REQUIRED if not section(text, name)]
    claims = section(text, "Capability maturity claims")
    rows = table_rows(claims)
    if claims and not rows:
        errors.append("maturity claim table has no data row; use the explicit None row")
    for capability, _from, to, evidence in rows:
        if capability.lower() == "none":
            continue
        if to not in {"Specified", "Coded", "Declared", *HIGH}:
            errors.append(f"{capability}: unknown target maturity state '{to}'")
            continue
        if to not in HIGH:
            continue
        path = evidence_path(evidence)
        if path is None or not path.as_posix().startswith("docs/evidence/"):
            errors.append(f"{capability}: {to} requires a docs/evidence path")
            continue
        full = root / path
        if not full.is_file():
            errors.append(f"{capability}: evidence file does not exist: {path.as_posix()}")
            continue
        body = full.read_text(encoding="utf-8", errors="replace").lower()
        for field in ("commit", "target identity", "utc", "result", "limitation"):
            if field not in body:
                errors.append(f"{capability}: evidence lacks required field '{field}'")
        required = {"Reconciled": "application", "Running": "endpointslice", "Verified": "failure"}[to]
        if required not in body:
            errors.append(f"{capability}: {to} evidence lacks '{required}' proof")
    return errors


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("body_file", type=Path)
    parser.add_argument("--root", type=Path, default=Path("."))
    args = parser.parse_args()
    errors = check(args.body_file.read_text(encoding="utf-8"), args.root)
    if errors:
        print("PR governance check failed:")
        for error in errors:
            print(f"- {error}")
        return 1
    print("PR governance check passed.")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
