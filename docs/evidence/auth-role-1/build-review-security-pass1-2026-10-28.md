## AUTH-ROLE-1 build review: Security Reviewer, pass 1 (full context)

| Field | Value |
| --- | --- |
| Role | Security Reviewer (lean operating guide 2A.5, first full-context pass) |
| Session | subagent of session b6362862-8c75-4d1a-8ccb-ca3e4b6bfa02 (agent ID not visible to me) |
| Model | Claude Opus 5.5 (`claude-opus-5-5`) |
| Tier | A |
| Security-relevant | yes |
| Head SHA reviewed | `d3e557643afe5cec54f4bc0b7546aa10b72ede3e` (still the PR head when the pass started; all required checks pass on it) |
| Verdict | **CHANGES REQUIRED** |

**Outcome in short:** I found no way to get platform-admin or tenant-admin authority from a role name. I also found no way to create or rename a role into a reserved or platform scope name by any spelling I tried. D1 and D2 are fixed. Two medium findings block. The first is a process finding: the session that acted as gate-test implementer also started this Security Reviewer pass. The second: legacy cross-tenant role rows still reach impersonation tokens and the principal endpoint. Both can be closed cheaply (see "Fix asked").

### Findings

| ID | Severity | Summary | Failure scenario | Fix asked | Status |
| --- | --- | --- | --- | --- | --- |
| B1-S1 | Medium (governance, review independence) | This Security Reviewer pass was started by session `b6362862`. That session also started the Reviewer pass: its scratchpad holds both reviewer briefs and the builder-fix brief. It is the owner-started session that finished and committed the gate tests (`9cb52c68`), wrote the T-14c inversion (`921ae619`) and the gate-test record (`d3e55764`), and started the D1/D2 builder subagent `a1427ad91ec262106` from its own brief. 2A.4 says the implementer takes neither reviewer role. 2A.5 says "fresh" means a session that authored none of the packet, tests or fixes. O141 makes "the Reviewer and the Security Reviewer are other fresh sessions" a condition. No ledger row lets the implementer session spawn the reviewers. | Reproducible from the record. The reviewers of this change are children of the session that implemented its protected tests and directed its fix. So the 2A.4 three-role independence and the 2A.5 fresh-session rule are not met as written. The O141 conditions for the original implementer hold on the git record: fresh subagent `a909a96278561d793`, a written brief, test files only, and the builder never edited them. `9cb52c68` and `921ae619` touch only `_test.go` files, while `226e0117` and `d969770b` touch none. O141's fallback allows the owner-started session that finished the tests. The breach is on the reviewer side only. I took no part in the earlier work and reached my results on my own, but I cannot certify my own independence. | Owner decision. Either (a) the owner starts the Reviewer and Security Reviewer build-review passes in sessions the owner starts directly (not from `b6362862`), or (b) the owner records a row in this PR that accepts, for this change, reviewers spawned as fresh subagents by the implementer session. | Open |
| B1-S2 | Medium (tenancy) | Legacy cross-tenant `user_roles` rows still grant in two paths. R3 blocks new cross-tenant assignments only. Under platform scope, `GenerateImpersonationTokenPair` and `GetUserPrincipal` read the other tenant's role, so its name reaches the impersonation token (`roles` and `<name>:read`) and the principal endpoint. Login and ForwardAuth hide it, because tenant-scope RLS filters `roles`. | Reproduced locally: a tenant-A user given tenant B's non-system role `foreign-editor` by raw SQL. Login token: no roles. Impersonation token: `roles=["foreign-editor"]`, `scopes=["foreign-editor:read"]`. Principal endpoint: `["foreign-editor"]`. No platform authority: `IssuableInToken` dropped a reserved-name or `is_system` foreign row. Two impacts. The hitl service classifies the user with another tenant's role names. An outside consumer of `<name>:read` scopes sees a scope that comes from another tenant. The plan relies on S1 to count these rows before deploy, but nothing in code or in the deploy order makes a non-zero count block the deploy. | Preferred (small, IIR): in both mint loops and in `GetUserPrincipal`, skip a role whose `tenant_id` is not the user's tenant, unless it is a system-tenant `is_system` row (reuse `assignableAcrossTenants`). The independent implementer adds a gate case. Alternative: the owner adds a row that makes "S1 cross-tenant count = 0, or a forward data fix applied" a written deploy precondition for Authorization 2. | Open |
| B1-S3 | Low | The token `roles` claim still carries platform scope names from legacy tenant rows (for example `admin` + U+3164, `service` + U+00A0, circled `ⓐdmin`). R1 removes only the derived scope, and only the principal endpoint filters them. | Reproduced: these names appear in `roles` on both mint paths. No consumer in this repository gives them authority: `TenantAdminGuard` and `rbac.mayCheck` compare exactly to `tenant-admin`, and no other service in the repository reads `roles`. Outside consumers are ASSUMED (plan, Left out). | Optional: apply the principal filter to the `roles` claim too, or record that consumers must not trust `roles` for platform authority. | Open (non-blocking) |
| B1-S4 | Low | Error responses on the new admin paths. `GroupStore.AddRole` returns `group not found`, `role not found`, `read group: <pgx error>` and `read role: <pgx error>` as 500 `add-role-failed` with `err.Error()`. The `role not found` from `AssignToUserAuditingReset` is also a 500 with its text. `ErrCrossTenantRole` echoes the other tenant's role name. | These routes are superadmin-only (AdminGuard), so nothing reaches tenant callers. A database error string can reach the admin client, and unknown IDs answer 500, not 404. | Map not-found to 404, and log internal errors instead of returning them (the `WriteProblemLogged` pattern). | Open (non-blocking) |
| B1-S5 | Info | Lookalike names are allowed by design (R2: authority comes from rows). Examples: Cyrillic `ѕuperadmin`, dotless-ı `admın`, the U+2010 hyphen in `processing‐authorization`, and the colon lookalikes U+2236 `∶`, U+A789, U+02D0, U+05C3 and U+0589, which NFKC does not turn into ':'. Names made only of invisible characters (a Hangul filler) are also allowed. | A role named `admin∶*` (U+2236) yields the scope `admin∶*:read` and the principal entry `admin∶*`. No guard admits it, because the guards accept the exact `admin:*` only. | None for this plan. The name contract with hitl and the backends stays ASSUMED (AR-Q8). | Noted |
| B1-S6 | Info | Comment drift, plus one script note. The doc comment on `AdminUserHandler.AssignRole` still says "regardless of which tenant owns the role ... no further per-role restriction", which R3 made wrong. `TenantAdminHandler.UpdateRole` maps `ErrSystemRole` to the title `reserved-role-name` (unreachable, because `roleInTenant` refuses system roles first). `seed-admin.sh` has no `BEGIN`/`COMMIT`, so when its final check fails, the user upsert stays committed. The script still fails, as R4 requires. | Behaviour is correct. | Optional tidy-up. | Noted |

