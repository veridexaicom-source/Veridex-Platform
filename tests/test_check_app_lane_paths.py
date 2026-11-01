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
GOOD = "services/auth-service/internal/handler/users.go"


def run(tmp_path: Path, body: str, files: list[str], *extra: str) -> subprocess.CompletedProcess:
    body_file = tmp_path / "body.md"
    body_file.write_text(body, encoding="utf-8")
    list_file = tmp_path / "files.txt"
    list_file.write_text("\n".join(files), encoding="utf-8")
    return subprocess.run(
        [sys.executable, "-I", str(SCRIPT), str(body_file), "--files", str(list_file), *extra],
        capture_output=True, text=True,
    )


def test_lane_paths_pass(tmp_path: Path) -> None:
    files = [
        GOOD,
        "services/auth-service/internal/handler/users_test.go",
        "services/auth-service/migrations/044_add_column.up.sql",
        "schemas/ingestion/classification/v1/x.schema.json",
        "apps/site/src/page.tsx",
    ]
    result = run(tmp_path, BODY, files, "--require-lane")
    assert result.returncode == 0 and "App lane path check passed: 5 file(s)." in result.stdout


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
        "tests/test_ingestion_widget.py",
        "tests/test_check_agent_contract.py",
        "services/auth-service/Dockerfile",
        "services/auth-service/dockerfile",
        "services/auth-service/Containerfile",
        "services/auth-service/.dockerignore",
        "services/auth-service/Makefile",
        "apps/site/Dockerfile",
        "apps/site/nginx.conf",
        "services/auth-service/go.mod",
        "services/auth-service/go.sum",
        "services/auth-service/go.work",
        "services/auth-service/go.work.sum",
        "services/auth-service/vendor/modules.txt",
        "apps/site/package.json",
        "apps/site/package-lock.json",
        "apps/site/.npmrc",
        "apps/site/.yarnrc.yml",
        "services/auth-service/AGENTS.md",
        "services/auth-service/CLAUDE.md",
        "services/auth-service/claude.local.md",
        "apps/site/GEMINI.md",
        "services/auth-service/.claude/settings.json",
        "services/auth-service/.codex/config.toml",
        "apps/site/.cursor/rules.md",
        "services/auth-service/.github/workflows/x.yml",
        "services/auth-service/scripts/seed-admin.sh",
        "services/auth-service/cmd/hashpw/main.go",
        "services/auth-service/cmd/migrate/main.go",
        "services/auth-service/cmd/auditworm/main.go",
        "services/nats-jetstream/cmd/generate-users/main.go",
        "services/nats-jetstream/declarations/users/deadletter-mover.json",
        "schemas/ingestion/auth-claims/v1/claims.schema.json",
        "services/auth-service/conftest.py",
        "services/auth-service/pyproject.toml",
        "services/auth-service/internal/wormjob/job.go",
        "services/nats-jetstream/internal/declarations/load.go",
        "apps/frontend/vite.config.ts",
        "apps/frontend/vitest.config.mts",
        "apps/frontend/playwright.config.ts",
        "apps/frontend/tsconfig.app.json",
        "services/auth-service/.golangci.yml",
        "apps/frontend/.env.production",
        "apps/frontend/bun.lockb",
        "services/ingestion/poetry.lock",
        "services/ingestion/requirements-dev.txt",
        "services/auth-service/internal/livecheck/webauthn_live_test.go",
        "services/auth-service/internal/testutil/softauth/softauth.go",
        "apps/site/eslint.config.js",
        "apps/site/postcss.config.cjs",
        "services/auth-service/.gitattributes",
        "services/auth-service/.gitmodules",
        "services/auth-service/internal/auth/zz_linux_amd64.syso",
        "services/auth-service/internal/auth/f_amd64.s",
        "services/auth-service/internal/auth/x.c",
        "services/ingestion/Pipfile",
        "services/ingestion/requirements.in",
        "apps/site/nginx.conf.template",
        "apps/site/default.conf",
        "apps/site/vitest.workspace.ts",
        "apps/site/tailwind.config.js",
        "apps/site/.prettierrc.js",
        "apps/site/.pnpmfile.cjs",
        "apps/site/.nvmrc",
        "services/auth-service/.go-version",
        "services/auth-service/internal/x/a.cxx",
        "services/auth-service/internal/x/a.hpp",
        "services/auth-service/internal/x/a.hh",
        "services/auth-service/internal/x/a.m",
        "services/auth-service/internal/x/a.sx",
        "services/auth-service/internal/x/wrap.swig",
        "services/auth-service/internal/x/wrap.swigcxx",
        "services/auth-service/internal/x/a.f",
        "apps/site/src/blob.wasm",
        "apps/site/src/addon.node",
        "services/auth-service/internal/x/a.hxx",
        "services/auth-service/internal/x/a.for",
        "services/auth-service/internal/x/a.f90",
    ],
)
def test_each_excluded_or_outside_path_fails_closed(tmp_path: Path, path: str) -> None:
    result = run(tmp_path, BODY, [GOOD, path])
    assert result.returncode == 1 and path in result.stdout


