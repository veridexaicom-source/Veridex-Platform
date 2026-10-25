#!/usr/bin/env python3
"""Check or append the pending ledger decisions.

A decision may be written as a file in docs/evidence/ledger-pending/ instead of
its own ledger pull request. A pending file is a proposal. A batch pull request
appends the files, in file-name order, as rows at the end of the ordering
decisions table of docs/evidence/gate-ledger.md and deletes them. The decision
binds when the owner merges that pull request (AGENTS.md, Governing Decisions).

  ledger-batch.py --check
      Validate every pending file. Changes nothing.
  ledger-batch.py --apply --pr-url https://github.com/<owner>/<repo>/pull/<n>
      Append the pending files and delete them. Does nothing when there are none.

Standard library only; reads and writes only the two paths below.
"""

from __future__ import annotations

from pathlib import Path
import re
import sys


ROOT = Path(__file__).resolve().parents[1]
PENDING_DIR = "docs/evidence/ledger-pending"
LEDGER = "docs/evidence/gate-ledger.md"
TABLE_HEADING = "## Ordering decisions"
FIELDS = ("Date", "Conflict", "Decision")
OPTIONAL = ("Source",)
NAME = re.compile(r"\d{4}-\d{2}-\d{2}-[a-z0-9][a-z0-9-]*\.md")
DATE = re.compile(r"\d{4}-\d{2}-\d{2}")
STATUS = "Status: PENDING. A proposal; it binds only when the owner merges the batch pull request that appends it."
PR_URL = re.compile(r"https://github\.com/[A-Za-z0-9._-]+/[A-Za-z0-9._-]+/pull/[0-9]+")
ROW_ID = re.compile(r"^\| O(\d+) \|")
MAX_BYTES = 20_000


class BatchError(Exception):
    pass


def read(path: Path, limit: int | None = MAX_BYTES) -> str:
    if path.is_symlink() or not path.is_file():
        raise BatchError(f"{path.name}: missing or not a regular file")
    data = path.read_bytes()
    if limit is not None and len(data) > limit:
        raise BatchError(f"{path.name}: larger than {limit} bytes")
    try:
        return data.decode("utf-8").replace("\r\n", "\n")
    except UnicodeDecodeError as exc:
        raise BatchError(f"{path.name}: not valid UTF-8 ({exc})") from exc


def pending_files() -> list[Path]:
    directory = ROOT / PENDING_DIR
    if not directory.is_dir():
        return []
    return sorted(p for p in directory.iterdir() if p.name != "README.md")


def parse(path: Path) -> dict[str, str]:
    """One pending file: a title line, the status line, then 'Field: text' lines."""
    if not NAME.fullmatch(path.name):
        raise BatchError(f"{path.name}: the name must be YYYY-MM-DD-slug.md (lower case letters, digits, hyphens)")
    lines = [line.rstrip() for line in read(path).split("\n") if line.strip()]
    if not lines or not lines[0].startswith("# "):
        raise BatchError(f"{path.name}: the first line must be a '# ' title")
    if STATUS not in lines:
        raise BatchError(f"{path.name}: missing the exact status line: {STATUS}")
    found: dict[str, str] = {}
    for line in lines[1:]:
        if line == STATUS:
            continue
        key, sep, value = line.partition(": ")
        if not sep or key not in FIELDS + OPTIONAL:
            raise BatchError(f"{path.name}: unexpected line '{line[:60]}' (allowed fields: {', '.join(FIELDS + OPTIONAL)}; one line each)")
        if key in found:
            raise BatchError(f"{path.name}: field {key} appears twice")
        if not value.strip():
            raise BatchError(f"{path.name}: field {key} is empty")
        if "|" in value:
            raise BatchError(f"{path.name}: field {key} contains '|', which would break the ledger table")
        found[key] = value.strip()
    missing = [f for f in FIELDS if f not in found]
    if missing:
        raise BatchError(f"{path.name}: missing fields {missing}")
    if not DATE.fullmatch(found["Date"]):
        raise BatchError(f"{path.name}: Date must be YYYY-MM-DD")
    return found


def check() -> list[str]:
    errors: list[str] = []
    for path in pending_files():
        try:
            parse(path)
        except BatchError as exc:
            errors.append(str(exc))
    return errors


def table_end(lines: list[str]) -> tuple[int, int]:
    """The index after the last row of the ordering table, and the highest O number in it."""
    try:
        start = lines.index(TABLE_HEADING)
    except ValueError as exc:
        raise BatchError(f"{LEDGER}: no '{TABLE_HEADING}' heading") from exc
    last = -1
    highest = 0
    for index in range(start + 1, len(lines)):
        line = lines[index]
        if line.startswith("## "):
            break
        match = ROW_ID.match(line)
        if match:
            last = index
            highest = max(highest, int(match.group(1)))
    if last == -1:
        raise BatchError(f"{LEDGER}: no decision rows under '{TABLE_HEADING}'")
    return last + 1, highest


def apply(pr_url: str) -> list[str]:
    if not PR_URL.fullmatch(pr_url):
        raise BatchError("--pr-url must be a https://github.com/<owner>/<repo>/pull/<number> link")
    files = pending_files()
    if not files:
        return []
    parsed = [(path, parse(path)) for path in files]
    ledger_path = ROOT / LEDGER
    lines = read(ledger_path, limit=None).split("\n")  # the size limit is for pending files only
    at, highest = table_end(lines)
    rows = []
    for offset, (_, fields) in enumerate(parsed, 1):
        decided_by = f"The repository owner, by merging {pr_url} (ledger batch)."
        if "Source" in fields:
            decided_by += f" Proposed in {fields['Source']}."
        rows.append(f"| O{highest + offset} | {fields['Date']} | {fields['Conflict']} | {fields['Decision']} | {decided_by} |")
    lines[at:at] = rows
    ledger_path.write_bytes("\n".join(lines).encode("utf-8"))
    for path, _ in parsed:
        path.unlink()
    return [row.split(" | ")[0].lstrip("| ") for row in rows]


def main(argv: list[str] | None = None) -> int:
    args = sys.argv[1:] if argv is None else argv
    try:
        if args == ["--check"]:
            errors = check()
            if errors:
                print("Pending ledger check failed:", file=sys.stderr)
                print("\n".join(f"- {e}" for e in errors), file=sys.stderr)
                return 1
            print(f"Pending ledger check passed: {len(pending_files())} pending.")
            return 0
        if len(args) == 3 and args[0] == "--apply" and args[1] == "--pr-url":
            ids = apply(args[2])
            print(f"Appended {', '.join(ids)}." if ids else "Nothing pending.")
            return 0
    except BatchError as exc:
        print(f"Ledger batch failed: {exc}", file=sys.stderr)
        return 1
    print("usage: ledger-batch.py --check | --apply --pr-url <pull request link>", file=sys.stderr)
    return 2


if __name__ == "__main__":
    raise SystemExit(main())
