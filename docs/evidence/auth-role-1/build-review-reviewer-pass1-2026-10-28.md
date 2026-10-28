## AUTH-ROLE-1 build review, Reviewer, first full-context pass

| Field | Value |
| --- | --- |
| Role | Reviewer (lean operating guide 2A.5, first full-context pass) |
| Session | subagent of session b6362862-8c75-4d1a-8ccb-ca3e4b6bfa02 (agent ID not exposed to this agent) |
| Model | Claude Opus 5.5 (`claude-opus-5-5`) |
| Tier | A |
| Security-relevant | yes |
| Head SHA reviewed | `d3e557643afe5cec54f4bc0b7546aa10b72ede3e` (PR head was still this SHA at start) |
| Verdict | **CHANGES REQUIRED**: one material finding (B1-R1, about independence), which only the owner can close. I found no material defect in the code, the migration or the gate tests |

### Summary

- The build meets R1 to R9 and the carried items as the plan states them, and adds nothing beyond them. The D1 and D2 fixes are correct. These checks are VERIFIED by reading the code and running the tests.
- Full local run at `d3e55764`: `go vet` passed with both tag sets. `go test -tags integration -count=1 -p 1 ./...` gave EXIT=0. It ran on Postgres 16, Redis 7 and Mailpit at the CI digests, with `auth_app` NOSUPERUSER NOBYPASSRLS NOINHERIT and migrations applied as `authuser`.
- `retryOnDeadlock`: inside a caller's transaction (`txKey`) it runs once. Outside one it runs up to 3 times, and only on 40P01. Every error path wraps with `%w`, so `errors.As` sees the deadlock. Each attempt's deferred Rollback runs before the next attempt starts. `TransitionAtomic` repeats the advisory lock, the latest-state read and `decide`, and `next` builds a new transition on each attempt.
- EnsureState resets `changed` on every `decide` (AR-C5); mutation X5 confirms this.
- Migration 044: the four re-created 042 functions are 042's text with only `search_path` changed. The tenants trigger matches R7. 043 is untouched. The down migration restores 042's text exactly. Every function is plain `CREATE OR REPLACE` with an unchanged signature, so the old image keeps working with 044.
- Rollback and deploy order: the plan's rollback still holds (revert the image, never run `migrate -down`). Nothing in the code makes the joint AUTH-D98 + AUTH-ROLE-1 deploy (042, 043 and 044 together) unsafe. The S1 count (OD-2) is still owed. During a rolling update, old pods keep the prefix guard until they are replaced; this is the same window as a rollback.
- CI at `d3e55764` (run 40650406224): `internal/service` took 1703.7 s (28.4 min) against `-timeout 40m`, and the job took 32m45s against `timeout-minutes: 45`. That is about 30% headroom. Not material today; see B1-R5.

### Findings

