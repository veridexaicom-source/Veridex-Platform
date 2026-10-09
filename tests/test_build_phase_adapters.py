from __future__ import annotations

import importlib.util
from pathlib import Path
import shutil
import subprocess
import sys

import pytest


ROOT = Path(__file__).resolve().parents[1]
CHECKER = ROOT / "scripts/check-build-phase-adapters.py"


def load_checker():
    spec = importlib.util.spec_from_file_location("build_phase_checker", CHECKER)
    assert spec is not None and spec.loader is not None
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def copy_contract(tmp_path: Path, checker) -> None:
    for relative in ("AGENTS.md", checker.STANDARD, checker.WORKFLOW, *checker.ADAPTERS):
        destination = tmp_path / relative
        destination.parent.mkdir(parents=True, exist_ok=True)
        shutil.copyfile(ROOT / relative, destination)


def test_all_build_phase_adapters_delegate_to_shared_workflow() -> None:
    result = subprocess.run(
        [sys.executable, "scripts/check-build-phase-adapters.py"],
        cwd=ROOT,
        capture_output=True,
        text=True,
        check=False,
    )

    assert result.returncode == 0, result.stdout + result.stderr
    assert result.stdout.strip() == "build-phase adapters: PASS"


@pytest.mark.parametrize("mutation", ["remove-standard-link", "add-local-path"])
def test_checker_rejects_nonportable_or_unlinked_adapter(
    tmp_path: Path, monkeypatch: pytest.MonkeyPatch, mutation: str
) -> None:
    checker = load_checker()
    copy_contract(tmp_path, checker)
    monkeypatch.setattr(checker, "ROOT", tmp_path)

    adapter = tmp_path / checker.ADAPTERS[0]
    text = adapter.read_text(encoding="utf-8")
    if mutation == "remove-standard-link":
        expected = checker.relative_target(checker.ADAPTERS[0], checker.STANDARD)
        text = text.replace(expected, "missing-standard.md")
    else:
        text += "\nC:\\Users\\example\\workflow.md\n"
    adapter.write_text(text, encoding="utf-8")

    assert checker.main() == 1
