import importlib.util
from pathlib import Path

import re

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
def raw_compact_scaffold() -> str:
    standard = Path("docs/plan-and-phase-standard.md").read_text(encoding="utf-8")
    return lint_plan_template.scaffold_text(standard, "### 12.2 Compact canonical scaffold")


FILLED = (
    ("[`Independent: <review reference>` or `N/A: <reason>`]", "N/A: no protected path is touched"),
    (
        "| [capability] | [ordered applicable states] | [state] | [state] | [`<State>: <reason>; ...` naming every omitted state, or `None`] | [paths] |",
        "| Widget | Specified, Coded | Coded | Coded | Declared: no manifests; Reconciled: no cluster; Running: library only; Verified: unit tests only | tests/x |",
    ),
    (
        "Evidence Context: [context ID] — plan revision=[value]; tested commit=[value]; image digest=[value or N/A]; target identity=[value or N/A]; UTC window=[value]; captured by=[value]; retention=[value]",
        "Evidence Context: EC-1 — plan revision=1; tested commit=abc123; image digest=N/A; target identity=N/A; UTC window=2026-10-11T00:00Z/01:00Z; captured by=ci; retention=90d",
    ),
    ("| Agent-Team profile | [`Not used` or `Used`] |", "| Agent-Team profile | `Not used` |"),
    ("`PASS` — [checklist evidence]", "`PASS` — checklist reviewed by the planner"),
)
CHARTER_PLACEHOLDER_START = "[When Agent-Team profile is `Used`"
LINE_FILLS = (
    ("| Status |", "| Status | `DRAFT` |"),
    ("| Parent plan/register |", "| Parent plan/register | None |"),
    ("| Parent identifiers |", "| Parent identifiers | None |"),
    ("| D1 |", "| D1 | Add widget | team | code/widget.py | `None` | unit tests pass | Coded | EG1 | out/e.txt unit | revert the commit | merged |"),
    ("| EG1 |", "| EG1 | widget works | D1 | Coded | pytest | unit | all tests pass | out/e.txt | commit changes | `PENDING` |"),
    ("| [path] |", "| out/e.txt | D1/EG1 | EC-1 | unit | pytest | abc123 | `PASS` | none noted |"),
)


def compact_scaffold() -> str:
    """The compact scaffold with its placeholders replaced by concrete valid values."""
    text = raw_compact_scaffold()
    for placeholder, value in FILLED:
        assert text.count(placeholder) == 1, placeholder
        text = text.replace(placeholder, value)
    start = text.index(CHARTER_PLACEHOLDER_START)
    end = text.index("### Compact Admission Checklist")
    text = text[:start] + "Not applicable — no agent team is used for this unit.\n\n" + text[end:]
    for prefix, line in LINE_FILLS:
        matches = [l for l in text.split("\n") if l.startswith(prefix)]
        assert len(matches) == 1, prefix
        text = text.replace(matches[0], line, 1)
    # Checklist evidence cells: `| Condition | `Answer` | [placeholder] |`
    text = re.sub(r"(?m)^(\| [^|\n]+ \| `\w+` \| )\[[^\]\n]+\]( \|)$", r"\1inspected by the planner\2", text)
    return re.sub(r"\[[^\]\n]+\](?!\()", "concrete detail", text)


@pytest.fixture(autouse=True)
def standard_active(monkeypatch: pytest.MonkeyPatch) -> None:
    """Compact packets are only valid once the standard is ACTIVE; tests of that gate undo this."""
    monkeypatch.setattr(lint_plan_template, "standard_is_active", lambda text=None: True)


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
            "N/A: no protected path is touched", "author self-review", 1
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


def compact_errors(tmp_path: Path, text: str) -> list[str]:
    candidate = tmp_path / "docs" / "unit-1-compact-plan.md"
    candidate.parent.mkdir(exist_ok=True)
    candidate.write_text(text, encoding="utf-8")
    return lint_plan_template.check(candidate, require_canonical=True)


def test_raw_scaffold_placeholders_are_not_accepted_as_a_plan(tmp_path: Path) -> None:
    assert compact_errors(tmp_path, raw_compact_scaffold()) != []


def test_standard_defines_the_compact_scaffold_markers() -> None:
    standard = Path("docs/plan-and-phase-standard.md")
    assert lint_plan_template.check(standard) == []


# F1: contradictory or relocated admission rows
def test_contradictory_checklist_row_fails(tmp_path: Path) -> None:
    text = compact_scaffold().replace(
        "| Trust-boundary change | `No` | inspected by the planner |",
        "| Trust-boundary change | `No` | inspected by the planner |\n| Trust-boundary change | `Yes` | auth flow changed |",
        1,
    )
    assert any("exactly one Trust-boundary change row" in e for e in compact_errors(tmp_path, text))


