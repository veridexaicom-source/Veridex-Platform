# AUTH-D98 build review: Reviewer, first pass

- **PR:** 758, head `040adc724cf2a39a30a92351b550ff4f9db0d018`
- **Role:** Reviewer, a fresh session independent of the builder (lean guide 2A.5)
- **Date:** 2026-10-26
- **Verdict:** CHANGES REQUIRED (R1 to R3 block). Otherwise the build matches C1 to C7 closely, and the gate tests are substantive, not vacuous.

## Findings

| ID | Severity | Finding |
| --- | --- | --- |
| R1 | Medium, blocking | `SetTenantClearance` does not refuse a target that holds `tenant-admin`, so one tenant admin can set another's levels (up to `internal`) without the platform path's owner alert. Variant: set a plain user's levels, then the user is promoted to tenant admin. |
| R2 | Medium, blocking | Every commit has the same author; nothing lets an approver check that the gate-test implementer was independent (2A.4). Record its session and model, and whether it was a subagent of the builder session. |
| R3 | Medium, blocking until recorded | The owner alert that O138 relies on does not exist yet, and the clearance endpoints are not behind the flag. Make the alert rule a hard precondition of the deploy, or gate the route. Consider a synchronous audit write for the `owner_alert` entry. |
| R4 | Medium, unconfirmed (2A.6), non-blocking | `aud` and `jti` optional in the schema: safe today, but IS-1 must require them, and no owner record accepts the deviation from C7. Owner: planner; expiry: before IS-1 is built. |
| R5 | Low | The AD-G1 `fails_closed_without_tenant_scope` case passes before the reserved-name count runs. |
| R6 | Low | Deviation 3 drops C6's per-tenant report; SQL `btrim` and Go `TrimSpace` normalize differently. |
| R7 | Low | The rollback note says a reverted image ignores the new table, but the epoch triggers keep writing to it. |
| R8 | Low | The restore runbook says the restore test "shows" the restore works, but AD-G6 has not run. |
| R9 | Low | The granter's limit is read outside the write transaction; exchange reads are not one snapshot. |
| R10 | Info | Gate tests rebuild the router chains rather than calling `router.New`; production wiring was checked by inspection. |

## Checks that found nothing

- Local `go build`, `go vet` (with and without the integration tag) and unit tests pass.
- Every C5 exchange refusal; `exp` cap; claims read fresh; error mapping.
- Migration 042 is expand-only, its seed runs under FORCE RLS, its CHECKs exist, its triggers are sound under FORCE RLS and RI cascades, the tenant-check trigger at `040adc72` is sound, and every annex section 1 lowering path fires a trigger.
- C6 roles: create, rename and assign refusals; issuance only from direct system rows; the `department-admin` grant is tenant-checked.
- Platform path refusals and the `internal` cap.
- Gate tests run as `auth_app`, name their mutations, and were not edited by the builder after `42377f9e`.
- The CI change is timeouts only; rollback uses the flag and never `migrate -down`; AD-G6 is honestly NOT RUN.
