import importlib.util
import os
import re
import subprocess
from pathlib import Path

import pytest


SPEC = importlib.util.spec_from_file_location(
    "lint_plan_template", Path("scripts/lint-plan-template.py")
)
assert SPEC is not None and SPEC.loader is not None
lint_plan_template = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(lint_plan_template)


def test_canonical_template_passes() -> None:
    path = Path("docs/plan-and-phase-standard.md")
    assert lint_plan_template.check(path) == []


@pytest.mark.parametrize("state", ["Specified", "Coded", "Declared", "Reconciled", "Running", "Verified"])
def test_missing_maturity_state_fails(tmp_path: Path, state: str) -> None:
    standard = Path("docs/plan-and-phase-standard.md")
    source = lint_plan_template.validation_text(standard, standard.read_text(encoding="utf-8"))
    docs = tmp_path / "docs"
    docs.mkdir()
    candidate = docs / "new-service-plan.md"
    candidate.write_text(
        source.replace(f"| {state} |", "| Missing |"),
        encoding="utf-8",
    )
    errors = lint_plan_template.check(candidate)
    assert any(state in error for error in errors)


def test_non_plan_document_is_ignored(tmp_path: Path) -> None:
    candidate = tmp_path / "runbook.md"
    candidate.write_text("# Recovery Runbook\n", encoding="utf-8")
    assert lint_plan_template.check(candidate) == []


@pytest.mark.parametrize("version", ["4.0.0", "5.0.0", "6.0.0", "7.0.0"])
def test_archived_standard_is_historical_not_a_new_plan(version: str) -> None:
    # CI lists it as an added document (a copy, not a rename), so it must be exempt.
    archive = Path(f"docs/archive/plan-and-phase-standard-{version}.md")
    assert archive.exists()
    assert lint_plan_template.check(archive) == []
    assert lint_plan_template.check(archive, require_canonical=True) == []


@pytest.mark.parametrize(
    "relative",
    [
        "docs/archive/another-plan.md",  # the directory is not exempt
        "docs/archive/plan-and-phase-standard-4.0.1.md",  # only the pinned name is exempt
        "docs/other/plan-and-phase-standard-4.0.0.md",  # the name elsewhere is not exempt
        "docs/foo/docs/archive/plan-and-phase-standard-4.0.0.md",  # a path tail is not the archive
        "plans/docs/archive/plan-and-phase-standard-4.0.0.md",
        "docs/archive/sub/plan-and-phase-standard-4.0.0.md",
    ],
)
def test_archive_exemption_is_exact(tmp_path: Path, relative: str) -> None:
    candidate = tmp_path / relative
    candidate.parent.mkdir(parents=True)
    candidate.write_text("# A plan\n\nNo scaffold.\n", encoding="utf-8")
    assert lint_plan_template.check(candidate) != []


TEMPLATE = Path("docs/templates/plan-and-closure-template-v6.md")


def template_copy(tmp_path: Path, change) -> Path:
    candidate = tmp_path / "docs" / "templates" / TEMPLATE.name
    candidate.parent.mkdir(parents=True)
    candidate.write_text(change(TEMPLATE.read_text(encoding="utf-8")), encoding="utf-8")
    return candidate


def test_real_template_passes_its_own_lint() -> None:
    assert lint_plan_template.check(TEMPLATE) == []
    assert lint_plan_template.check(TEMPLATE, require_canonical=True) == []


@pytest.mark.parametrize("marker", lint_plan_template.CANONICAL_MARKERS)
def test_template_change_that_drops_a_canonical_marker_fails(tmp_path: Path, marker: str, monkeypatch) -> None:
    # A change to the template alone must be linted; the standard need not be in the diff.
    candidate = template_copy(tmp_path, lambda text: text.replace(marker, "REMOVED", 1))
    monkeypatch.setattr(lint_plan_template, "CANONICAL_TEMPLATE", candidate)
    errors = lint_plan_template.check(candidate)
    assert errors
    if marker != "| Standard version |":  # without it the document is read as a legacy plan instead
        assert any(marker in error for error in errors)


def test_template_without_a_scaffold_fence_fails(tmp_path: Path, monkeypatch) -> None:
    candidate = template_copy(tmp_path, lambda text: text.replace("```markdown", "```text"))
    monkeypatch.setattr(lint_plan_template, "CANONICAL_TEMPLATE", candidate)
    assert lint_plan_template.check(candidate) == ["canonical scaffold is missing or malformed"]


def test_standard_lint_fails_closed_when_the_template_is_unreadable(monkeypatch) -> None:
    monkeypatch.setattr(lint_plan_template, "CANONICAL_TEMPLATE", Path("docs/templates/does-not-exist.md"))
    standard = Path("docs/plan-and-phase-standard.md")
    assert lint_plan_template.check(standard) == ["canonical scaffold is missing or malformed"]


def test_compatibility_files_are_pointers_only() -> None:
    pointer = Path("docs/planning-standard.md")
    assert pointer.read_text(encoding="utf-8") == "[Canonical Plan, Phase, and Unit Build Standard](plan-and-phase-standard.md)\n"
    # The scaffold lives only in the standard; a second template copy must not return.
    assert not Path("docs/templates/plan-and-phase-template.md").exists()


def test_canonical_standard_contains_complete_evidence_contract() -> None:
    source = Path("docs/plan-and-phase-standard.md").read_text(encoding="utf-8")
    template = Path("docs/templates/plan-and-closure-template-v6.md").read_text(encoding="utf-8")
    for field in ("Packet rev", "Commit/image", "Invocation", "Limits"):
        assert field in template
    for field in ("packet path and revision", "tested commit", "exact sanitized invocation", "limitations"):
        assert field in source
    assert "## 2. One-unit lifecycle" in source
    assert "## 9. Closure" in source


def test_headings_inside_fence_do_not_satisfy_plan_contract(tmp_path: Path) -> None:
    candidate = tmp_path / "docs" / "fenced-plan.md"
    candidate.parent.mkdir()
    headings = "\n".join(f"## {i}. {heading}" for i, heading in enumerate(lint_plan_template.REQUIRED_HEADINGS, 1))
    maturity = "\n".join(lint_plan_template.MATURITY_LINES)
    candidate.write_text(f"# Fenced Plan\n\n```markdown\n{headings}\n{maturity}\n```\n", encoding="utf-8")
    errors = lint_plan_template.check(candidate)
    assert any("missing required section" in error for error in errors)


def test_canonical_scaffold_must_be_a_markdown_fence(tmp_path: Path) -> None:
    template = lint_plan_template.CANONICAL_TEMPLATE
    assert lint_plan_template.validation_text(
        Path("docs/plan-and-phase-standard.md"),
        Path("docs/plan-and-phase-standard.md").read_text(encoding="utf-8"),
    ).startswith("# [Plan, Phase, or Unit Name]")
    assert template.is_file()


