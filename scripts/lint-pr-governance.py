#!/usr/bin/env python3
"""Validate the pull-request contract and evidence-backed maturity claims."""

from __future__ import annotations

import argparse
import re
from pathlib import Path

REQUIRED = ("Outcome and scope", "Authority", "Verification", "Capability maturity claims", "Risk and rollback", "Independent review")
HIGH = {"Reconciled", "Running", "Verified"}
STATES = {"Specified", "Coded", "Declared", *HIGH}
NONE_CELLS = {"none", "n/a", "na"}
HEADER = ["capability", "from", "to", "evidence"]
EVIDENCE_PREFIX = "docs/evidence/"
COMMENT = re.compile(r"<!--.*?-->", re.DOTALL)
LABEL_ONLY = re.compile(r"^\s*(?:[-*]\s+)?(?:\[[ xX]\]\s+)?[^:|]{0,80}:\s*$")


def normalize(text: str) -> str:
    """Drop HTML comments (invisible when rendered) and unify line endings."""
    return COMMENT.sub("", text.replace("\r\n", "\n").replace("\r", "\n"))


def section(text: str, name: str) -> str:
    match = re.search(rf"(?ms)^##\s+{re.escape(name)}\s*$(.*?)(?=^##\s+|\Z)", text)
    return match.group(1).strip() if match else ""


def heading_count(text: str, name: str) -> int:
    return len(re.findall(rf"(?m)^##\s+{re.escape(name)}\s*$", text))


def has_content(block: str) -> bool:
    """True when the block holds something other than empty or label-only template lines."""
    return any(line.strip() and not LABEL_ONLY.match(line) for line in block.splitlines())


def split_row(line: str) -> list[str]:
    return [cell.strip() for cell in line.strip().removeprefix("|").removesuffix("|").split("|")]


def is_delimiter(line: str) -> bool:
    return "|" in line and all(set(cell) <= {"-", ":", " "} and cell for cell in split_row(line))


def table_rows(block: str) -> tuple[list[list[str]], list[str]]:
    """Return the 4-cell data rows and every problem line.

    GitHub renders a row without leading pipes, so any line containing a pipe is a row.
    A header (the line before a delimiter row) must be exactly the expected columns, so a
    reordered header cannot swap what From and To mean.
    """
    lines = [line for line in block.splitlines() if "|" in line]
    rows, problems, header_seen = [], [], False
    for index, line in enumerate(lines):
        if is_delimiter(line):
            continue
        cells = split_row(line)
        if index + 1 < len(lines) and is_delimiter(lines[index + 1]):
            if [cell.lower() for cell in cells] != HEADER:
                problems.append(f"unexpected table header (columns must be {' | '.join(HEADER)}): {line.strip()}")
            header_seen = True
        elif len(cells) == 4:
            rows.append(cells)
        else:
            problems.append(f"malformed maturity claim row (need exactly 4 cells): {line.strip()}")
    if rows and not header_seen:
        problems.append("maturity claim table has no header row: | Capability | From | To | Evidence |")
    return rows, problems


def evidence_paths(cell: str) -> list[str]:
    """Every docs/evidence/ path in the cell; a match must start at a token boundary."""
    found = re.findall(r"(?:(?<=^)|(?<=[\s(`\[,;]))(docs/evidence/[^`)\]\s,;]+)", cell)
    return [path.rstrip(".:") for path in found]


def resolve_evidence(root: Path, rel: str) -> tuple[Path | None, str]:
    """Resolve rel inside root/docs/evidence; refuse traversal, symlink escape, non-files."""
    if not rel.isprintable() or "\\" in rel or any(part in {"", ".", ".."} for part in rel.split("/")[:-1] + [rel.rsplit("/", 1)[-1]]):
        return None, f"evidence path is not a normalized docs/evidence path: {rel}"
    try:
        base = (root / "docs" / "evidence").resolve()
        full = (root / rel).resolve()
    except (OSError, ValueError):
        return None, f"evidence path cannot be resolved: {rel!r}"
    if base != full and base not in full.parents:
        return None, f"evidence path escapes docs/evidence: {rel}"
    if not full.is_file():
        return None, f"evidence file does not exist: {rel}"
    return full, ""


def check(text: str, root: Path = Path(".")) -> list[str]:
    text = normalize(text)
    errors = [f"missing required section: {name}" for name in REQUIRED if not has_content(section(text, name))]
    # Only the first section of a name is parsed, so a repeat would hide content from the linter.
    errors += [f"duplicate section: {name}" for name in REQUIRED if heading_count(text, name) > 1]
    claims = section(text, "Capability maturity claims")
    rows, malformed = table_rows(claims)
    errors += malformed
    if claims and not rows:
        errors.append("maturity claim table has no data row; use the explicit None row")
    for capability, start, to, evidence in rows:
        if capability.lower() in NONE_CELLS:
            if not (start.lower() in NONE_CELLS and to.lower() in NONE_CELLS):
                errors.append(f"'{capability}' row must have N/A in From and To; it cannot carry a claim")
            continue
        if to not in STATES:
            errors.append(f"{capability}: unknown target maturity state '{to}'")
            continue
        if to not in HIGH:
            continue
        paths = evidence_paths(evidence)
        if not paths:
            errors.append(f"{capability}: {to} requires a docs/evidence path")
            continue
        for rel in paths:
            full, problem = resolve_evidence(root, rel)
            if full is None:
                errors.append(f"{capability}: {problem}")
                continue
            body = full.read_text(encoding="utf-8", errors="replace").lower()
            for field in ("commit", "target identity", "utc", "result", "limitation"):
                if field not in body:
                    errors.append(f"{capability}: evidence {rel} lacks required field '{field}'")
            required = {"Reconciled": "application", "Running": "endpointslice", "Verified": "failure"}[to]
            if required not in body:
                errors.append(f"{capability}: {to} evidence {rel} lacks '{required}' proof")
    return errors


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("body_file", type=Path)
    parser.add_argument("--root", type=Path, default=Path("."))
    args = parser.parse_args()
    errors = check(args.body_file.read_text(encoding="utf-8", errors="replace"), args.root)
    if errors:
        print("PR governance check failed:")
        for error in errors:
            print(f"- {error}")
        return 1
    print("PR governance check passed.")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