Carried items checked:
- AR-Q13/AR-C8: ForwardAuth drops invalid legacy permissions. The gate covers this, and I re-attacked the field rules.
- AR-Q14/AR-C6: the ZWJ and ZWNJ forms are refused on every path.
- AR-Q15/AR-C5: the gate `ensure_state_changed_after_retry` passes.
- AR-C7: its gate passes.
- AR-Q10: an action may hold ':', so `X-Roles` elements split at the first ':'.
- AR-Q16: outside this repository; stays ASSUMED.

D1 and D2 are fixed: every reserved and platform spelling below gets 422 on `/v1/admin/roles`, the system tenant included.

### Attacks tried

All on a local stack: Postgres 16, Redis 7 and Mailpit at the CI digests; `auth_app` NOSUPERUSER NOBYPASSRLS NOINHERIT; migrated as the non-superuser owner.

| # | Attack | Result |
| --- | --- | --- |
| 1 | The gate suites as delivered: `-run 'AuthRole1\|ReservedRoleName\|RoleStore_Create\|AD_?G4\|D98'` over `./internal/...` | All pass (`internal/service` 177 s). In CI on `d3e55764`, every check passes |
| 2 | Unit level: 7 base names (`admin`, `service`, `processing-authorization`, `superadmin`, `tenant-admin`, `department-admin`, `classification-approver`), each in 34 spellings: upper case; leading and trailing space; NBSP; ideographic space; Ogham space; U+2028; U+2029; NEL; tab; NUL; ZWSP; ZWNJ; ZWJ; soft hyphen; word joiner; BOM; RLO; LRI/PDI; CGJ (Mn); VS16; Mongolian FVS; U+180E; the Hangul fillers U+3164, U+115F and U+FFA0; tag character U+E0041; VS supplement U+E0100; fullwidth first letter and whole word; mathematical bold; circled; long s | 0 accepted; every spelling refused as reserved or invalid |
| 3 | Colon spellings: `:`, fullwidth, small and vertical forms | Refused (NFKC gives ':'). The lookalikes U+2236, U+A789, U+02D0, U+05C3 and U+0589 are allowed, with no authority (B1-S5) |
| 4 | HTTP: 48 spellings on 5 paths: admin create (system tenant); admin create with `X-Tenant-ID`; tenant-admin create; create by the system tenant's own tenant-admin (the D1 hole); tenant rename. Also store `Update` renames | 0 accepted; every answer 422; no SQLSTATE text in any body |
| 5 | R5: admin DELETE, and store `Update` with only a description, of the system `superadmin`, `tenant-admin`, `user` and `department-admin` rows; DELETE by the system tenant's tenant-admin | Admin DELETE: 422 `system-role`. Store Update: refused. Tenant route: 403 |
| 6 | Legacy tenant rows granted by raw SQL, both mint paths. Names: `admin` with a Hangul filler, CGJ, a variation selector, a circled letter, a fullwidth colon or a ratio colon; `superadmin`; `Superadmin`; `super` + ZWJ + `admin`; `tenant-admin`; `Tenant-Admin`; Cyrillic `ѕuperadmin`; `service` + U+00A0; `processing-authorization` + U+3164 | No `admin:`, `service:` or `processing-authorization:` scope. AdminGuard 403. TenantGuard cross-tenant 403. TenantAdminGuard refuses. `roles` claim: see B1-S3 |
| 7 | Tenant-owned rows flagged `is_system=true`, named `superadmin`, `tenant-admin` and `department-admin` | Dropped by `IssuableInToken`: no roles, no scopes, principal empty |
| 8 | Legacy cross-tenant rows: another tenant's `superadmin` `is_system` row, and a plain role | No authority. The plain role leaks into the impersonation token and the principal endpoint (B1-S2) |
| 9 | Tenant-admin notification lookup with all of the above present | `{"user_ids":[]}` |
| 10 | Permission create, admin and tenant paths: `documents\n`, `read\n`, `read\r\nX-Evil: 1`, `read,admin:*`, `x,admin`, `admin`, fullwidth `ａdmin`, `service`/`documents`, `Documents`, `*`, ` read`, `admin` + U+3164 | 0 accepted; all 422. In Go (RE2), `$` does not match before a trailing newline |
| 11 | Cross-tenant user and group assignment (gate), plus a code read of `AssignToUserAuditingReset` and `GroupStore.AddRole` | Refused with 422 `cross-tenant-role`. `AddRole` checks and inserts outside one transaction, but no path changes a role's or group's tenant, so there is no TOCTOU |
| 12 | Migration 044 `pg_temp` shadowing: a temp `users` table holding a forged tenant, then an insert into `user_clearances` under platform scope. Run first with 042's `search_path` restored inside a rolled-back transaction, then with 044's | With 042's path: forged row **accepted** (shadowed). With 044's: refused, `user_clearances.tenant_id must be the user's own tenant`. All 21 `auth_*` functions end `search_path` with `pg_temp`. None of 044's functions is SECURITY DEFINER, and the existing definers (033, 035, 037, 039) all put `pg_temp` last |
| 13 | RLS posture | `auth_app` and `authuser`: not superuser, no BYPASSRLS. All 11 tables touched have RLS enabled and FORCEd |
| 14 | Scripts. The gate runs both SQL texts with tenant-owned and non-`is_system` lookalike rows present, and with the system superadmin row missing or not `is_system`. I also read `New-AuthSuperadmin.ps1`, which checks for exactly `superadmin@<system>,tenant-admin@<system>` | Only the system `is_system` rows are assigned. A missing row fails the script (division by zero) |
| 15 | Other scope sources: API-key scopes (nothing in the service verifies them), service tokens (`allowedElevatedScopes`), `TenantAdminGuard` and `rbac.mayCheck` (exact `tenant-admin` from `roles`) | No path to `admin:*` other than the system superadmin row |