def test_every_phase_requires_all_sections(tmp_path: Path) -> None:
    source = lint_plan_template.validation_text(
        Path("docs/plan-and-phase-standard.md"),
        Path("docs/plan-and-phase-standard.md").read_text(encoding="utf-8"),
    )
    second = source.replace("## 9. Failure Model\n", "## 9. Missing Failure Model\n", 1)
    candidate = tmp_path / "docs" / "two-phase-plan.md"
    candidate.parent.mkdir()
    candidate.write_text(source + "\n" + second, encoding="utf-8")
    errors = lint_plan_template.check(candidate)
    assert any("Failure Model appears 1 times; Objective appears 2 times" in error for error in errors)


def test_maturity_definitions_must_be_in_each_maturity_section(tmp_path: Path) -> None:
    source = lint_plan_template.validation_text(
        Path("docs/plan-and-phase-standard.md"),
        Path("docs/plan-and-phase-standard.md").read_text(encoding="utf-8"),
    )
    definition = "Running"
    candidate = tmp_path / "docs" / "misplaced-plan.md"
    candidate.parent.mkdir()
    candidate.write_text(source.replace(definition, "Missing", 1) + "\n" + definition, encoding="utf-8")
    errors = lint_plan_template.check(candidate)
    assert any("Capability Maturity section 1 must have a table whose header lists" in error for error in errors)


def test_canonical_plan_missing_new_contract_field_fails(tmp_path: Path) -> None:
    standard = Path("docs/plan-and-phase-standard.md")
    source = lint_plan_template.validation_text(standard, standard.read_text(encoding="utf-8"))
    marker = "| Protected? / owner |"
    assert marker in source
    candidate = tmp_path / "docs" / "canonical-plan.md"
    candidate.parent.mkdir()
    candidate.write_text(source.replace(marker, "| Validity |", 1), encoding="utf-8")
    errors = lint_plan_template.check(candidate)
    assert any("Protected? / owner" in error for error in errors)


def test_legacy_plan_is_not_forced_into_new_schema() -> None:
    legacy = Path("docs/Engineering Documents/enterprise-ingestion-service-plan.md")
    if legacy.is_file():
        assert lint_plan_template.check(legacy) == []


def test_new_legacy_shaped_plan_is_rejected() -> None:
    legacy = Path("docs/Engineering Documents/enterprise-ingestion-service-plan.md")
    if legacy.is_file():
        errors = lint_plan_template.check(legacy, require_canonical=True)
        assert "new plan must declare the canonical Standard version" in errors



def legacy_two_phase_plan() -> tuple[str, str]:
    """The scaffold without a Standard version, repeated once with its definitions removed."""
    standard = Path("docs/plan-and-phase-standard.md")
    source = lint_plan_template.validation_text(standard, standard.read_text(encoding="utf-8"))
    source = "\n".join(line for line in source.splitlines() if not line.startswith("| Standard version |")) + "\n"
    definitions = "\n".join(lint_plan_template.MATURITY_LINES) + "\n"
    return source + definitions, source


def test_legacy_plan_states_definitions_once(tmp_path: Path) -> None:
    first, second = legacy_two_phase_plan()
    candidate = tmp_path / "docs" / "legacy-two-phase-plan.md"
    candidate.parent.mkdir()
    candidate.write_text(first + "\n" + second, encoding="utf-8")
    assert lint_plan_template.check(candidate) == []


def test_legacy_plan_missing_a_definition_fails(tmp_path: Path) -> None:
    first, second = legacy_two_phase_plan()
    definition = lint_plan_template.MATURITY_LINES[4]
    candidate = tmp_path / "docs" / "legacy-broken-plan.md"
    candidate.parent.mkdir()
    candidate.write_text(first.replace(definition, "") + "\n" + second, encoding="utf-8")
    assert f"missing exact maturity definition: {definition}" in lint_plan_template.check(candidate)


# CI must hand the plan linters every changed plan document, including top-level
# docs/*.md files, but must not newly lint a plain move of a historical plan (the
# standard forbids reformatting those merely to adopt it; main never linted
# renames). These tests run the real command line extracted from ci.yml, so a
# mutation of the workflow changes what they observe.
def ci_command(name: str) -> str:
    workflow = Path(".github/workflows/ci.yml").read_text(encoding="utf-8")
    lines = [line for line in workflow.splitlines() if line.lstrip().startswith("mapfile") and f"-t {name} " in line]
    assert len(lines) == 1, name
    match = re.search(r"< <\((?P<command>git .*)\)\s*$", lines[0])
    assert match, lines[0]
    return match.group("command")


def run_ci_list(repo: Path, name: str, base: str, head: str) -> list[str]:
    """Run the workflow's own git arguments (parsed like the shell would) in repo."""
    import shlex

    argv = [{"$base": base, '"$base"': base}.get(part, part) for part in shlex.split(ci_command(name))]
    argv = [head if part == "$HEAD_SHA" else part for part in argv]
    assert argv[0] == "git" and "$" not in "".join(argv)
    result = subprocess.run(argv, cwd=repo, capture_output=True, check=True)
    return [item.decode("utf-8") for item in result.stdout.split(bytes([0])) if item]


def build_ci_repo(tmp_path: Path, banner_only: bool) -> tuple[Path, str, str]:
    def git(*args: str) -> str:
        return subprocess.run(["git", "-C", str(tmp_path), *args], capture_output=True, text=True, check=True).stdout

    try:
        git("init", "-q")
    except (OSError, subprocess.CalledProcessError):
        if os.environ.get("CI"):
            raise  # on CI a missing git must fail the test, not skip it
        pytest.skip("git is not available")
    git("config", "user.email", "t@example.invalid")
    git("config", "user.name", "t")
    git("config", "diff.renames", "true")  # git's default; do not depend on a developer's global setting
    (tmp_path / "docs").mkdir()
    body = "".join(f"line {i} of a long enough legacy document body\n" for i in range(40))
    (tmp_path / "docs" / "old plan.md").write_text(body, encoding="utf-8")
    (tmp_path / "docs" / "moved plan.md").write_text(body.replace("line", "row"), encoding="utf-8")
    git("add", "-A")
    git("commit", "-q", "-m", "base")
    base = git("rev-parse", "HEAD").strip()
    git("mv", "docs/old plan.md", "docs/archive plan.md")  # an exact move
    git("mv", "docs/moved plan.md", "docs/superseded plan.md")
    if banner_only:  # a move plus a one-line superseded banner, like the O42 archive move
        text = (tmp_path / "docs" / "superseded plan.md").read_text(encoding="utf-8")
        (tmp_path / "docs" / "superseded plan.md").write_text("> Superseded.\n" + text, encoding="utf-8")
    (tmp_path / "docs" / "top level.md").write_text("new\n", encoding="utf-8")
    git("add", "-A")
    git("commit", "-q", "-m", "change")
    return tmp_path, base, git("rev-parse", "HEAD").strip()


