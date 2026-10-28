## AUTH-ROLE-1 build review: Reviewer, pass 2 (final full-context pass)

| Field | Value |
| --- | --- |
| Role | Reviewer (lean operating guide 2A.5, final full-context pass) |
| Session | owner-started session `b81b62ec-387e-4833-8c3f-b04fad5dc402` |
| Model | Claude Opus 5.5 (`claude-opus-5-5`) |
| Tier | A |
| Security-relevant | yes |
| Head SHA reviewed | `113cb534cd86a897818c9a5c440a405cc41a9b61` (still the PR head when the pass started) |
| Verdict | **CHANGES REQUIRED**: one material finding (B2-R1, medium, authorization). It can be closed either by a small code fix or by an owner deploy precondition |

### Summary

- **The pass 1 fixes are correct as far as they go.** `GrantsInTenant` closes B1-S2 for both mint paths and the principal endpoint. Unknown user, role and group IDs now get 404 with fixed text, and no internal error text. No other status code changed. All of this is VERIFIED by reading the code and running tests on my own stack.
- **One gap is left (B2-R1).** A legacy row that gives a tenant user a system-tenant role that is not `is_system`, directly or through a group, still puts that role's permissions into ForwardAuth's `X-Roles`. Tokens and the principal now drop the same row. So the fix's own rule ("a legacy cross-tenant row grants nothing") holds for tokens but not for backends. Another customer tenant's role does not leak: RLS hides it, and I checked this.
- **Tests.** I ran the full suite at `113cb534` on Postgres 16, Redis 7 and Mailpit at the CI digests, with `auth_app` NOSUPERUSER NOBYPASSRLS NOINHERIT and migrations applied as `authuser`. `go test -tags integration -count=1 -p 1 ./...` gave EXIT=0 (`internal/service` 450 s). `go vet` passed with both tag sets. Unit tests passed, except the known timing-flaky `TestVerifyPasswordConstantTime_NoTimingOracle` in the untouched `internal/auth` package.
- **Mutations.** I ran five of my own (Y1 to Y5). One was killed. Four survived, which shows that parts of the pass 1 fix have no gate test (B2-R2, B2-R3).
- **Plan scope.** The whole change still meets R1 to R9 and the carried items. The pass 1 delta adds only what B1-S2 and B1-S4 asked for. B1-S3 left undone is sound: R1 drops only the derived scope, R3 filters only the principal, and no consumer in this repository takes authority from a platform name in `roles` (`TenantAdminGuard` and `rbac.mayCheck` match `tenant-admin` exactly).
- **Rollback and deploy.** Unchanged and still safe. The pass 1 fix adds no migration, so reverting the image is still the rollback, with no `migrate -down`. The joint AUTH-D98 + AUTH-ROLE-1 deploy (042, 043 and 044 together) is not affected. The S1 count (OD-2) is still owed and now matters more (B2-R1, B2-R4).
- **CI.** Neither failing non-required job at `113cb534` can be caused by this change. Both passed at `d36b9f3c`, and `113cb534` only changes one evidence file. "ForwardAuth binding" runs Traefik against a **stub** auth-service (`scripts/test-forwardauth-isolated.py`), so no auth-service code runs in it. It failed only "after the mutants, the real chain passes EG2 and EG3 again", which looks like a timing flake after the fixed `sleep 4`. "Temporal worker spread rule" failed while the k3s agent was starting (`flannel failed to sync address annotations ... unexpected EOF`), before any repository workload ran. A re-run is the owner's or builder's call; I did not re-run either job.

### Findings