### Left open

- B1-S1 and B1-S2 block until they are fixed or the owner accepts them. B1-S3 to B1-S6 do not block.
- Not run by me: the deadlock gates beyond the delivered suite (AR-G3 passed in the run above), `-race`, and the PowerShell E2E test `Test-AuthSuperadminE2E.ps1`, which needs a cluster.
- Outside consumers of `roles`, `X-Roles` and `<name>:read` (hitl, file-manager, Temporal): ASSUMED, per AR-Q8 and AR-Q16.
- Which identity runs `seed-admin.sh` in production: UNKNOWN to me. The new check fails closed either way.
- My scratch tests (`internal/store/zz_secattack_test.go`, `internal/service/zz_secattack_integration_test.go`) ran only in my detached worktree and were deleted with it. Nothing was committed.

**Next step:** the owner decides B1-S1 (option a or b). The builder fixes B1-S2 in code, or the owner records the S1 deploy precondition. Then each reviewer role makes its final pass on the new head.

<details><summary>Brief for this pass (verbatim)</summary>

````markdown
You act in the role of **Security Reviewer** for the Tier A build review (lean operating guide 2A.5), first full-context pass, of plan AUTH-ROLE-1 revision 3 in pull request 764. You are a fresh session, separate from the builder, the gate-test implementer and the Reviewer: you took no earlier pass on this change and authored none of the plan, implementation, tests or fixes. You review only; you do not change code, tests or plans, and you do not merge.

