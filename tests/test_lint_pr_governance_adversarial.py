"""Adversarial cases: each tries to get an unsupported maturity claim past the linter."""

import importlib.util
from pathlib import Path

import pytest

SPEC = importlib.util.spec_from_file_location("lint_pr_governance", Path("scripts/lint-pr-governance.py"))
assert SPEC and SPEC.loader
lint = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(lint)

BODY = """## Outcome and scope
Done.
## Authority
Issue and plan.
## Verification
Tests passed.
## Capability maturity claims
| Capability | From | To | Evidence |
| --- | --- | --- | --- |
{rows}
## Risk and rollback
Revert.
## Independent review
Independent.
"""

GOOD = "Commit: abc\nTarget identity: c\nUTC: now\nResult: PASS\nLimitations: none\nEndpointSlice ready\nfailure test\napplication synced\n"


def body(*rows: str) -> str:
    return BODY.format(rows="\n".join(rows))


@pytest.fixture()
def root(tmp_path: Path) -> Path:
    (tmp_path / "docs/evidence").mkdir(parents=True)
    (tmp_path / "docs/evidence/ok.md").write_text(GOOD, encoding="utf-8")
    (tmp_path / "secret.md").write_text(GOOD, encoding="utf-8")
    return tmp_path


def failed(text: str, root: Path) -> bool:
    return bool(lint.check(text, root))


def test_control_row_passes(root: Path) -> None:
    assert lint.check(body("| API | Reconciled | Verified | docs/evidence/ok.md |"), root) == []


@pytest.mark.parametrize(
    "row",
    [
        "| None | Coded | Verified | N/A |",  # 'None' name must not exempt a real claim
        "| none | Running | Verified | N/A |",
        "| Capability | Coded | Verified | N/A |",  # name equal to the header word
        "| API | Coded | Verified | N/A | extra |",  # 5 cells must not be silently ignored
        "| API | Coded | Verified |",  # 3 cells
        "| API | Coded | Verified | docs/evidence/../../secret.md |",  # traversal
        "| API | Coded | Verified | docs/evidence/../secret.md |",
        "| API | Coded | Verified | https://example.test/docs/evidence/ok.md |",  # foreign URL containing the path
        "| API | Coded | Verified | docs/evidence/ok.md, docs/evidence/missing.md |",  # one good, one missing
        "| API | Coded | Verified | docs/evidence/ |",  # directory
        "| API | Coded | verified | N/A |",  # case games must not pass
    ],
)
def test_bypass_rows_fail(row: str, root: Path) -> None:
    assert failed(body(row), root), row


def test_high_claim_hidden_behind_none_row_fails(root: Path) -> None:
    assert failed(body("| None | N/A | N/A | N/A |", "| API | Coded | Verified | N/A |"), root)


def test_symlink_escape_fails(root: Path) -> None:
    link = root / "docs/evidence/link.md"
    try:
        link.symlink_to(root / "secret.md")
    except (OSError, NotImplementedError):
        pytest.skip("symlinks unavailable")
    assert failed(body("| API | Coded | Verified | docs/evidence/link.md |"), root)


def test_html_comment_cannot_supply_required_section(root: Path) -> None:
    text = body("| None | N/A | N/A | N/A |").replace("## Authority\nIssue and plan.", "<!--\n## Authority\nfake\n-->")
    assert any("Authority" in e for e in lint.check(text, root))


def test_commented_out_high_claim_row_is_not_a_claim_and_commented_none_is_not_none(root: Path) -> None:
    text = BODY.format(rows="<!-- | None | N/A | N/A | N/A | -->")
    assert failed(text, root)


def test_template_label_only_sections_fail(root: Path) -> None:
    text = body("| None | N/A | N/A | N/A |").replace("Tests passed.", "- Commands run and results:\n- Tests not run and reason:")
    assert any("Verification" in e for e in lint.check(text, root))


def test_crlf_body_is_parsed_like_lf(root: Path) -> None:
    text = body("| API | Coded | Verified | N/A |").replace("\n", "\r\n")
    assert failed(text, root)
    ok = body("| API | Reconciled | Verified | docs/evidence/ok.md |").replace("\n", "\r\n")
    assert lint.check(ok, root) == []


def test_empty_claims_section_fails(root: Path) -> None:
    text = BODY.format(rows="").replace("| Capability | From | To | Evidence |\n| --- | --- | --- | --- |\n", "")
    assert failed(text, root)


def test_row_without_leading_pipe_is_still_a_row(root: Path) -> None:
    # GitHub renders this as a table row; the linter must not skip it.
    assert failed(body("| None | N/A | N/A | N/A |", "API | Coded | Verified | N/A"), root)


def test_reordered_header_cannot_swap_columns(root: Path) -> None:
    text = BODY.format(rows="| API | Verified | Coded | N/A |").replace(
        "| Capability | From | To | Evidence |", "| Capability | To | From | Evidence |"
    )
    assert failed(text, root)


def test_missing_header_row_fails(root: Path) -> None:
    text = BODY.format(rows="| None | N/A | N/A | N/A |").replace("| Capability | From | To | Evidence |\n| --- | --- | --- | --- |\n", "")
    assert failed(text, root)


def test_second_table_inside_section_fails(root: Path) -> None:
    extra = "| Capability | To | From | Evidence |\n| --- | --- | --- | --- |\n| API | Verified | Coded | N/A |"
    assert failed(body("| None | N/A | N/A | N/A |", "", extra), root)


def test_trailing_sentence_punctuation_is_not_part_of_the_path(root: Path) -> None:
    assert lint.check(body("| API | Reconciled | Verified | see docs/evidence/ok.md. |"), root) == []


def test_duplicate_claims_section_cannot_hide_a_claim(root: Path) -> None:
    hidden = "\n## Capability maturity claims\n| Capability | From | To | Evidence |\n| --- | --- | --- | --- |\n| API | Coded | Verified | N/A |\n"
    errors = lint.check(body("| None | N/A | N/A | N/A |") + hidden, root)
    assert any("duplicate section" in e for e in errors)


def test_real_template_is_rejected_until_filled(root: Path) -> None:
    template = Path(".github/PULL_REQUEST_TEMPLATE.md").read_text(encoding="utf-8")
    assert failed(template, root)


@pytest.mark.parametrize("path", ["docs/evidence/ok.md"+chr(0), "docs/evidence/"+chr(0x202e)+"ok.md", "docs/evidence/"+"a"*5000])
def test_hostile_path_characters_fail_cleanly(path: str, root: Path) -> None:
    errors = lint.check(body("| API | Coded | Verified | " + path + " |"), root)
    assert errors


def test_non_utf8_body_file_is_decoded_leniently(tmp_path: Path) -> None:
    body_file = tmp_path / "body.md"
    body_file.write_bytes(b"## Outcome and scope\n\xff\xfe")
    assert lint.check(body_file.read_text(encoding="utf-8", errors="replace"), tmp_path)
