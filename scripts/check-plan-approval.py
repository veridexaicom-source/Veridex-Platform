#!/usr/bin/env python3
"""Fail closed when a plan approval record does not match the plan it approves.

Standard 7.0.0 Section 7 and the plan approval rule of AGENTS.md 2.1 (Governing
Decisions, "Plan approvals and review counts"; AGENTS.md 3.0 keeps the record file
only for a full plan, see 5.8 and 6.21): a plan is approved by the owner's typed message, which the
agent records in docs/evidence/<plan>/owner-approval-<UTC date>-rev<revision>.md.
This checker reads every such record and compares it with git. It proves the
record is consistent with the plan file; it cannot prove who typed the message.
The owner's merge of the pull request that adds the record does that.

Files named owner-approval-<date>.md (without -rev) predate the rule and are
not checked. Run from anywhere; --root selects the repository.
"""

from __future__ import annotations

import argparse
import re
import subprocess
import sys
from datetime import datetime, timezone
from pathlib import Path

RECORD_NAME = re.compile(r"^owner-approval-(\d{4}-\d{2}-\d{2})-rev(.+)\.md$")
SHA = re.compile(r"^[0-9a-f]{40}$")
UTC_TIME = re.compile(r"^(\d{4}-\d{2}-\d{2}) (\d{2}):(\d{2}) UTC$")
VERSION = re.compile(r"^`VERIDEX-PLAN-STANDARD` \d+\.\d+\.\d+$")
PRIOR = re.compile(r"^(.+?) at `([0-9a-f]{40})`$")
FIELDS = (
    "Plan ID",
    "Plan file",
    "Revision",
    "Commit SHA",
    "Plan blob",
    "Standard version in force",
    "Created or revised",
    "Created / revised",
    "Previously approved",
    "Diff range",
    "Message time",
    "Session",
)
SEVERITIES = {"high", "medium", "low", "info"}
STATUSES = {"resolved", "open", "accepted"}
# A message made only of these words is a bare assent and never an approval.
ASSENT_WORDS = {
    "yes", "y", "yep", "yeah", "ok", "okay", "sure", "approve", "approved", "go", "ahead",
    "proceed", "do", "it", "lgtm", "fine", "agreed", "agree", "please", "confirm", "confirmed",
}
MAX_RECORD = 200_000


class GitError(Exception):
    pass


def git(root: Path, *args: str) -> str:
    try:
        done = subprocess.run(
            ["git", "-C", str(root), *args], capture_output=True, text=True, encoding="utf-8", timeout=60
        )
    except (OSError, subprocess.TimeoutExpired) as exc:
        raise GitError(f"git {' '.join(args)}: {exc}") from exc
    if done.returncode != 0:
        raise GitError(f"git {' '.join(args)}: {done.stderr.strip() or 'failed'}")
    return done.stdout


def strip_code(value: str) -> str:
    value = value.strip()
    if len(value) >= 2 and value.startswith("`") and value.endswith("`") and value.count("`") == 2:
        return value[1:-1]
    return value


def cells(line: str) -> list[str]:
    return [cell.strip() for cell in line.strip().strip("|").split("|")]


def field_table(text: str, errors: list[str]) -> dict[str, str]:
    """The first table, read as Field | Value rows. A field may appear only once."""
    values: dict[str, str] = {}
    seen_table = False
    for line in text.splitlines():
        if line.startswith("|"):
            seen_table = True
            row = cells(line)
            if len(row) != 2 or row[0] in ("Field", "---") or set(row[0]) <= {"-", " "}:
                continue
            if row[0] in values:
                errors.append(f"field '{row[0]}' appears more than once")
            values[row[0]] = row[1]
        elif seen_table:
            break
    for name in FIELDS:
        if not values.get(name):
            errors.append(f"missing field '{name}'")
    return values


def section(text: str, heading: str) -> str:
    match = re.search(rf"(?ms)^## {re.escape(heading)}\s*$\n(.*?)(?=^## |\Z)", text)
    return match.group(1) if match else ""


def is_bare_assent(message: str) -> bool:
    words = re.findall(r"[a-z0-9]+", message.lower())
    return not words or set(words) <= ASSENT_WORDS


