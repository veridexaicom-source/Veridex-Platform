## AUTH-ROLE-1 build review: Security Reviewer, pass 2 (final)

| Field | Value |
| --- | --- |
| Role | Security Reviewer (lean operating guide 2A.5, final pass) |
| Session | owner-started session `f81a0c58-516a-4c85-ab56-bb453dade5fb` |
| Model | Claude Opus 5.5 (`claude-opus-5-5`) |
| Tier | A |
| Security-relevant | yes |
| Head SHA reviewed | `113cb534cd86a897818c9a5c440a405cc41a9b61` (still the PR head when the pass started) |
| Verdict | **CHANGES REQUIRED** (one medium finding, B2-S1; small fix, or an owner deploy precondition) |

**Outcome in short:** B1-S2 is fixed for tokens and the principal endpoint. I found no way to get platform-admin, cross-tenant or tenant-admin authority from a role name, by any spelling or on any mint or guard path. One gap of the same kind as B1-S2 remains. A legacy row that gives a tenant user (directly or through a group) a system-tenant role that is **not** `is_system` still grants that role's permissions through ForwardAuth `X-Roles` and `/v1/rbac/check`. Tokens and the principal endpoint drop the same row. R3 refuses such rows for new assignments, so only legacy rows are affected.

### Findings

| ID | Severity | Summary | Failure scenario | Fix asked | Status |
| --- | --- | --- | --- | --- | --- |
| B2-S1 | Medium (tenancy, authorization) | `PermissionStore.GetUserPermissions` (`internal/store/permission_store.go:133`) joins `user_roles` and `group_roles` to `role_permissions` with no check on who owns the role. Under tenant scope, RLS hides other tenants' roles. But migration 034's `shared_catalogue` policy makes **every** system-tenant role and its `role_permissions` readable, `is_system` or not. So a legacy cross-tenant row that R3 now refuses still grants permissions. ForwardAuth (`X-Roles`) and `RBACService.Check` both read this function. This behaviour existed before this change, so it is not a regression. But it leaves R3 and the B1-S2 rule ("a legacy cross-tenant row grants nothing") true for names and false for permissions. | Reproduced locally as `auth_app` under FORCE RLS. A system-tenant role with `is_system=false`, holding the system-tenant permission `zzsec…:write`, was given by raw SQL to a tenant-A user. Login token: roles `[]`, scopes `[]`. Impersonation: `[]`. Principal: `[]`. **ForwardAuth `X-Roles=["zzsec…:write"]`; RBAC check allowed=true.** The same happens through a tenant-A group holding that role through a legacy `group_roles` row: `X-Roles` has the permission and RBAC allows it. A positive control: the admin API now refuses the same assignment with 422 `cross-tenant-role`. A tenant-B role, directly or through a group, grants nothing (RLS hides it). | Preferred (small, IIR): in both role branches of `GetUserPermissions`, join `roles r ON r.id = rp.role_id` and `users u ON u.id = $1`, and keep a row only when `r.tenant_id = u.tenant_id OR (r.tenant_id = <system> AND r.is_system)`, the same rule as `assignableAcrossTenants`. The independent implementer adds a gate case covering both the direct and the group path, through ForwardAuth and RBAC check, with a mutation proof. Alternative: the owner records a row that makes "S1 count of cross-tenant `user_roles` and `group_roles` rows = 0, or a forward data fix applied" a written precondition for Authorization 2. S1 (OD-2) already counts these rows. | Open |
| B2-S2 | Info | Comment drift. `role_store.go:453` still opens with the old `GetUserIDsByRoleName` doc comment, now above the new `GetUserIDsBySystemRole` comment. `TenantAdminHandler.UpdateRole` still maps `ErrSystemRole` to the title `reserved-role-name`; B1-S6 noted it, and it cannot be reached. | Behaviour is correct. | Optional tidy-up. | Noted |
| B2-S3 | Info | Two CI checks fail on `113cb534`: "ForwardAuth binding on pinned Traefik (isolated k3s)" (EG5: "after the mutants, the real chain passes EG2 and EG3 again", 25 of 26) and "Temporal worker spread rule (isolated k3s)" (node-controller start-up errors). Neither is a required check, and this diff touches no manifest or harness file. Both pass on main. Every required check passes, including the auth-service `-race` integration job. | They look like harness flakes (ASSUMED). I did not re-run CI (not allowed). | The owner may re-run both before merge. | Noted |
| B2-S4 | Info (process) | The owner started this session directly, as B1-S1 asked. The brief for it sits in the scratchpad of session `b6362862`, the session B1-S1 named. I authored no part of the plan, implementation, tests, fixes or briefs, and I started no agent. Whether this closes B1-S1 is the owner's call. | Not applicable. | None. | Noted |