@pytest.mark.parametrize(
    "body",
    [
        "app lane (operating guide 2B)",
        "App lane (operating guide 2B.)",
        "App lane (guide 2B)",
        "App lane (operating guide **2B**)",
        "App&nbsp;lane (operating guide 2B)",
        "App\u200b lane (operating guide 2B)",
        "<!-- App lane (operating guide 2B) -->",
        "APP-LANE (Operating Guide 2b)",
        "<!--\nApp lane (operating guide 2B)\n",
        "> App lane (operating guide 2B)",
        "- App lane (operating guide 2B)",
        "```\nApp lane (operating guide 2B)\n```",
        "App lane [operating guide 2B]",
    ],
)
def test_a_marker_lookalike_fails_closed(tmp_path: Path, body: str) -> None:
    result = run(tmp_path, body, ["kubernetes/x.yaml"])
    assert result.returncode == 1 and "looks like an app lane marker" in result.stdout


@pytest.mark.parametrize(
    "body",
    [
        "## Outcome and scope\n\nAdds the app lane (lean operating guide 1.2, Section 2B).\n",
        "Follows the app lane (operating guide 2B.9) for the deploy note.\n",
        "App lane (operating guide 2B.9) covers the deploy note.\n",
    ],
)
def test_unmarked_pull_request_is_not_checked(tmp_path: Path, body: str) -> None:
    result = run(tmp_path, body, ["kubernetes/x.yaml"])
    assert result.returncode == 0 and "not an app lane" in result.stdout


@pytest.mark.parametrize(
    "body",
    [
        "Tier A change.\n",
        "This is App lane (operating guide 2B) work.\n",
        "<!--\nApp lane (operating guide 2B)",
        "Body\n\n    App lane (operating guide 2B)\n",
        "```\nApp lane (operating guide 2B)\n~~~\n",
        "Body\u2028App lane (operating guide 2B)\n",
        "```\n```x\nApp lane (operating guide 2B)\n```\n",
        "```\n        ```\nApp lane (operating guide 2B)\n```\n",
        "<style>\nApp lane (operating guide 2B)\n</style>\n",
        "<script>\nApp lane (operating guide 2B)\n</script>\n",
        "<textarea>\nApp lane (operating guide 2B)\n</textarea>\n",
        "<?x\nApp lane (operating guide 2B)\n?>\n",
        "<!X\nApp lane (operating guide 2B)\n>\n",
        "<![CDATA[\nApp lane (operating guide 2B)\n]]>\n",
    ],
)
def test_require_lane_fails_without_a_visible_marker_line(tmp_path: Path, body: str) -> None:
    result = run(tmp_path, body, [GOOD], "--require-lane")
    assert result.returncode == 1


@pytest.mark.parametrize(
    "body",
    [
        "x\rApp lane (operating guide 2B)",
        "x\r\nApp lane (operating guide 2B)\r\n",
        "```\ncode\n```\nApp lane (operating guide 2B)\n",
        "<style>a{}</style>\nApp lane (operating guide 2B)\n",
    ],
)
def test_a_visible_marker_line_counts(tmp_path: Path, body: str) -> None:
    result = run(tmp_path, body, [GOOD], "--require-lane")
    assert result.returncode == 0 and "passed: 1 file(s)" in result.stdout


def test_require_lane_fails_without_the_marker(tmp_path: Path) -> None:
    result = run(tmp_path, "## Outcome and scope\n\nTier A change.\n", [GOOD], "--require-lane")
    assert result.returncode == 1 and "does not carry the visible marker" in result.stdout


def test_an_empty_change_list_fails_closed(tmp_path: Path) -> None:
    result = run(tmp_path, BODY, [])
    assert result.returncode == 1 and "no changed files" in result.stdout


def git_repo(tmp_path: Path) -> tuple[Path, list[str], str]:
    repo = tmp_path / "repo"
    repo.mkdir()
    git = ["git", "-C", str(repo), "-c", "user.name=t", "-c", "user.email=t@example.invalid"]
    subprocess.run(git + ["init", "-q"], check=True)
    (repo / "README").write_text("x", encoding="utf-8")
    subprocess.run(git + ["add", "-A"], check=True)
    subprocess.run(git + ["commit", "-qm", "base"], check=True)
    base = subprocess.run(git + ["rev-parse", "HEAD"], check=True, capture_output=True, text=True).stdout.strip()
    return repo, git, base


