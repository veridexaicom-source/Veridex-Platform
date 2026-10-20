import importlib.util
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


def test_activation_ledger_row_removal_fails_closed(tmp_path: Path) -> None:
    root = fixture(tmp_path)
    ledger = root / validator.FILES["ledger"]
    ledger.write_text(
        "\n".join(line for line in ledger.read_text(encoding="utf-8").splitlines() if not line.startswith("| O87 |")) + "\n",
        encoding="utf-8",
    )
    assert any("O87" in error for error in validator.check(root))
