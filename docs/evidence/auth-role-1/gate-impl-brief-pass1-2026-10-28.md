You act as the **gate-test implementer** (lean operating guide 2A.4, ledger row O141) for plan AUTH-ROLE-1 revision 3, pull request 764. You are a fresh agent started by the builder session 44b92f67-8281-46d2-a29c-77e9a4bbb245 with this written brief. You write and change **test files only** (`*_test.go`). You never edit production code, except temporary mutation proofs that you restore exactly. You do not push, merge, or start any other agent.

**Start commit:** b7fd58059210af06181dc2846eb6db89c39d2950 (the builder's pass-1 fix on top of the PR head d36b9f3c).

**Workspace:** create your own detached worktree:
`git -C C:/Users/Daniel/Documents/Veridex-Platform worktree add --detach C:/Users/Daniel/AppData/Local/Temp/claude/c--Users-Daniel-Documents-Veridex-Platform/44b92f67-8281-46d2-a29c-77e9a4bbb245/scratchpad/ar1gt b7fd58059210af06181dc2846eb6db89c39d2950`
Commit your tests there (detached HEAD is fine). Leave the worktree in place at the end; the builder fast-forwards to your commits.

**Read:**
- AGENTS.md; docs/operating-guide.md Section 2A (steps 4 and 5).
- docs/evidence/auth-role-1/plan.md (R1 to R9, protected gates AR-G1 to AR-G3).
- docs/evidence/auth-role-1/gate-tests-2026-10-28.md (existing gates and mutation proofs M1 to M6).
- docs/evidence/auth-role-1/build-review-reviewer-pass1-2026-10-28.md (B1-R2, B1-R3, mutations X3 and X4) and build-review-security-pass1-2026-10-28.md (B1-S2).
- The builder's fix: `git show b7fd5805`. It adds `store.GrantsInTenant(role, userTenant)` and uses it in both mint loops (`GenerateTokenPair`, `GenerateImpersonationTokenPair` in internal/service/token_service.go) and in `GetUserPrincipal` (internal/handler/internal_service.go). It also makes admin group AddRole and admin user AssignRole answer 404 for an unknown group or role.
- The existing gate tests in services/auth-service/internal/service/auth_role1_*_integration_test.go, and their helpers in auth_role1_env_integration_test.go.

**Add these gate cases** (in the existing AUTH-ROLE-1 gate files, following their style and helpers):

1. **B1-S2, legacy cross-tenant row.** Seed by raw SQL (superuser connection, as the existing tests seed legacy rows) a tenant-A user who holds, through `user_roles`, tenant B's non-system role (for example `foreign-editor`). Assert, running as `auth_app` under FORCE RLS as the other gates do:
   - the impersonation token (`GenerateImpersonationTokenPair`, or the HTTP impersonation path if the existing helpers drive that) has no `foreign-editor` in `roles` and no `foreign-editor:read` in `scopes`;
   - the principal endpoint (`GetUserPrincipal`, `/internal/...` route as the existing `PrincipalFiltersByRow` test calls it) does not list `foreign-editor`;
   - the login token also lacks it (it already does, through RLS; keep it as a regression check).
   - **Positive control:** the same user's own tenant-A plain role still appears in `roles` and as `<name>:read` on both mint paths and on the principal endpoint, and a system-tenant `is_system` role (for example the system `user` role, or `tenant-admin` where the existing tests already assign it) still appears.
   - **Mutation (name it in a comment and run it):** replace `store.GrantsInTenant(r, target.TenantID)` with `store.IssuableInToken(r)` in `GenerateImpersonationTokenPair`; the case must fail. Separately, do the same in `GetUserPrincipal`; the case must fail.
2. **B1-R2, forced deadlock for the two untested R8 paths.** Add a `forced_victim` case (as AR-G3 `SuspensionDeadlock` has for `TransitionAtomic` and `TenantStore.Update`) for `TenantStore.SoftDelete` and for `TenantStateStore.Insert`: Postgres must pick the suspension or soft delete as the deadlock victim at least once, and the operation must still succeed through the retry. **Mutation:** remove the retry from each path (call the body once, as the reviewer's X3 did); its case must fail. Keep the run count per pair small: the `internal/service` package already takes about 28 of its 40 minutes on CI under `-race`. Report how many seconds your new cases add locally.
3. **B1-R3, pin the D2 mapping.** In AR-G2 `names_refused`, a refusal on the admin create path that is not 422 must fail the test (today it only logs). Check the other paths in the same loop and make a non-422 refusal fail there too, unless the plan gives that path a different status; say which you changed. **Mutation:** make `AdminRoleHandler.Create` answer 500 for `ErrInvalidRoleName` again (the reviewer's X4); the test must fail.

Optional, only if small: none. Do not add anything else.

**Local test stack (yours only; do not touch any other container, including ar1pg, ar1redis, ar1mail and ar1fx*):** in WSL docker, with the CI image digests:
`wsl -e sh -c 'docker rm -f ar1gtpg ar1gtredis ar1gtmail >/dev/null 2>&1; docker run -d --name ar1gtpg -p 27432:5432 -e POSTGRES_PASSWORD=postgres -e POSTGRES_DB=authtest postgres@sha256:721873c34ceb9f8d8fc265984940dc982404c105f19ad51be9fdc5970a6080ea; docker run -d --name ar1gtredis -p 27379:6379 redis@sha256:858f009f9709ce576febc734aa78b8f6d624b82571f9ddb6bda4377c833b3499; docker run -d --name ar1gtmail -p 27025:1025 -p 27825:8025 axllent/mailpit@sha256:81370195cd4a0eab9604d17c2617a7525b0486f9365555253b6c5376c6350f1a'`
After pg_isready, create the roles exactly as .github/workflows/auth-service.yml does (`CREATE ROLE authuser LOGIN PASSWORD 'test' NOSUPERUSER NOBYPASSRLS; CREATE ROLE auth_app LOGIN PASSWORD 'test' NOSUPERUSER NOBYPASSRLS NOINHERIT NOCREATEDB NOCREATEROLE NOREPLICATION; ALTER DATABASE authtest OWNER TO authuser; ALTER SCHEMA public OWNER TO authuser;`) and migrate as authuser from services/auth-service: `DATABASE_URL="postgres://authuser:test@localhost:27432/authtest?sslmode=disable" go run ./cmd/migrate -up`.
Test env: TEST_DATABASE_URL=postgres://postgres:postgres@localhost:27432/authtest?sslmode=disable, TEST_APP_DATABASE_URL=postgres://auth_app:test@localhost:27432/authtest?sslmode=disable, TEST_OWNER_DATABASE_URL=postgres://authuser:test@localhost:27432/authtest?sslmode=disable, TEST_DATABASE_ADMIN_URL=postgres://postgres:postgres@localhost:27432/authtest?sslmode=disable, TEST_DATABASE_SCRATCH_BASE=postgres://postgres:postgres@localhost:27432/, TEST_REDIS_ADDR=localhost:27379, TEST_MAILPIT_SMTP_PORT=27025, TEST_MAILPIT_API=http://localhost:27825. Run integration tests with `-tags integration -count=1 -p 1`. In Git Bash, set MSYS_NO_PATHCONV=1 for wsl commands that take paths. Fail fast if a port is taken; do not reuse someone else's container. Remove your three containers at the end.

**Done means:**
- `go vet ./...` and `go vet -tags integration ./...` clean.
- Your new and changed cases pass at your commit, and the full `go test -tags integration -count=1 -p 1 ./...` passes.
- Every mutation above was applied, run, shown to fail the named case, and restored; `git diff` on non-test files is empty afterwards.
- One or more commits that touch only `_test.go` files, message prefix `test(auth):`, ending with `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`.

**Limits:** no cluster access, no kubectl, no ssh, no secret reads, no pushes, no merges, no PR comments, no edits to non-test files (other than restored mutations), no other agents. Do not read tenant data.

**Final report to your caller:** your agent ID if you can see it, your model, the commit SHAs, the files and test names you added or changed, each mutation with its result, the local timing of the new cases, the full-suite result, and anything you left open.