| ID | Severity | Summary | Failure scenario | Fix asked | Status |
| --- | --- | --- | --- | --- | --- |
| B2-R1 | medium (material, authorization) | `GrantsInTenant` covers tokens and the principal only. `PermissionStore.GetUserPermissions` (ForwardAuth `X-Roles`, `/v1/rbac/check`, `/v1/rbac/permissions`) still resolves permissions through every `user_roles` and `group_roles` row. Under tenant scope, the `shared_catalogue` policies (034) make system-tenant roles, their `role_permissions` and their permissions readable. So a legacy row to a system-tenant role that is **not** `is_system`, which R3 now refuses, still grants its permissions | Reproduced on my stack with a scratch test (deleted). A tenant-A user holds, by raw SQL, a system-tenant non-`is_system` role with permission `zzsys…:read`, and is a member of a tenant-A group that holds another one with `zzsysgroup…:read`. A tenant-B role with its own permission is also attached. Login token: `roles=[] scopes=[]`. Impersonation token: `[]`. Principal: `[]`. ForwardAuth: 200 with `X-Roles="zzsys…:read,zzsysgroup…:read"`. The tenant-B permission is absent, because RLS hides it. This is not a regression and gives no platform authority. But after deploy, backends still honour a grant that R3 and the B1-S2 fix treat as void, and tokens and `X-Roles` disagree about it | Either (a) **builder**: filter the two role-derived branches of `GetUserPermissions` to roles in the user's tenant or system-tenant `is_system` rows, the same rule as `assignableAcrossTenants`, and the **independent implementer** adds a gate case covering the direct and group paths through ForwardAuth; or (b) **owner**: a ledger row in this PR making "S1 count of cross-tenant `user_roles` and `group_roles` rows = 0, or a forward data fix applied" a written precondition of Authorization 2 | Open |
| B2-R2 | low | The B1-S2 gate case uses only a tenant-B role, so two parts of the fix have no test. (1) The `is_system` condition for system-tenant rows in `GrantsInTenant`. (2) The login-side switch from `IssuableInToken` to `GrantsInTenant` in `GenerateTokenPair` | Y1 (`GrantsInTenant` admits any system-tenant row) survives every AR-G1/AR-G2 case, and my probe then shows the system plain role in the login token, the impersonation token and the principal. Y2 (login back to `IssuableInToken`) survives, and the login token then carries the system plain role and `<name>:read` | Implementer: add a system-tenant non-`is_system` legacy row to `legacy_cross_tenant_row_grants_nothing` and assert it on all three paths | Open |
| B2-R3 | low | The B1-S4 404 mapping has no test. No test asks for an unknown role (user or group assignment) or an unknown group | Y3 (group `AddRole` back to 500) and Y4 (user `AssignRole` unknown role back to 500) both survive. Behaviour checked by probe: all four unknown-ID cases answer 404 with `detail` "user not found", "role not found" or "group not found" | Implementer: add the three unknown-ID cases next to `assign_role_unknown_user_404` | Open |
| B2-R4 | info | `GrantsInTenant` also changes ordinary login. A tenant user holding a legacy system-tenant non-`is_system` role loses its name and `<name>:read` from every token at deploy. This follows R3, but it is wider than the loss OD-1 accepted, which covers platform scope names only | Shown by Y2 (the opposite case). Without the mutation, login returns `roles=[]` for that user | Owner awareness. The S1 count (OD-2) already counts these rows | Noted |
| B2-R5 | info (process) | The brief for this pass, and the brief for the pass 1 builder session `44b92f67`, are files in the scratchpad of session `b6362862`. That is the session the gate-test record names as finishing and committing `9cb52c68` and `921ae619`. The owner started both sessions directly, so this pass meets 2A.5 "fresh": I authored nothing in the packet. But the implementer session still drafts the builder's and the reviewers' instructions. No owner decision on B1-R1 or B1-S1 is recorded in the PR or the ledger | Reproducible from the first user turn of `44b92f67`, which points to `b6362862`'s `ar1-builder-pass1-fixes-brief.md`, and from this brief's path. I read the record and the code myself rather than relying on the brief's summary | Owner: record whether option (a) of B1-R1 is met, and whether the pass 1 reviews count as each role's first pass | Noted |
| B2-R6 | info | The gate-test implementer's brief (`ar1-gate-impl-pass1-brief.md`) exists only in the builder's temporary scratchpad. It is not retained with the evidence | If the temp folder is cleared, the written-brief condition of O141 can no longer be shown | Optional: keep the brief in `docs/evidence/auth-role-1/` | Noted |

**Row O141, for the `590f8650` implementer:** the conditions are met. I checked each one in the session transcript and in git.
- Fresh, not a fork: the subagent `a8150002db1da6084` file shows `agentType: general-purpose`, `parentUuid: null`, and a first turn that only points to a written brief.
- Model: every one of its 101 model entries is `claude-opus-5-5`.
- Brief: it exists, at the builder's scratchpad path (see B2-R6).
- Recorded in the build evidence: the ID, model and commit are all there.
- Test files only: `590f8650` changes only the three `auth_role1_g*_integration_test.go` files. `b7fd5805` changes no test file, and `113cb534` changes only the build-evidence file.
- Reviewer and Security Reviewer in other fresh sessions: met for this Reviewer pass. The Security Reviewer pass 2 is not yet recorded.

### Status of every pass 1 finding