### Status of pass 1 findings

| ID | Pass 2 status |
| --- | --- |
| B1-S1 (medium, independence) | For the owner. This pass ran in an owner-started session (see B2-S4). |
| B1-S2 (medium, tenancy) | **Fixed** for the impersonation token and the principal endpoint (`GrantsInTenant`, `b7fd5805`; gate case `590f8650`, which passes). Attacked again below and holds on those paths. A sibling path on permissions remains: B2-S1. |
| B1-S3 (low) | Still open by the builder's choice. I judge it safe within this repository; see attack 9. |
| B1-S4 (low) | **Fixed.** Unknown group, role or user IDs give 404, and other errors are logged, not returned. See attack 10. |
| B1-S5 (info) | Unchanged by design. One more colon lookalike found, U+02F8 (`admin˸`): allowed, and it grants nothing. |
| B1-S6 (info) | The `AssignRole` comment is fixed. The `UpdateRole` title and the `seed-admin.sh` transaction note remain (B2-S2). |

### Attacks tried

Local stack: Postgres 16, Redis 7 and Mailpit at the CI digests. `auth_app` is NOSUPERUSER NOBYPASSRLS NOINHERIT, and migrations ran as the non-superuser owner `authuser`, as in CI. Scratch tests were run and then deleted, and nothing was committed.

