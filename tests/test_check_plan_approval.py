"""Baseline and mutation tests for scripts/check-plan-approval.py."""

from __future__ import annotations

import importlib.util
import re
import subprocess
from pathlib import Path

import pytest

SPEC = importlib.util.spec_from_file_location("check_plan_approval", Path("scripts/check-plan-approval.py"))
checker = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(checker)  # type: ignore[union-attr]

PLAN = "docs/plans/demo-plan.md"
PLAN_TEXT = """# Demo plan

## Document Control

| Field | Value |
| --- | --- |
| Status | `PROPOSED` |
| Plan ID and revision | DEMO-PLAN {revision} |
| Created / revised | 2026-10-20 10:00 UTC / {revised} |

## Decisions

None open.
"""


def run(root: Path, *args: str) -> str:
    return subprocess.run(["git", "-C", str(root), *args], check=True, capture_output=True, text=True).stdout.strip()


def commit_plan(root: Path, revision: str, revised: str) -> str:
    (root / PLAN).parent.mkdir(parents=True, exist_ok=True)
    (root / PLAN).write_text(PLAN_TEXT.format(revision=revision, revised=revised), encoding="utf-8")
    run(root, "add", "-A")
    run(root, "-c", "user.name=t", "-c", "user.email=t@example.invalid", "commit", "-q", "-m", revision,
        "--date", "2026-10-20T10:00:00Z")
    return run(root, "rev-parse", "HEAD")


@pytest.fixture()
def repo(tmp_path: Path) -> dict:
    root = tmp_path / "repo"
    root.mkdir()
    run(root, "init", "-q")
    first = commit_plan(root, "1.0.0", "2026-10-20 10:00 UTC")
    second = commit_plan(root, "1.1.0", "2026-10-21 09:30 UTC")
    return {"root": root, "first": first, "second": second}


def record(sha: str, blob: str, *, revision="1.1.0", kind="revised", prior=None, diff=None,
           times="2026-10-20 10:00 UTC / 2026-10-21 09:30 UTC",
           message=None, when="2099-01-02 12:00 UTC", findings=None) -> str:
    message = message if message is not None else f"I approve DEMO-PLAN revision {revision} at {sha[:8]}"
    findings = findings if findings is not None else (
        "| ID | Severity | Status | Failure | Review record |\n| --- | --- | --- | --- | --- |\n"
        "| F1 | medium | resolved | example | review.md |\n"
    )
    return f"""# Plan approval: DEMO-PLAN revision {revision}

| Field | Value |
| --- | --- |
| Plan ID | DEMO-PLAN |
| Plan file | `{PLAN}` |
| Revision | {revision} |
| Commit SHA | `{sha}` |
| Plan blob | `{blob}` |
| Standard version in force | `VERIDEX-PLAN-STANDARD` 7.0.0 |
| Created or revised | {kind} |
| Created / revised | {times} |
| Previously approved | {prior} |
| Diff range | {diff} |
| Message time | {when} |
| Session | test-session |

## Owner message

> {message}

## Changes

- Adds a section.

## Owner report

### Findings

{findings}
### Open decisions

None.
"""


def write(repo: dict, text: str, name: str = "owner-approval-2099-01-02-rev1.1.0.md") -> list[str]:
    folder = repo["root"] / "docs" / "evidence" / "demo-plan"
    folder.mkdir(parents=True, exist_ok=True)
    for old in folder.glob("owner-approval-*.md"):
        old.unlink()
    (folder / name).write_text(text, encoding="utf-8")
    return [error for path in checker.records(repo["root"]) for error in checker.check_record(repo["root"], path)]


def good(repo: dict, **changes) -> str:
    sha, first = repo["second"], repo["first"]
    blob = run(repo["root"], "rev-parse", f"{sha}:{PLAN}")
    values = dict(prior=f"1.0.0 at `{first}`", diff=f"`{first}..{sha}`")
    values.update(changes)
    return record(sha, blob, **values)


def test_a_matching_revised_record_passes(repo: dict) -> None:
    assert write(repo, good(repo)) == []


def test_a_matching_created_record_passes(repo: dict) -> None:
    sha = repo["first"]
    blob = run(repo["root"], "rev-parse", f"{sha}:{PLAN}")
    text = record(sha, blob, revision="1.0.0", kind="created", prior="none", diff="none",
                  times="2026-10-20 10:00 UTC / 2026-10-20 10:00 UTC")
    assert write(repo, text, "owner-approval-2099-01-02-rev1.0.0.md") == []


def test_legacy_records_without_a_revision_in_the_name_are_not_checked(repo: dict) -> None:
    assert write(repo, "not a record", "owner-approval-2026-10-10.md") == []