def test_second_admission_decision_fails(tmp_path: Path) -> None:
    text = compact_scaffold().replace(
        "| Profile | `Compact` |", "| Profile | `Compact` |\n| Compact admission | `FAIL` — migration |", 1
    )
    assert any("exactly one 'Compact admission' row" in e for e in compact_errors(tmp_path, text))


def test_checklist_row_moved_outside_the_checklist_fails(tmp_path: Path) -> None:
    text = compact_scaffold()
    row = "| Migration | `No` | inspected by the planner |\n"
    assert row in text
    text = text.replace(row, "", 1) + "\n" + row
    assert any("exactly one Migration row inside the checklist" in e for e in compact_errors(tmp_path, text))


def test_duplicate_profile_row_fails(tmp_path: Path) -> None:
    text = compact_scaffold().replace("| Profile | `Compact` |", "| Profile | `Compact` |\n| Profile | `Full` |", 1)
    assert any("exactly one 'Profile' row" in e for e in compact_errors(tmp_path, text))


# F2: protected-path grammar
@pytest.mark.parametrize(
    "value",
    (
        "not independent; author self-review",
        "N/A",
        "independently skipped",
        "no n/a reason given: self",
        "Independent:",
        "N/A: none",
        "N/A: TBD",
    ),
)
def test_protected_path_value_must_match_the_grammar(tmp_path: Path, value: str) -> None:
    text = compact_scaffold().replace("N/A: no protected path is touched", value, 1)
    assert any("protected-path" in e for e in compact_errors(tmp_path, text))


def test_protected_path_independent_reference_is_accepted(tmp_path: Path) -> None:
    text = compact_scaffold().replace("N/A: no protected path is touched", "Independent: docs/plan-and-phase-standard.md", 1)
    assert compact_errors(tmp_path, text) == []


# F3: maturity content
def maturity_row(text: str) -> str:
    return next(line for line in text.splitlines() if line.startswith("| Widget |"))


@pytest.mark.parametrize(
    ("old", "new", "message"),
    (
        ("Declared: no manifests; Reconciled: no cluster; Running: library only; Verified: unit tests only", "N/A", "must name omitted state"),
        ("Declared: no manifests; Reconciled: no cluster; Running: library only; Verified: unit tests only", "None", "must name omitted state"),
        ("Declared: no manifests; Reconciled: no cluster; Running: library only; Verified: unit tests only", "Declared: n/a; Reconciled: no cluster; Running: library only; Verified: unit tests only", "must name omitted state Declared"),
        ("Declared: no manifests; Reconciled: no cluster; Running: library only; Verified: unit tests only", "Declared: no manifests; Reconciled: no cluster; Running: library only", "must name omitted state Verified"),
        ("| Specified, Coded | Coded | Coded |", "| Specified, Coded | Verified | Coded |", "an N/A is not proof"),
        ("| Specified, Coded | Coded | Coded |", "| Coded, Specified | Coded | Coded |", "in order"),
        ("| Specified, Coded | Coded | Coded |", "| [chain] | Coded | Coded |", "in order"),
    ),
)
def test_compact_maturity_content_fails_closed(tmp_path: Path, old: str, new: str, message: str) -> None:
    base = compact_scaffold()
    row = maturity_row(base)
    assert old in row
    errors = compact_errors(tmp_path, base.replace(row, row.replace(old, new, 1), 1))
    assert any(message in e for e in errors), errors


def test_compact_full_chain_requires_none(tmp_path: Path) -> None:
    base = compact_scaffold()
    row = maturity_row(base)
    full = "| Widget | Specified, Coded, Declared, Reconciled, Running, Verified | Verified | Verified | None | tests/x |"
    assert compact_errors(tmp_path, base.replace(row, full, 1)) == []
    bad = full.replace("| None |", "| Declared: n |", 1)
    assert any("must be `None`" in e for e in compact_errors(tmp_path, base.replace(row, bad, 1)))


# F4: Evidence Context
def test_unresolved_evidence_context_fails(tmp_path: Path) -> None:
    text = compact_scaffold().replace("| out/e.txt | D1/EG1 | EC-1 |", "| out/e.txt | D1/EG1 | CTX-DOES-NOT-EXIST |", 1)
    assert any("unresolved context" in e for e in compact_errors(tmp_path, text))


def test_missing_evidence_context_fails(tmp_path: Path) -> None:
    lines = [line for line in compact_scaffold().splitlines() if not line.startswith("Evidence Context:")]
    assert any("exactly one single-line" in e for e in compact_errors(tmp_path, "\n".join(lines) + "\n"))


def test_duplicate_evidence_context_fails(tmp_path: Path) -> None:
    text = compact_scaffold()
    line = next(line for line in text.splitlines() if line.startswith("Evidence Context:"))
    assert any("exactly one single-line" in e for e in compact_errors(tmp_path, text.replace(line, line + "\n" + line, 1)))