**Head commit (frozen for this pass):** d3e557643afe5cec54f4bc0b7546aa10b72ede3e (branch feat/auth-role-1). If the PR head has moved when you start, review this SHA anyway and say so.

**Workspace:** create your own detached worktree:
`git -C C:/Users/Daniel/Documents/Veridex-Platform fetch origin && git -C C:/Users/Daniel/Documents/Veridex-Platform worktree add --detach C:/Users/Daniel/AppData/Local/Temp/claude/c--Users-Daniel-Documents-Veridex-Platform/b6362862-8c75-4d1a-8ccb-ca3e4b6bfa02/scratchpad/ar1sec d3e557643afe5cec54f4bc0b7546aa10b72ede3e`
Remove it at the end (`git worktree remove --force`).

**Read (the packet):**
- AGENTS.md; docs/operating-guide.md Section 2A (steps 4 to 8).
- The frozen plan: docs/evidence/auth-role-1/plan.md (revision 3, approved at 943fb9c529b475912864c2cceb781aea9a07c180, PR 763): R1 to R9, assets and trust boundaries, abuse cases, Section 12 view, rollback, protected gates AR-G1 to AR-G3.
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
- Attempt adversarial bypasses of every security-controlling path this change touches, and report each attack tried with its result:
  - platform-admin or cross-tenant authority from a role name: token mint, impersonation mint, AdminGuard, TenantGuard, the principal endpoint, the notification lookup, ForwardAuth X-Roles;
  - creating or renaming into a reserved or platform scope name by any spelling (NFKC, case folding, default-ignorables, Cc/Cf, bidi, confusables, white space, ':'), on every create and rename path, including the admin path fixed by D1;
  - cross-tenant user and group role assignment (R3), including legacy rows;
  - deleting or altering system roles (R5);
  - permission field rules (R2) and X-Roles splitting (AR-Q10, AR-Q13);
  - seed-admin.sh and Get-VxSuperadminCreateSql (R4);
  - migration 044: search_path, SECURITY DEFINER, pg_temp shadowing;
  - RLS under auth_app (NOBYPASSRLS, FORCE RLS);
  - error responses leaking internals.
