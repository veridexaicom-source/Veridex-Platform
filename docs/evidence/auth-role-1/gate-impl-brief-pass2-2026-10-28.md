You act as the **gate-test implementer** (lean operating guide 2A.4, ledger row O141) for plan AUTH-ROLE-1 revision 3, pull request 764, pass 2 fixes. You are a fresh agent started by the builder session 44b92f67-8281-46d2-a29c-77e9a4bbb245 with this written brief. You write and change **test files only** (`*_test.go`). You never edit production code, except temporary mutation proofs that you restore exactly. You do not push, merge, comment on the PR, or start any other agent.

**Start commit:** 373f0f37f57062413d5a61194662ef5b6bb0f6ae (the builder's B2-R1 fix on top of the PR head 113cb534).

**Workspace:** create your own detached worktree:
`git -C C:/Users/Daniel/Documents/Veridex-Platform worktree add --detach C:/Users/Daniel/AppData/Local/Temp/claude/c--Users-Daniel-Documents-Veridex-Platform/44b92f67-8281-46d2-a29c-77e9a4bbb245/scratchpad/ar1gt2 373f0f37f57062413d5a61194662ef5b6bb0f6ae`
Commit your tests there (detached HEAD is fine). Leave the worktree in place at the end; the builder fast-forwards to your commits.

**Read:**
- AGENTS.md; docs/operating-guide.md Section 2A (steps 4 and 5).
- docs/evidence/auth-role-1/plan.md (R1 to R9, protected gates AR-G1 to AR-G3).
- docs/evidence/auth-role-1/gate-tests-2026-10-28.md and the "Pass 1 fixes" section of build-evidence-2026-10-26.md (mutations M1 to M11).
- The pass 2 review records, in C:/Users/Daniel/AppData/Local/Temp/claude/c--Users-Daniel-Documents-Veridex-Platform/b6362862-8c75-4d1a-8ccb-ca3e4b6bfa02/scratchpad/: build-review-reviewer-pass2-2026-10-28.md (B2-R1, B2-R2, B2-R3, mutations Y1 to Y4) and build-review-security-pass2-2026-10-28.md (B2-S1).
- The builder's fixes: `git show b7fd5805` (pass 1: `store.GrantsInTenant`, the 404 answers) and `git show 373f0f37` (pass 2: `PermissionStore.GetUserPermissions` keeps a role-derived permission only when the role is in the user's tenant or is a system-tenant `is_system` row, on the direct `user_roles` branch and the `group_roles` branch).
- The existing gate tests in services/auth-service/internal/service/auth_role1_*_integration_test.go and their helpers, especially `TestAuthRole1_ARG1_LegacyCrossTenantRowGrantsNothing`, `TestAuthRole1_ARG1_ForwardAuthXRolesParse` and `assign_role_unknown_user_404`.

**Add these gate cases** (in the existing AUTH-ROLE-1 gate files, following their style and helpers; seed legacy rows by raw SQL on the superuser connection, and run the checks as `auth_app` under FORCE RLS, as the other gates do):

1. **B2-R1, permissions from a legacy cross-tenant row.** A tenant-A user holds:
   - directly, by a raw-SQL `user_roles` row, a system-tenant role with `is_system = false` that carries a system-tenant permission (for example `zzsysdirect:read`);
   - through a tenant-A group (raw-SQL `group_roles` row; membership by the normal path or raw SQL), another system-tenant non-`is_system` role carrying a different system-tenant permission (for example `zzsysgroup:read`).
   Assert that neither permission appears in ForwardAuth's `X-Roles` and that `/v1/rbac/check` denies both, each on its own (direct and group).
   - **Positive controls,** on the same user in the same test: a tenant-A role with its own permission, held directly, and another held through the group, both appear in `X-Roles` and are allowed by `/v1/rbac/check`. A system-tenant `is_system` role that carries a permission, held directly, still grants it. Use an existing seeded one if there is one; if not, flag a raw-SQL system `is_system` fixture role clearly as a fixture and clean it up.
   - Beware the RBAC cache: make sure each assertion reads fresh state (the cache key includes `rbac_generation`, which writes to `user_roles`, `group_roles`, `group_members` and `role_permissions` bump).
   - **Mutations (name each in a comment and run it):** (a) drop the owner condition from the `user_roles` branch of `GetUserPermissions`: the direct case must fail and the group case must still pass. (b) Drop it from the `group_roles` branch: the group case must fail and the direct case must still pass. (c) Change `OR (r.tenant_id = $2 AND r.is_system)` to `OR r.tenant_id = $2`: both cases must fail.