def document_control(plan: str) -> str:
    """The plan's text before its Decisions section or section 1."""
    end = re.search(r"(?m)^## (Decisions|1\.)", plan)
    return plan[: end.start()] if end else plan


def plan_created_revised(control: str) -> str | None:
    for line in control.splitlines():
        if line.startswith("|"):
            row = cells(line)
            if len(row) >= 2 and row[0] == "Created / revised":
                return row[1]
    return None


def parse_time(value: str) -> datetime | None:
    match = UTC_TIME.match(value)
    if not match:
        return None
    try:
        return datetime.strptime(f"{match.group(1)} {match.group(2)}:{match.group(3)}", "%Y-%m-%d %H:%M").replace(
            tzinfo=timezone.utc
        )
    except ValueError:
        return None


def check_owner_report(text: str, errors: list[str]) -> None:
    report = section(text, "Owner report")
    if not report.strip():
        errors.append("missing '## Owner report' section (a copy of the owner report at approval)")
        return
    findings = re.search(r"(?ms)^### Findings\s*$\n(.*?)(?=^### |\Z)", report)
    if not findings or not re.search(r"(?m)^### Open decisions\s*$", report):
        errors.append("the owner report needs '### Findings' and '### Open decisions' parts")
        return
    lines = [line for line in findings.group(1).splitlines() if line.startswith("|")]
    if not lines:
        if "none." not in findings.group(1).lower():
            errors.append("the Findings part has no table; write 'None.' when there are none")
        return
    if cells(lines[0])[:3] != ["ID", "Severity", "Status"]:
        errors.append("the Findings table must start with the columns ID | Severity | Status")
        return
    for line in lines[2:]:
        row = cells(line)
        if len(row) < 3 or not row[0]:
            errors.append(f"owner report row '{line.strip()}' needs ID, Severity and Status")
            continue
        if row[1].lower() not in SEVERITIES:
            errors.append(f"owner report row '{row[0]}' has severity '{row[1]}', not one of {sorted(SEVERITIES)}")
        if row[2].lower() not in STATUSES:
            errors.append(f"owner report row '{row[0]}' has status '{row[2]}', not one of {sorted(STATUSES)}")