def run_git_mode(tmp_path: Path, repo: Path, base: str) -> subprocess.CompletedProcess:
    body_file = tmp_path / "body.md"
    body_file.write_text(BODY, encoding="utf-8")
    return subprocess.run(
        [sys.executable, "-I", str(SCRIPT.resolve()), str(body_file), "--base", base],
        capture_output=True, text=True, cwd=repo,
    )


def test_git_mode_reads_the_real_diff(tmp_path: Path) -> None:
    repo, git, base = git_repo(tmp_path)
    (repo / "kubernetes").mkdir()
    (repo / "kubernetes" / "deploy.yaml").write_text("x", encoding="utf-8")
    subprocess.run(git + ["add", "-A"], check=True)
    subprocess.run(git + ["commit", "-qm", "digest"], check=True)
    result = run_git_mode(tmp_path, repo, base)
    assert result.returncode == 1 and "kubernetes/deploy.yaml" in result.stdout


@pytest.mark.parametrize(
    "line",
    [
        'os.Setenv("X", os.Getenv("GITHUB_ENV"))',
        "echo x >> $GITHUB_PATH",
        "//go:debug tlsrsakex=1",
        "//go:linkname fastrand runtime.fastrand",
    ],
)
def test_git_mode_fails_an_added_line_that_can_reach_ci_or_crypto(tmp_path: Path, line: str) -> None:
    repo, git, base = git_repo(tmp_path)
    target = repo / "services" / "svc"
    target.mkdir(parents=True)
    (target / "main.go").write_text(f"package main\n{line}\n", encoding="utf-8")
    subprocess.run(git + ["add", "-A"], check=True)
    subprocess.run(git + ["commit", "-qm", "ci"], check=True)
    result = run_git_mode(tmp_path, repo, base)
    assert result.returncode == 1 and "services/svc/main.go: adds a line naming" in result.stdout


def test_git_mode_checks_an_added_line_that_looks_like_a_file_header(tmp_path: Path) -> None:
    repo, git, base = git_repo(tmp_path)
    target = repo / "apps" / "web"
    target.mkdir(parents=True)
    (target / "a.test.ts").write_text("let i = 0;\n++ i; f(process.env.GITHUB_PATH);\n", encoding="utf-8")
    subprocess.run(git + ["add", "-A"], check=True)
    subprocess.run(git + ["commit", "-qm", "header"], check=True)
    result = run_git_mode(tmp_path, repo, base)
    assert result.returncode == 1 and "apps/web/a.test.ts: adds a line naming GITHUB_PATH" in result.stdout


def test_git_mode_reads_lines_that_gitattributes_marks_binary(tmp_path: Path) -> None:
    repo, git, base = git_repo(tmp_path)
    (repo / ".gitattributes").write_text("*.go -diff\n", encoding="utf-8")
    subprocess.run(git + ["add", "-A"], check=True)
    subprocess.run(git + ["commit", "-qm", "attributes"], check=True)
    base = subprocess.run(git + ["rev-parse", "HEAD"], check=True, capture_output=True, text=True).stdout.strip()
    target = repo / "services" / "svc"
    target.mkdir(parents=True)
    (target / "b.go").write_text("package main\n//go:linkname x y\n", encoding="utf-8")
    subprocess.run(git + ["add", "-A"], check=True)
    subprocess.run(git + ["commit", "-qm", "hidden"], check=True)
    result = run_git_mode(tmp_path, repo, base)
    assert result.returncode == 1 and "services/svc/b.go: adds a line naming //go:linkname" in result.stdout


def commit_bytes(repo: Path, git: list[str], rel: str, data: bytes) -> None:
    target = repo / rel
    target.parent.mkdir(parents=True, exist_ok=True)
    target.write_bytes(data)
    subprocess.run(git + ["add", "-A"], check=True)
    subprocess.run(git + ["commit", "-qm", rel], check=True)


def commit_mode(repo: Path, git: list[str], rel: str, mode: str, target: str) -> None:
    """Commits an index entry with a given mode, so the test needs no symlink support from the OS."""
    if mode == "160000":
        oid = target
    else:
        oid = subprocess.run(
            git + ["hash-object", "-w", "--stdin"], input=target, check=True, capture_output=True, text=True,
        ).stdout.strip()
    subprocess.run(git + ["update-index", "--add", "--cacheinfo", f"{mode},{oid},{rel}"], check=True)
    subprocess.run(git + ["commit", "-qm", rel], check=True)


