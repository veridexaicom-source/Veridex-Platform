import importlib.util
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
    expected = {
        Path("docs/planning-standard.md"): "[Canonical Plan, Phase, and Unit Build Standard](plan-and-phase-standard.md)\n",
        Path("docs/templates/plan-and-phase-template.md"): "[Canonical Plan, Phase, and Unit Build Standard](../plan-and-phase-standard.md#12-canonical-plan-and-phase-profiles)\n",
    }
    for path, content in expected.items():
        assert path.read_text(encoding="utf-8") == content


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
    candidate.write_text("# Standard\n\n## 12. Canonical plan and phase profiles\n", encoding="utf-8")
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
def compact_scaffold() -> str:
    standard = Path("docs/plan-and-phase-standard.md").read_text(encoding="utf-8")
    return lint_plan_template.scaffold_text(standard, "### 12.2 Compact canonical scaffold")


def test_compact_template_passes(tmp_path: Path) -> None:
    candidate = tmp_path / "docs" / "unit-1-compact-plan.md"
    candidate.parent.mkdir()
    candidate.write_text(compact_scaffold(), encoding="utf-8")
    assert lint_plan_template.check(candidate, require_canonical=True) == []


def test_compact_requires_pass_admission(tmp_path: Path) -> None:
    candidate = tmp_path / "docs" / "unit-1-compact-plan.md"
    candidate.parent.mkdir()
    candidate.write_text(
        compact_scaffold().replace("| Compact admission | `PASS`", "| Compact admission | `UNKNOWN`", 1),
        encoding="utf-8",
    )
    errors = lint_plan_template.check(candidate, require_canonical=True)
    assert any("PASS admission" in error for error in errors)


def test_compact_requires_explicit_na_reason_column(tmp_path: Path) -> None:
    candidate = tmp_path / "docs" / "unit-1-compact-plan.md"
    candidate.parent.mkdir()
    candidate.write_text(
        compact_scaffold().replace("N/A states and reason", "N/A", 1),
        encoding="utf-8",
    )
    errors = lint_plan_template.check(candidate, require_canonical=True)
    assert any("N/A states and reason" in error for error in errors)


@pytest.mark.parametrize(
    ("condition", "required", "invalid"),
    (
        ("Deliverables", "One", "Two"),
        ("Rollback boundaries", "One", "Two"),
        ("New architecture", "No", "Yes"),
        ("Trust-boundary change", "No", "Yes"),
        ("Migration", "No", "Unknown"),
        ("Durable-state transition", "No", "Yes"),
        ("Destructive operation", "No", "Yes"),
        ("Material cross-service contract", "No", "Yes"),
        ("Dependencies at required maturity", "Yes", "Unknown"),
        ("Tier A impact (Section 14)", "No", "Yes"),
    ),
)
def test_compact_admission_conditions_fail_closed(
    tmp_path: Path, condition: str, required: str, invalid: str
) -> None:
    candidate = tmp_path / "docs" / "unit-1-compact-plan.md"
    candidate.parent.mkdir()
    candidate.write_text(
        compact_scaffold().replace(
            f"| {condition} | `{required}` |", f"| {condition} | `{invalid}` |", 1
        ),
        encoding="utf-8",
    )
    errors = lint_plan_template.check(candidate, require_canonical=True)
    assert f"compact admission requires {condition} = {required}" in errors


def test_protected_path_requires_independent_review_or_na(tmp_path: Path) -> None:
    candidate = tmp_path / "docs" / "unit-1-compact-plan.md"
    candidate.parent.mkdir()
    candidate.write_text(
        compact_scaffold().replace(
            "[independent review reference or `N/A` with reason]", "author self-review", 1
        ),
        encoding="utf-8",
    )
    errors = lint_plan_template.check(candidate, require_canonical=True)
    assert any("protected-path compact admission" in error for error in errors)



@pytest.mark.parametrize("tier", ("A", "D", "B / C"))
def test_compact_rejects_tier_a_and_malformed_risk_tier(tmp_path: Path, tier: str) -> None:
    candidate = tmp_path / "docs" / "unit-1-compact-plan.md"
    candidate.parent.mkdir()
    candidate.write_text(compact_scaffold().replace("| Risk tier | `B` |", f"| Risk tier | `{tier}` |", 1), encoding="utf-8")
    errors = lint_plan_template.check(candidate, require_canonical=True)
    assert any("Tier A requires the full profile" in error for error in errors)


def test_compact_requires_risk_tier_row(tmp_path: Path) -> None:
    candidate = tmp_path / "docs" / "unit-1-compact-plan.md"
    candidate.parent.mkdir()
    candidate.write_text(compact_scaffold().replace("| Risk tier | `B` |\n", "", 1), encoding="utf-8")
    errors = lint_plan_template.check(candidate, require_canonical=True)
    assert any("Risk tier" in error for error in errors)