def test_ci_lists_top_level_docs(tmp_path: Path) -> None:
    repo, base, head = build_ci_repo(tmp_path, banner_only=True)
    assert "docs/top level.md" in run_ci_list(repo, "changed", base, head)
    assert "docs/top level.md" in run_ci_list(repo, "added", base, head)


def test_ci_does_not_newly_lint_plain_or_bannered_moves_of_historical_plans(tmp_path: Path) -> None:
    repo, base, head = build_ci_repo(tmp_path, banner_only=True)
    for name in ("changed", "added"):
        listed = run_ci_list(repo, name, base, head)
        assert "docs/archive plan.md" not in listed and "docs/superseded plan.md" not in listed, (name, listed)


def test_ci_command_is_the_one_the_workflow_runs() -> None:
    for name in ("changed", "added"):
        command = ci_command(name)
        assert "'docs/*.md'" in command and "'docs/**/*.md'" in command
        assert "--no-renames" not in command and "-M" not in command and "-C" not in command
        assert "--find-renames" not in command and "--find-copies" not in command and "diff.renames" not in command
    workflow = Path(".github/workflows/ci.yml").read_text(encoding="utf-8")
    assert 'lint-plan-template.py --base "$base" "${changed[@]}"' in workflow
    assert "lint-plan-template.py --require-canonical" in workflow and 'lint-plan-integrity.py "${changed[@]}"' in workflow


def test_a_file_named_like_the_standard_is_linted_as_an_ordinary_plan(tmp_path: Path) -> None:
    candidate = tmp_path / "docs" / "x" / "plan-and-phase-standard.md"
    candidate.parent.mkdir(parents=True)
    candidate.write_text("# Plan with no sections" + chr(10), encoding="utf-8")
    errors = lint_plan_template.check(candidate)
    assert any("missing required section" in error for error in errors)


def test_a_state_name_in_a_body_row_does_not_replace_the_header(tmp_path: Path) -> None:
    standard = Path("docs/plan-and-phase-standard.md")
    source = lint_plan_template.validation_text(standard, standard.read_text(encoding="utf-8"))
    header = "| Capability | Specified | Coded | Declared | Reconciled | Running | Verified |"
    assert header in source
    swapped = "| Capability | Coded | Specified | Declared | Reconciled | Running | Verified |"
    body_row = "| x | Specified Coded Declared Reconciled Running Verified |"
    candidate = tmp_path / "docs" / "header-plan.md"
    candidate.parent.mkdir()
    candidate.write_text(source.replace(header, swapped) + chr(10) + body_row + chr(10), encoding="utf-8")
    errors = lint_plan_template.check(candidate)
    assert any("header lists" in error for error in errors)


def test_a_file_named_like_the_template_is_linted_as_an_ordinary_plan(tmp_path: Path) -> None:
    candidate = tmp_path / "docs" / "x" / TEMPLATE.name
    candidate.parent.mkdir(parents=True)
    candidate.write_text(TEMPLATE.read_text(encoding="utf-8") + "Anything outside the fence." + chr(10), encoding="utf-8")
    errors = lint_plan_template.check(candidate)
    assert any("missing required section" in error for error in errors)


# Standard 6.0.0 Section 1: created and revised times, the planner model, open and closed decisions.
V6_FILLS = (
    ("[planner identity] / `claude-opus-5-5` (Claude Opus 5.5)", "Planner session 7 / `claude-opus-5-5`"),
    ("[YYYY-MM-DD HH:MM UTC] / [YYYY-MM-DD HH:MM UTC]", "2026-10-22 09:15 UTC / 2026-10-22 15:02 UTC"),
    ("#### PD-1: [question to decide]", "#### PD-1: Which store holds the queue?"),
    ("- Decider: [owner, or the role for a choice `AGENTS.md` leaves to agents]", "- Decider: Repository owner"),
    ("- Needed by: [deliverable, Exit Gate, or YYYY-MM-DD HH:MM UTC it blocks]", "- Needed by: D.QUEUE.2"),
    ("| A | [option] | [ramifications] |", "| A | NATS JetStream | Already approved; replay; idempotent consumers needed |"),
    ("| B | [option] | [ramifications] |", "| B | Redis list | Simpler; not durable, so not allowed as a record |"),
    ("- Recommended: Option [A or B] — [reason].", "- Recommended: Option A — cheaper to reverse."),
    (
        "| PD-[n] | [question] | [option] | [decider / ledger row, pull request, or record] | [YYYY-MM-DD HH:MM UTC] |",
        "| PD-2 | Which port? | B | Builder / pull request #1 | 2026-10-21 10:00 UTC |",
    ),
)


def v6_plan() -> str:
    text = lint_plan_template.scaffold_fence(TEMPLATE.read_text(encoding="utf-8"))
    for placeholder, value in V6_FILLS:
        assert text.count(placeholder) == 1, placeholder
        text = text.replace(placeholder, value)
    return text


def v6_errors(tmp_path: Path, text: str, require_canonical: bool = False) -> list[str]:
    candidate = tmp_path / "docs" / "new-service-plan.md"
    candidate.parent.mkdir(parents=True, exist_ok=True)
    candidate.write_text(text, encoding="utf-8")
    return lint_plan_template.check(candidate, require_canonical=require_canonical)


def test_a_filled_6_0_0_plan_passes(tmp_path: Path) -> None:
    assert v6_errors(tmp_path, v6_plan(), require_canonical=True) == []


def test_a_6_0_0_plan_with_nothing_open_or_closed_passes(tmp_path: Path) -> None:
    text = re.sub(r"(?ms)^#### PD-1.*?(?=^### Closed Decisions)", "None open.\n\n", v6_plan())
    text = text.replace("| PD-2 | Which port? | B | Builder / pull request #1 | 2026-10-21 10:00 UTC |\n", "None closed.\n")
    assert v6_errors(tmp_path, text) == []


def test_a_new_plan_must_declare_6_0_0(tmp_path: Path) -> None:
    errors = v6_errors(tmp_path, v6_plan().replace("6.0.0", "5.0.0"), require_canonical=True)
    assert any("new plan must declare `VERIDEX-PLAN-STANDARD` 6.0.0" in error for error in errors)


def test_a_changed_5_0_0_plan_keeps_the_5_0_0_rules(tmp_path: Path) -> None:
    v5 = lint_plan_template.scaffold_fence(Path("docs/templates/plan-and-closure-template-v5.md").read_text(encoding="utf-8"))
    assert v6_errors(tmp_path, v5) == []