| ID | Severity | Summary | Failure scenario | Fix asked | Status |
| --- | --- | --- | --- | --- | --- |
| B1-R1 | medium (material) | Independence under 2A.4, 2A.5 and row O141 is not shown as written. Session `b6362862` acted as the gate-test implementer: it finished and committed `9cb52c68`, and it authored the change to the protected test in `921ae619`. The same session started the builder fix subagent `a1427ad9` and wrote its brief (`d969770b`). It then started this Reviewer pass as its own subagent and wrote the brief that states the finding history. 2A.4 says the implementer takes neither Reviewer role. O141 accepts only a builder-spawned implementer, under conditions, and requires the Reviewer and Security Reviewer to be "other fresh sessions". No row covers an implementer-spawned builder, or Reviewer and Security Reviewer passes spawned by the implementer. The gate-test record also says this session "never acted as builder", yet it directed the D1 and D2 builder fix | Reproducible from `docs/evidence/auth-role-1/gate-tests-2026-10-28.md` and this comment's own provenance. The same session specified a production fix, changed the protected test that judges it, and launched the review of both. That is the collapse of roles 2A.4 forbids, whatever the code quality | Owner decision. Either (a) the owner starts the Reviewer and Security Reviewer build-review sessions directly, not from session `b6362862`, or (b) the owner accepts this arrangement in a ledger row that names the implementer-spawned builder fix and the implementer-spawned review passes | Open (owner) |
| B1-R2 | low | No gate test covers R8 for `TenantStore.SoftDelete` or `TenantStateStore.Insert`. AR-G3 drives only `TransitionAtomic` and `TenantStore.Update` | Mutation X3 removes the retry from both paths. AR-G3, AD-G4 and every tenant test still pass. The code is correct by inspection | Implementer: add a `forced_victim` case for SoftDelete and for Insert | Open |
| B1-R3 | low | The D2 fix (admin create answers 422 for `ErrInvalidRoleName`) is not pinned. `names_refused` only logs a refusal that is not 422 | Mutation X4 restores the 500 answer with the internal error text; every test passes | Implementer: make a non-422 refusal on the admin path an error | Open |
| B1-R4 | info | R7's lock order is pinned only by the body text. The behavioural `suspension_deadlock` test passes with 042's unlocked body, because R8's retry masks the deadlock | Mutation X6. The text check (`migration_044_function_bodies`) does catch it | None needed. Optionally, assert that the suspension makes no 40P01 attempt in the clearance_set pairs | Noted |
| B1-R5 | low | The CI-time claim in the gate-test evidence ("about 23 of its 25 minutes") is out of date | Actual figures: 28.4 min against a 40-min package limit, and a 32m45s job against a 45-min job limit. About 30% headroom, so the next growth of a similar size leaves little room | Correct the evidence line. Before more gate suites land, plan to split or shard `internal/service` | Open |
| B1-R6 | info | The new fail-closed `SELECT 1 / ...` in `Get-VxSuperadminCreateSql` adds a `1` row to the psql output that `New-AuthSuperadmin.ps1` parses | VERIFIED by simulation: parsing still passes (3 fields), but the printed user is "1", a newline, then the uuid. Cosmetic only | Optional: run the check in a `DO` block that raises, so it returns no row | Noted |
| B1-R7 | info | `seed-admin.sh` has no `BEGIN`/`COMMIT` | When the final check fails, the script fails as R4 requires, but the user upsert from earlier in the script stays committed | Optional: wrap the script in one transaction | Noted |
| B1-R8 | info | Some problem titles are inexact. Tenant `UpdateRole` maps `ErrSystemRole` and `ErrInvalidRoleName` to `reserved-role-name`. `GroupStore.AddRole` answers 500 for an unknown group or role. The tenant and admin create paths title reserved names differently | Status codes are correct (422) apart from the unknown group or role | Optional | Noted |
| B1-R9 | info | The AR-Q10 contract (a backend splits an `X-Roles` element at the first `:`) and the AR-Q16 assumption appear only in the plan and in test comments, not in `docs/architecture/forwardauth-binding.md`, which backends read | None in this repository | Add one line to the ForwardAuth binding doc | Noted |
| B1-R10 | info | `checkNewRoleName` writes ZWNJ and ZWJ as invisible rune literals | Verified by byte dump that they are U+200C and U+200D, so the code is correct. Hard to review | Use the escaped forms `‌` and `‍` | Noted |
| B1-R11 | low, UNCONFIRMED | "Took the first agent's files unchanged" cannot be checked. The implementer's output sat uncommitted in the builder's worktree with no recorded hash | Not reproducible. No sign of builder edits was found | Future O141 builds: commit or hash the implementer's output at hand-off. Owner: Daniel (repository owner). Expiry: before the merge of PR 764 | Open (UNCONFIRMED) |

D1 and D2 from the gate tests: both fixed and VERIFIED. `RoleStore.Create` refuses reserved names in every tenant (the AR-G2 admin path and `TestRoleStore_Create_RefusesReservedNamesInSystemTenant` pass), and admin create answers 422 (`invalid-role-name`). The D2 mapping has no test pinning it (B1-R3).

### Mutations and checks tried

Each production mutation was applied in a detached worktree and restored with `git checkout`, with `git diff` empty after each one. The database mutation was restored by re-applying 044's function, and the `pg_get_functiondef` md5 matched before and after.

| # | Mutation | Tests run | Result |
| --- | --- | --- | --- |
| X1 | `ValidPermissionFields` without its `!IsPlatformScopeName(resourceType)` check | ARG1 ForwardAuthXRolesParse, ARG2 NamesRefused, store unit test | Killed: `admin:read`, `service:documents` and `processing-authorization:halt` appear in X-Roles; 6 permissions created; unit test fails |
| X2 | `IsPlatformScopeName` without the `:` rule | ARG1 AdminNamedTenantRoleNotPlatformAdmin, PrincipalFiltersByRow | Killed: `admin:x:read` and `admin:*:read` minted (16 accepted); principal reports `admin:*`, `admin:x`, `service:x` |
| X3 | No retry in `TenantStore.SoftDelete` and `TenantStateStore.Insert` | All `TestAuthRole1_*`, AD-G4, every `Tenant*` test in service, store and handler | Survived (B1-R2) |
| X4 | Admin create stops mapping `ErrInvalidRoleName` to 422 (D2 restored) | ARG2 NamesRefused, reserved-name and admin-role tests | Survived: the 500 `create-failed` answers were only logged (B1-R3) |
| X5 | `changed = false` removed from EnsureState's `decide` | ARG3 EnsureStateChangedAfterRetry | Killed: 5 of 5 runs report `changed=true` |
| X6 | Live `auth_tenants_epoch_trigger` set back to 042's body (DB mutation) | ARG3 Migration044FunctionBodies, SuspensionDeadlock | Body test killed it; SuspensionDeadlock passed (B1-R4) |

