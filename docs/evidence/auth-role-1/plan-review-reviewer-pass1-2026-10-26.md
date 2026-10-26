# AUTH-ROLE-1 plan review: Reviewer, pass 1

- **PR:** 763, plan commit `46b0a3c24a50d5a82767e5ddd33591aecb71fc0b` (revision 1)
- **Role:** Reviewer, a fresh session, not the author (lean guide 2A.2)
- **Date:** 2026-10-26
- **Verdict:** CHANGES REQUIRED (AR-P1 to AR-P3 medium). R1, R3, R4, R6 and R8 are sound.

## Findings

| ID | Severity | Finding |
| --- | --- | --- |
| AR-P1 | Medium | R5 breaks AUTH-D98 gate AD-G4's `system_role_deletion` case (it deletes an `is_system` role and expects 204); the builder may not edit it, and the plan gives the implementer no instruction. |
| AR-P2 | Medium | R7's lock-order fix is incomplete: a user committed between the lock and the upsert escapes the lock; bulk writers (department deletion, role-delete cascade) take compatible locks and write epochs in another order, so deadlocks remain, and the planned test covers only `SetForTarget`. |
| AR-P3 | Medium | "Re-creates migration 042's functions" could undo 043's lock fix in `auth_user_roles_epoch_trigger`; AR-G3 checks only `search_path`. |
| AR-P4 | Low | R5's enforcement point and paths are unstated; a database trigger would break down migrations and fixture cleanup. Today a superadmin can delete version-1 system roles. |
| AR-P5 | Low | ASCII-only names refuse legitimate names; the rule should apply only to new or changed names. |
| AR-P6 | Low | Admin role assignment accepts any tenant's role; API keys store free-form `admin:` scopes (no in-repo verifier). |
| AR-P7 | Low | The abuse case should name both mint paths. |
| AR-P8 | Info | Deploy wording; map only the users foreign key to 404; new tenants' `user` role is not `is_system`; hitl's rules UNKNOWN; `TOKEN_TTL` deployed value unchecked. |

## Attacks tried

Every plan claim checked against the code (VERIFIED); other name or scope checks in the service (none missed in-repo; `user:*` from a tenant row named `user` is intended); seeds and fixtures with `:`, `admin` or non-ASCII names (none); the R9-1 fix against `SetForTarget` (fixed) and other paths (AR-P2); system-role rename and delete paths (AR-P1, AR-P4); rollback; owning layer, tier and length (correct).