| ID | Status after this pass |
| --- | --- |
| B1-S2 | Fixed for both mint paths and the principal (VERIFIED). The ForwardAuth residual is now B2-R1. The gate case does not cover the system-tenant non-`is_system` case (B2-R2) |
| B1-S4 / B1-R8 | Fixed (VERIFIED by probe: 404, no internal text; other errors go through `WriteProblemLogged`). No gate test (B2-R3) |
| B1-S6 | Fixed (read the comment) |
| B1-R2 | Gated: the `ForcedVictimSoftDeleteAndInsert` cases pass in my full run. I relied on the implementer's M9 and M10 and did not repeat them |
| B1-R3 | Gated: the non-422 case is now `t.Errorf`. I relied on the implementer's M11 |
| B1-S3 | Deliberately not done. The decision is sound (see the summary). Still the owner's call for a later plan |
| B1-R5 | Corrected in `d36b9f3c` |
| B1-R1, B1-S1 | Open (owner). See B2-R5 |
| B1-R11 | The hand-off hash check is now in the gate-test record. It stays UNCONFIRMED as to who edited the files before hashing, with no new evidence either way |
| B1-R4, B1-R6, B1-R7, B1-R9, B1-R10, B1-S5 | Noted. Nothing changed, and none of them blocks |

### Mutations and checks tried

Each mutation was applied with `sed` in my detached worktree, run, and restored with `git checkout`. `git status` and `git diff` were empty after each one, and after I deleted my scratch test.

| # | Mutation | Tests run | Result |
| --- | --- | --- | --- |
| Y1 | `GrantsInTenant`: `assignableAcrossTenants(...)` → `r.TenantID == userTenant \|\| r.TenantID == systemTenantID` (drops `is_system`) | `TestAuthRole1_(ARG1\|ARG2\|AssignRole\|AdminGuard\|TenantGuard)`, `ReservedRoleName`, in service, handler, store and middleware | **Survived** (B2-R2). The probe then shows the system plain role in login, impersonation and the principal |
| Y2 | `GenerateTokenPair`: `GrantsInTenant` → `IssuableInToken` | Same | **Survived** (B2-R2). The probe then shows the role and `<name>:read` in the login token |
| Y3 | Admin group `AddRole`: no 404 mapping (500 again) | Same | **Survived** (B2-R3) |
| Y4 | Admin user `AssignRole`: unknown role no longer 404 | Same | **Survived** (B2-R3) |
| Y5 | `GetUserPrincipal`: `!IsPlatformScopeName` filter removed | Same | Killed: `TestAuthRole1_ARG1_PrincipalFiltersByRow` fails |

Other checks:
- **Platform-scope read paths.** I listed every reader of `user_roles` and `group_roles` in non-test code: `GetByUser`, which feeds both mint paths and the principal; `GetUserPermissions`, which feeds the RBAC cache, ForwardAuth and `rbac_service`; `IssuedD98Roles` and `holdsSystemRole`, which already require a system `is_system` row; and `GetUserIDsBySystemRole`. Only `GetUserPermissions` is left without the R3 rule (B2-R1). ForwardAuth scopes its read to the token's tenant (`ScopeToTenantClaim`). The `/v1/rbac/*` routes are tenant-scoped.
- **Paths that must not change.** Normal login for own-tenant roles and system `is_system` rows is unchanged: the positive controls pass, and so do the AD-G1 and AD-G4 suites. ForwardAuth code is unchanged by the pass 1 fix. System roles still issue (`superadmin` → `admin:*`, `tenant-admin`). The one intended change for legacy rows is B2-R4.
- **404 mapping.** `ErrRoleNotFound` and `ErrGroupNotFound` are sentinels compared with `errors.Is`. The other `"role not found"` strings in `role_store.go` (lines 178 and 193) are on other paths and keep their mapping. Cross-tenant still answers 422.
- **CI logs** for run 40680286870, as described in the summary.

### Left open

- B2-R1 (material): code fix (a) or owner row (b).
- B2-R2 and B2-R3: implementer, low.
- B1-R1, B1-S1 and B2-R5: owner.
- The Security Reviewer pass 2 on this head.
- The S1 count (OD-2) and Authorization 2.
- I did not run `-race` locally; CI runs it.
- I did not repeat M1 to M11, and did not attack the deadlock paths beyond the delivered suite.
- Outside consumers of `X-Roles`, `roles` and `<name>:read`: still ASSUMED (AR-Q8, AR-Q16).

<details><summary>Brief for this pass (verbatim)</summary>

````markdown
You act in the role of **Reviewer** for the Tier A build review (lean operating guide 2A.5), final pass, of plan AUTH-ROLE-1 revision 3 in pull request 764. The owner started this session directly. You are fresh: you took no earlier pass on this change and authored none of the plan, implementation, tests, fixes or briefs. You review only; you do not change code, tests or plans, you start no other agent, and you do not merge.

**Head commit (frozen for this pass):** 113cb534cd86a897818c9a5c440a405cc41a9b61 (branch feat/auth-role-1). If the PR head has moved when you start, review this SHA anyway and say so.

**Workspace:** create your own detached worktree:
`git -C C:/Users/Daniel/Documents/Veridex-Platform fetch origin && git -C C:/Users/Daniel/Documents/Veridex-Platform worktree add --detach C:/Users/Daniel/AppData/Local/Temp/ar1rev2 113cb534cd86a897818c9a5c440a405cc41a9b61`
Remove it at the end (`git worktree remove --force`).