Other checks:
- Read every function 042 and 043 own against 044's up and down files.
- Confirmed that FORCE RLS on `users` gives `auth_app` no separate UPDATE policy that could hide rows from `FOR KEY SHARE`.
- Confirmed that `GetByUser` reads direct rows only, so `admin:*` comes only from a direct system `superadmin` row.
- Confirmed that `TenantAdminGuard` and `rbac.go` use the filtered `roles` claim.
- Found no other mint path or `admin:` prefix check in `internal/` or `cmd/`.
- Checked every caller of the changed store functions (`user_service`, `tenant_service`, `clearance.go`). The full suite passed.

### Left open

- B1-R1 (owner).
- B1-R2, B1-R3 and B1-R5 (implementer, and the evidence owner).
- The S1 count (OD-2).
- AR-Q16 and the hitl name rules: ASSUMED, outside this repository.
- I ran the suite without `-race` locally. CI ran it with `-race` and passed.
- I did not review the security-reviewer scope (adversarial bypass); that is a separate pass.

<details><summary>Brief for this pass (verbatim)</summary>

You act in the role of **Reviewer** for the Tier A build review (lean operating guide 2A.5), first full-context pass, of plan AUTH-ROLE-1 revision 3 in pull request 764. You are a fresh session: you took no earlier pass on this change and authored none of the plan, implementation, tests or fixes. You review only; you do not change code, tests or plans, and you do not merge.

**Head commit (frozen for this pass):** d3e557643afe5cec54f4bc0b7546aa10b72ede3e (branch feat/auth-role-1). If the PR head has moved when you start, review this SHA anyway and say so.

**Workspace:** create your own detached worktree:
`git -C C:/Users/Daniel/Documents/Veridex-Platform fetch origin && git -C C:/Users/Daniel/Documents/Veridex-Platform worktree add --detach C:/Users/Daniel/AppData/Local/Temp/claude/c--Users-Daniel-Documents-Veridex-Platform/b6362862-8c75-4d1a-8ccb-ca3e4b6bfa02/scratchpad/ar1rev d3e557643afe5cec54f4bc0b7546aa10b72ede3e`
Remove it at the end (`git worktree remove --force`).

**Read (the packet):**
- AGENTS.md; docs/operating-guide.md Section 2A (steps 4 to 8).
- The frozen plan: docs/evidence/auth-role-1/plan.md (revision 3, approved at 943fb9c529b475912864c2cceb781aea9a07c180, PR 763): R1 to R9, abuse cases, Section 12 view, rollback, protected gates AR-G1 to AR-G3.
- Plan review records in docs/evidence/auth-role-1/ (plan-review-*.md), especially "Carried to the build" in plan-review-rev3-confirm-2026-10-26.md.
- Evidence: docs/evidence/auth-role-1/build-evidence-2026-10-26.md and gate-tests-2026-10-28.md.
- The diff: `git diff $(git merge-base origin/main d3e55764)..d3e55764` (services/auth-service, scripts/VeridexAuthOps.psm1, migration 044, docs).
- The protected tests: services/auth-service/internal/service/auth_role1_*_integration_test.go, internal/middleware/auth_role1_guards_test.go, internal/store/auth_role1_names_test.go, the rewritten AD-G4 case in auth_d98_g4_epoch_integration_test.go, and reserved_role_name_integration_test.go.
- PR 764 comments (`gh pr view 764 --comments`).

**Finding history (every finding so far, with status):**
- Plan review: AR-P1 to AR-P8, AR-Q1 to AR-Q12, AR-C1 to AR-C4 closed in revision 3. Carried to the build (the build must meet each): AR-Q13/AR-C8, AR-Q14/AR-C6, AR-Q15/AR-C5, AR-C7, AR-Q10, AR-Q16 (ASSUMED, outside this repository).
- Found by the gate tests (gate-tests-2026-10-28.md): D1 (RoleStore.Create kept a system-tenant exception for reserved names; the admin API created " Tenant-Admin ", fullwidth and ZWJ/ZWNJ variants) and D2 (admin create answered 500 with internal error text for ErrInvalidRoleName). Both fixed in d969770b, with the T-14c boundary test inverted in 921ae619. Status: fixed, to be checked by this pass.
- Process note to check: the gate tests were written by a builder-spawned implementer subagent that stopped before committing, then finished and committed by a separate owner-started session; the D1/D2 fix came from a separate builder subagent started by that session. Judge whether row O141's conditions and 2A.4 independence hold, and report.

