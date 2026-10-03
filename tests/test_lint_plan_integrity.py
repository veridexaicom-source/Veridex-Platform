import importlib.util
from pathlib import Path

import pytest

SPEC = importlib.util.spec_from_file_location(
    "lint_plan_integrity", Path("scripts/lint-plan-integrity.py")
)
assert SPEC is not None and SPEC.loader is not None
lint_plan_integrity = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(lint_plan_integrity)

PLAN = Path("docs/Engineering Documents/enterprise-ingestion-service-plan.md")
pytestmark = pytest.mark.skipif(not PLAN.is_file(), reason="ingestion plan not present")


def mutated(old: str, new: str) -> list[str]:
    text = lint_plan_integrity.load_plan(PLAN)
    assert old in text, f"mutation anchor missing: {old!r}"
    return lint_plan_integrity.check_text(text.replace(old, new, 1))


def test_plan_is_consistent() -> None:
    assert lint_plan_integrity.check(PLAN) == []


def test_non_plan_is_ignored(tmp_path: Path) -> None:
    other = tmp_path / "notes.md"
    other.write_text("# Notes\n", encoding="utf-8")
    assert lint_plan_integrity.check(other) == []


def test_undefined_dependency_fails() -> None:
    errors = mutated("| D3-D8 |\n| D10 |", "| D3-D8, D999 |\n| D10 |")
    assert any("undefined D999" in e for e in errors)


def test_later_phase_dependency_fails() -> None:
    errors = mutated("| ingestion service/store | D16, D99 |", "| ingestion service/store | D16, D99, D60 |")
    assert any("later phase" in e for e in errors)


def test_cycle_fails() -> None:
    errors = mutated("| this plan + `docs/architecture/ingestion-service-architecture.md` | None |",
                     "| this plan + `docs/architecture/ingestion-service-architecture.md` | D2 |")
    assert any("cycle" in e for e in errors)


def test_missing_gate_fails() -> None:
    text = lint_plan_integrity.load_plan(PLAN)
    kept = [line for line in text.splitlines() if not line.startswith("| EG30 |")]
    errors = lint_plan_integrity.check_text("\n".join(kept))
    assert any("EG30: missing" in e for e in errors)


def test_invalid_proof_class_fails() -> None:
    errors = mutated("| Source audit | static |", "| Source audit | vibes |")
    assert any("vibes" in e for e in errors)


def test_dangling_reference_fails() -> None:
    errors = mutated("Complete D4 and classify", "Complete D4 and EG999 classify")
    assert any("EG999" in e for e in errors)


def test_unphased_deliverable_fails() -> None:
    errors = mutated("D9-D17, D99-D100, D104.\n", "D9-D17, D99-D100.\n")
    assert any("D104: not assigned to any phase" in e for e in errors)


def test_broken_invariant_numbering_fails() -> None:
    errors = mutated("\n14. Every document", "\n15. Every document")
    assert any("invariants are not numbered" in e for e in errors)


def test_gate_citing_later_phase_fails() -> None:
    errors = mutated("| D1, D5-D8 |\n| EG3 |", "| D1, D5-D8, D60 |\n| EG3 |")
    assert any("later phase" in e for e in errors)


def test_uncovered_deliverable_fails() -> None:
    errors = mutated("| D99-D100, D104 |\n| EG65 |", "| D99-D100 |\n| EG65 |")
    assert "D104: not cited as evidence by any exit gate" in errors


def test_scope_and_deliverables_disagreement_fails() -> None:
    errors = mutated("In: D9-D17, D99-D100, D104. Out:", "In: D9-D17, D99-D100. Out:")
    assert any("scope 'In:' and Deliverables disagree on D104" in e for e in errors)


def copy_plan(tmp_path: Path) -> Path:
    import shutil

    docs = tmp_path / "docs"
    docs.mkdir()
    shutil.copy(PLAN, docs / PLAN.name)
    shutil.copytree(PLAN.with_name(PLAN.stem + "-phases"), docs / (PLAN.stem + "-phases"))
    return docs / PLAN.name


def test_phase_file_is_checked_through_its_master(tmp_path: Path) -> None:
    master = copy_plan(tmp_path)
    phase = master.with_name(master.stem + "-phases") / "is-1.md"
    assert lint_plan_integrity.master_for(phase) == master
    assert lint_plan_integrity.check(phase) == []
    phase.write_text(phase.read_text(encoding="utf-8").replace("D9-D17, D99-D100, D104.", "D9-D17.", 1), encoding="utf-8")
    errors = lint_plan_integrity.check(phase)
    assert any("scope 'In:' and Deliverables disagree" in e for e in errors)


def test_missing_phase_file_fails(tmp_path: Path) -> None:
    master = copy_plan(tmp_path)
    (master.with_name(master.stem + "-phases") / "is-4.md").unlink()
    errors = lint_plan_integrity.check(master)
    assert any("D42: not assigned to any phase" in e for e in errors)


def test_template_placeholders_are_ignored() -> None:
    template = Path("docs/templates/plan-and-phase-template.md")
    if not template.is_file():
        pytest.skip("plan template not present")
    assert lint_plan_integrity.check(template) == []


def as_prefix(text: str, prefix: str) -> str:
    """The same plan with its phases renamed from IS-n to <prefix>-n."""
    return text.replace("# Phase IS-", f"# Phase {prefix}-")


def test_other_phase_prefix_is_accepted() -> None:
    # A plan for another unit uses its own prefix (e.g. TA) and is held to
    # every rule exactly as the ingestion plan is.
    text = as_prefix(lint_plan_integrity.load_plan(PLAN), "TA")
    assert "# Phase IS-" not in text
    assert lint_plan_integrity.check_text(text) == []


def test_rules_still_apply_under_another_prefix() -> None:
    text = as_prefix(lint_plan_integrity.load_plan(PLAN), "TA")
    anchor = "| ingestion service/store | D16, D99 |"
    assert anchor in text
    errors = lint_plan_integrity.check_text(text.replace(anchor, "| ingestion service/store | D16, D99, D60 |", 1))
    assert any("later phase" in e and "(TA-" in e for e in errors)


def test_mixed_phase_prefixes_fail() -> None:
    text = lint_plan_integrity.load_plan(PLAN).replace("# Phase IS-1", "# Phase TA-1", 1)
    errors = lint_plan_integrity.check_text(text)
    assert any("more than one prefix: IS, TA" in e for e in errors)


def test_phase_files_with_another_prefix_are_loaded(tmp_path: Path) -> None:
    master = copy_plan(tmp_path)
    phases = master.with_name(master.stem + "-phases")
    for f in sorted(phases.glob("is-*.md")):
        f.write_text(as_prefix(f.read_text(encoding="utf-8"), "TA"), encoding="utf-8")
        f.rename(phases / f.name.replace("is-", "ta-", 1))
    master.write_text(as_prefix(master.read_text(encoding="utf-8"), "TA"), encoding="utf-8")
    assert not list(phases.glob("is-*.md"))
    assert lint_plan_integrity.check(master) == []
    # Removing a renamed phase file is still caught, so the files really are read.
    (phases / "ta-4.md").unlink()
    assert any("D42: not assigned to any phase" in e for e in lint_plan_integrity.check(master))