@pytest.mark.parametrize("marker", lint_plan_template.V6_MARKERS)
def test_a_6_0_0_plan_missing_a_new_field_fails(tmp_path: Path, marker: str) -> None:
    errors = v6_errors(tmp_path, v6_plan().replace(marker, "REMOVED"))
    assert any(f"6.0.0 plan missing required marker: {marker}" in error for error in errors)


@pytest.mark.parametrize(
    ("old", "new", "needle"),
    [
        ("2026-10-22 09:15 UTC / 2026-10-22 15:02 UTC", "2026-10-22 / 2026-10-22", "with real dates and times"),
        ("2026-10-22 09:15 UTC / 2026-10-22 15:02 UTC", "2026-10-22 25:15 UTC / 2026-10-22 15:02 UTC", "with real dates and times"),
        ("2026-10-22 09:15 UTC / 2026-10-22 15:02 UTC", "2026-02-30 09:15 UTC / 2026-10-22 15:02 UTC", "with real dates and times"),
        ("2026-10-22 09:15 UTC / 2026-10-22 15:02 UTC", "2026-10-23 09:15 UTC / 2026-10-22 15:02 UTC", "revised time is earlier"),
        ("Planner session 7 / `claude-opus-5-5`", "Planner session 7 / `claude-sonnet-5-5`", "Planner / model"),
        ("Planner session 7 / `claude-opus-5-5`", "Planner / `claude-opus-5-5` then claude-haiku-5-5", "Planner / model"),
        ("Planner session 7 / `claude-opus-5-5`", "[planner identity] / `claude-opus-5-5`", "Planner / model"),
        ("Planner session 7 / `claude-opus-5-5`", "Planner session 7 / Claude Opus", "Planner / model"),
        ("| B | Redis list | Simpler; not durable, so not allowed as a record |\n", "", "at least two options"),
        ("| B | Redis list | Simpler; not durable, so not allowed as a record |", "| B | Redis list |  |", "must fill what it means and its ramifications"),
        ("| B | Redis list |", "| A | Redis list |", "repeats an option label"),
        ("| B | Redis list |", "| B | [option] |", "still holds a template placeholder"),
        ("| B | Redis list | Simpler; not durable, so not allowed as a record |", "| --- | --- | --- |", "at least two options"),
        ("Option A — cheaper", "Option C — cheaper", "recommends option C"),
        ("- Recommended: Option A — cheaper to reverse.", "", "must have one line '- Recommended"),
        ("- Recommended: Option A — cheaper to reverse.", "- Recommended: Option A", "must have one line '- Recommended"),
        ("- Decider: Repository owner", "- Decider:", "must state '- Decider: ...'"),
        ("- Needed by: D.QUEUE.2", "- Needed by:", "must state '- Needed by: ...'"),
        ("| Builder / pull request #1 |", "| [decider / ledger row] |", "still holds a template placeholder"),
        ("Planner session 7 / `claude-opus-5-5`", " / `claude-opus-5-5`", "Planner / model"),
        ("Planner session 7 / `claude-opus-5-5`", "Codex / gpt-5.5 with `claude-opus-5-5` review", "Planner / model"),
        ("`VERIDEX-PLAN-STANDARD` 6.0.0 |", "`VERIDEX-PLAN-STANDARD` 6.0.0 superseded by 5.0.0 |", "must be exactly"),
        ("#### PD-1: Which store holds the queue?", "#### Which store holds the queue?", "heading must be 'PD-<n>: question'"),
        ("| PD-2 |", "| PD-1 |", "listed as both open and closed"),
        ("| PD-2 |", "| D-2 |", "closed decision ID must be PD-<n>"),
        ("2026-10-21 10:00 UTC |", "yesterday |", "must give its closed time"),
        ("| PD-2 | Which port? | B |", "| PD-2 | Which port? |  |", "must fill exactly five cells"),
        ("Decisions still to be made. Write `None open.` when there are none.", "None open.", "not both"),
        ("Decisions already made. Write `None closed.` when there are none.", "None closed.\n", "not both"),
        ("## Decisions\n", "## Choices\n", "missing required section: Decisions"),
    ],
)
def test_a_broken_6_0_0_field_fails(tmp_path: Path, old: str, new: str, needle: str) -> None:
    text = v6_plan()
    assert old in text, old
    errors = v6_errors(tmp_path, text.replace(old, new, 1))
    assert any(needle in error for error in errors), errors


def test_open_and_closed_decisions_must_not_be_swapped(tmp_path: Path) -> None:
    text = v6_plan().replace("### Open Decisions", "### X").replace("### Closed Decisions", "### Open Decisions").replace("### X", "### Closed Decisions")
    errors = v6_errors(tmp_path, text)
    assert any("one Open Decisions part followed by one Closed Decisions part" in error for error in errors)


def test_6_0_0_fields_inside_a_code_fence_do_not_count(tmp_path: Path) -> None:
    text = v6_plan()
    decisions = re.search(r"(?ms)^## Decisions\n.*?(?=^## 1\. Objective)", text).group(0)
    errors = v6_errors(tmp_path, text.replace(decisions, "```text\n" + decisions + "```\n\n", 1))
    assert any("missing required section: Decisions" in error for error in errors)


# Review pass 1 bypasses: rows GFM still renders, markers only in prose, hidden or fenced fields.
@pytest.mark.parametrize(
    ("old", "new", "needle"),
    [
        ("| Planner / model | Planner session 7 / `claude-opus-5-5` |", " | Planner / model | Planner / `claude-sonnet-5-5` |", "Planner / model"),
        ("| Planner / model | Planner session 7 / `claude-opus-5-5` |", "   | Planner / model | Codex / gpt-5 |", "Planner / model"),
        ("| Created / revised | 2026-10-22 09:15 UTC / 2026-10-22 15:02 UTC |", "  | Created / revised | 2026-10-22 / 2026-10-22 |", "with real dates and times"),
        ("| Planner / model | Planner session 7 / `claude-opus-5-5` |\n", "", "missing required marker: | Planner / model |"),
        ("| Planner / model | Planner session 7 / `claude-opus-5-5` |", "<!--\n| Planner / model | Planner session 7 / `claude-opus-5-5` |\n-->", "missing required marker: | Planner / model |"),
    ],
)
def test_a_6_0_0_field_a_reader_does_not_see_correctly_fails(tmp_path: Path, old: str, new: str, needle: str) -> None:
    text = v6_plan()
    assert old in text, old
    text = text.replace(old, new, 1)
    if "missing required marker" in needle:
        text = text.replace("## Decisions\n", "Fields `| Planner / model |` and `| Created / revised |` are above.\n\n## Decisions\n", 1)
    errors = v6_errors(tmp_path, text)
    assert any(needle in error for error in errors), errors