**Your focus:**
- Does the build meet R1 to R9 and every carried item exactly as the plan states, no more and no less? Any plan item missing, any behavior added that the plan did not ask for?
- Correctness and failure modes: retryOnDeadlock (R8) inside and outside a caller's transaction; EnsureState `changed` (AR-C5); migration 044 up and down against the 042/043 bodies; deadlock ordering in the tenants trigger; error mapping (status codes, no internal error text where the plan or the code's style forbids it); regressions in callers of the changed store functions.
- Do the gate tests test the real invariant (not a proxy), run as auth_app under FORCE RLS where the plan says, have positive controls, and fail on plausible regressions? Pick at least three mutations of your own beyond M1 to M6, apply them locally, run, restore exactly, and report.
- Rollback and deploy order: is the plan's rollback still true for this code (old image with 044, no migrate -down)? Does anything make the joint AUTH-D98 + AUTH-ROLE-1 deploy unsafe?
- CI: the auth-service test job now runs about 28 minutes under -race against a 40-minute package limit; say whether that is a finding.

**Local test stack (yours only; do not touch any other container):** in WSL docker, with the CI image digests:
`wsl -e sh -c 'docker rm -f ar1revpg ar1revredis ar1revmail >/dev/null 2>&1; docker run -d --name ar1revpg -p 45432:5432 -e POSTGRES_PASSWORD=postgres -e POSTGRES_DB=authtest postgres@sha256:721873c34ceb9f8d8fc265984940dc982404c105f19ad51be9fdc5970a6080ea; docker run -d --name ar1revredis -p 46379:6379 redis@sha256:858f009f9709ce576febc734aa78b8f6d624b82571f9ddb6bda4377c833b3499; docker run -d --name ar1revmail -p 41025:1025 -p 48025:8025 axllent/mailpit@sha256:81370195cd4a0eab9604d17c2617a7525b0486f9365555253b6c5376c6350f1a'`
After pg_isready, create the roles exactly as .github/workflows/auth-service.yml does (authuser owner NOBYPASSRLS; auth_app NOSUPERUSER NOBYPASSRLS NOINHERIT NOCREATEDB NOCREATEROLE NOREPLICATION; database and public schema owned by authuser) and migrate as authuser from services/auth-service: `DATABASE_URL="postgres://authuser:test@localhost:45432/authtest?sslmode=disable" go run ./cmd/migrate -up`.
Test env: TEST_DATABASE_URL=postgres://postgres:postgres@localhost:45432/authtest?sslmode=disable, TEST_APP_DATABASE_URL=postgres://auth_app:test@localhost:45432/authtest?sslmode=disable, TEST_OWNER_DATABASE_URL=postgres://authuser:test@localhost:45432/authtest?sslmode=disable, TEST_DATABASE_ADMIN_URL=postgres://postgres:postgres@localhost:45432/authtest?sslmode=disable, TEST_DATABASE_SCRATCH_BASE=postgres://postgres:postgres@localhost:45432/, TEST_REDIS_ADDR=localhost:46379, TEST_MAILPIT_SMTP_PORT=41025, TEST_MAILPIT_API=http://localhost:48025. Run integration tests with `-tags integration -count=1 -p 1`. Remove your three containers at the end. In Git Bash, set MSYS_NO_PATHCONV=1 for wsl commands that take paths.

**Limits:** no cluster access, no kubectl, no ssh, no secret reads, no pushes, no merges, no edits to any repository file other than local mutations you restore exactly. Do not read tenant data.

**Findings:** report every finding in this one pass, each with one severity (high, medium, low, info) as in standard Section 7. Only high or medium with a reproducible failure scenario is material. A finding you cannot reproduce is UNCONFIRMED. A finding about security, authorization or tenancy is at least medium.

**Verdict:** post it as a PR 764 comment (`gh pr comment 764 --body-file <file>`) that gives: the role (Reviewer); "subagent of session b6362862-8c75-4d1a-8ccb-ca3e4b6bfa02" plus your agent ID if you know it; the model; tier A; security-relevant: yes; the full head SHA d3e557643afe5cec54f4bc0b7546aa10b72ede3e; the verdict (APPROVE, APPROVE WITH FIXES or CHANGES REQUIRED); the findings table (ID with prefix B1-R, severity, summary, failure scenario, fix asked, status); the mutations and checks tried with results; what you left open; and this brief quoted word for word in a collapsed <details> block. Also write the same text to C:/Users/Daniel/AppData/Local/Temp/claude/c--Users-Daniel-Documents-Veridex-Platform/b6362862-8c75-4d1a-8ccb-ca3e4b6bfa02/scratchpad/ar1-build-review-reviewer-pass1-2026-10-28.md.

Final report to your caller: the verdict, the findings table, the comment URL and the file path.

</details>