@pytest.mark.parametrize("field", lint_plan_template.CONTEXT_FIELDS)
def test_evidence_context_field_is_required(tmp_path: Path, field: str) -> None:
    text = compact_scaffold()
    line = next(line for line in text.splitlines() if line.startswith("Evidence Context:"))
    broken = line.replace(f"{field}=", "x=", 1)
    assert any(f"missing a value for {field}" in e for e in compact_errors(tmp_path, text.replace(line, broken, 1)))


def test_evidence_context_empty_value_fails(tmp_path: Path) -> None:
    text = compact_scaffold().replace("captured by=ci", "captured by=", 1)
    assert any("missing a value for captured by" in e for e in compact_errors(tmp_path, text))


# F5: compact requires the 3.0.0 standard row, in modified files too
@pytest.mark.parametrize("replacement", ("", "| Standard version | `VERIDEX-PLAN-STANDARD` 2.0.1 |\n"))
def test_compact_requires_standard_three_even_when_not_added(tmp_path: Path, replacement: str) -> None:
    text = compact_scaffold().replace("| Standard version | `VERIDEX-PLAN-STANDARD` 3.0.0 |\n", replacement, 1)
    candidate = tmp_path / "docs" / "unit-1-compact-plan.md"
    candidate.parent.mkdir(exist_ok=True)
    candidate.write_text(text, encoding="utf-8")
    errors = lint_plan_template.check(candidate)
    assert any("Standard version" in e for e in errors)


# F6: PASS is an exact token
def test_admission_pass_must_be_an_exact_token(tmp_path: Path) -> None:
    text = compact_scaffold().replace("| Compact admission | `PASS` — checklist reviewed by the planner |", "| Compact admission | `PASS`-NOT (migration present) |", 1)
    assert any("PASS admission decision" in e for e in compact_errors(tmp_path, text))


@pytest.mark.parametrize(
    ("old", "new"),
    (
        ("| Specified, Coded |", "| Specified, Coded (not Verified) |"),
        ("| Specified, Coded |", "| all of Specified and Coded |"),
        ("captured by=ci", "captured by=[who]"),
        ("EC-1 — plan revision", "[EC-1] — plan revision"),
    ),
)
def test_compact_prose_and_placeholders_are_not_accepted(tmp_path: Path, old: str, new: str) -> None:
    text = compact_scaffold()
    assert old in text
    assert compact_errors(tmp_path, text.replace(old, new)) != []



# ---------------------------------------------------------------------------
# Tier 2 review 2 (N1-N9) mutation tests
# ---------------------------------------------------------------------------
def with_row(text: str, old: str, new: str) -> str:
    assert old in text, old
    return text.replace(old, new, 1)


CTX = "Evidence Context: EC-1 — plan revision=1; tested commit=abc123; image digest=N/A; target identity=N/A; UTC window=2026-10-11T00:00Z/01:00Z; captured by=ci; retention=90d"


# N2: Evidence Context
@pytest.mark.parametrize(
    "line",
    (
        "Evidence Context: EC-1 — plan revision=N/A; tested commit=N/A; image digest=N/A; target identity=N/A; UTC window=N/A; captured by=N/A; retention=N/A",
        CTX + "; tested commit=def456",
        CTX.replace("tested commit", "untested commit"),
        CTX.replace("plan revision=1", "xplan revision=1"),
        "Evidence Context: EC-1 — plan revision=tested commit=image digest=target identity=UTC window=captured by=retention=1",
        CTX.replace("tested commit=abc123", "tested commit=pending"),
        CTX.replace("tested commit=abc123", "tested commit=TBD."),
        CTX.replace("retention=90d", "retention=​"),
    ),
)
def test_n2_evidence_context_mutations_fail(tmp_path: Path, line: str) -> None:
    assert compact_errors(tmp_path, with_row(compact_scaffold(), CTX, line)) != []


def test_n2_na_is_allowed_only_for_digest_and_target(tmp_path: Path) -> None:
    assert compact_errors(tmp_path, compact_scaffold()) == []
    assert compact_errors(tmp_path, with_row(compact_scaffold(), "captured by=ci", "captured by=N/A")) != []


# N3: maturity table
ROW_REASONS = "Declared: no manifests; Reconciled: no cluster; Running: library only; Verified: unit tests only"