@pytest.mark.parametrize(
    "data",
    [
        b"package main\n\r//go:debug tlsrsakex=1\n",
        b"package main\nx := 1\r//go:linkname foo bar\n",
        b"package main\nvar s = 1 \r os.Getenv(\"GITHUB_ENV\")\n",
    ],
)
def test_git_mode_reads_a_token_after_a_lone_cr(tmp_path: Path, data: bytes) -> None:
    repo, git, base = git_repo(tmp_path)
    commit_bytes(repo, git, "services/svc/debug.go", data)
    result = run_git_mode(tmp_path, repo, base)
    assert result.returncode == 1 and "services/svc/debug.go: adds a line naming" in result.stdout


@pytest.mark.parametrize(
    "line",
    [
        "GRANT SELECT ON widgets TO app_user;",
        "revoke all on widgets from public;",
        "ALTER ROLE app_user BYPASSRLS;",
        "CREATE FUNCTION f() RETURNS int LANGUAGE sql SECURITY  DEFINER AS 'select 1';",
        "ALTER TABLE widgets DISABLE ROW LEVEL SECURITY;",
        "ALTER TABLE widgets NO FORCE ROW LEVEL SECURITY;",
        "ALTER DEFAULT PRIVILEGES GRANT SELECT ON TABLES TO app_user;",
        "CREATE ROLE helper;",
        "SET ROLE postgres;",
        "ALTER TABLE widgets OWNER TO postgres;",
    ],
)
def test_git_mode_fails_an_added_sql_line_that_changes_access(tmp_path: Path, line: str) -> None:
    repo, git, base = git_repo(tmp_path)
    commit_bytes(repo, git, "services/svc/migrations/050_x.up.sql", f"{line}\n".encode())
    result = run_git_mode(tmp_path, repo, base)
    assert result.returncode == 1 and "services/svc/migrations/050_x.up.sql: adds SQL with" in result.stdout


@pytest.mark.parametrize(
    ("rel", "sql"),
    [
        ("services/svc/migrations/050_x.up.sql", "CREATE USER evil SUPERUSER;"),
        ("services/svc/migrations/050_x.up.sql", "ALTER USER auth_app WITH SUPERUSER;"),
        ("services/svc/migrations/050_x.up.sql", "SET LOCAL ROLE postgres;"),
        ("services/svc/migrations/050_x.up.sql", "SET SESSION AUTHORIZATION postgres;"),
        ("services/svc/migrations/050_x.up.sql", "REASSIGN OWNED BY auth_app TO evil;"),
        ("services/svc/migrations/050_x.up.sql", "DROP POLICY tenant_isolation ON users;"),
        ("services/svc/migrations/050_x.up.sql", "ALTER POLICY p ON users USING (tenant_id IS NOT NULL);"),
        ("services/svc/migrations/050_x.up.sql", "CREATE POLICY open ON users USING ( true );"),
        ("services/svc/migrations/050_x.up.sql", "CREATE POLICY w ON users FOR INSERT WITH CHECK (TRUE);"),
        ("services/svc/migrations/050_x.up.sql", "CREATE FUNCTION f() RETURNS int SECURITY\nDEFINER AS 'select 1';"),
        ("services/svc/migrations/050_x.up.sql", "ALTER TABLE users OWNER/**/TO evil;"),
        ("services/svc/migrations/050_x.up.sql", "ALTER TABLE users NO FORCE ROW LEVEL\n-- note\nSECURITY;"),
        ("services/svc/migrations/050_x.up.pgsql", "GRANT ALL ON users TO PUBLIC;"),
        ("services/svc/migrations/050_x.up.txt", "ALTER TABLE users NO FORCE ROW LEVEL SECURITY;"),
        ("services/svc/migrations/050_a b.up.sql", "GRANT ALL ON t TO x;"),
        ("services/svc/migrations/050_x.down.sql", "GRANT ALL ON users TO PUBLIC;"),
        ("services/svc/migrations/050_x.down.sql", "CREATE POLICY open ON users USING (true);"),
    ],
)
def test_git_mode_fails_added_sql_in_any_form_that_changes_access(tmp_path: Path, rel: str, sql: str) -> None:
    repo, git, base = git_repo(tmp_path)
    commit_bytes(repo, git, rel, f"{sql}\n".encode())
    result = run_git_mode(tmp_path, repo, base)
    assert result.returncode == 1 and f"{rel}: adds SQL with" in result.stdout


