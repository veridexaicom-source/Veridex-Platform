# AUTH-D98 revision 9 plan review: Reviewer, pass 1

- **PR:** 760, plan commit `bbbe222a33c69968511c8d76d5007984386071fc`
- **Role:** Reviewer, a fresh session, not the author (lean guide 2A.2)
- **Date:** 2026-10-26
- **Verdict:** APPROVE WITH FIXES. The rule is right and in the right layer; P1 and P2 are needed for the plan's claim to hold.

## Findings

| ID | Severity | Finding | Fix asked |
| --- | --- | --- | --- |
| P1 | Medium | `SetTenantClearance` checks `tenant-admin` outside the `Set` transaction, so a promotion that commits between the check and the write leaves a tenant admin with tenant-set levels (the R1 outcome; security review T2). | Run the refusal inside the write transaction after the user row is locked (`FOR UPDATE` conflicts with the `FOR KEY SHARE` the `user_roles` insert takes); test `tenant_clearance_promotion_race`, both orders. |
| P2 | Medium | 042 and the revision 8 image are merged; nothing stops a deploy with 042 but not 043, and 043 does nothing for tenant admins who already carry levels. | A deploy precondition (never 042 without 043), or a one-time reset in 043 of every current system `tenant-admin` holder; say which and test it. |
| P3 | Low | The plan does not name the mechanism; an application-level reset would miss the direct-SQL writers (ops scripts, seed scripts, the data harness, manual SQL). | Name an AFTER INSERT OR UPDATE trigger on `user_roles` matching the system role by identity; state that group roles are not promotions. |
| P4 | Low | `tenant_admin_promotion_resets_levels` "on each role-write path" is partly vacuous: only admin `AssignRole` and direct SQL can assign `tenant-admin`. | Name the cases (admin assign, raw insert under platform and tenant scope, `UPDATE ... SET role_id`, bootstrap SQL, remove and re-add, held-role re-assign, tenant-owned row, group-held role), each with a positive control, as `auth_app` under FORCE. |
| P5 | Info | Demote and re-promote wipes platform-set levels (fail-safe, unstated); the platform path has the mirror race (alerted). | State it; apply the P1 lock to both endpoints. |

## Attacks tried

Promotion paths in code (only admin `AssignRole` assigns `tenant-admin`); direct SQL and ops scripts (caught by a trigger); a trigger under FORCE RLS as invoker (achievable, same transaction); role renames into or out of `tenant-admin` (refused by the API); groups (never reach tokens); `ON CONFLICT DO NOTHING` re-assignment (a row trigger does not fire); interaction with the `user_roles` DELETE trigger and the epoch (no conflict); promote-then-platform-set (works); concurrent set during promotion (open, P1); 042-before-043 deploy (open, P2); factual claims against the code (match); tier and layer (correct); rollback (consistent).