@pytest.mark.parametrize(
    "replacement",
    (
        ("| Specified, Coded | Coded | Verified |", "| Specified, Coded | Coded | verified |"),
        ("| Specified, Coded | Coded | Coded |", "| Specified, Coded | Banana | Coded |"),
        ("| Specified, Coded | Coded | Coded |", "| Specified, Coded | Coded | Done |"),
        (ROW_REASONS, "Declared: TBD.; Reconciled: no cluster; Running: library only; Verified: unit tests only"),
        (ROW_REASONS, "Declared: n/a.; Reconciled: no cluster; Running: library only; Verified: unit tests only"),
        (ROW_REASONS, "Declared: ​; Reconciled: no cluster; Running: library only; Verified: unit tests only"),
        (ROW_REASONS, "Declared: Reconciled: Running: Verified: x"),
        (ROW_REASONS, ROW_REASONS + "; Declared: again here"),
        ("| Specified, Coded |", "| Specified, Specified, Coded |"),
        ("| tests/x |", "| |"),
    ),
)
def test_n3_maturity_mutations_fail(tmp_path: Path, replacement: tuple[str, str]) -> None:
    base = compact_scaffold()
    row = next(line for line in base.splitlines() if line.startswith("| Widget |"))
    old, new = replacement
    if old not in row:  # the first case swaps in an Effective maturity that is itself omitted
        row_new = row.replace("| Coded | Coded |", "| Coded | verified |", 1)
    else:
        row_new = row.replace(old, new, 1)
    assert row_new != row
    assert compact_errors(tmp_path, base.replace(row, row_new, 1)) != []


# N4: label variants count as duplicates
@pytest.mark.parametrize(
    "extra",
    (
        " | Migration | `Yes` | auth flow |",
        "| migration | `Yes` | x |",
        "| Migration | `Yes` | x |",
        "| MIGRATION | `Yes` | x |",
        "| Migration​ | `Yes` | x |",
    ),
)
def test_n4_label_variants_are_duplicates(tmp_path: Path, extra: str) -> None:
    base = compact_scaffold()
    anchor = next(line for line in base.splitlines() if line.startswith("| Migration |"))
    errors = compact_errors(tmp_path, base.replace(anchor, anchor + "\n" + extra, 1))
    assert any("exactly one Migration row" in e for e in errors), errors


# N5: protected-path grammar and the protected path list
@pytest.mark.parametrize(
    "value",
    (
        "Independent: author self-review",
        "Independent: self",
        "Independent: reviewed",
        "N/A: not independent",
        "N/A: TBD.",
        "N/A: ​",
        "N/A: none",
    ),
)
def test_n5_protected_path_self_review_fails(tmp_path: Path, value: str) -> None:
    text = with_row(compact_scaffold(), "N/A: no protected path is touched", value)
    assert any("protected-path" in e for e in compact_errors(tmp_path, text))


def test_n5_cilium_mtu_path_needs_independent_review(tmp_path: Path) -> None:
    base = compact_scaffold()
    row = next(line for line in base.splitlines() if line.startswith("| D1 |"))
    cells = [c.strip() for c in row.strip("|").split("|")]
    cells[3] = "ansible/roles/cilium/defaults/main.yml (MTU)"
    moved = "| " + " | ".join(cells) + " |"
    errors = compact_errors(tmp_path, base.replace(row, moved, 1))
    assert any("matches a Tier A protected pattern or keyword" in e for e in errors), errors
    independent = with_row(base.replace(row, moved, 1), "N/A: no protected path is touched", "Independent: docs/plan-and-phase-standard.md")
    assert compact_errors(tmp_path, independent) == []


def test_n5_protected_patterns_are_read_from_the_standard() -> None:
    patterns = lint_plan_template.protected_patterns()
    assert "ansible/**" in patterns and "**/migrations/**" in patterns and len(patterns) >= 10


@pytest.mark.parametrize(
    ("pattern", "path", "expected"),
    (
        ("ansible/**", "ansible/roles/x/main.yml", True),
        ("ansible/**", "ansible", False),
        ("**/migrations/**", "services/auth/migrations/001.sql", True),
        ("**/*.sops.*", "gitops/secrets/a.sops.yaml", True),
        ("**/cilium/**", "kubernetes/cilium", False),
        ("**/auth*/**", "services/auth-service/x.go", True),
        ("**/auth*/**", "services/author/x.go", True),
        ("**/auth*/**", "services/billing/x.go", False),
    ),
)
def test_n5_glob_semantics(pattern: str, path: str, expected: bool) -> None:
    assert bool(lint_plan_template.glob_regex(pattern).match(path)) is expected


# N6: exactly one deliverable, D1, counted in the table itself
@pytest.mark.parametrize("row_id", ("D-2", "D1a", "d2", "Deliverable 2"))
def test_n6_hidden_second_deliverable_fails(tmp_path: Path, row_id: str) -> None:
    base = compact_scaffold()
    row = next(line for line in base.splitlines() if line.startswith("| D1 |"))
    second = row.replace("| D1 |", f"| {row_id} |", 1)
    errors = compact_errors(tmp_path, base.replace(row, row + "\n" + second, 1))
    assert any("exactly one deliverable" in e for e in errors), errors


def test_n6_single_deliverable_must_be_d1(tmp_path: Path) -> None:
    base = compact_scaffold()
    row = next(line for line in base.splitlines() if line.startswith("| D1 |"))
    assert any("exactly one deliverable" in e for e in compact_errors(tmp_path, base.replace(row, row.replace("| D1 |", "| D2 |", 1), 1)))