@pytest.mark.parametrize("wrap", [("<!--\n", "-->\n"), ("~~~\n", "~~~\n"), ("````text\n", "````\n")])
def test_a_hidden_or_fenced_decisions_section_does_not_count(tmp_path: Path, wrap: tuple[str, str]) -> None:
    text = v6_plan()
    decisions = re.search(r"(?ms)^## Decisions\n.*?(?=^## 1\. Objective)", text).group(0)
    errors = v6_errors(tmp_path, text.replace(decisions, wrap[0] + decisions + wrap[1] + "\n", 1))
    assert any("missing required section: Decisions" in error for error in errors), errors


def test_an_open_decision_under_closed_decisions_fails(tmp_path: Path) -> None:
    text = v6_plan().replace("| PD-2 | Which port? | B | Builder / pull request #1 | 2026-10-21 10:00 UTC |\n",
                             "| PD-2 | Which port? | B | Builder / pull request #1 | 2026-10-21 10:00 UTC |\n\n#### PD-3: Hidden question\n", 1)
    assert any("must not hold '####' entries" in error for error in v6_errors(tmp_path, text))


def test_a_markdown_link_in_a_closed_decision_is_not_a_placeholder(tmp_path: Path) -> None:
    text = v6_plan().replace("| Builder / pull request #1 |", "| Owner / [O107](../evidence/gate-ledger.md) |", 1)
    assert v6_errors(tmp_path, text) == []


# Review pass 2: Markdown that renders but that visible() drops must fail, not be skipped.
AFTER_RECOMMENDED = "- Recommended: Option A — cheaper to reverse. The recommendation does not decide.\n"


@pytest.mark.parametrize(
    "insert",
    [
        "\nWe never write `<!--` in rows.\n\n#### PD-3: Do we skip options?\n- Decider: owner\n\nNo options.\n\nAnd `-->` closes nothing.\n",
        "\nWe never write `<!--` in rows.\n\n| Planner / model | X / `claude-sonnet-5-5` |\n| --- | --- |\n\nAnd `-->` closes nothing.\n",
        "\n```text\nexample\n````\n\n#### PD-3: Do we skip options?\n- Decider: owner\n\n<div>\n\n```\n\n</div>\n",
    ],
)
def test_a_decision_line_hidden_from_the_linter_but_shown_to_a_reader_fails(tmp_path: Path, insert: str) -> None:
    text = v6_plan()
    assert AFTER_RECOMMENDED in text
    errors = v6_errors(tmp_path, text.replace(AFTER_RECOMMENDED, AFTER_RECOMMENDED + insert, 1), require_canonical=True)
    assert any("is hidden by an HTML comment or code fence" in error for error in errors), errors


def test_an_unclosed_inline_comment_in_closed_decisions_fails(tmp_path: Path) -> None:
    text = v6_plan().replace("### Closed Decisions\n", "### Closed Decisions\nWe never write `<!--` here.\n", 1)
    errors = v6_errors(tmp_path, text, require_canonical=True)
    assert any("is hidden by an HTML comment or code fence" in error for error in errors), errors


def test_a_huge_planner_cell_fails_fast(tmp_path: Path) -> None:
    import time

    text = v6_plan().replace("Planner session 7 / `claude-opus-5-5`", "a" * 100_000 + " /", 1)
    start = time.monotonic()
    errors = v6_errors(tmp_path, text)
    assert time.monotonic() - start < 5
    assert any("longer than" in error or "Planner / model" in error for error in errors)


# Security pass 2: invisible or look-alike characters, the base comparison, slow patterns.
@pytest.mark.parametrize("dot", ["6.\u200b0.0", "6\u20240.0", "\uff16.0.0"])
def test_a_version_with_hidden_or_look_alike_characters_fails(tmp_path: Path, dot: str) -> None:
    text = v6_plan().replace("`VERIDEX-PLAN-STANDARD` 6.0.0 |", f"`VERIDEX-PLAN-STANDARD` {dot} |", 1)
    text = text.replace("Planner session 7 / `claude-opus-5-5`", "Planner / `gpt-9`", 1)
    errors = v6_errors(tmp_path, text)
    assert any("plain ASCII characters only" in error for error in errors), errors


def test_a_long_bracket_run_in_a_title_fails_fast(tmp_path: Path) -> None:
    import time

    text = v6_plan().replace("#### PD-1: Which store holds the queue?", "#### PD-1: " + "[" * 200_000, 1)
    start = time.monotonic()
    errors = v6_errors(tmp_path, text)
    assert time.monotonic() - start < 5
    assert errors


def git_repo(tmp_path: Path, monkeypatch) -> tuple[Path, Path]:
    repo = tmp_path / "repo"
    (repo / "docs").mkdir(parents=True)
    for args in (["init", "-q"], ["config", "user.email", "test@example.invalid"], ["config", "user.name", "test"]):
        subprocess.run(["git", "-C", str(repo), *args], check=True)
    monkeypatch.setattr(lint_plan_template, "REPO_ROOT", repo)
    return repo, repo / "docs" / "queue-plan.md"


def commit(repo: Path, plan: Path, text: str) -> str:
    plan.write_text(text, encoding="utf-8", newline="\n")
    subprocess.run(["git", "-C", str(repo), "add", "."], check=True)
    subprocess.run(["git", "-C", str(repo), "commit", "-q", "-m", "x"], check=True)
    return subprocess.run(["git", "-C", str(repo), "rev-parse", "HEAD"], check=True, capture_output=True, text=True).stdout.strip()


REVISED = "2026-10-22 09:15 UTC / 2026-10-22 15:02 UTC"
LATER = "2026-10-22 09:15 UTC / 2026-10-23 08:00 UTC"


@pytest.mark.parametrize(
    ("change", "needle"),
    [
        (lambda text: text.replace("| PD-2 | Which port? | B | Builder / pull request #1 | 2026-10-21 10:00 UTC |\n", "None closed.\n").replace(REVISED, LATER), "decision PD-2 was deleted"),
        (lambda text: text.replace("| PD-2 | Which port? |", "| PD-2 | Which region? |").replace(REVISED, LATER), "PD-2 changed its question"),
        (lambda text: text.replace("Which store holds the queue?", "Which cache?").replace(REVISED, LATER), "PD-1 changed its question"),
        (lambda text: text.replace("### Closed Decisions\nDecisions already made.", "### Closed Decisions\nDecisions already made. Edited."), "move the revised time forward"),
        (lambda text: text.replace(REVISED, "2026-10-21 09:15 UTC / 2026-10-23 08:00 UTC"), "created time must not change"),
    ],
)
def test_a_revision_that_breaks_the_decision_or_time_rules_fails(tmp_path: Path, monkeypatch, change, needle: str) -> None:
    repo, plan = git_repo(tmp_path, monkeypatch)
    base = commit(repo, plan, v6_plan())
    plan.write_text(change(v6_plan()), encoding="utf-8", newline="\n")
    errors = lint_plan_template.check(plan, base=base)
    assert any(needle in error for error in errors), errors