@pytest.mark.parametrize(
    "sql",
    [
        "-- Lets a tenant admin grant the viewer role.\nALTER TABLE users ADD COLUMN note text;\n",
        "/* Revoke is handled by the API. */\nALTER TABLE users ADD COLUMN revoked_at timestamptz;\n",
        "ALTER TABLE permissions ADD COLUMN granted boolean NOT NULL DEFAULT false;\n",
    ],
)
def test_git_mode_passes_sql_words_in_comments_and_identifiers(tmp_path: Path, sql: str) -> None:
    repo, git, base = git_repo(tmp_path)
    commit_bytes(repo, git, "services/svc/migrations/050_x.up.sql", sql.encode())
    result = run_git_mode(tmp_path, repo, base)
    assert result.returncode == 0 and "passed: 1 file(s)" in result.stdout


@pytest.mark.parametrize(
    ("rel", "sql"),
    [
        # Comment markers inside quotes are not comments (R2-1, S2-1).
        ("services/svc/migrations/050_x.up.sql", "SELECT '--'; GRANT ALL ON t TO x;"),
        ("services/svc/migrations/050_x.up.sql", "SELECT '/*';\nALTER TABLE t DISABLE ROW LEVEL SECURITY;\nSELECT '*/';"),
        ("services/svc/migrations/050_x.up.sql", 'CREATE TABLE "a--b"(id int); GRANT ALL ON t TO x;'),
        ("services/svc/migrations/050_x.up.sql", "DO $q$ SELECT '/*' $q$;\nGRANT ALL ON t TO x;\nDO $q$ SELECT '*/' $q$;"),
        ("services/svc/migrations/050_x.up.sql", "SELECT E'it\\'s --';\nGRANT ALL ON t TO x;"),
        # The last direction in the name wins, as in golang-migrate (R2-2, S2-2).
        ("services/svc/migrations/104_x.down.up.sql", "ALTER TABLE t DISABLE ROW LEVEL SECURITY;\nDROP POLICY p ON t;"),
        # Equivalent forms (R2-4).
        ("services/svc/migrations/050_x.up.sql", "SELECT set_config('role', 'postgres', false);"),
        ("services/svc/migrations/050_x.up.sql", "CREATE POLICY p ON t USING ((true));"),
        ("services/svc/migrations/050_x.up.sql", "CREATE POLICY p ON t USING (1 = 1);"),
        ("services/svc/migrations/050_x.up.sql", "CREATE POLICY p ON t TO PUBLIC USING (tenant_id IS NOT NULL);"),
        # SQL files outside a migrations folder (R2-6).
        ("services/svc/internal/db/a.pgsql", "GRANT ALL ON t TO x;"),
        ("services/svc/internal/db/query.sql.tmpl", "GRANT ALL ON t TO x;"),
    ],
)
def test_git_mode_fails_sql_that_hides_or_renames_an_access_change(tmp_path: Path, rel: str, sql: str) -> None:
    repo, git, base = git_repo(tmp_path)
    commit_bytes(repo, git, rel, f"{sql}\n".encode())
    result = run_git_mode(tmp_path, repo, base)
    assert result.returncode == 1 and f"{rel}: adds SQL with" in result.stdout


@pytest.mark.parametrize("sql", ["SELECT 'unterminated;\n", "/* never closed\nSELECT 1;\n", "DO $q$ SELECT 1;\n"])
def test_git_mode_fails_sql_with_an_unterminated_quote_or_comment(tmp_path: Path, sql: str) -> None:
    repo, git, base = git_repo(tmp_path)
    commit_bytes(repo, git, "services/svc/migrations/050_x.up.sql", sql.encode())
    result = run_git_mode(tmp_path, repo, base)
    assert result.returncode == 1 and "unterminated quote or comment" in result.stdout


def test_git_mode_reads_the_whole_file_so_an_unchanged_line_cannot_close_a_comment(tmp_path: Path) -> None:
    repo, git, base = git_repo(tmp_path)
    rel = "services/svc/internal/db/b.sql"
    commit_bytes(repo, git, rel, b"CREATE TABLE u(id int);\nSELECT 1; -- note */\n")
    base = subprocess.run(git + ["rev-parse", "HEAD"], check=True, capture_output=True, text=True).stdout.strip()
    commit_bytes(repo, git, rel, b"CREATE TABLE u(id int);\n/*\nSELECT 1; -- note */\nGRANT ALL ON u TO x;\n/* tail */\n")
    result = run_git_mode(tmp_path, repo, base)
    assert result.returncode == 1 and f"{rel}: adds SQL with GRANT" in result.stdout