# N7: the compact profile is rejected until the standard is ACTIVE
def test_n7_compact_is_rejected_while_the_standard_is_proposed(tmp_path: Path, monkeypatch: pytest.MonkeyPatch) -> None:
    monkeypatch.undo()
    standard = Path("docs/plan-and-phase-standard.md").read_text(encoding="utf-8")
    assert lint_plan_template.standard_is_active(standard) == bool(re.search(r"(?m)^\| Status \| `ACTIVE`", standard))
    assert not lint_plan_template.standard_is_active(standard.replace("`PROPOSED`", "`DRAFT`", 1))
    assert lint_plan_template.standard_is_active(standard.replace("| Status | `PROPOSED`", "| Status | `ACTIVE`", 1))
    if not lint_plan_template.standard_is_active():
        assert any("not available until" in e for e in compact_errors(tmp_path, compact_scaffold()))


def test_n7_activation_flag_overrides_for_a_given_standard(tmp_path: Path) -> None:
    candidate = tmp_path / "docs" / "unit-1-compact-plan.md"
    candidate.parent.mkdir()
    candidate.write_text(compact_scaffold(), encoding="utf-8")
    assert lint_plan_template.check(candidate, require_canonical=True, standard_active=False) != []
    assert lint_plan_template.check(candidate, require_canonical=True, standard_active=True) == []


# N8: review counts are per packet and change
def test_n8_standard_states_cumulative_review_counts() -> None:
    text = " ".join(Path("docs/plan-and-phase-standard.md").read_text(encoding="utf-8").split())
    assert "cumulative across reviewers, candidate SHAs and `BLOCKED_FINDINGS` returns" in text
    assert "a new reviewer does not reset them" in text
    assert "The iteration count carries over (Section 9)" in text


# N9: admission evidence and Agent-Team / Loop Charter
@pytest.mark.parametrize(
    ("old", "new"),
    (
        ("inspected by the planner", "[inspection]"),
        ("inspected by the planner", "TBD"),
        ("`PASS` — checklist reviewed by the planner", "`PASS` — [checklist evidence]"),
        ("`PASS` — checklist reviewed by the planner", "`PASS` —  "),
        ("| Agent-Team profile | `Not used` |", "| Agent-Team profile | Maybe |"),
        ("| Agent-Team profile | `Not used` |", "| Agent-Team profile | `Used` |"),
        ("Not applicable — no agent team is used for this unit.", "Not applicable"),
        ("Not applicable — no agent team is used for this unit.", "Used by everyone"),
    ),
)
def test_n9_admission_evidence_and_loop_charter_mutations_fail(tmp_path: Path, old: str, new: str) -> None:
    assert compact_errors(tmp_path, with_row(compact_scaffold(), old, new)) != []


def test_n9_used_requires_every_charter_term(tmp_path: Path) -> None:
    base = with_row(compact_scaffold(), "| Agent-Team profile | `Not used` |", "| Agent-Team profile | `Used` |")
    values = {"risk tier": "B", "loop caps": "5 iterations"}
    charter = "\n".join(f"- {t}: {values.get(t, 'documented value')}" for t in lint_plan_template.LOOP_CHARTER_TERMS)
    base = with_row(base, "Not applicable — no agent team is used for this unit.", charter)
    assert compact_errors(tmp_path, base) == []
    assert any("loop caps" in e for e in compact_errors(tmp_path, base.replace("- loop caps: 5 iterations", "- loop caps: unlimited", 1)))
    assert any("loop caps" in e for e in compact_errors(tmp_path, base.replace("- loop caps: 5 iterations", "- loop caps: TBD later", 1)))
    assert any("risk tier" in e for e in compact_errors(tmp_path, base.replace("- risk tier: B", "- risk tier: A", 1)))
    assert any("stop codes" in e for e in compact_errors(tmp_path, base.replace("- stop codes: documented value\n", "", 1)))
    for deferred in ("see chat", "TBD later", "see above"):
        assert compact_errors(tmp_path, base.replace("- model classes: documented value", f"- model classes: {deferred}", 1)) != []


# CI: top-level docs/*.md must reach the plan linters
def test_ci_plan_step_covers_top_level_docs() -> None:
    workflow = Path(".github/workflows/ci.yml").read_text(encoding="utf-8")
    lines = [line for line in workflow.splitlines() if "git -c core.quotePath=false diff --name-only" in line and "docs/" in line]
    assert len(lines) == 2
    for line in lines:
        assert "'docs/*.md'" in line and "'docs/**/*.md'" in line


@pytest.mark.parametrize(
    "path",
    (
        "ansible\\roles\\cilium\\main.yml",
        "./ansible/roles/x.yml",
        "/ansible/roles/x.yml",
        "ANSIBLE/roles/x.yml",
        "ansible//roles/x.yml",
        "ansible／roles／x.yml",
        "an​sible/roles/x.yml",
        "'ansible/roles/x.yml'",
    ),
)
def test_protected_path_match_survives_separator_and_case_tricks(tmp_path: Path, path: str) -> None:
    base = compact_scaffold()
    row = next(line for line in base.splitlines() if line.startswith("| D1 |"))
    cells = [c.strip() for c in row.strip("|").split("|")]
    cells[3] = path
    errors = compact_errors(tmp_path, base.replace(row, "| " + " | ".join(cells) + " |", 1))
    assert any("matches a Tier A protected pattern or keyword" in e for e in errors), errors


