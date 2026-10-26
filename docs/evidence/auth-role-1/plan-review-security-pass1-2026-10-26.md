# AUTH-ROLE-1 plan review: Security Reviewer, pass 1

- **PR:** 763, plan commit `46b0a3c24a50d5a82767e5ddd33591aecb71fc0b` (revision 1)
- **Role:** Security Reviewer, a fresh session separate from the author and the Reviewer (lean guide 2A.2)
- **Date:** 2026-10-26
- **Verdict:** APPROVE WITH FIXES. No high finding; R1 to R8 close T1, F1, T3, the seed-script match and T9-1 to T9-4.

## Findings

| ID | Severity | Finding | Fix asked |
| --- | --- | --- | --- |
| AR-Q1 | Medium | R7's "cannot deadlock" is too broad: `FOR KEY SHARE` blocks only `FOR UPDATE` holders, so a role-delete cascade or a user deactivation can still deadlock with a suspension (40P01), leaving the tenant active until a retry. | Narrow the claim or lock `FOR NO KEY UPDATE`; write `user_clearances` in `user_id` order; test cascade and deactivation against suspension; retry 40P01 once on suspension, or state the operator retries. |
| AR-Q2 | Medium | The plan does not say whether `admin` names join `reservedRoleNames`. If they do, `ReservedNameRoleCount` blocks a tenant's ingestion exchange; if not, the principal endpoint still reports them. | A separate platform-scope-name predicate for the issuance skip and R2; state what R3 filters; tie to S1. |
| AR-Q3 | Medium | ForwardAuth's `X-Roles` is `<resource_type>:<action>`, and tenant-admin permission create does not validate them, so `admin`/`*` yields `admin:*` in `X-Roles`; role names also collide with issued scope prefixes (`service:`, `processing-authorization:`). No in-repo consumer trusts these (VERIFIED); outside backends UNKNOWN. | Refuse such permission values and every issued-scope prefix, or put ForwardAuth and permissions under Left out with a stated contract and an owner risk. |
| AR-Q4 | Low | The script fix should not depend on a psql variable and should fail closed. | Literal system-tenant and `is_system` match; `ON_ERROR_STOP` and a row-count check. |
| AR-Q5 | Low | R5's enforcement point and recovery path are unstated; today `DELETE /v1/admin/roles/{id}` can delete the version-1 system `superadmin` and lock out every platform admin (VERIFIED). `is_system` also covers each tenant's `user` role. | Enforce in `RoleStore.Update` and `Delete`; say whether a database trigger is added; recovery is a forward migration. |
| AR-Q6 | Low | S1 should count every R2 class and confirm the system rows exist; R2 refuses accented names, a product effect for the owner. | Widen S1; add an owner decision. |
| AR-Q7 | Info | `AdminGuard` checks every request, so loss of access is immediate at deploy; the 15-minute window applies only to outside services. | Reword the blast radius. |
| AR-Q8 | Info | R3 closes F1 only if hitl's name set matches `reservedRoleNames` (ASSUMED). | Record it. |
| AR-Q9 | Info | "Before AUTH-D98" is not possible (main holds both); "with" is safe. An image rollback reopens T1 and T9-4. | State both. |

## Attacks tried and blocked (after the plan is built)

Tenant roles named `admin` variants (a derived scope always ends `:read`); `superadmin` lookalikes; group roles; refresh tokens; impersonation tokens; service, workload, Temporal and ingestion tokens; the internal API key; `TenantAdminGuard` and RBAC checks; SCIM, SSO and bulk import (no role assignment); tenant admins (no assignment path); user API keys (no authenticating middleware); spoofed ForwardAuth headers (stripped); version tricks on R5; R6; R8; 044's `search_path`; no control weakened.

## Left open

Outside consumers of `X-Roles`, `roles[]` and prefix scopes (UNKNOWN); S1 (owner authorization); direct SQL as `auth_app` (trust boundary). OD-1: accept. OD-2: yes, with the wider S1.