def test_git_mode_counts_against_the_base_so_an_existing_grant_does_not_fail_an_edit(tmp_path: Path) -> None:
    repo, git, base = git_repo(tmp_path)
    rel = "services/svc/internal/db/schema.sql"
    commit_bytes(repo, git, rel, b"GRANT SELECT ON t TO app;\n")
    base = subprocess.run(git + ["rev-parse", "HEAD"], check=True, capture_output=True, text=True).stdout.strip()
    commit_bytes(repo, git, rel, b"GRANT SELECT ON t TO app;\nCREATE INDEX i ON t(id);\n")
    assert run_git_mode(tmp_path, repo, base).returncode == 0
    commit_bytes(repo, git, rel, b"GRANT SELECT ON t TO app;\nCREATE INDEX i ON t(id);\nGRANT INSERT ON t TO app;\n")
    result = run_git_mode(tmp_path, repo, base)
    assert result.returncode == 1 and f"{rel}: adds SQL with GRANT" in result.stdout


@pytest.mark.parametrize(
    "sql",
    [
        "UPDATE users SET \"role\" = 'admin' WHERE \"role\" IS NULL;\n",
        "SELECT '-- not a comment', $$ /* nor this */ $$;\n",
        "ALTER TABLE t ADD COLUMN note text DEFAULT E'line\\nbreak';\n",
        "SELECT $1::int;\n",
    ],
)
def test_git_mode_passes_ordinary_sql_with_quotes_and_a_role_column(tmp_path: Path, sql: str) -> None:
    repo, git, base = git_repo(tmp_path)
    commit_bytes(repo, git, "services/svc/migrations/050_x.up.sql", sql.encode())
    result = run_git_mode(tmp_path, repo, base)
    assert result.returncode == 0 and "passed: 1 file(s)" in result.stdout


def test_git_mode_fails_inline_cgo(tmp_path: Path) -> None:
    repo, git, base = git_repo(tmp_path)
    commit_bytes(repo, git, "services/svc/internal/x/c.go", b'package x\n\n// #cgo LDFLAGS: -lfoo\nimport "C"\n')
    result = run_git_mode(tmp_path, repo, base)
    assert result.returncode == 1 and "services/svc/internal/x/c.go: adds a line that imports cgo" in result.stdout


@pytest.mark.parametrize("source", [b'package x\n\nimport\t"C"\n', b'package x\n\nimport (\n\t// #include <stdio.h>\n\t"C"\n)\n'])
def test_git_mode_fails_other_cgo_import_forms(tmp_path: Path, source: bytes) -> None:
    repo, git, base = git_repo(tmp_path)
    commit_bytes(repo, git, "services/svc/internal/x/c.go", source)
    result = run_git_mode(tmp_path, repo, base)
    assert result.returncode == 1 and "adds a line that imports cgo" in result.stdout


@pytest.mark.parametrize(
    "sql",
    [
        # A lone CR ends a line comment in PostgreSQL (S3-1).
        "CREATE TABLE t(a int);\n-- note\rGRANT ALL ON t TO app;",
        # Non-ASCII dollar-quote tags and identifiers (R3-2, S3-2).
        "SELECT $\u00e9$ -- $\u00e9$; GRANT ALL ON t TO app;",
        "SELECT $\u00e9$ /* $\u00e9$; GRANT ALL ON t TO app; SELECT $\u00e9$ */ $\u00e9$;",
        "SELECT 1 \u20ac$$, ' $$ -- '; GRANT SELECT ON t TO app;",
        # The = forms of SET role and session_authorization (R3-1, S3-4).
        "SET role = app;",
        "SET LOCAL role = app;",
        "SET SESSION role = app;",
        "ALTER DATABASE d SET role = app;",
        "SET session_authorization = app;",
        "SELECT set_config('session_authorization', 'app', false);",
        # String parsing and schema ownership (S3-5, S3-7).
        "SET standard_conforming_strings = off;",
        "SET backslash_quote = on;",
        "CREATE SCHEMA s AUTHORIZATION app_rt;",
    ],
)
def test_git_mode_fails_pass_3_sql_bypasses(tmp_path: Path, sql: str) -> None:
    repo, git, base = git_repo(tmp_path)
    rel = "services/svc/migrations/104_a.up.sql"
    commit_bytes(repo, git, rel, f"{sql}\n".encode())
    result = run_git_mode(tmp_path, repo, base)
    assert result.returncode == 1 and f"{rel}: adds SQL with" in result.stdout