def test_protected_path_in_any_cell_of_the_deliverable_row_counts(tmp_path: Path) -> None:
    base = compact_scaffold()
    row = next(line for line in base.splitlines() if line.startswith("| D1 |"))
    cells = [c.strip() for c in row.strip("|").split("|")]
    cells[1] = "change ansible/roles/cilium/defaults/main.yml"
    errors = compact_errors(tmp_path, base.replace(row, "| " + " | ".join(cells) + " |", 1))
    assert any("matches a Tier A protected pattern or keyword" in e for e in errors), errors


@pytest.mark.parametrize("reason", ("n a", "a b c", "-- --", "x y"))
def test_reasons_need_a_real_word(tmp_path: Path, reason: str) -> None:
    text = with_row(compact_scaffold(), "N/A: no protected path is touched", f"N/A: {reason}")
    assert any("protected-path" in e for e in compact_errors(tmp_path, text))
    text = with_row(compact_scaffold(), "Declared: no manifests;", f"Declared: {reason};")
    assert any("must name omitted state Declared" in e for e in compact_errors(tmp_path, text))


# ---------------------------------------------------------------------------
# Tier 2 review 3 (M1-M8) mutation tests
# ---------------------------------------------------------------------------
import subprocess  # noqa: E402


def d1_with(text: str, **cells: str) -> str:
    row = next(line for line in text.splitlines() if line.startswith("| D1 |"))
    parts = [c.strip() for c in row.strip("|").split("|")]
    index = {"outcome": 1, "path": 3, "tests": 5}
    for key, value in cells.items():
        parts[index[key]] = value
    return text.replace(row, "| " + " | ".join(parts) + " |", 1)


# M1: real repository paths and keywords
@pytest.mark.parametrize(
    "path",
    (
        "kubernetes/platform/databases/cluster/main-gate14-credentials.enc.yaml",
        "kubernetes/cluster/wave6-safeguards/veridex-messaging-netpol-10-nats.yaml",
        "kubernetes/cluster/policies/rbac-guard.yaml",
        "kubernetes/infrastructure/ingress/rbac.yaml",
        "kubernetes/infrastructure/storage/crds.yaml",
        "kubernetes/platform/databases/temporal/10-cluster.yaml",
        "scripts/lint-plan-template.py",
        "scripts/lint_plan_common.py",
        ".github/CODEOWNERS",
        "gitops/platform/cnpg/cluster.yaml",
        "services/auth-service/main.go",
        "[ansible/roles/x](x)",
        "<ansible/roles/x>",
        "docs/../ansible/roles/x.yml",
    ),
)
def test_m1_real_tier_a_paths_need_independent_review(tmp_path: Path, path: str) -> None:
    errors = compact_errors(tmp_path, d1_with(compact_scaffold(), path=path))
    assert any("protected pattern or keyword" in e for e in errors), errors


@pytest.mark.parametrize("outcome", ("Ansible role cilium", "rotate the SOPS key", "add a CNPG backup", "Kyverno rule"))
def test_m1_keywords_without_a_path_need_independent_review(tmp_path: Path, outcome: str) -> None:
    errors = compact_errors(tmp_path, d1_with(compact_scaffold(), outcome=outcome, path="code/widget.py"))
    assert any("protected pattern or keyword" in e for e in errors), errors


def test_m1_unrelated_paths_pass(tmp_path: Path) -> None:
    assert compact_errors(tmp_path, d1_with(compact_scaffold(), path="apps/site/page.tsx")) == []


def test_m1_every_security_relevant_repository_file_is_covered() -> None:
    try:
        files = subprocess.run(["git", "ls-files"], capture_output=True, text=True, check=True).stdout.splitlines()
    except (OSError, subprocess.CalledProcessError):
        pytest.skip("git is not available")
    patterns = [lint_plan_template.glob_regex(p) for p in lint_plan_template.protected_patterns()]
    keywords = re.compile(
        r"(auth|rbac|netpol|network-polic|\.enc\.|crd|etcd|cnpg|longhorn|migration|cilium|nats|redis|minio|temporal|"
        r"traefik|sops|secret|credential|kyverno|k3s|operator|tenant)",
        re.IGNORECASE,
    )
    uncovered = [
        f for f in files
        if keywords.search(f) and not f.startswith(("docs/", "agent-skills/", "tests/")) and not any(g.match(f) for g in patterns)
    ]
    assert uncovered == []


