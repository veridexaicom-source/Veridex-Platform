import importlib.util
from pathlib import Path

SPEC = importlib.util.spec_from_file_location("lint_pr_governance", Path("scripts/lint-pr-governance.py"))
assert SPEC and SPEC.loader
lint = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(lint)

BASE = """## Outcome and scope
Done.
## Authority
Issue and plan.
## Verification
Tests passed.
## Capability maturity claims
| Capability | From | To | Evidence |
| --- | --- | --- | --- |
{row}
## Risk and rollback
Revert.
## Independent review
Independent.
"""


def test_no_claim_passes(tmp_path: Path) -> None:
    assert lint.check(BASE.format(row="| None | N/A | N/A | N/A |"), tmp_path) == []


def test_verified_without_evidence_fails(tmp_path: Path) -> None:
    errors = lint.check(BASE.format(row="| API | Running | Verified | none |"), tmp_path)
    assert any("docs/evidence" in error for error in errors)


def test_reconciled_repository_doc_is_not_live_evidence(tmp_path: Path) -> None:
    errors = lint.check(BASE.format(row="| API | Declared | Reconciled | docs/architecture/api.md |"), tmp_path)
    assert any("docs/evidence" in error for error in errors)


def test_valid_running_evidence_passes(tmp_path: Path) -> None:
    evidence = tmp_path / "docs/evidence/api-running.md"
    evidence.parent.mkdir(parents=True)
    evidence.write_text("Commit: abc\nTarget identity: cluster-a\nUTC window: now\nResult: PASS\nLimitations: none\nEndpointSlice ready\n", encoding="utf-8")
    body = BASE.format(row="| API | Reconciled | Running | docs/evidence/api-running.md |")
    assert lint.check(body, tmp_path) == []


def test_missing_required_section_fails(tmp_path: Path) -> None:
    errors = lint.check("## Outcome and scope\nDone", tmp_path)
    assert any("Authority" in error for error in errors)