def test_a_proper_revision_passes_the_base_comparison(tmp_path: Path, monkeypatch) -> None:
    repo, plan = git_repo(tmp_path, monkeypatch)
    base = commit(repo, plan, v6_plan())
    # PD-1 closes under the same ID and question, and the revised time moves forward.
    text = re.sub(r"(?ms)^#### PD-1.*?(?=^### Closed Decisions)", "None open.\n\n", v6_plan())
    text = text.replace("| PD-2 | Which port? |", "| PD-1 | Which store holds the queue? | A | Owner / pull request #2 | 2026-10-23 07:00 UTC |\n| PD-2 | Which port? |")
    plan.write_text(text.replace(REVISED, LATER), encoding="utf-8", newline="\n")
    assert lint_plan_template.check(plan, base=base) == []


def test_a_closed_decision_may_not_reopen(tmp_path: Path, monkeypatch) -> None:
    repo, plan = git_repo(tmp_path, monkeypatch)
    base = commit(repo, plan, v6_plan())
    text = v6_plan().replace("| PD-2 | Which port? | B | Builder / pull request #1 | 2026-10-21 10:00 UTC |\n", "None closed.\n")
    text = text.replace("### Closed Decisions", "#### PD-2: Which port?\n- Decider: owner\n- Needed by: D.QUEUE.3\n\n| Option | What it means | Ramifications (benefits, costs, risks, reversibility) |\n| --- | --- | --- |\n| A | 80 | Plain |\n| B | 443 | TLS |\n\n- Recommended: Option B \u2014 encrypted.\n\n### Closed Decisions", 1)
    plan.write_text(text.replace(REVISED, LATER), encoding="utf-8", newline="\n")
    errors = lint_plan_template.check(plan, base=base)
    assert any("was closed and is open again" in error for error in errors), errors


def test_an_unknown_base_fails_closed(tmp_path: Path, monkeypatch) -> None:
    repo, plan = git_repo(tmp_path, monkeypatch)
    commit(repo, plan, v6_plan())
    errors = lint_plan_template.check(plan, base="0" * 40)
    assert any("is not a commit" in error for error in errors), errors


def test_a_plan_added_in_the_change_has_no_base_rules(tmp_path: Path, monkeypatch) -> None:
    repo, plan = git_repo(tmp_path, monkeypatch)
    base = commit(repo, repo / "docs" / "other.md", "# Notes\n")
    plan.write_text(v6_plan(), encoding="utf-8", newline="\n")
    assert lint_plan_template.check(plan, base=base, require_canonical=True) == []


def test_the_ci_step_gives_the_linter_its_base() -> None:
    step = Path(".github/workflows/ci.yml").read_text(encoding="utf-8").split("- name: Validate changed plans and phases", 1)[1].split("- name:", 1)[0]
    assert "BASE_SHA: ${{ github.event.pull_request.base.sha }}" in step
    assert 'base=${BASE_SHA:-HEAD^}' in step
    assert 'python3 scripts/lint-plan-template.py --base "$base" "${changed[@]}"' in step


# Review pass 3: a 6.0.0 plan cannot leave the 6.0.0 rules to get past the base comparison.
@pytest.mark.parametrize(
    "downgrade",
    [
        lambda text: text.replace("`VERIDEX-PLAN-STANDARD` 6.0.0 |", "`VERIDEX-PLAN-STANDARD` 5.0.0 |", 1),
        lambda text: text.replace("`VERIDEX-PLAN-STANDARD` 6.0.0 |", "`VERIDEX-PLAN-STANDARD` 6.0.O |", 1),
        lambda text: re.sub(r"(?m)^(\| Standard version \|.*)$", "<!--\n\\1\n-->", text, count=1),
    ],
)
def test_a_6_0_0_plan_that_stops_declaring_6_0_0_fails(tmp_path: Path, monkeypatch, downgrade) -> None:
    repo, plan = git_repo(tmp_path, monkeypatch)
    base = commit(repo, plan, v6_plan())
    text = downgrade(v6_plan().replace("| PD-2 | Which port? | B | Builder / pull request #1 | 2026-10-21 10:00 UTC |\n", "None closed.\n"))
    plan.write_text(text, encoding="utf-8", newline="\n")
    errors = lint_plan_template.check(plan, base=base)
    assert any("must keep declaring it" in error for error in errors), errors


def test_a_missing_git_fails_with_a_message(tmp_path: Path, monkeypatch) -> None:
    repo, plan = git_repo(tmp_path, monkeypatch)
    base = commit(repo, plan, v6_plan())

    def no_git(*args, **kwargs):
        raise FileNotFoundError("git")

    monkeypatch.setattr(lint_plan_template.subprocess, "run", no_git)
    errors = lint_plan_template.check(plan, base=base)
    assert any("git is unavailable" in error for error in errors), errors


def test_a_whitespace_padded_heading_is_linear(tmp_path: Path) -> None:
    import time

    candidate = tmp_path / "docs" / "padded-plan.md"
    candidate.parent.mkdir(parents=True)
    candidate.write_text("## Objective" + " \t" * 200_000 + "x\n", encoding="utf-8")
    start = time.monotonic()
    lint_plan_template.check(candidate)
    assert time.monotonic() - start < 5


# Review pass 4: plan detection cannot be dodged, symlinks and huge files are refused.
def test_a_packet_under_docs_plans_is_a_plan_whatever_its_title(tmp_path: Path, monkeypatch) -> None:
    repo, _ = git_repo(tmp_path, monkeypatch)
    (repo / "docs" / "plans").mkdir()
    packet = repo / "docs" / "plans" / "veridex-cache.md"
    packet.write_text(v6_plan().replace("6.0.0", "5.0.0").replace("# [Plan, Phase, or Unit Name]", "# Cache unit"), encoding="utf-8")
    assert any("must declare" in error for error in lint_plan_template.check(packet, require_canonical=True))
    readme = repo / "docs" / "plans" / "README.md"
    readme.write_text("# Plans\n", encoding="utf-8")
    assert lint_plan_template.check(readme, require_canonical=True) == []


def test_a_doc_with_a_standard_version_row_is_a_plan(tmp_path: Path) -> None:
    candidate = tmp_path / "docs" / "veridex-unit-60.md"
    candidate.parent.mkdir(parents=True)
    candidate.write_text(v6_plan().replace("# [Plan, Phase, or Unit Name]", "# Unit 60: Ingest").replace("## Decisions\n", "## Choices\n"), encoding="utf-8")
    assert any("missing required section: Decisions" in error for error in lint_plan_template.check(candidate, require_canonical=True))