def test_m1_an_empty_pattern_list_fails_closed(tmp_path: Path) -> None:
    candidate = tmp_path / "docs" / "unit-1-compact-plan.md"
    candidate.parent.mkdir()
    candidate.write_text(compact_scaffold(), encoding="utf-8")
    errors = lint_plan_template.compact_errors(lint_plan_template.lint_view(compact_scaffold()), patterns=[], active=True)
    assert any("pattern list is missing or empty" in e for e in errors)
    assert lint_plan_template.protected_patterns("## Nothing here") == []


def test_m1_patterns_also_cover_everything_beneath_a_matching_directory() -> None:
    regex = lint_plan_template.glob_regex("**/*cnpg*")
    assert regex.match("gitops/platform/cnpg/cluster.yaml") and regex.match("a/x-cnpg-y")
    assert not regex.match("gitops/platform/other/cluster.yaml")


# M2: indented rows still render as table rows
def test_m2_indented_second_deliverable_row_fails(tmp_path: Path) -> None:
    base = compact_scaffold()
    row = next(line for line in base.splitlines() if line.startswith("| D1 |"))
    sneaky = "   " + row.replace("code/widget.py", "ansible/roles/cilium/tasks/main.yml", 1)
    errors = compact_errors(tmp_path, base.replace(row, row + "\n" + sneaky, 1))
    assert any("exactly one deliverable" in e for e in errors), errors


def test_m2_indented_capability_row_is_validated(tmp_path: Path) -> None:
    base = compact_scaffold()
    row = next(line for line in base.splitlines() if line.startswith("| Widget |"))
    sneaky = "  | Auth | Banana | Verified | Verified | N/A | TBD |"
    assert compact_errors(tmp_path, base.replace(row, row + "\n" + sneaky, 1)) != []


def test_m2_indented_evidence_row_must_cite_the_context(tmp_path: Path) -> None:
    base = compact_scaffold()
    row = next(line for line in base.splitlines() if line.startswith("| out/e.txt |"))
    sneaky = " " + row.replace("EC-1", "EC-999", 1)
    assert any("unresolved context" in e for e in compact_errors(tmp_path, base.replace(row, row + "\n" + sneaky, 1)))


def test_m2_four_space_indent_is_code_and_does_not_count(tmp_path: Path) -> None:
    base = compact_scaffold()
    row = next(line for line in base.splitlines() if line.startswith("| D1 |"))
    assert compact_errors(tmp_path, base.replace(row, row + "\n\n    " + row, 1)) == []


# M3: every table in a section is validated
def test_m3_second_evidence_table_is_validated(tmp_path: Path) -> None:
    base = compact_scaffold()
    header = next(line for line in base.splitlines() if line.startswith("| Evidence |"))
    row = next(line for line in base.splitlines() if line.startswith("| out/e.txt |"))
    second = header + "\n| --- | --- | --- | --- | --- | --- | --- | --- |\n" + row.replace("EC-1", "EC-999", 1)
    assert any("unresolved context" in e for e in compact_errors(tmp_path, base.replace(row, row + "\n\n" + second, 1)))


def test_m3_second_capability_table_is_validated(tmp_path: Path) -> None:
    base = compact_scaffold()
    header = next(line for line in base.splitlines() if line.startswith("| Capability |"))
    row = next(line for line in base.splitlines() if line.startswith("| Widget |"))
    second = header + "\n| --- | --- | --- | --- | --- | --- |\n| Auth | Banana | Verified | Verified | N/A | TBD |"
    assert compact_errors(tmp_path, base.replace(row, row + "\n\n" + second, 1)) != []


# M4: what the linter checks is what a reader sees
def test_m4_hidden_comment_cannot_supply_the_no_answer(tmp_path: Path) -> None:
    base = compact_scaffold()
    row = next(line for line in base.splitlines() if line.startswith("| Migration |"))
    visible = "| Мigration | `Yes` | adds migration 004 |"
    hidden = "<!-- " + row + " -->"
    errors = compact_errors(tmp_path, base.replace(row, visible + "\n" + hidden, 1))
    assert any("exactly one Migration row" in e or "Migration = No" in e for e in errors), errors


def test_m4_tilde_fenced_row_is_not_a_table_row(tmp_path: Path) -> None:
    base = compact_scaffold()
    row = next(line for line in base.splitlines() if line.startswith("| Migration |"))
    errors = compact_errors(tmp_path, base.replace(row, "~~~\n" + row + "\n~~~", 1))
    assert any("exactly one Migration row" in e for e in errors), errors


def test_m4_homoglyph_label_duplicates_are_caught(tmp_path: Path) -> None:
    base = compact_scaffold()
    row = next(line for line in base.splitlines() if line.startswith("| Migration |"))
    extra = row.replace("Migration", "Mіgration").replace("`No`", "`Yes`")
    assert any("exactly one Migration row" in e for e in compact_errors(tmp_path, base.replace(row, row + "\n" + extra, 1)))


