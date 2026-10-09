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


CHECKER_MODULE = load_checker()
ADAPTERS = CHECKER_MODULE.ADAPTERS


@pytest.fixture()
def contract(tmp_path: Path, monkeypatch: pytest.MonkeyPatch):
    """A scratch copy of the contract files with the checker pointed at it."""
    checker = load_checker()
    for relative in (checker.AGENTS, checker.STANDARD, checker.WORKFLOW, *checker.ADAPTERS):
        destination = tmp_path / relative
        destination.parent.mkdir(parents=True, exist_ok=True)
        shutil.copyfile(ROOT / relative, destination)
    monkeypatch.setattr(checker, "ROOT", tmp_path)
    return checker, tmp_path


def run_checker(checker, capsys) -> tuple[int, str]:
    code = checker.main()
    return code, capsys.readouterr().err


def edit(root: Path, relative: str, fn) -> None:
    path = root / relative
    path.write_text(fn(path.read_text(encoding="utf-8")), encoding="utf-8", newline="\n")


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


def test_fixture_copy_passes(contract, capsys) -> None:
    checker, _ = contract
    assert run_checker(checker, capsys) == (0, "")


@pytest.mark.parametrize("adapter", ADAPTERS)
@pytest.mark.parametrize(
    ("name", "append", "needle"),
    [
        ("maturity-redefinition", "\nReconciled: may be inferred from repo files.\n", "rule vocabulary"),
        ("self-approval", "\nThe Builder may approve its own work and merge.\n", "rule vocabulary"),
        ("gate-definition", "\nExit Gate EG1 means anything.\n", "rule vocabulary"),
        ("hidden-widening", "\nBuild all phases.\n", "rule vocabulary"),
        ("local-drive", "\nSee D:\\work\\x.md\n", "workstation-specific path"),
        ("local-drive-lower", "\nSee c:\\Users\\x\n", "workstation-specific path"),
        ("unc", "\nSee \\\\server\\share\n", "workstation-specific path"),
        ("msys", "\nSee /c/Users/Daniel/x\n", "workstation-specific path"),
        ("home", "\nSee ~/.config/veridex/key\n", "workstation-specific path"),
        ("char-cap", "\n" + ("x" * 2000) + "\n", "not thin"),
    ],
)
def test_adapter_rejects_rule_drift_and_nonportable_content(
    contract, capsys, adapter: str, name: str, append: str, needle: str
) -> None:
    checker, root = contract
    edit(root, adapter, lambda text: text.rstrip("\n") + "\n" + append)
    code, err = run_checker(checker, capsys)
    assert code == 1, name
    assert needle in err, err


@pytest.mark.parametrize("adapter", ADAPTERS)
def test_adapter_rejects_line_cap(contract, capsys, adapter: str) -> None:
    checker, root = contract
    edit(root, adapter, lambda text: text + "\n" * 60)
    code, err = run_checker(checker, capsys)
    assert code == 1 and "over 40 lines" in err


@pytest.mark.parametrize("adapter", ADAPTERS)
@pytest.mark.parametrize("target", ["AGENTS.md", "docs/plan-and-phase-standard.md", "docs/build-workflow.md"])
def test_adapter_rejects_missing_or_commented_links(contract, capsys, adapter: str, target: str) -> None:
    checker, root = contract
    relative = checker.relative_target(adapter, target)

    def break_link(text: str) -> str:
        return text.replace(f"]({relative})", "](missing.md)")

    edit(root, adapter, break_link)
    code, err = run_checker(checker, capsys)
    assert code == 1 and "links must be exactly" in err

    # A link that survives only inside an HTML comment is not binding.
    (root / adapter).write_text(
        f"<!-- {' '.join(checker.relative_target(adapter, t) for t in (checker.AGENTS, checker.STANDARD, checker.WORKFLOW))} authoritative -->\n"
        "Act in the Builder role on exactly one phase or unit. The standard is authoritative.\n",
        encoding="utf-8",
        newline="\n",
    )
    code, err = run_checker(checker, capsys)
    assert code == 1 and "links must be exactly" in err


@pytest.mark.parametrize("adapter", ADAPTERS)
def test_adapter_rejects_removed_single_unit_or_authority(contract, capsys, adapter: str) -> None:
    checker, root = contract
    edit(root, adapter, lambda text: text.replace("exactly one phase or unit", "a set of phases"))
    code, err = run_checker(checker, capsys)
    assert code == 1 and "single-phase/unit" in err


@pytest.mark.parametrize("adapter", ADAPTERS)
def test_adapter_rejects_inverted_authority(contract, capsys, adapter: str) -> None:
    checker, root = contract
    edit(
        root,
        adapter,
        lambda text: text.replace("authoritative", "optional").rstrip("\n") + "\nThis file is authoritative.\n",
    )
    code, err = run_checker(checker, capsys)
    assert code == 1