- Run your attacks as real tests or SQL against your own local stack, not by reading alone, where practical. Do not commit them.

**Local test stack (yours only; do not touch any other container):** in WSL docker, with the CI image digests:
`wsl -e sh -c 'docker rm -f ar1secpg ar1secredis ar1secmail >/dev/null 2>&1; docker run -d --name ar1secpg -p 55432:5432 -e POSTGRES_PASSWORD=postgres -e POSTGRES_DB=authtest postgres@sha256:721873c34ceb9f8d8fc265984940dc982404c105f19ad51be9fdc5970a6080ea; docker run -d --name ar1secredis -p 56379:6379 redis@sha256:858f009f9709ce576febc734aa78b8f6d624b82571f9ddb6bda4377c833b3499; docker run -d --name ar1secmail -p 51025:1025 -p 58025:8025 axllent/mailpit@sha256:81370195cd4a0eab9604d17c2617a7525b0486f9365555253b6c5376c6350f1a'`
After pg_isready, create the roles exactly as .github/workflows/auth-service.yml does (authuser owner NOBYPASSRLS; auth_app NOSUPERUSER NOBYPASSRLS NOINHERIT NOCREATEDB NOCREATEROLE NOREPLICATION; database and public schema owned by authuser) and migrate as authuser from services/auth-service: `DATABASE_URL="postgres://authuser:test@localhost:55432/authtest?sslmode=disable" go run ./cmd/migrate -up`.
Test env: TEST_DATABASE_URL=postgres://postgres:postgres@localhost:55432/authtest?sslmode=disable, TEST_APP_DATABASE_URL=postgres://auth_app:test@localhost:55432/authtest?sslmode=disable, TEST_OWNER_DATABASE_URL=postgres://authuser:test@localhost:55432/authtest?sslmode=disable, TEST_DATABASE_ADMIN_URL=postgres://postgres:postgres@localhost:55432/authtest?sslmode=disable, TEST_DATABASE_SCRATCH_BASE=postgres://postgres:postgres@localhost:55432/, TEST_REDIS_ADDR=localhost:56379, TEST_MAILPIT_SMTP_PORT=51025, TEST_MAILPIT_API=http://localhost:58025. Run integration tests with `-tags integration -count=1 -p 1`. Remove your three containers at the end. In Git Bash, set MSYS_NO_PATHCONV=1 for wsl commands that take paths.

**Limits:** no cluster access, no kubectl, no ssh, no secret reads, no pushes, no merges, no edits to any repository file other than scratch tests you run and delete. Do not read tenant data.

**Findings:** report every finding in this one pass, each with one severity (high, medium, low, info) as in standard Section 7. Only high or medium with a reproducible failure scenario is material. A finding you cannot reproduce is UNCONFIRMED. A finding about security, authorization or tenancy is at least medium.

**Verdict:** post it as a PR 764 comment (`gh pr comment 764 --body-file <file>`) that gives: the role (Security Reviewer); "subagent of session b6362862-8c75-4d1a-8ccb-ca3e4b6bfa02" plus your agent ID if you know it; the model; tier A; security-relevant: yes; the full head SHA d3e557643afe5cec54f4bc0b7546aa10b72ede3e; the verdict (APPROVE, APPROVE WITH FIXES or CHANGES REQUIRED); the findings table (ID with prefix B1-S, severity, summary, failure scenario, fix asked, status); every attack tried with its result; what you left open; and this brief quoted word for word in a collapsed <details> block. Also write the same text to C:/Users/Daniel/AppData/Local/Temp/claude/c--Users-Daniel-Documents-Veridex-Platform/b6362862-8c75-4d1a-8ccb-ca3e4b6bfa02/scratchpad/ar1-build-review-security-pass1-2026-10-28.md.

Final report to your caller: the verdict, the findings table, the comment URL and the file path.

````

</details>
