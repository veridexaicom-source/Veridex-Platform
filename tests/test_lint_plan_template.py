import importlib.util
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


def test_missing_maturity_definition_fails(tmp_path: Path) -> None:
    standard = Path("docs/plan-and-phase-standard.md")
    source = lint_plan_template.validation_text(standard, standard.read_text(encoding="utf-8"))
    docs = tmp_path / "docs"
    docs.mkdir()
    candidate = docs / "new-service-plan.md"
    candidate.write_text(
        source.replace("**Running:** desired workloads are available and Services have ready EndpointSlices.\n", ""),
        encoding="utf-8",
    )
    errors = lint_plan_template.check(candidate)
    assert any("Running" in error for error in errors)


def test_non_plan_document_is_ignored(tmp_path: Path) -> None:
    candidate = tmp_path / "runbook.md"
    candidate.write_text("# Recovery Runbook\n", encoding="utf-8")
    assert lint_plan_template.check(candidate) == []


def test_compatibility_files_are_pointers_only() -> None:
    pointer = Path("docs/planning-standard.md")
    assert pointer.read_text(encoding="utf-8") == "[Canonical Plan, Phase, and Unit Build Standard](plan-and-phase-standard.md)\n"
    # The scaffold lives only in the standard; a second template copy must not return.
    assert not Path("docs/templates/plan-and-phase-template.md").exists()


def test_canonical_standard_contains_complete_evidence_contract() -> None:
    source = Path("docs/plan-and-phase-standard.md").read_text(encoding="utf-8")
    for field in ("Plan revision", "Tested commit", "Commands", "Limitations"):
        assert field in source
    assert "## 3. Required build lifecycle" in source
    assert "## 10. Closure rule" in source


def test_headings_inside_fence_do_not_satisfy_plan_contract(tmp_path: Path) -> None:
    candidate = tmp_path / "docs" / "fenced-plan.md"
    candidate.parent.mkdir()
    headings = "\n".join(f"## {i}. {heading}" for i, heading in enumerate(lint_plan_template.REQUIRED_HEADINGS, 1))
    maturity = "\n".join(lint_plan_template.MATURITY_LINES)
    candidate.write_text(f"# Fenced Plan\n\n```markdown\n{headings}\n{maturity}\n```\n", encoding="utf-8")
    errors = lint_plan_template.check(candidate)
    assert any("missing required section" in error for error in errors)


def test_canonical_scaffold_must_be_a_markdown_fence(tmp_path: Path) -> None:
    docs = tmp_path / "docs"
    docs.mkdir()
    candidate = docs / "plan-and-phase-standard.md"
    candidate.write_text("# Standard\n\n## 12. Canonical plan and phase scaffold\n", encoding="utf-8")
    assert "canonical scaffold is missing or malformed" in lint_plan_template.check(candidate)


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
    definition = "- **Running:** desired workloads are available and Services have ready EndpointSlices.\n"
    candidate = tmp_path / "docs" / "misplaced-plan.md"
    candidate.parent.mkdir()
    candidate.write_text(source.replace(definition, "", 1) + "\n" + definition, encoding="utf-8")
    errors = lint_plan_template.check(candidate)
    assert any("Capability Maturity section 1 missing exact definition" in error for error in errors)


def test_canonical_plan_missing_new_contract_field_fails(tmp_path: Path) -> None:
    standard = Path("docs/plan-and-phase-standard.md")
    source = lint_plan_template.validation_text(standard, standard.read_text(encoding="utf-8"))
    marker = "| Validity/revalidation triggers |"
    assert marker in source
    candidate = tmp_path / "docs" / "canonical-plan.md"
    candidate.parent.mkdir()
    candidate.write_text(source.replace(marker, "| Validity |", 1), encoding="utf-8")
    errors = lint_plan_template.check(candidate)
    assert any("Validity/revalidation triggers" in error for error in errors)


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
    second = source
    for line in lint_plan_template.MATURITY_LINES:
        second = second.replace(line + "\n", "")
    return source, second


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


# CI must hand the plan linters every changed plan document: top-level docs/*.md
# files and renamed-and-edited files included, but not unchanged moves of
# historical plans (the standard forbids reformatting those merely to adopt it).
def ci_diff_lines() -> dict[str, str]:
    workflow = Path(".github/workflows/ci.yml").read_text(encoding="utf-8")
    lines = [line for line in workflow.splitlines() if "git -c core.quotePath=false diff --name-only" in line and "docs/" in line]
    assert len(lines) == 2
    return {"changed": next(line for line in lines if "-t changed" in line), "added": next(line for line in lines if "-t added" in line)}


def test_ci_plan_step_diff_commands() -> None:
    lines = ci_diff_lines()
    for line in lines.values():
        assert "'docs/*.md'" in line and "'docs/**/*.md'" in line
    assert "-M100%" in lines["changed"] and "--diff-filter=AM " in lines["changed"]
    assert "--diff-filter=A " in lines["added"]
    workflow = Path(".github/workflows/ci.yml").read_text(encoding="utf-8")
    assert 'lint-plan-template.py "${changed[@]}"' in workflow
    assert "lint-plan-template.py --require-canonical" in workflow and 'lint-plan-integrity.py "${changed[@]}"' in workflow


def run_ci_lists(tmp_path: Path, edit_renamed: bool) -> tuple[list[str], list[str]]:
    def git(*args: str) -> str:
        return subprocess.run(["git", "-C", str(tmp_path), *args], capture_output=True, text=True, check=True).stdout

    try:
        git("init", "-q")
    except (OSError, subprocess.CalledProcessError):
        pytest.skip("git is not available")
    git("config", "user.email", "t@example.invalid")
    git("config", "user.name", "t")
    git("config", "diff.renames", "true")  # CI's default; do not depend on a developer's global setting
    (tmp_path / "docs").mkdir()
    body = "".join(f"line {i} of a long enough legacy document body\n" for i in range(40))
    (tmp_path / "docs" / "old plan.md").write_text(body, encoding="utf-8")
    git("add", "-A")
    git("commit", "-q", "-m", "base")
    base = git("rev-parse", "HEAD").strip()
    git("mv", "docs/old plan.md", "docs/archive plan.md")
    if edit_renamed:
        (tmp_path / "docs" / "archive plan.md").write_text(body + "one more line\n", encoding="utf-8")
    (tmp_path / "docs" / "top level.md").write_text("new\n", encoding="utf-8")
    git("add", "-A")
    git("commit", "-q", "-m", "change")
    head = git("rev-parse", "HEAD").strip()

    def listed(name: str) -> list[str]:
        command = ci_diff_lines()[name]
        flags = [part for part in command.split() if part.startswith(("-M", "--diff-filter"))]
        out = git("-c", "core.quotePath=false", "diff", "--name-only", "-z", *flags, base, head, "--", "docs/*.md", "docs/**/*.md")
        return [item for item in out.split("\0") if item]

    return listed("changed"), listed("added")


def test_ci_lists_top_level_docs_and_edited_renames_but_not_pure_moves(tmp_path: Path) -> None:
    changed, _added = run_ci_lists(tmp_path, edit_renamed=True)
    assert "docs/top level.md" in changed and "docs/archive plan.md" in changed


def test_ci_does_not_lint_an_unchanged_move_of_a_historical_plan(tmp_path: Path) -> None:
    changed, added = run_ci_lists(tmp_path, edit_renamed=False)
    assert "docs/archive plan.md" not in changed and "docs/archive plan.md" not in added
    assert "docs/top level.md" in changed and "docs/top level.md" in added