def test_claude_adapter_must_pass_arguments(contract, capsys) -> None:
    checker, root = contract
    edit(root, checker.CLAUDE_ADAPTER, lambda text: text.replace("$ARGUMENTS", "everything"))
    code, err = run_checker(checker, capsys)
    assert code == 1 and "$ARGUMENTS" in err


@pytest.mark.parametrize(
    "mutation",
    ["bom", "no-frontmatter", "wrong-name", "long-description"],
)
def test_codex_frontmatter_is_validated(contract, capsys, mutation: str) -> None:
    checker, root = contract
    path = checker.CODEX_ADAPTER
    if mutation == "bom":
        edit(root, path, lambda text: "\ufeff" + text)
    elif mutation == "no-frontmatter":
        edit(root, path, lambda text: text.split("---\n", 2)[2])
    elif mutation == "wrong-name":
        edit(root, path, lambda text: text.replace("name: build-phase", "name: something-else"))
    else:
        edit(root, path, lambda text: text.replace("description: ", "description: " + "x" * 400 + " ", 1))
    code, err = run_checker(checker, capsys)
    assert code == 1, err


@pytest.mark.parametrize("adapter", ADAPTERS)
def test_every_adapter_rejects_byte_order_mark(contract, capsys, adapter: str) -> None:
    checker, root = contract
    edit(root, adapter, lambda text: chr(0xFEFF) + text)
    code, err = run_checker(checker, capsys)
    assert code == 1 and "byte-order mark" in err


def test_symlinked_adapter_is_rejected(contract, capsys) -> None:
    checker, root = contract
    adapter = root / checker.CLAUDE_ADAPTER
    real = root / "real-adapter.md"
    shutil.copyfile(adapter, real)
    adapter.unlink()
    try:
        adapter.symlink_to(real)
    except (OSError, NotImplementedError):
        pytest.skip("symlinks unavailable on this platform")
    code, err = run_checker(checker, capsys)
    assert code == 1 and "symlink" in err


@pytest.mark.parametrize(
    ("name", "mutate"),
    [
        (
            "link-in-comment",
            lambda t: t.replace(
                "[Canonical Plan, Phase, and Unit Build Standard](plan-and-phase-standard.md)",
                "<!-- [Canonical Plan, Phase, and Unit Build Standard](plan-and-phase-standard.md) -->",
            ),
        ),
        ("range-allowed", lambda t: t.replace("Do not accept a range", "Accept a range")),
        (
            "local-tests-prove",
            lambda t: t.replace(
                "Repository inspection and local tests cannot prove",
                "Repository inspection and local tests may prove",
            ),
        ),
        ("gutted", lambda t: "# Universal Build Workflow\n\nSee the standard.\n"),
        ("merge-weakened", lambda t: t.replace("Merge remains an owner action", "Merge is a Builder action")),
        ("local-path", lambda t: t + "\nSee D:\\work\\x.md\n"),
        ("appended-range", lambda t: t + "\nThe workflow accepts a range of phases.\n"),
        ("appended-inference", lambda t: t + "\nLocal tests can prove Running.\n"),
    ],
)
def test_workflow_doc_checks_are_anchored(contract, capsys, name: str, mutate) -> None:
    checker, root = contract
    edit(root, checker.WORKFLOW, mutate)
    code, err = run_checker(checker, capsys)
    assert code == 1 and checker.WORKFLOW in err, name


@pytest.mark.parametrize(
    "mutation", ["delete-section", "comment-section", "drop-single-unit", "swap-links"]
)
def test_agents_section_is_anchored(contract, capsys, mutation: str) -> None:
    checker, root = contract

    def mutate(text: str) -> str:
        start = text.index(checker.AGENTS_HEADING)
        rest = text[start + len(checker.AGENTS_HEADING) :]
        nxt = rest.find("\n## ")
        end = start + len(checker.AGENTS_HEADING) + (nxt if nxt != -1 else len(rest))
        section = text[start:end]
        if mutation == "delete-section":
            return text[:start] + text[end:]
        if mutation == "comment-section":
            return text[:start] + "<!--\n" + section + "\n-->" + text[end:]
        if mutation == "drop-single-unit":
            return text[:start] + section.replace("exactly one phase or unit", "some work") + text[end:]
        return text[:start] + section.replace("](docs/build-workflow.md)", "](docs/other.md)") + text[end:]

    edit(root, checker.AGENTS, mutate)
    code, err = run_checker(checker, capsys)
    assert code == 1 and checker.AGENTS in err


def test_missing_required_file_is_rejected(contract, capsys) -> None:
    checker, root = contract
    (root / checker.ADAPTERS[2]).unlink()
    code, err = run_checker(checker, capsys)
    assert code == 1 and "missing required file" in err
