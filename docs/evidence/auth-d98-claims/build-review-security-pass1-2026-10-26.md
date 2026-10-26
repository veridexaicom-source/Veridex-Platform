# AUTH-D98 build review: Security Reviewer, first pass

- **PR:** 758, head `040adc724cf2a39a30a92351b550ff4f9db0d018`
- **Role:** Security Reviewer, a fresh session independent of the builder and the Reviewer (lean guide 2A.5)
- **Date:** 2026-10-26
- **Verdict:** APPROVE WITH FIXES. No privilege escalation or cross-tenant path found in what the PR adds.

## Findings

| ID | Severity | Finding | Builder action |
| --- | --- | --- | --- |
| S1 | Medium | Login grants `admin:*` to any role named `superadmin`, and `TenantAdminGuard` admits any `tenant-admin` claim, whichever tenant owns the row. A tenant role renamed before this PR (the hole it closes) would keep that power. Whether one exists is UNKNOWN. | See the fix record |
| S2 | Low | Go `TrimSpace` and SQL `btrim` normalize differently; zero-width and lookalike names are not reserved. No token effect. | See the fix record |
| S3 | Low | Nothing stops `AUDIENCE` (or the Temporal or workload audience) being set to `ingestion`, which would let ingestion tokens through `ValidateToken`. | See the fix record |
| S4 | Low | A system-tenant user (superadmin) can exchange for an ingestion token. | See the fix record |
| S5 | Low | `aud` and `jti` are optional in the schema (a disclosed deviation); IS-1 must require them. | See the fix record |
| S6 | Info | Migration 042 functions have no fixed `search_path`. | See the fix record |
| S7 | Info | No G4 case for department deletion; a tenant admin can lower a user above their own limit, and can grant `department-admin` to themselves; a `users.tenant_id` change would hide the row (no such path exists). | Recorded |
| S8 | Info | The PR changes `.github/`, so only the owner merges. | Recorded |

## Attacks tried and blocked

- **Roles:** reserved and D98 names on create, in every tenant and with case and whitespace variants; renames to reserved names (422); renaming the system `department-admin`; assigning approver roles on every path; D98 roles through groups; a tenant-owned `department-admin` row; cross-tenant grant and revoke.
- **Clearance:** raising above the granter's limit; `executive_only`; max above clearance (handler, store and CHECK); every platform-path refusal; levels set by create, invite, SCIM or SSO.
- **Exchange:** impersonation, service, ingestion, Temporal and actor tokens; wrong audience or token type; cut-off, inactive, deleted, mismatched-tenant, suspended-tenant and expired subjects; `exp` capped at 240 s and at the subject's `exp`; claims read fresh, none copied; ingestion tokens refused on every Auth Service route and in ForwardAuth; route absent while the flag is off.
- **RLS and migration 042:** cross-tenant read and write; in-scope mislabelling refused by the trigger; out-of-scope rows refused by RLS (42501); `ON CONFLICT` against an invisible row; epoch triggers bound by the writer's scope; epoch never falls; every lowering path raises it; the seed runs under FORCE RLS.

## Left open

- Whether any tenant-owned role already has a reserved name in production (S1). Checking needs an owner-authorized tenant-data read.
- A subject token can be exchanged repeatedly until its own `exp` (RFC 8693, by design); single use of the ingestion `jti` is ingestion's job (D16).
- PR41/PR45 (row O138) and OD-6 (row O139): accepted.
- The reviewer did not rerun the integration gate tests (no Docker); they passed in CI.