@pytest.mark.parametrize("disguise", ["\n" * 61 + "# Queue\n", "# Queue unit\n"])
def test_a_6_0_0_plan_that_stops_looking_like_a_plan_is_still_compared(tmp_path: Path, monkeypatch, disguise: str) -> None:
    repo, _ = git_repo(tmp_path, monkeypatch)
    packet = repo / "docs" / "veridex-queue.md"
    base = commit(repo, packet, v6_plan().replace("# [Plan, Phase, or Unit Name]", "# Queue plan"))
    text = v6_plan().replace("# [Plan, Phase, or Unit Name]\n", disguise)
    text = text.replace("| Standard version | `VERIDEX-PLAN-STANDARD` 6.0.0 |\n", "")
    packet.write_text(text.replace("| PD-2 | Which port? | B | Builder / pull request #1 | 2026-10-21 10:00 UTC |\n", "None closed.\n"), encoding="utf-8")
    errors = lint_plan_template.check(packet, base=base)
    assert any("must keep declaring it" in error for error in errors), errors


def test_a_symlinked_plan_is_refused(tmp_path: Path) -> None:
    docs = tmp_path / "docs"
    docs.mkdir()
    target = docs / "b-plan.md"
    target.write_text(v6_plan(), encoding="utf-8")
    link = docs / "a-plan.md"
    try:
        link.symlink_to(target)
    except OSError:
        pytest.skip("symbolic links are not available")
    assert lint_plan_template.check(link) == ["a document under docs/ must be a regular file, not a symbolic link"]


def test_an_unterminated_fence_run_is_linear(tmp_path: Path) -> None:
    import time

    text = v6_plan() + "~" * 1_500_000
    start = time.monotonic()
    v6_errors(tmp_path, text)
    assert time.monotonic() - start < 10


def test_a_huge_document_is_refused_before_any_regex(tmp_path: Path) -> None:
    errors = v6_errors(tmp_path, v6_plan() + "x" * 2_000_001)
    assert any("longer than 2000000 characters" in error for error in errors)


def test_a_field_name_with_extra_spaces_is_the_same_field(tmp_path: Path) -> None:
    text = v6_plan().replace("| Standard version | `VERIDEX-PLAN-STANDARD` 6.0.0 |", "| Standard version | `VERIDEX-PLAN-STANDARD` 6.0.0 |\n| Standard  version | `VERIDEX-PLAN-STANDARD` 5.0.0 |", 1)
    assert any("every Standard version row" in error for error in v6_errors(tmp_path, text, require_canonical=True))


# Review pass 5: one field spelling for every check, so extra spaces cannot switch rules off.
@pytest.mark.parametrize("spelling", ["| Standard  version |", "| Standard version|", "|Standard\tversion |"])
def test_a_respelled_version_field_does_not_switch_off_the_6_0_0_checks(tmp_path: Path, monkeypatch, spelling: str) -> None:
    repo, plan = git_repo(tmp_path, monkeypatch)
    base = commit(repo, plan, v6_plan())
    text = v6_plan().replace("| Standard version |", spelling, 1)
    text = text.replace("Planner session 7 / `claude-opus-5-5`", "Codex / gpt-5.5", 1).replace(REVISED, "2026-10-22 / 2026-10-22", 1)
    text += "\n" + "\n".join(lint_plan_template.MATURITY_LINES) + "\n"
    plan.write_text(text, encoding="utf-8", newline="\n")
    errors = lint_plan_template.check(plan, base=base)
    assert any("Planner / model" in error for error in errors), errors
    assert any("with real dates and times" in error for error in errors), errors


def test_a_respaced_planner_row_hidden_from_the_linter_fails(tmp_path: Path) -> None:
    insert = "\nWe never write `<!--` in rows.\n\n| Field | Value |\n| --- | --- |\n| Planner  /  model | Codex / `gpt-5.5` |\n\nAnd `-->` closes nothing.\n"
    text = v6_plan().replace("## 1. Objective", insert + "\n## 1. Objective", 1)
    errors = v6_errors(tmp_path, text, require_canonical=True)
    assert any("is hidden by an HTML comment or code fence" in error for error in errors), errors


# Review pass 6: the plain-region rule closes the whole class of disguised spellings.
@pytest.mark.parametrize(
    "spelling",
    [
        "| Standard\u00a0version |",
        "| **Standard version** |",
        "| standard version |",
        "| Standard&nbsp;version |",
        "| Standard version<!-- --> |",
    ],
)
def test_a_disguised_version_field_name_fails_on_any_plan(tmp_path: Path, spelling: str) -> None:
    text = v6_plan().replace("6.0.0", "5.0.0").replace("| Standard version |", spelling, 1)
    assert any("write the field name exactly" in error for error in v6_errors(tmp_path, text)), spelling


@pytest.mark.parametrize("value", ["`VERIDEX-PLAN-STANDARD` 6\\.0\\.0", "`VERIDEX-PLAN-STANDARD` 6&#46;0&#46;0", "VERIDEX-PLAN-STANDARD 6.0.0"])
def test_a_disguised_version_value_fails(tmp_path: Path, value: str) -> None:
    text = v6_plan().replace("`VERIDEX-PLAN-STANDARD` 6.0.0 |", value + " |", 1)
    assert any("write the version exactly" in error for error in v6_errors(tmp_path, text)), value


def test_a_disguised_version_row_makes_any_doc_a_plan(tmp_path: Path) -> None:
    candidate = tmp_path / "docs" / "architecture" / "queue-design.md"
    candidate.parent.mkdir(parents=True)
    candidate.write_text(v6_plan().replace("# [Plan, Phase, or Unit Name]", "# Queue design").replace("| Standard version |", "| Standard\u00a0version |", 1), encoding="utf-8")
    assert lint_plan_template.check(candidate, require_canonical=True) != []


@pytest.mark.parametrize(
    ("old", "new", "needle"),
    [
        ("#### PD-1: Which store holds the queue?", " #### PD-1: Which store holds the queue?", "open decision heading is exactly"),
        ("#### PD-1: Which store holds the queue?", "##### PD-1: Which store holds the queue?", "open decision heading is exactly"),
        ("### Closed Decisions", "  ### Closed Decisions", "write the heading exactly"),
        ("### Open Decisions", "###  Open Decisions", "write the heading exactly"),
        ("- Recommended: Option A", "* Recommended: Option A", "starting exactly '- Recommended:'"),
        ("- Decider: Repository owner", " - Decider: Repository owner", "starting exactly '- Decider:'"),
        ("| B | Redis list |", "| B | Redis list `<!--` |", "must be plain Markdown"),
        ("| B | Redis list |", "| B | Redis&nbsp;list |", "must be plain Markdown"),
        ("| B | Redis list |", "| B | Redis\\_list |", "must be plain Markdown"),
        ("| B | Redis list |", "| B | Redis\u2007list |", "must be plain Markdown"),
    ],
)
def test_a_disguised_decision_line_fails(tmp_path: Path, old: str, new: str, needle: str) -> None:
    text = v6_plan()
    assert old in text, old
    errors = v6_errors(tmp_path, text.replace(old, new, 1), require_canonical=True)
    assert any(needle in error for error in errors), errors


