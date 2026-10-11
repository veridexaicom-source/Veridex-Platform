from __future__ import annotations

import importlib.util
from pathlib import Path

import pytest

SPEC = importlib.util.spec_from_file_location("lint_plan_common", Path("scripts/lint_plan_common.py"))
assert SPEC and SPEC.loader
common = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(common)


def test_lint_view_removes_html_comments_including_unclosed() -> None:
    assert common.lint_view("a\n<!-- hidden\nrow -->\nb") == "a\n\nb"
    assert common.lint_view("a\n<!-- never closed\nb") == "a\n"


def test_lint_view_removes_backtick_and_tilde_fences() -> None:
    assert common.lint_view("a\n```\nx\n```\nb") == "a\nb"
    assert common.lint_view("a\n~~~\nx\n~~~\nb") == "a\nb"
    assert common.lint_view("a\n   ~~~ info\nx\n   ~~~\nb") == "a\nb"


def test_lint_view_fence_rules_follow_commonmark() -> None:
    # A closing fence must be at least as long and use the same character.
    assert common.lint_view("a\n````\nx\n```\ny\n````\nb") == "a\nb"
    assert common.lint_view("a\n```\nx\n~~~\ny\n```\nb") == "a\nb"
    # An unclosed fence runs to the end of the document.
    assert common.lint_view("a\n```\nx\ny") == "a"
    # A backtick fence whose info string contains a backtick is not a fence.
    assert common.lint_view("a\n```x`\nvisible\nb") == "a\n```x`\nvisible\nb"
    # Four spaces of indent is indented code, not a fence.
    assert common.lint_view("a\n    ```\nvisible\n    ```\nb") == "a\n    ```\nvisible\n    ```\nb"


def test_lint_view_folds_line_endings() -> None:
    assert common.lint_view("a\r\nb\rc") == "a\nb\nc"


TABLE = "| A | B |\n| --- | --- |\n| 1 | 2 |"


def test_parse_tables_reads_indented_rows_up_to_three_spaces() -> None:
    ((header, rows),) = common.parse_tables(TABLE + "\n  | 3 | 4 |\n   | 5 | 6 |")
    assert header == ["A", "B"] and rows == [["1", "2"], ["3", "4"], ["5", "6"]]


def test_parse_tables_ignores_four_space_indented_code() -> None:
    ((header, rows),) = common.parse_tables(TABLE + "\n    | 3 | 4 |")
    assert rows == [["1", "2"]]
    assert common.parse_tables("    | A | B |\n    | --- | --- |\n    | 1 | 2 |") == []


def test_parse_tables_keeps_escaped_pipes_in_their_cell() -> None:
    ((_h, rows),) = common.parse_tables("| A | B |\n| --- | --- |\n| x \\| y | z |")
    assert rows == [["x \\| y", "z"]]


def test_parse_tables_finds_every_table_and_stops_at_blank_lines() -> None:
    tables = common.parse_tables(TABLE + "\n\n| C |\n| --- |\n| 9 |\n\n| 8 |")
    assert [t[0] for t in tables] == [["A", "B"], ["C"]]
    assert tables[0][1] == [["1", "2"]] and tables[1][1] == [["9"]]


def test_skeleton_folds_lookalikes_invisibles_and_case() -> None:
    assert common.skeleton("Мigration") == "migration"  # Cyrillic capital Em
    assert common.skeleton("Mig​ration ") == "migration"
    assert common.skeleton("ＭＩＧＲＡＴＩＯＮ") == "migration"


def test_section_stops_at_a_heading_of_the_same_or_higher_level() -> None:
    text = "## One\na\n### Sub\nb\n## Two\nc"
    assert common.section(text, "## One") == "a\n### Sub\nb"
    assert common.section(text, "### Sub") == "b"
    assert common.section("## One\na\n## One\nb", "## One") == ""  # ambiguous heading fails closed
    assert common.sections("## One\na\n## One\nb", "## One") == 2


@pytest.mark.parametrize("line", ("", "|", "| a |"))
def test_split_cells_tolerates_degenerate_lines(line: str) -> None:
    assert isinstance(common.split_cells(line), list)