**Read (the packet):**
- AGENTS.md; docs/operating-guide.md Section 2A (steps 4 to 8); ledger row O141 in docs/evidence/gate-ledger.md.
- The frozen plan: docs/evidence/auth-role-1/plan.md (revision 3, approved at 943fb9c529b475912864c2cceb781aea9a07c180): R1 to R9, abuse cases, rollback, protected gates AR-G1 to AR-G3; the plan review records (plan-review-*.md), especially "Carried to the build".
- Evidence: build-evidence-2026-10-26.md (including "Pass 1 fixes"), gate-tests-2026-10-28.md, build-review-reviewer-pass1-2026-10-28.md, build-review-security-pass1-2026-10-28.md.
- The whole diff against main: `git diff $(git merge-base origin/main 113cb534)..113cb534`, and the pass 1 fix delta: `git diff d36b9f3c..113cb534` (b7fd5805 production, 590f8650 tests, 113cb534 evidence).
- PR 764 comments (`gh pr view 764 --comments`).

**Finding history:** read the two pass 1 records for the full tables. In short: B1-S2 (medium, cross-tenant legacy rows reach the impersonation token and the principal endpoint) is reported fixed in b7fd5805 with a gate case in 590f8650; B1-S4/B1-R8 (unknown IDs answered 500) fixed; B1-R2 and B1-R3 gated in 590f8650; B1-S6 comment fixed; B1-S3 deliberately not done (outside R1 to R9); B1-R1/B1-S1 (independence of pass 1) open for the owner.

**Your focus:**
- This is the final pass: judge the whole change, not only the delta. Does the build meet R1 to R9 and every carried item exactly, no more and no less? Is each pass 1 fix correct and complete, and is the B1-S3 decision sound?
- `store.GrantsInTenant`: does it close B1-S2 on every read path that runs under platform scope, and does it change any path that must not change (normal login, ForwardAuth, system roles)?
- The 404 mapping: correct for unknown group, role and user, with no internal error text, and no change to other status codes?
- Gate tests in 590f8650: do they test the real invariant as auth_app under FORCE RLS, with positive controls? Apply at least three mutations of your own beyond M1 to M11, run, restore exactly, and report.
- Row O141: do the 590f8650 implementer's recorded ID, model, brief and commit meet its conditions?
- Rollback and the joint AUTH-D98 + AUTH-ROLE-1 deploy: still safe?
- CI: two non-required jobs failed at 113cb534 (ForwardAuth binding, Temporal worker spread rule). Say whether either could be caused by this change.

**Local test stack (yours only; do not touch any other container):** in WSL docker, with the CI image digests from .github/workflows/auth-service.yml, names ar2revpg / ar2revredis / ar2revmail, ports 45532 (Postgres), 46479 (Redis), 41125 and 48125 (Mailpit SMTP and API). First check `docker ps` that the ports are free. Create the roles exactly as the workflow does and migrate as authuser (`go run ./cmd/migrate -up`). Run integration tests with `-tags integration -count=1 -p 1`, setting TEST_DATABASE_URL, TEST_APP_DATABASE_URL, TEST_OWNER_DATABASE_URL, TEST_DATABASE_ADMIN_URL, TEST_DATABASE_SCRATCH_BASE, TEST_REDIS_ADDR, TEST_MAILPIT_SMTP_PORT and TEST_MAILPIT_API to your ports. Remove your containers at the end. In Git Bash, set MSYS_NO_PATHCONV=1 for wsl commands that take paths.

**Limits:** no cluster access, no kubectl, no ssh, no secret reads, no pushes, no merges, no CI re-runs, no edits to any repository file other than local mutations you restore exactly. Do not read tenant data.

**Findings:** report every finding in this one pass with one severity (high, medium, low, info) as in standard Section 7. Only high or medium with a reproducible failure scenario is material. A finding you cannot reproduce is UNCONFIRMED. A finding about security, authorization or tenancy is at least medium.

**Verdict:** post it as a PR 764 comment (`gh pr comment 764 --body-file <file>`) giving: the role (Reviewer), "owner-started session" plus your session ID, the model, tier A, security-relevant: yes, the full head SHA, the verdict (APPROVE, APPROVE WITH FIXES or CHANGES REQUIRED), the findings table (ID prefix B2-R, severity, summary, failure scenario, fix asked, status), the status of every pass 1 finding, the mutations and checks tried with results, what you left open, and this brief word for word in a collapsed <details> block. Also write the same text to docs/evidence/auth-role-1/build-review-reviewer-pass2-2026-10-28.md in your worktree only, and tell the owner its path; do not commit it.

````

</details>