@pytest.mark.parametrize(
    ("mutate", "expected"),
    [
        (lambda t, r: t.replace(r["second"], r["second"][:8], 1), "full 40-character"),
        (lambda t, r: re.sub(r"(\| Plan blob \| `)[0-9a-f]{40}", lambda m: m.group(1) + "0" * 40, t), "Plan blob"),
        (lambda t, r: t.replace("2026-10-21 09:30 UTC", "2026-10-21 09:31 UTC"), "differs from the plan's"),
        (lambda t, r: t.replace("| Revision | 1.1.0 |", "| Revision | 1.2.0 |"), "file name revision"),
        (lambda t, r: t.replace("| Created or revised | revised |", "| Created or revised | created |"), "created plan must have"),
        (lambda t, r: t.replace(f"`{r['first']}..", "`deadbeef.."), "Diff range must be"),
        (lambda t, r: t.replace("| Plan ID | DEMO-PLAN |", "| Plan ID | OTHER-PLAN |"), "does not name Plan ID"),
        (lambda t, r: t.replace("| Message time | 2099-01-02 12:00 UTC |", "| Message time | 2099-01-03 12:00 UTC |"), "file name date"),
        (lambda t, r: t.replace("| Message time | 2099-01-02 12:00 UTC |", "| Message time | 2099-01-02 noon |"), "Message time must read"),
        (lambda t, r: t.replace("| Session | test-session |\n", ""), "missing field 'Session'"),
        (lambda t, r: t.replace("- Adds a section.", "See the pull request."), "missing '## Changes' list"),
        (lambda t, r: t.replace("| F1 | medium |", "| F1 | critical |"), "has severity"),
        (lambda t, r: t.replace("| medium | resolved |", "| medium | ignored |"), "has status"),
        (lambda t, r: t.split("## Owner report")[0], "missing '## Owner report'"),
        (lambda t, r: t.replace("`VERIDEX-PLAN-STANDARD` 7.0.0", "7.0.0"), "Standard version in force"),
        (lambda t, r: t.replace("| Plan file | `docs/plans/demo-plan.md` |", "| Plan file | `../outside.md` |"), "repository-relative"),
    ],
)
def test_each_mismatch_fails_closed(repo: dict, mutate, expected: str) -> None:
    errors = write(repo, mutate(good(repo), repo))
    assert any(expected in error for error in errors), errors


@pytest.mark.parametrize("message", ["yes", "Yes, approve.", "go ahead", "OK proceed", "approved!", ""])
def test_a_bare_assent_is_never_an_approval(repo: dict, message: str) -> None:
    errors = write(repo, good(repo, message=message))
    assert any("bare assent" in error or "missing '## Owner message'" in error for error in errors), errors


def test_the_message_must_name_plan_revision_and_sha(repo: dict) -> None:
    errors = write(repo, good(repo, message="I approve the plan we discussed"))
    assert any("Plan ID" in e for e in errors)
    assert any("revision" in e for e in errors)
    assert any("commit SHA" in e for e in errors)


def test_a_sha_that_is_not_a_commit_fails(repo: dict) -> None:
    text = good(repo).replace(repo["second"], "f" * 40)
    assert any("is not a commit" in error for error in write(repo, text))


def test_a_sha_not_reachable_from_head_fails(repo: dict) -> None:
    root = repo["root"]
    run(root, "checkout", "-q", "-b", "side", repo["first"])
    side = commit_plan(root, "1.1.0", "2026-10-21 09:30 UTC")
    run(root, "checkout", "-q", "-")
    run(root, "reset", "-q", "--hard", repo["first"])
    blob = run(root, "rev-parse", f"{side}:{PLAN}")
    text = record(side, blob, prior=f"1.0.0 at `{repo['first']}`", diff=f"`{repo['first']}..{side}`")
    assert any("not reachable from HEAD" in error for error in write(repo, text))


def test_a_message_before_the_commit_fails(repo: dict) -> None:
    text = good(repo).replace("2099-01-02 12:00 UTC", "2026-01-02 12:00 UTC")
    errors = write(repo, text, "owner-approval-2026-01-02-rev1.1.0.md")
    assert any("earlier than the commit" in error for error in errors), errors


def test_a_duplicated_field_fails(repo: dict) -> None:
    text = good(repo).replace("| Session | test-session |", "| Session | test-session |\n| Session | other |")
    assert any("more than once" in error for error in write(repo, text))


def test_command_line_exit_codes(repo: dict, capsys) -> None:
    write(repo, good(repo))
    assert checker.main(["--root", str(repo["root"])]) == 0
    write(repo, good(repo, message="yes"))
    assert checker.main(["--root", str(repo["root"])]) == 1
    assert "Plan approval check failed" in capsys.readouterr().out


def test_the_checker_runs_in_ci_and_is_code_owned() -> None:
    ci = Path(".github/workflows/ci.yml").read_text(encoding="utf-8")
    assert "python3 scripts/check-plan-approval.py" in ci
    assert "tests/test_check_plan_approval.py" in ci
    owners = Path(".github/CODEOWNERS").read_text(encoding="utf-8")
    assert "/scripts/check-plan-approval.py " in owners
    assert "/tests/test_check_plan_approval.py " in owners
