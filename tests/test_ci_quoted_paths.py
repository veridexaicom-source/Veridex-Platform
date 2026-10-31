from pathlib import Path
import subprocess


ROOT = Path(__file__).resolve().parents[1]


def _nul_diff_paths(repo: Path, base: str, head: str, pathspec: str) -> list[str]:
    result = subprocess.run(
        [
            "git",
            "-c",
            "core.quotePath=false",
            "diff",
            "--name-only",
            "-z",
            base,
            head,
            "--",
            pathspec,
        ],
        cwd=repo,
        check=True,
        capture_output=True,
    )
    return [item.decode("utf-8") for item in result.stdout.split(b"\0") if item]


def test_nul_delimited_diff_preserves_unusual_paths(tmp_path: Path) -> None:
    repo = tmp_path / "repo"
    repo.mkdir()
    subprocess.run(["git", "init", "-q"], cwd=repo, check=True)
    subprocess.run(["git", "config", "user.email", "ci@example.invalid"], cwd=repo, check=True)
    subprocess.run(["git", "config", "user.name", "CI Test"], cwd=repo, check=True)

    paths = [
        "docs/plans/space name.md",
        "docs/plans/tab\tname.md",
        "docs/plans/line\nbreak.md",
        "docs/plans/non-ascii-ñ.md",
        "docs/plans/-leading-hyphen.md",
    ]
    supported_paths = []
    for relative in paths:
        path = repo / relative
        path.parent.mkdir(parents=True, exist_ok=True)
        try:
            path.write_text("first\n", encoding="utf-8")
        except OSError:
            # Windows rejects tabs and newlines in filenames; Linux CI covers
            # the complete set of valid Git paths.
            continue
        supported_paths.append(relative)
    subprocess.run(["git", "add", "--all"], cwd=repo, check=True)
    subprocess.run(["git", "commit", "-qm", "base"], cwd=repo, check=True)
    base = subprocess.run(
        ["git", "rev-parse", "HEAD"], cwd=repo, check=True, capture_output=True, text=True
    ).stdout.strip()

    for relative in supported_paths:
        (repo / relative).write_text("second\n", encoding="utf-8")
    subprocess.run(["git", "commit", "-qam", "change"], cwd=repo, check=True)

    assert set(_nul_diff_paths(repo, base, "HEAD", "docs/**/*.md")) == set(supported_paths)


def test_workflows_consume_git_paths_as_nul_delimited_arrays() -> None:
    ci = (ROOT / ".github/workflows/ci.yml").read_text(encoding="utf-8")
    temporal = (ROOT / ".github/workflows/temporal-worker.yml").read_text(encoding="utf-8")

    assert ci.count("mapfile -d '' -t") >= 2
    assert ci.count("core.quotePath=false diff --name-only -z") >= 2
    assert "python3 scripts/lint-plan-template.py --base \"$base\" \"${changed[@]}\"" in ci
    assert "python3 scripts/lint-plan-template.py --require-canonical \"${added[@]}\"" in ci

    assert "mapfile -d '' -t changed" in temporal
    assert "core.quotePath=false diff --name-only -z --diff-filter=MDR" in temporal
    assert "if (( ${#changed[@]} )); then" in temporal
    assert "printf '  %q\\n' \"${changed[@]}\"" in temporal
