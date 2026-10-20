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


def test_archived_4_0_0_standard_is_historical_not_a_new_plan() -> None:
    # CI lists it as an added document (a copy, not a rename), so it must be exempt.
    archive = Path("docs/archive/plan-and-phase-standard-4.0.0.md")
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


TEMPLATE = Path("docs/templates/plan-and-closure-template-v5.md")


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
    template = Path("docs/templates/plan-and-closure-template-v5.md").read_text(encoding="utf-8")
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
    assert 'lint-plan-template.py "${changed[@]}"' in workflow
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