2. **B2-R2, extend `LegacyCrossTenantRowGrantsNothing`.** Add a raw-SQL legacy `user_roles` row to a system-tenant `is_system = false` role. Assert that the login token, the impersonation token and the principal endpoint all omit its name, and `<name>:read`. **Mutations:** (Y1) `GrantsInTenant` admits any system-tenant row (drop `is_system`): the case must fail. (Y2) `GenerateTokenPair` back to `store.IssuableInToken(r)`: the login assertion must fail.
3. **B2-R3, the 404 answers.** Next to `assign_role_unknown_user_404`, add:
   - admin user `AssignRole` with a known user and an unknown role: 404, with `detail` "role not found";
   - admin group `AddRole` with an unknown group: 404, "group not found";
   - admin group `AddRole` with a known group and an unknown role: 404, "role not found".
   Assert that no body holds SQLSTATE or `pgx` text. **Mutations:** (Y3) group `AddRole` back to a 500 for not-found; (Y4) user `AssignRole` unknown role back to a 500. Each must fail its case.

Do not add anything else. Keep the run time small; the `internal/service` package already takes most of its 40-minute CI limit under `-race`. Report how many seconds your new cases add locally.

**Local test stack (yours only; do not touch any other container, including ar1pg, ar1redis, ar1mail and ar1fx*):** in WSL docker, with the CI image digests:
`wsl -e sh -c 'docker rm -f ar1gtpg ar1gtredis ar1gtmail >/dev/null 2>&1; docker run -d --name ar1gtpg -p 27432:5432 -e POSTGRES_PASSWORD=postgres -e POSTGRES_DB=authtest postgres@sha256:721873c34ceb9f8d8fc265984940dc982404c105f19ad51be9fdc5970a6080ea; docker run -d --name ar1gtredis -p 27379:6379 redis@sha256:858f009f9709ce576febc734aa78b8f6d624b82571f9ddb6bda4377c833b3499; docker run -d --name ar1gtmail -p 27025:1025 -p 27825:8025 axllent/mailpit@sha256:81370195cd4a0eab9604d17c2617a7525b0486f9365555253b6c5376c6350f1a'`
After pg_isready, create the roles exactly as .github/workflows/auth-service.yml does (`CREATE ROLE authuser LOGIN PASSWORD 'test' NOSUPERUSER NOBYPASSRLS; CREATE ROLE auth_app LOGIN PASSWORD 'test' NOSUPERUSER NOBYPASSRLS NOINHERIT NOCREATEDB NOCREATEROLE NOREPLICATION; ALTER DATABASE authtest OWNER TO authuser; ALTER SCHEMA public OWNER TO authuser;`) and migrate as authuser from services/auth-service: `DATABASE_URL="postgres://authuser:test@localhost:27432/authtest?sslmode=disable" go run ./cmd/migrate -up`.
Test env: TEST_DATABASE_URL=postgres://postgres:postgres@localhost:27432/authtest?sslmode=disable, TEST_APP_DATABASE_URL=postgres://auth_app:test@localhost:27432/authtest?sslmode=disable, TEST_OWNER_DATABASE_URL=postgres://authuser:test@localhost:27432/authtest?sslmode=disable, TEST_DATABASE_ADMIN_URL=postgres://postgres:postgres@localhost:27432/authtest?sslmode=disable, TEST_DATABASE_SCRATCH_BASE=postgres://postgres:postgres@localhost:27432/, TEST_REDIS_ADDR=localhost:27379, TEST_MAILPIT_SMTP_PORT=27025, TEST_MAILPIT_API=http://localhost:27825. Run integration tests with `-tags integration -count=1 -p 1`. In Git Bash, set MSYS_NO_PATHCONV=1 for wsl commands that take paths. Fail fast if a port is taken; do not reuse someone else's container. Remove your three containers at the end.

**Done means:**
- `go vet ./...` and `go vet -tags integration ./...` clean.
- Your new and changed cases pass at your commit, and the full `go test -tags integration -count=1 -p 1 ./...` passes.
- Every mutation above was applied, run, shown to fail the named case (and, where stated, to leave the other case passing), and restored. `git diff` on non-test files is empty afterwards.
- One or more commits that touch only `_test.go` files, message prefix `test(auth):`, ending with `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`.

**Limits:** no cluster access, no kubectl, no ssh, no secret reads, no pushes, no merges, no PR comments, no edits to non-test files (other than restored mutations), no other agents. Do not read tenant data.

**Final report to your caller:** your agent ID if you can see it, your model, the commit SHAs, the files and test names you added or changed, each mutation with its result, the local timing of the new cases, the full-suite result, and anything you left open.