def test_an_underlined_decisions_heading_fails(tmp_path: Path) -> None:
    text = v6_plan().replace("## 1. Objective", "Decisions\n---------\n\n## 1. Objective", 1)
    assert any("not an underlined one" in error for error in v6_errors(tmp_path, text))


def test_a_double_spaced_subsection_heading_does_not_crash(tmp_path: Path) -> None:
    errors = v6_errors(tmp_path, v6_plan().replace("### Open Decisions", "###  Open Decisions", 1))
    assert errors


def test_plain_text_elsewhere_in_a_6_0_0_plan_is_not_restricted(tmp_path: Path) -> None:
    text = v6_plan().replace("[Observable outcome.]", "Use `a\\b` and &amp; and <!-- a note --> here.", 1)
    assert v6_errors(tmp_path, text, require_canonical=True) == []


def test_a_slow_title_line_is_linear(tmp_path: Path) -> None:
    import time

    candidate = tmp_path / "docs" / "notes.md"
    candidate.parent.mkdir(parents=True)
    candidate.write_text("# " + " " * 40_000 + "x" * 40_000 + "\n", encoding="utf-8")
    start = time.monotonic()
    lint_plan_template.check(candidate)
    assert time.monotonic() - start < 5


def test_a_non_6_0_0_version_cell_may_hold_non_ascii_text(tmp_path: Path) -> None:
    # Review pass 7: a 3.0.0 plan citing a section with a section sign must not newly fail.
    text = v6_plan().replace("`VERIDEX-PLAN-STANDARD` 6.0.0 |", "`VERIDEX-PLAN-STANDARD` 3.0.0 (\u00a72) |", 1)
    assert not any("plain ASCII characters only" in error for error in v6_errors(tmp_path, text))


def test_a_6_0_0_version_cell_must_still_be_plain_ascii(tmp_path: Path) -> None:
    text = v6_plan().replace("`VERIDEX-PLAN-STANDARD` 6.0.0 |", "`VERIDEX-PLAN-STANDARD` 6.0.0\u200b |", 1)
    assert any("plain ASCII characters only" in error for error in v6_errors(tmp_path, text))


# The closed plan loop rule file has "plan" in its name but is a rule, not a plan. The exemption
# is the exact resolved path of that one file; nothing else may ride on it.
RULE_FILE = Path("docs/governance/closed-plan-loop.md")


def test_the_closed_plan_loop_rule_file_is_not_a_plan() -> None:
    assert RULE_FILE.is_file()
    text = RULE_FILE.read_text(encoding="utf-8")
    assert lint_plan_template.is_plan(RULE_FILE, text) is False
    assert lint_plan_template.check(RULE_FILE) == []
    assert lint_plan_template.check(RULE_FILE, require_canonical=True) == []


def test_the_exemption_set_is_exactly_the_one_rule_file() -> None:
    # Adding a second exempt path needs a reviewed change to this test.
    assert lint_plan_template.GOVERNANCE_RULE_FILES == {RULE_FILE.resolve()}


def test_a_dotted_path_that_resolves_to_the_rule_file_is_the_rule_file() -> None:
    dotted = Path("docs/other/../governance/closed-plan-loop.md")
    assert lint_plan_template.is_plan(dotted, "# Rule\n") is False


@pytest.mark.parametrize(
    "relative",
    [
        "docs/other/closed-plan-loop.md",  # the name elsewhere is not exempt
        "docs/plans/closed-plan-loop.md",
        "docs/foo/docs/governance/closed-plan-loop.md",  # a path tail is not the exempt path
        "plans/docs/governance/closed-plan-loop.md",
        "docs/governance/sub/closed-plan-loop.md",
        "docs/governance/closed-plan-loop-2.md",  # a sibling name is not exempt
        "docs/governance/some-plan.md",
        "docs/governance/Closed-Plan-Loop-Copy.md",
    ],
)
def test_the_rule_file_exemption_is_exact_in_a_copy(tmp_path: Path, relative: str) -> None:
    candidate = tmp_path / relative
    candidate.parent.mkdir(parents=True)
    candidate.write_text("# A plan\n\nNo scaffold.\n", encoding="utf-8")
    assert lint_plan_template.is_plan(candidate, "# A plan\n") is True
    assert any("missing required section" in error for error in lint_plan_template.check(candidate))


@pytest.mark.parametrize(
    "relative",
    [
        "docs/governance/closed-plan-loop-2.md",
        "docs/governance/some-plan.md",
        "docs/governance/closed-plan-loop.md.md",
        "docs/governance/sub/closed-plan-loop.md",
        "docs/other/closed-plan-loop.md",
        "docs/plans/closed-plan-loop.md",
    ],
)
def test_the_rule_file_exemption_does_not_reach_paths_under_the_real_governance_folder(relative: str) -> None:
    # is_plan reads no file, so these paths need not exist; they are resolved under the real repository.
    assert lint_plan_template.is_plan(Path(relative), "# A plan\n") is True


def test_the_exemption_does_not_hide_other_governance_plans() -> None:
    other = Path("docs/governance/agent-lessons-plan.md")
    assert other.is_file()
    assert lint_plan_template.is_plan(other, other.read_text(encoding="utf-8")) is True
    assert lint_plan_template.is_plan(Path("docs/governance/multi-agent-governance-plan.md"), "# x\n") is True


def test_a_symlink_at_the_rule_file_path_that_resolves_elsewhere_is_still_linted(tmp_path: Path, monkeypatch) -> None:
    repo = tmp_path / "repo"
    (repo / "docs" / "governance").mkdir(parents=True)
    elsewhere = repo / "docs" / "other-plan.md"
    elsewhere.write_text("# A plan\n", encoding="utf-8")
    link = repo / "docs" / "governance" / "closed-plan-loop.md"
    try:
        link.symlink_to(elsewhere)
    except OSError:
        pytest.skip("symbolic links are not available")
    monkeypatch.setattr(lint_plan_template, "REPO_ROOT", repo)
    monkeypatch.setattr(lint_plan_template, "GOVERNANCE_RULE_FILES", {link.parent.resolve() / link.name})
    # The pinned path is the link's own location, but it resolves to another file, so it is not the rule file.
    assert lint_plan_template.is_plan(link, "# A plan\n") is True
    assert lint_plan_template.check(link) == ["a document under docs/ must be a regular file, not a symbolic link"]