@pytest.mark.parametrize(
    ("old", "new"),
    [
        (b"GRANT SELECT ON public_info TO app_ro;\n", b"GRANT ALL ON users TO app_ro;\n"),
        (b"COMMENT ON TABLE t IS 'we revoke later';\n", b"COMMENT ON TABLE t IS 'later'; REVOKE ALL ON audit FROM auditor;\n"),
    ],
)
def test_git_mode_fails_a_rewritten_or_swapped_statement(tmp_path: Path, old: bytes, new: bytes) -> None:
    repo, git, base = git_repo(tmp_path)
    rel = "services/svc/internal/db/schema.sql"
    commit_bytes(repo, git, rel, old)
    base = subprocess.run(git + ["rev-parse", "HEAD"], check=True, capture_output=True, text=True).stdout.strip()
    commit_bytes(repo, git, rel, new)
    result = run_git_mode(tmp_path, repo, base)
    assert result.returncode == 1 and f"{rel}: adds SQL with" in result.stdout


@pytest.mark.parametrize("delete", [False, True])
def test_git_mode_fails_a_change_to_an_existing_migration(tmp_path: Path, delete: bool) -> None:
    repo, git, base = git_repo(tmp_path)
    rel = "services/svc/migrations/050_a.up.sql"
    commit_bytes(repo, git, rel, b"CREATE TABLE t(a int);\n")
    base = subprocess.run(git + ["rev-parse", "HEAD"], check=True, capture_output=True, text=True).stdout.strip()
    if delete:
        (repo / rel).unlink()
        subprocess.run(git + ["add", "-A"], check=True)
        subprocess.run(git + ["commit", "-qm", "delete"], check=True)
    else:
        commit_bytes(repo, git, rel, b"CREATE TABLE t(a int, b int);\n")
    result = run_git_mode(tmp_path, repo, base)
    assert result.returncode == 1 and f"{rel}: changes or deletes an existing migration" in result.stdout


def test_git_mode_lets_a_down_migration_undo_its_own_rls(tmp_path: Path) -> None:
    sql = (
        "DROP POLICY IF EXISTS tenant_isolation ON widgets;\n"
        "ALTER TABLE widgets NO FORCE ROW LEVEL SECURITY;\n"
        "ALTER TABLE widgets DISABLE ROW LEVEL SECURITY;\n"
        "DROP TABLE widgets;\n"
    )
    repo, git, base = git_repo(tmp_path)
    commit_bytes(repo, git, "services/svc/migrations/050_widgets.down.sql", sql.encode())
    result = run_git_mode(tmp_path, repo, base)
    assert result.returncode == 0 and "passed: 1 file(s)" in result.stdout


def test_git_mode_passes_an_ordinary_migration_with_a_policy(tmp_path: Path) -> None:
    sql = (
        "CREATE TABLE widgets (id uuid PRIMARY KEY, tenant_id uuid NOT NULL);\n"
        "ALTER TABLE widgets ENABLE ROW LEVEL SECURITY;\n"
        "ALTER TABLE widgets FORCE ROW LEVEL SECURITY;\n"
        "CREATE POLICY tenant_isolation ON widgets USING (tenant_id = current_setting('app.tenant_id')::uuid);\n"
    )
    repo, git, base = git_repo(tmp_path)
    commit_bytes(repo, git, "services/svc/migrations/050_widgets.up.sql", sql.encode())
    result = run_git_mode(tmp_path, repo, base)
    assert result.returncode == 0 and "passed: 1 file(s)" in result.stdout


def test_sql_tokens_outside_sql_files_are_left_to_review(tmp_path: Path) -> None:
    repo, git, base = git_repo(tmp_path)
    commit_bytes(repo, git, "apps/site/src/copy.ts", b'export const help = "Grant access from the admin page";\n')
    result = run_git_mode(tmp_path, repo, base)
    assert result.returncode == 0


@pytest.mark.parametrize(
    ("rel", "mode", "target", "message"),
    [
        ("services/svc/internal/link.go", "120000", "../../../.github/workflows/ci.yml", "adds or changes a symlink"),
        ("services/svc/internal/sub", "160000", "1" * 40, "adds or changes a submodule (gitlink)"),
    ],
)
def test_git_mode_fails_symlinks_and_submodules(tmp_path: Path, rel: str, mode: str, target: str, message: str) -> None:
    repo, git, base = git_repo(tmp_path)
    commit_mode(repo, git, rel, mode, target)
    result = run_git_mode(tmp_path, repo, base)
    assert result.returncode == 1 and f"{rel}: {message}" in result.stdout


def test_git_mode_fails_a_binary_that_is_not_an_image_or_font(tmp_path: Path) -> None:
    repo, git, base = git_repo(tmp_path)
    commit_bytes(repo, git, "services/svc/internal/blob.bin", b"\x00\x01\x02GITHUB\x00")
    result = run_git_mode(tmp_path, repo, base)
    assert result.returncode == 1 and "services/svc/internal/blob.bin: adds or changes a binary file" in result.stdout


