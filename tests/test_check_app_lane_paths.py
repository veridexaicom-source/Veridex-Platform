import importlib.util
import subprocess
import sys
from pathlib import Path

import pytest


SCRIPT = Path("scripts/check-app-lane-paths.py")
SPEC = importlib.util.spec_from_file_location("check_app_lane_paths", SCRIPT)
assert SPEC is not None and SPEC.loader is not None
lane = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(lane)

BODY = "## Outcome and scope\n\nApp lane (operating guide 2B)\n"


def run(tmp_path: Path, body: str, files: list[str]) -> subprocess.CompletedProcess:
    body_file = tmp_path / "body.md"
    body_file.write_text(body, encoding="utf-8")
    list_file = tmp_path / "files.txt"
    list_file.write_text("\n".join(files), encoding="utf-8")
    return subprocess.run(
        [sys.executable, "-I", str(SCRIPT), str(body_file), "--files", str(list_file)],
        capture_output=True, text=True,
    )


def test_lane_paths_pass(tmp_path: Path) -> None:
    files = [
        "services/auth-service/internal/handler/users.go",
        "services/auth-service/migrations/044_add_column.up.sql",
        "schemas/ingestion/classification/v1/x.schema.json",
        "apps/site/src/page.tsx",
        "tests/test_ingestion_widget.py",
    ]
    result = run(tmp_path, BODY, files)
    assert result.returncode == 0, result.stdout


@pytest.mark.parametrize(
    "path",
    [
        "kubernetes/applications/auth-service/deployment.yaml",
        "gitops/applications/auth-service.yaml",
        "docs/evidence/gate-ledger.md",
        "scripts/check-app-lane-paths.py",
        ".github/workflows/ci.yml",
        "AGENTS.md",
        "schemas/inventory.schema.json",
        "packages/outbox/outbox.go",
        "services/auth-service/Dockerfile",
        "apps/site/Dockerfile",
        "services/auth-service/go.mod",
        "services/auth-service/go.sum",
        "apps/site/package.json",
        "apps/site/package-lock.json",
        "services/auth-service/scripts/seed-admin.sh",
        "services/auth-service/cmd/hashpw/main.go",
        "services/nats-jetstream/cmd/generate-users/main.go",
        "services/nats-jetstream/declarations/users/deadletter-mover.json",
        "schemas/ingestion/auth-claims/v1/claims.schema.json",
        "tests/conftest.py",
        "tests/sub/conftest.py",
        "tests/__init__.py",
        "tests/fixtures/data.json",
        "tests/test_ingestion_classification_schemas.py",
        "tests/helpers.py",
        "pytest.ini",
        "services/auth-service/pyproject.toml",
    ],
)
def test_each_excluded_or_outside_path_fails_closed(tmp_path: Path, path: str) -> None:
    result = run(tmp_path, BODY, ["services/auth-service/internal/handler/users.go", path])
    assert result.returncode == 1 and path in result.stdout


def test_unmarked_pull_request_is_not_checked(tmp_path: Path) -> None:
    result = run(tmp_path, "## Outcome and scope\n\nTier A change.\n", ["kubernetes/x.yaml"])
    assert result.returncode == 0 and "not an app lane" in result.stdout


def test_marker_hidden_in_a_comment_does_not_count(tmp_path: Path) -> None:
    assert not lane.in_lane("<!-- App lane (operating guide 2B) -->")
    assert lane.in_lane(BODY)


def test_an_empty_change_list_fails_closed(tmp_path: Path) -> None:
    result = run(tmp_path, BODY, [])
    assert result.returncode == 1 and "no changed files" in result.stdout


def test_git_mode_reads_the_real_diff(tmp_path: Path) -> None:
    repo = tmp_path / "repo"
    repo.mkdir()
    git = ["git", "-C", str(repo), "-c", "user.name=t", "-c", "user.email=t@example.invalid"]
    subprocess.run(git + ["init", "-q"], check=True)
    (repo / "README").write_text("x", encoding="utf-8")
    subprocess.run(git + ["add", "-A"], check=True)
    subprocess.run(git + ["commit", "-qm", "base"], check=True)
    base = subprocess.run(git + ["rev-parse", "HEAD"], check=True, capture_output=True, text=True).stdout.strip()
    (repo / "kubernetes").mkdir()
    (repo / "kubernetes" / "deploy.yaml").write_text("x", encoding="utf-8")
    subprocess.run(git + ["add", "-A"], check=True)
    subprocess.run(git + ["commit", "-qm", "digest"], check=True)
    body_file = tmp_path / "body.md"
    body_file.write_text(BODY, encoding="utf-8")
    result = subprocess.run(
        [sys.executable, "-I", str(SCRIPT.resolve()), str(body_file), "--base", base],
        capture_output=True, text=True, cwd=repo,
    )
    assert result.returncode == 1 and "kubernetes/deploy.yaml" in result.stdout


def test_ci_runs_the_check_in_the_required_governance_job() -> None:
    workflow = Path(".github/workflows/pr-governance.yml").read_text(encoding="utf-8")
    assert "scripts/check-app-lane-paths.py" in workflow
    assert "fetch-depth: 0" in workflow