def check_record(root: Path, path: Path) -> list[str]:
    errors: list[str] = []
    name = RECORD_NAME.match(path.name)
    assert name
    try:
        if path.stat().st_size > MAX_RECORD:
            return [f"larger than {MAX_RECORD} bytes"]
        text = path.read_text(encoding="utf-8")
    except (OSError, UnicodeError) as exc:
        return [f"unreadable UTF-8 file: {exc}"]
    values = field_table(text, errors)
    if errors:
        return errors

    plan_id = values["Plan ID"]
    plan_file = strip_code(values["Plan file"])
    revision = values["Revision"]
    sha = strip_code(values["Commit SHA"])
    blob = strip_code(values["Plan blob"])
    kind = values["Created or revised"].lower()

    if name.group(2) != revision:
        errors.append(f"file name revision '{name.group(2)}' differs from the Revision field '{revision}'")
    if not VERSION.match(values["Standard version in force"]):
        errors.append("Standard version in force must read `VERIDEX-PLAN-STANDARD` X.Y.Z")
    message_time = parse_time(values["Message time"])
    if message_time is None:
        errors.append("Message time must read YYYY-MM-DD HH:MM UTC")
    elif message_time.strftime("%Y-%m-%d") != name.group(1):
        errors.append("the file name date differs from the Message time date")
    if not SHA.match(sha):
        errors.append("Commit SHA must be the full 40-character lower-case SHA")
        return errors
    if not SHA.match(blob):
        errors.append("Plan blob must be the full 40-character blob ID")
    if plan_file.startswith(("/", "\\")) or ".." in Path(plan_file).parts:
        errors.append("Plan file must be a repository-relative path")
        return errors

    try:
        git(root, "cat-file", "-e", f"{sha}^{{commit}}")
    except GitError:
        errors.append(f"Commit SHA {sha} is not a commit in this repository")
        return errors
    try:
        git(root, "merge-base", "--is-ancestor", sha, "HEAD")
    except GitError:
        errors.append(f"Commit SHA {sha} is not reachable from HEAD")
    try:
        actual_blob = git(root, "rev-parse", f"{sha}:{plan_file}").strip()
        plan = git(root, "show", f"{sha}:{plan_file}")
    except GitError:
        errors.append(f"{plan_file} does not exist at {sha}")
        return errors
    if blob != actual_blob:
        errors.append(f"Plan blob {blob} differs from the blob of {plan_file} at {sha} ({actual_blob})")

    control = document_control(plan)
    if plan_id not in control:
        errors.append(f"the plan's document control at {sha} does not name Plan ID '{plan_id}'")
    if revision not in control:
        errors.append(f"the plan's document control at {sha} does not name revision '{revision}'")
    plan_times = plan_created_revised(control)
    if plan_times is None:
        errors.append(f"the plan at {sha} has no 'Created / revised' row")
    elif plan_times != values["Created / revised"]:
        errors.append(f"Created / revised '{values['Created / revised']}' differs from the plan's '{plan_times}'")

    if message_time is not None:
        try:
            committed = datetime.fromtimestamp(int(git(root, "show", "-s", "--format=%ct", sha).strip()), timezone.utc)
            if message_time < committed.replace(second=0):
                errors.append("Message time is earlier than the commit it approves")
        except (GitError, ValueError):
            errors.append(f"cannot read the commit time of {sha}")

    prior = values["Previously approved"]
    diff_range = strip_code(values["Diff range"])
    if kind == "created":
        if prior.lower() != "none" or diff_range.lower() != "none":
            errors.append("a created plan must have Previously approved 'none' and Diff range 'none'")
    elif kind == "revised":
        match = PRIOR.match(prior)
        if not match:
            errors.append("a revised plan needs Previously approved as '<revision> at `<full SHA>`'")
        else:
            prior_sha = match.group(2)
            try:
                git(root, "cat-file", "-e", f"{prior_sha}^{{commit}}")
                git(root, "merge-base", "--is-ancestor", prior_sha, sha)
            except GitError:
                errors.append(f"previously approved SHA {prior_sha} is not an ancestor of {sha}")
            if diff_range != f"{prior_sha}..{sha}":
                errors.append(f"Diff range must be `{prior_sha}..{sha}`")
            if match.group(1) == revision:
                errors.append("a revised plan must have a new revision")
    else:
        errors.append("Created or revised must be 'created' or 'revised'")

    message = "\n".join(line[1:].strip() for line in section(text, "Owner message").splitlines() if line.startswith(">"))
    if not message.strip():
        errors.append("missing '## Owner message' quoted with '>'")
    else:
        if is_bare_assent(message):
            errors.append("the owner message is a bare assent and never an approval")
        if plan_id.lower() not in message.lower():
            errors.append("the owner message does not name the Plan ID")
        if revision.lower() not in message.lower():
            errors.append("the owner message does not name the revision")
        if not re.search(rf"\b{sha[:8]}", message.lower()):
            errors.append("the owner message does not name the commit SHA (at least its first 8 characters)")
    if not re.search(r"(?m)^\s*[-*] \S", section(text, "Changes")):
        errors.append("missing '## Changes' list (at least one item)")
    check_owner_report(text, errors)
    return errors


def records(root: Path) -> list[Path]:
    base = root / "docs" / "evidence"
    if not base.is_dir():
        return []
    return sorted(path for path in base.rglob("owner-approval-*.md") if RECORD_NAME.match(path.name))


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--root", type=Path, default=Path(__file__).resolve().parents[1])
    args = parser.parse_args(argv)
    root = args.root.resolve()
    failures = 0
    found = records(root)
    for path in found:
        for error in check_record(root, path):
            failures += 1
            print(f"{path.relative_to(root).as_posix()}: {error}")
    if failures:
        print(f"Plan approval check failed: {failures} problem(s).")
        return 1
    print(f"Plan approval check passed: {len(found)} record(s).")
    return 0


if __name__ == "__main__":
    sys.exit(main())
