"""Tests for scripts/ledger-batch.py against a scratch copy of the ledger layout."""

from __future__ import annotations

import importlib.util
from pathlib import Path

import pytest

ROOT = Path(__file__).resolve().parents[1]
SCRIPT = ROOT / "scripts" / "ledger-batch.py"
URL = "https://github.com/veridexaicom-source/Veridex-Platform/pull/999"

LEDGER = """# Ledger

## Ordering decisions

| # | Date (UTC) | Conflict | Decision | Decided by |
|---|---|---|---|---|
| O1 | 2026-09-13 | first | yes | owner |
| O104 | 2026-10-21 | later | yes | owner |
| O103 | 2026-10-21 | out of order | yes | owner |

## Open ordering conflicts

text
"""


def pending(title="T", date="2026-10-22", conflict="c", decision="d", extra=""):
    status = "Status: PENDING. A proposal; it binds only when the owner merges the batch pull request that appends it."
    return f"# {title}\n\n{status}\nDate: {date}\nConflict: {conflict}\nDecision: {decision}\n{extra}"


@pytest.fixture()
def batch(tmp_path, monkeypatch):
    spec = importlib.util.spec_from_file_location("ledger_batch", SCRIPT)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    monkeypatch.setattr(module, "ROOT", tmp_path)
    (tmp_path / "docs/evidence/ledger-pending").mkdir(parents=True)
    (tmp_path / module.LEDGER).write_text(LEDGER, encoding="utf-8", newline="\n")
    (tmp_path / module.PENDING_DIR / "README.md").write_text("# readme\n", encoding="utf-8")
    return module, tmp_path


def add(root, name, text):
    (root / "docs/evidence/ledger-pending" / name).write_text(text, encoding="utf-8", newline="\n")


def test_real_repository_passes():
    spec = importlib.util.spec_from_file_location("ledger_batch_real", SCRIPT)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    assert module.check() == []


def test_nothing_pending_changes_nothing(batch):
    module, root = batch
    before = (root / module.LEDGER).read_text(encoding="utf-8")
    assert module.apply(URL) == []
    assert (root / module.LEDGER).read_text(encoding="utf-8") == before


def test_apply_appends_after_the_last_row_with_next_ids_and_deletes_files(batch):
    module, root = batch
    add(root, "2026-10-22-b.md", pending(decision="second"))
    add(root, "2026-10-22-a.md", pending(decision="first", extra="Source: pull request 5\n"))
    assert module.apply(URL) == ["O105", "O106"]
    text = (root / module.LEDGER).read_text(encoding="utf-8")
    rows = [l for l in text.split("\n") if l.startswith("| O")]
    assert [r.split(" | ")[0] for r in rows] == ["| O1", "| O104", "| O103", "| O105", "| O106"]
    assert "| first |" in rows[3] and f"merging {URL} (ledger batch). Proposed in pull request 5." in rows[3]
    assert "| second |" in rows[4]
    assert text.index("| O106 |") < text.index("## Open ordering conflicts")
    assert [p.name for p in (root / module.PENDING_DIR).iterdir()] == ["README.md"]


def test_apply_twice_is_idempotent(batch):
    module, root = batch
    add(root, "2026-10-22-a.md", pending())
    module.apply(URL)
    once = (root / module.LEDGER).read_text(encoding="utf-8")
    assert module.apply(URL) == []
    assert (root / module.LEDGER).read_text(encoding="utf-8") == once


@pytest.mark.parametrize(
    "name, text, needle",
    [
        ("Bad Name.md", pending(), "the name must be"),
        ("2026-10-22-a.md", pending().replace("Status: PENDING", "Status: DECIDED"), "status line"),
        ("2026-10-22-a.md", pending(decision="a | b"), "contains '|'"),
        ("2026-10-22-a.md", pending(date="22 Oct"), "Date must be"),
        ("2026-10-22-a.md", pending(extra="Decision: twice\n"), "appears twice"),
        ("2026-10-22-a.md", pending(extra="Surprise: x\n"), "unexpected line"),
        ("2026-10-22-a.md", pending().replace("Decision: d\n", ""), "missing fields"),
        ("2026-10-22-a.md", pending(conflict=" "), "unexpected line"),
    ],
)
def test_bad_pending_files_fail_the_check_and_block_apply(batch, name, text, needle):
    module, root = batch
    add(root, name, text)
    assert any(needle in e for e in module.check())
    before = (root / module.LEDGER).read_text(encoding="utf-8")
    with pytest.raises(module.BatchError):
        module.apply(URL)
    assert (root / module.LEDGER).read_text(encoding="utf-8") == before
    assert (root / module.PENDING_DIR / name).exists()


@pytest.mark.parametrize("url", ["", "http://github.com/a/b/pull/1", "https://github.com/a/b/issues/1", "https://evil.example/a/b/pull/1"])
def test_apply_needs_a_pull_request_link(batch, url):
    module, root = batch
    add(root, "2026-10-22-a.md", pending())
    with pytest.raises(module.BatchError):
        module.apply(url)


def test_a_ledger_without_the_table_fails(batch):
    module, root = batch
    (root / module.LEDGER).write_text("# nothing\n", encoding="utf-8")
    add(root, "2026-10-22-a.md", pending())
    with pytest.raises(module.BatchError):
        module.apply(URL)


def test_apply_works_on_a_ledger_larger_than_the_pending_file_limit(batch):
    module, root = batch
    filler = "".join(f"| O{n} | 2026-09-13 | {'x' * 200} | yes | owner |\n" for n in range(2, 200))
    big = LEDGER.replace("| O104 |", filler + "| O104 |")
    assert len(big.encode("utf-8")) > module.MAX_BYTES
    (root / module.LEDGER).write_text(big, encoding="utf-8", newline="\n")
    add(root, "2026-10-22-a.md", pending())
    assert module.apply(URL) == ["O200"]


def test_an_oversized_pending_file_is_still_refused(batch):
    module, root = batch
    add(root, "2026-10-22-a.md", pending(decision="d" * (module.MAX_BYTES + 1)))
    assert any("larger than" in e for e in module.check())
    with pytest.raises(module.BatchError):
        module.apply(URL)
