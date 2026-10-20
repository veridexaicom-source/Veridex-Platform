import fnmatch
import importlib.util
import re
import shutil
from pathlib import Path


SPEC = importlib.util.spec_from_file_location(
    "validate_plan_standard_v5", Path("scripts/validate-plan-standard-v5.py")
)
assert SPEC is not None and SPEC.loader is not None
validator = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(validator)


def fixture(tmp_path: Path) -> Path:
    for relative in validator.FILES.values():
        target = tmp_path / relative
        target.parent.mkdir(parents=True, exist_ok=True)
        shutil.copy2(relative, target)
    return tmp_path


def test_repository_bundle_passes() -> None:
    assert validator.check(Path.cwd()) == []


def test_archive_mutation_fails_closed(tmp_path: Path) -> None:
    root = fixture(tmp_path)
    archive = root / validator.FILES["archive"]
    archive.write_text(archive.read_text(encoding="utf-8") + "\nmutation\n", encoding="utf-8")
    assert any("archive hash changed" in error for error in validator.check(root))


def test_missing_packet_section_fails_closed(tmp_path: Path) -> None:
    root = fixture(tmp_path)
    template = root / validator.FILES["template"]
    template.write_text(
        template.read_text(encoding="utf-8").replace("## 11. Security and Privacy", "## Security and Privacy", 1),
        encoding="utf-8",
    )
    assert any("exact 16-section scaffold" in error for error in validator.check(root))


def test_activation_or_role_weakening_fails_closed(tmp_path: Path) -> None:
    root = fixture(tmp_path)
    standard = root / validator.FILES["standard"]
    standard.write_text(
        standard.read_text(encoding="utf-8").replace("an agent MUST NOT merge this activation", "an agent may merge this activation", 1),
        encoding="utf-8",
    )
    profile = root / validator.FILES["profile"]
    profile.write_text(profile.read_text(encoding="utf-8").replace("| Security Reviewer |", "| Security Observer |", 1), encoding="utf-8")
    errors = validator.check(root)
    assert any("agent MUST NOT merge" in error for error in errors)
    assert any("Security Reviewer" in error for error in errors)


def edit_ledger(root: Path, change) -> None:
    ledger = root / validator.FILES["ledger"]
    ledger.write_text(change(ledger.read_text(encoding="utf-8")), encoding="utf-8")


def activation_row(root: Path) -> str:
    ledger = (root / validator.FILES["ledger"]).read_text(encoding="utf-8")
    return next(line for line in ledger.splitlines() if validator.ACTIVATION_ROW_TEXT in line)


def test_activation_ledger_row_removal_fails_closed(tmp_path: Path) -> None:
    root = fixture(tmp_path)
    row = activation_row(root)
    edit_ledger(root, lambda text: text.replace(row + "\n", "", 1))
    assert any("exactly one decision row must activate" in error for error in validator.check(root))


def test_duplicate_activation_ledger_row_fails_closed(tmp_path: Path) -> None:
    root = fixture(tmp_path)
    row = activation_row(root)
    duplicate = re.sub(r"^\| O\d+ \|", "| O9996 |", row)
    edit_ledger(root, lambda text: text.replace(row + "\n", row + "\n" + duplicate + "\n", 1))
    assert any("found 2" in error for error in validator.check(root))


def test_activation_row_must_fill_all_five_ledger_cells(tmp_path: Path) -> None:
    # A four-cell row shifts its text into the Conflict column and leaves Decided by empty.
    root = fixture(tmp_path)
    row = activation_row(root)
    cells = [cell.strip() for cell in row.strip().strip("|").split(" | ")]
    short = "| " + " | ".join(cells[:2] + cells[3:]) + " |"
    edit_ledger(root, lambda text: text.replace(row, short, 1))
    assert any("five cells" in error for error in validator.check(root))


def test_activation_row_must_link_the_pull_request(tmp_path: Path) -> None:
    root = fixture(tmp_path)
    edit_ledger(root, lambda text: text.replace(validator.ACTIVATION_ROW_PR, "https://example.invalid/pull/694", 1))
    assert any("Decided by cell must link" in error for error in validator.check(root))


def test_activation_row_must_stay_owner_only(tmp_path: Path) -> None:
    root = fixture(tmp_path)
    edit_ledger(root, lambda text: text.replace(validator.ACTIVATION_ROW_END, "An agent may merge it. |", 1))
    assert any("must state that it is owner-only" in error for error in validator.check(root))


def test_later_ledger_rows_do_not_break_the_bundle(tmp_path: Path) -> None:
    # The ledger is append-only, so every later decision lands after the activation row.
    root = fixture(tmp_path)
    row = activation_row(root)
    later = "| O9998 | 2099-01-01 | A later decision. | Context. | Owner. |"
    edit_ledger(root, lambda text: text.replace(row + "\n", row + "\n" + later + "\n", 1))
    assert validator.check(root) == []


def test_the_activation_row_may_take_any_id(tmp_path: Path) -> None:
    # The row takes the next free ID when the owner merges, which another pull request may have used.
    root = fixture(tmp_path)
    row = activation_row(root)
    renumbered = re.sub(r"^\| O\d+ \|", "| O9997 |", row)
    edit_ledger(root, lambda text: text.replace(row, renumbered, 1))
    assert validator.check(root) == []


def code_owned(path: str) -> bool:
    for line in Path(".github/CODEOWNERS").read_text(encoding="utf-8").splitlines():
        if not line.strip() or line.startswith("#"):
            continue
        pattern = line.split()[0].lstrip("/")
        if (pattern.endswith("/") and path.startswith(pattern)) or fnmatch.fnmatch(path, pattern):
            return True
    return False


def test_bundle_validator_and_its_tests_are_code_owned() -> None:
    # Standard 5.0.0 Section 8: independent ownership review for the standard, validators and adapters.
    governed = [relative.as_posix() for relative in validator.FILES.values()]
    governed += ["scripts/validate-plan-standard-v5.py", "tests/test_validate_plan_standard_v5.py"]
    assert [path for path in governed if not code_owned(path)] == []