# M7b: no placeholders or invalid enumerations anywhere in a compact packet
@pytest.mark.parametrize(
    ("old", "new"),
    (
        ("Add widget", "[observable result]"),
        ("code/widget.py", "[type/path]"),
        ("out/e.txt unit", "[artifact/proof class]"),
        ("widget works", "[falsifiable assertion]"),
        ("| unit | all tests pass |", "| banana | all tests pass |"),
        ("`PENDING` |", "`PENDING` / `PASS` |"),
        ("| unit | pytest | abc123 |", "| [class] | pytest | abc123 |"),
        ("| unit | pytest | abc123 |", "| banana | pytest | abc123 |"),
        ("| abc123 | `PASS` |", "| [hash/ID] | `PASS` |"),
        ("| abc123 | `PASS` |", "| abc123 | `PASS` / `FAIL` |"),
        ("| Status | `DRAFT` |", "| Status | `DRAFT` / `PROPOSED` |"),
        ("| Status | `DRAFT` |", "| Status | Done |"),
        ("concrete detail", "[unfilled]"),
    ),
)
def test_m7b_placeholders_and_invalid_enumerations_fail(tmp_path: Path, old: str, new: str) -> None:
    text = compact_scaffold()
    assert old in text, old
    assert compact_errors(tmp_path, text.replace(old, new, 1)) != []


def test_m7b_empty_deliverable_cell_fails(tmp_path: Path) -> None:
    assert compact_errors(tmp_path, d1_with(compact_scaffold(), tests="")) != []


# Non-material items closed alongside
def test_admission_evidence_cannot_report_a_failure(tmp_path: Path) -> None:
    text = with_row(compact_scaffold(), "checklist reviewed by the planner", "FAIL: migration present")
    assert any("PASS admission decision" in e for e in compact_errors(tmp_path, text))


def test_independent_docs_reference_must_exist(tmp_path: Path) -> None:
    text = with_row(compact_scaffold(), "N/A: no protected path is touched", "Independent: docs/evidence/nowhere/review.md")
    assert any("does not exist" in e for e in compact_errors(tmp_path, text))


def test_activation_reads_only_the_document_control_status(monkeypatch: pytest.MonkeyPatch) -> None:
    monkeypatch.undo()
    standard = Path("docs/plan-and-phase-standard.md").read_text(encoding="utf-8")
    assert lint_plan_template.standard_is_active(standard.replace("| Status | `PROPOSED`", "| Status | `ACTIVE`", 1))
    # An ACTIVE row elsewhere (for example in a scaffold example) does not activate the standard.
    spoofed = standard + "\n\n## 99. Example\n\n| Field | Value |\n| --- | --- |\n| Status | `ACTIVE` |\n"
    assert lint_plan_template.standard_is_active(spoofed) == lint_plan_template.standard_is_active(standard)
    assert not lint_plan_template.standard_is_active("")
    assert not lint_plan_template.standard_is_active("## Document control\n\nno table\n")


# M7: renamed files must reach the plan linters in CI
def test_m7_ci_diff_includes_renames() -> None:
    workflow = Path(".github/workflows/ci.yml").read_text(encoding="utf-8")
    changed = next(line for line in workflow.splitlines() if "-t changed" in line)
    assert "--diff-filter=AMR" in changed


def test_m7_a_renamed_and_edited_doc_is_listed_by_the_ci_command(tmp_path: Path) -> None:
    def git(*args: str) -> str:
        return subprocess.run(["git", "-C", str(tmp_path), *args], capture_output=True, text=True, check=True).stdout

    try:
        git("init", "-q")
    except (OSError, subprocess.CalledProcessError):
        pytest.skip("git is not available")
    git("config", "user.email", "t@example.invalid")
    git("config", "user.name", "t")
    (tmp_path / "docs").mkdir()
    body = "".join(f"line {i} of a long enough document body\n" for i in range(40))
    (tmp_path / "docs" / "old.md").write_text(body, encoding="utf-8")
    git("add", "-A")
    git("commit", "-q", "-m", "base")
    base = git("rev-parse", "HEAD").strip()
    git("mv", "docs/old.md", "docs/unit-1-plan.md")
    (tmp_path / "docs" / "unit-1-plan.md").write_text(body + "one more line\n", encoding="utf-8")
    git("add", "-A")
    git("commit", "-q", "-m", "rename")
    head = git("rev-parse", "HEAD").strip()
    listed = git("-c", "core.quotePath=false", "diff", "--name-only", "-z", "--diff-filter=AMR", base, head, "--", "docs/*.md", "docs/**/*.md")
    assert "docs/unit-1-plan.md" in listed.split("\0")
    dropped = git("-c", "core.quotePath=false", "diff", "--name-only", "-z", "--diff-filter=AM", base, head, "--", "docs/*.md", "docs/**/*.md")
    assert "docs/unit-1-plan.md" not in dropped.split("\0")  # the old filter lost the file