| # | Attack | Result |
| --- | --- | --- |
| 1 | Delivered gates: `-run 'AuthRole1\|ReservedRoleName\|RoleStore_\|AD_?G4\|D98' ./internal/...` with `-tags integration -count=1 -p 1` | EXIT=0 (`internal/service` 188 s, store and middleware pass), including `LegacyCrossTenantRowGrantsNothing` and `ForcedVictimSoftDeleteAndInsert` |
| 2 | B1-S2, direct row to a system-tenant role that is not `is_system` (holding a system permission) | Login, impersonation, principal: nothing. **ForwardAuth `X-Roles` and RBAC check grant the permission (B2-S1).** A new admin assignment is refused with 422 |
| 3 | B1-S2 via group: a tenant-A group with legacy `group_roles` to (a) a system role that is not `is_system`, and (b) a tenant-B role that also links to a system permission | Tokens and principal: nothing. (a) **granted through `X-Roles` and RBAC (B2-S1)**. (b) nothing; RLS hides tenant B's `role_permissions` |
| 4 | Cross-tenant group membership by raw SQL (either tenant id) | Refused by the migration 028 FKs `fk_group_members_user_tenant` and `fk_group_members_group_tenant` |
| 5 | A role's tenant changed after assignment (tenant A to B, then to system, not `is_system`) | Login, impersonation and principal drop it at once. A system row flagged `is_system` by raw SQL is honoured. That is by design, since system rows come only from migrations |
| 6 | Deleted or renamed roles | Delete cascades `user_roles`. Rename into any reserved or platform spelling is refused (gate `names_refused`, and attack 8). R5 refuses rename and delete of `is_system` rows |
| 7 | Notification lookup with a system-tenant `Tenant-Admin` row that is not `is_system`, plus a tenant-owned `tenant-admin` row | `{"user_ids":[]}`. Positive control: a holder of the system `tenant-admin` row is listed |
| 8 | Names, unit level, beyond pass 1's 238 spellings. Six base names with CGJ mid-word, U+1160 and U+FFA0 Hangul fillers, Khmer U+17B4, Mongolian FVS4 U+180F, invisible operator U+2063, musical format U+1D173, language tag U+E0001, soft hyphen mid-word, NBSP plus upper case plus U+205F. Also `admin` with mathematical sans, squared and superscript first letters. Colon forms U+FE55, U+FF1A and U+FE13, and `user：*`, `ADMIN`, `Service`+U+3000, fullwidth `ｓｅｒｖｉｃｅ`, long-s `proceſsing-authorization` | 0 accepted, each refused as reserved, platform or invalid (my first run listed 15 as accepted, all from a fixture bug that swapped in an `a` as the first letter of non-`a` words). U+02F8 `admin˸` is allowed, a lookalike with no authority (B1-S5) |
| 9 | Is B1-S3 safe? I looked for every reader of the `roles` claim or `X-Roles` in this repository: `services/`, `apps/`, `kubernetes/` | Readers of `roles`: `TenantAdminGuard` and `rbac.mayCheck` (exact `tenant-admin`, which only the system `is_system` row can produce), the token introspection echo (`handler/token.go:130`, display only), and the ingestion token (`IssuedD98Roles`, system `is_system` rows only). No other service in the repository reads either. `AdminGuard` and `TenantGuard` read only `scopes`, and only the exact `admin:*`. Safe within the repository. Outside consumers stay ASSUMED (AR-Q8) |
| 10 | 404 existence oracle: a tenant-admin token on `/v1/admin/users/{id}/roles` and `/v1/admin/groups/{id}/roles`, with existing tenant-B IDs and random IDs. A superadmin with random and real mixes. TenantGuard with `X-Tenant-ID` of another tenant | Tenant admin: 403 `admin-required` in every case, so no oracle. Superadmin: 404 `user/role/group not found` (it already sees every tenant under platform scope). TenantGuard: 403 |
| 11 | Permission fields: `user`/`*`, `user`/`read`, `documents`/`read:admin:*`, dotless-ı action, Cyrillic `ѕervice`, trailing NBSP, `_x`, `:`, `-` | Only `user`/`read` valid. It does not reproduce an issued scope, because `user:*` needs `*`, which is refused |
| 12 | Other mint paths (a code read): refresh, SSO and MFA all go through `GenerateTokenPair`. `MintServiceToken` uses `allowedElevatedScopes`. The ingestion exchange uses `IssuedD98Roles` | Every role-derived scope passes `GrantsInTenant` plus the `IsPlatformScopeName` skip. No other `:read` builder |
| 13 | R3 writers: every `INSERT INTO user_roles/group_roles/group_members` in non-test code | Only `AssignToUserAuditingReset` (checks the user's tenant inside the transaction), `GroupStore.AddRole` (checks group and role tenant), and `AddMember` (FK-bound) |
| 14 | Migration 044 and the functions (live `pg_proc`) | All 18 `auth_*` functions end `search_path` with `pg_temp`. The 7 SECURITY DEFINER functions (033 to 039) also end with `pg_temp`. None of 044's functions is a definer. I did not re-run the `pg_temp` shadowing attack; pass 1 did, and the config it relied on is unchanged |
| 15 | RLS posture (live catalog) | `auth_app` and `authuser`: not superuser, no BYPASSRLS. `roles`, `user_roles`, `group_roles`, `groups`, `group_members`, `permissions`, `role_permissions`, `user_permissions`, `users`, `user_clearances` and `tenants` all have RLS enabled and FORCEd |
| 16 | R8 retry side effects (code read): what runs inside `retryOnDeadlock` | Database writes only (`access_token_cutoffs` upsert with `GREATEST`). The retry is skipped inside a caller's transaction. `EnsureState` resets `changed` on each `decide` |
| 17 | Error text: new 404 and 500 bodies | 500s use `WriteProblemLogged` with fixed text. `cross-tenant-role` echoes the role name, which is superadmin-only and also readable through the shared catalogue |

### Left open

- B2-S1 blocks until it is fixed in code (with a gate case by an independent implementer) or the owner records the S1 deploy precondition.
- B1-S1 is for the owner.
- Not run by me: `-race`; the full `./...` integration suite (CI's required job passed it on this SHA); the PowerShell E2E `Test-AuthSuperadminE2E.ps1` (needs a cluster); re-running the `pg_temp` shadowing attack.
- Outside consumers of `roles`, `X-Roles` and `<name>:read` stay ASSUMED (AR-Q8, AR-Q16).

**Next step:** the owner chooses how to close B2-S1: the builder fixes `GetUserPermissions` plus a gate case from an independent implementer, or the owner records the deploy precondition row. Then one Security Reviewer confirm pass on the B2-S1 delta.

<details><summary>Brief for this pass (verbatim)</summary>

````markdown
You act in the role of **Security Reviewer** for the Tier A build review (lean operating guide 2A.5), final pass, of plan AUTH-ROLE-1 revision 3 in pull request 764. The owner started this session directly. You are fresh: separate from the builder, the gate-test implementers and the Reviewer; you took no earlier pass on this change and authored none of the plan, implementation, tests, fixes or briefs. You review only; you do not change code, tests or plans, you start no other agent, and you do not merge.

**Head commit (frozen for this pass):** 113cb534cd86a897818c9a5c440a405cc41a9b61 (branch feat/auth-role-1). If the PR head has moved when you start, review this SHA anyway and say so.

**Workspace:** create your own detached worktree:
`git -C C:/Users/Daniel/Documents/Veridex-Platform fetch origin && git -C C:/Users/Daniel/Documents/Veridex-Platform worktree add --detach C:/Users/Daniel/AppData/Local/Temp/ar1sec2 113cb534cd86a897818c9a5c440a405cc41a9b61`
Remove it at the end (`git worktree remove --force`).

**Read (the packet):**
- AGENTS.md; docs/operating-guide.md Section 2A (steps 4 to 8); ledger row O141 in docs/evidence/gate-ledger.md.
- The frozen plan: docs/evidence/auth-role-1/plan.md (revision 3, approved at 943fb9c529b475912864c2cceb781aea9a07c180): R1 to R9, assets and trust boundaries, abuse cases, Section 12 view, rollback, AR-G1 to AR-G3; the plan review records, especially "Carried to the build".
- Evidence: build-evidence-2026-10-26.md (including "Pass 1 fixes"), gate-tests-2026-10-28.md, build-review-reviewer-pass1-2026-10-28.md, build-review-security-pass1-2026-10-28.md.
- The whole diff against main: `git diff $(git merge-base origin/main 113cb534)..113cb534`, and the pass 1 fix delta: `git diff d36b9f3c..113cb534`.
- PR 764 comments (`gh pr view 764 --comments`).

**Finding history:** read the two pass 1 records for the full tables. In short: B1-S2 (medium, cross-tenant legacy `user_roles` rows reach the impersonation token and the principal endpoint) is reported fixed in b7fd5805 via `store.GrantsInTenant` with a gate case in 590f8650; B1-S4/B1-R8 fixed (404 for unknown IDs, internal errors logged); B1-S3 (platform scope names in the token `roles` claim) deliberately not done; B1-R1/B1-S1 (independence of pass 1) open for the owner.

**Your focus:** this is the final security pass; judge the whole change, not only the delta. Attempt adversarial bypasses and report each attack with its result:
- B1-S2 bypasses: a foreign role via group membership, a foreign system-tenant role that is not `is_system`, a role whose tenant changes after assignment, a deleted or renamed role, any other read path under platform scope (notification lookup, ForwardAuth X-Roles, admin listing) that still counts foreign rows.
- Platform-admin or cross-tenant authority from a role name on every mint and guard path (R1, R2), by any spelling (NFKC, case folding, default-ignorables, Cc/Cf, bidi, confusables, white space, ':').
- Is leaving B1-S3 open safe? Name any consumer of the `roles` claim that could treat a platform scope name as authority.
- The 404 mapping: does it let a caller probe for IDs in another tenant (an existence oracle across tenants)?
- R3, R5, migration 044 (search_path, pg_temp), RLS under auth_app (NOBYPASSRLS, FORCE RLS), error text leaks.
- Run your attacks as real tests or SQL against your own local stack where practical. Do not commit them.

**Local test stack (yours only; do not touch any other container):** in WSL docker, with the CI image digests from .github/workflows/auth-service.yml, names ar2secpg / ar2secredis / ar2secmail, ports 55532 (Postgres), 56479 (Redis), 51125 and 58125 (Mailpit SMTP and API). First check `docker ps` that the ports are free. Create the roles exactly as the workflow does and migrate as authuser (`go run ./cmd/migrate -up`). Run integration tests with `-tags integration -count=1 -p 1`, setting TEST_DATABASE_URL, TEST_APP_DATABASE_URL, TEST_OWNER_DATABASE_URL, TEST_DATABASE_ADMIN_URL, TEST_DATABASE_SCRATCH_BASE, TEST_REDIS_ADDR, TEST_MAILPIT_SMTP_PORT and TEST_MAILPIT_API to your ports. Remove your containers at the end. In Git Bash, set MSYS_NO_PATHCONV=1 for wsl commands that take paths.

**Limits:** no cluster access, no kubectl, no ssh, no secret reads, no pushes, no merges, no CI re-runs, no edits to any repository file other than scratch tests you run and delete. Do not read tenant data.

**Findings:** report every finding in this one pass with one severity (high, medium, low, info) as in standard Section 7. Only high or medium with a reproducible failure scenario is material. A finding you cannot reproduce is UNCONFIRMED. A finding about security, authorization or tenancy is at least medium.

**Verdict:** post it as a PR 764 comment (`gh pr comment 764 --body-file <file>`) giving: the role (Security Reviewer), "owner-started session" plus your session ID, the model, tier A, security-relevant: yes, the full head SHA, the verdict (APPROVE, APPROVE WITH FIXES or CHANGES REQUIRED), the findings table (ID prefix B2-S, severity, summary, failure scenario, fix asked, status), the status of every pass 1 finding, every attack tried with its result, what you left open, and this brief word for word in a collapsed <details> block. Also write the same text to docs/evidence/auth-role-1/build-review-security-pass2-2026-10-28.md in your worktree only, and tell the owner its path; do not commit it.

````

</details>
