# AUTH-D98 build review: Security Reviewer, final pass

- **PR:** 758, head `2eedd003da75356d22ae357120ab39a18f42c224`
- **Role:** Security Reviewer, final full-context pass, in a fresh session independent of the builder, the Reviewer and the earlier reviewers (lean guide 2A.5)
- **Date:** 2026-10-26
- **Verdict:** APPROVE. No new privilege-escalation or cross-tenant path in this PR; every first-pass S finding is closed or honestly recorded open.

## S1 to S8

| ID | Status |
| --- | --- |
| S1 | Closed for tokens: `IssuableInToken` filters login and impersonation roles, case and whitespace variants included; group roles never reach tokens. Open: whether a reserved-name tenant row exists in production (owner-authorized read). |
| S2 | Closed for tokens; zero-width and lookalike names open and recorded. Count errors fail closed. |
| S3 | Closed. jwx compares audiences exactly, so case variants are harmless. |
| S4 | Closed, including a system subject that claims another tenant. |
| S5 | Open; the owner decides (2A.3). |
| S6 | Closed: SECURITY INVOKER functions, no schema before `public`, CHECK still valid. |
| S7, S8 | Recorded. |

## New findings

- **T1 (low, older than this PR, not blocking):** `token_service.go:455-458` gives any other role name the scope `<name>:read`, and `middleware/admin.go:21` admits any scope starting with `admin:`. A tenant admin can create a role named `admin`; if a superadmin assigns it (the only assignment path), its holder passes `AdminGuard` and reaches every tenant through `/v1/admin/*`. Fix in its own security-path change: `AdminGuard` requires exactly `admin:*`, or no derived scope may start with `admin:` unless it comes from the system superadmin row.
- **T2 (info):** the tenant-admin check and the level write are separate steps; a promotion in between gives the same outcome as the open R1 remainder.
- **T3 (info, older):** `GetUserIDsByRoleName` matches `tenant-admin` by name only; a pre-existing tenant row with that name would receive hitl escalation notifications (a notification leak, no access).

## Attacks tried and blocked

Tenant rows with reserved names (exact, mixed case, whitespace) in both token paths; roles through groups; system-tenant rows without `is_system`; names from SCIM and default-role provisioning; ForwardAuth and RBAC role checks (they read token claims); the tenant-admin target refusal under RLS and on database error; the `department-admin` endpoints; system-tenant exchange; audience variants; reserved-name count errors and scope; migration 042 functions; and the original exchange, RLS, trigger and role surfaces for regressions.

## Left open

S1's production check, S2's lookalike names, S5 (owner), the R1 remainder and T2, T1 (its own fix), the R3 deploy precondition. Integration suites not rerun (CI passed them).