def test_git_mode_passes_an_image(tmp_path: Path) -> None:
    repo, git, base = git_repo(tmp_path)
    commit_bytes(repo, git, "apps/site/public/logo.png", b"\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR\x00")
    result = run_git_mode(tmp_path, repo, base)
    assert result.returncode == 0 and "passed: 1 file(s)" in result.stdout


def test_git_mode_passes_clean_lane_code(tmp_path: Path) -> None:
    repo, git, base = git_repo(tmp_path)
    target = repo / "services" / "svc"
    target.mkdir(parents=True)
    (target / "main.go").write_text("package main\n", encoding="utf-8")
    subprocess.run(git + ["add", "-A"], check=True)
    subprocess.run(git + ["commit", "-qm", "clean"], check=True)
    result = run_git_mode(tmp_path, repo, base)
    assert result.returncode == 0 and "passed: 1 file(s)" in result.stdout


def test_git_mode_quotes_non_ascii_paths_and_fails_closed(tmp_path: Path) -> None:
    repo, git, base = git_repo(tmp_path)
    target = repo / "services" / "svc"
    target.mkdir(parents=True)
    (target / "na\u00efve.go").write_text("x", encoding="utf-8")
    subprocess.run(git + ["add", "-A"], check=True)
    subprocess.run(git + ["commit", "-qm", "unicode"], check=True)
    result = run_git_mode(tmp_path, repo, base)
    assert result.returncode == 1 and "git quotes this path" in result.stdout


def test_ci_runs_the_base_copy_of_the_check_in_the_governance_job() -> None:
    workflow = Path(".github/workflows/pr-governance.yml").read_text(encoding="utf-8")
    assert "fetch-depth: 0" in workflow
    assert 'git show "$BASE_SHA:scripts/check-app-lane-paths.py"' in workflow
    assert '--base "$(git rev-parse HEAD^1)"' in workflow


def test_the_marker_line_is_pinned_to_the_retired_guide_wording() -> None:
    # Finding F-01 of the AOG-1 adoption source table: the marker still names the lean guide's "2B" although
    # guide Section 9 replaced it. Renaming it also needs the PR bodies, the template and the governance job to
    # change, so a rename must be a visible change to this test (guide 9.6 requires "the exact marker line").
    assert lane.MARKER == "App lane (operating guide 2B)"
    assert BODY.splitlines()[-1] == lane.MARKER


def test_the_command_shape_of_guide_9_12_1_passes_on_a_temporary_git_repository(tmp_path: Path) -> None:
    # Guide 9.12.1: python -I <main copy> <body file> --base $(git merge-base origin/main HEAD) --require-lane,
    # and the merge body quotes the line "App lane path check passed: N file(s)".
    repo, git, base = git_repo(tmp_path)
    (repo / "services" / "auth-service" / "internal").mkdir(parents=True)
    (repo / "services" / "auth-service" / "internal" / "users.go").write_text("package internal\n", encoding="utf-8")
    (repo / "services" / "auth-service" / "internal" / "users_test.go").write_text("package internal\n", encoding="utf-8")
    subprocess.run(git + ["add", "-A"], check=True)
    subprocess.run(git + ["commit", "-qm", "lane change"], check=True)
    main_copy = tmp_path / "main-copy-of-check-app-lane-paths.py"
    main_copy.write_bytes(SCRIPT.read_bytes())
    body_file = tmp_path / "body.md"
    body_file.write_text(BODY, encoding="utf-8")
    result = subprocess.run(
        [sys.executable, "-I", str(main_copy), str(body_file), "--base", base, "--require-lane"],
        capture_output=True, text=True, cwd=repo,
    )
    assert result.returncode == 0, result.stdout + result.stderr
    assert result.stdout.splitlines()[-1] == "App lane path check passed: 2 file(s)."


def test_the_command_shape_of_guide_9_12_1_refuses_a_body_without_the_marker(tmp_path: Path) -> None:
    repo, git, base = git_repo(tmp_path)
    (repo / "services").mkdir()
    (repo / "services" / "x.go").write_text("package x\n", encoding="utf-8")
    subprocess.run(git + ["add", "-A"], check=True)
    subprocess.run(git + ["commit", "-qm", "lane change"], check=True)
    body_file = tmp_path / "body.md"
    body_file.write_text("## Outcome and scope\n\nNo marker here.\n", encoding="utf-8")
    result = subprocess.run(
        [sys.executable, "-I", str(SCRIPT.resolve()), str(body_file), "--base", base, "--require-lane"],
        capture_output=True, text=True, cwd=repo,
    )
    assert result.returncode == 1 and "does not carry the visible marker" in result.stdout
