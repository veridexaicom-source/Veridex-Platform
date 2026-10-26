# AUTH-D98 annex (part of the plan, revision 9)

## 1. Write paths that raise the epoch

Each of these raises `revocation_epoch` in the same transaction:

- the dedicated clearance endpoint, when it lowers `clearance_level` or `max_assignable_level`;
- a department change on any path: tenant-admin `UpdateUser`, admin user update, SCIM;
- removal of a direct `user_roles` row, or deletion of a system role;
- user deactivation, deletion and SCIM deprovision;
- tenant suspension (`revokeTenantAccessTx`), with one rise per affected user;
- assignment of the system `tenant-admin` role, which also resets both levels to `public` (C1, revision 9).

The role-write paths gated by C6 are:

- tenant-admin user update;
- the tenant-admin `department-admin` grant endpoint;
- the platform admin endpoint that sets a tenant admin's levels;
- tenant-admin role create and rename;
- admin user role add;
- admin role create and rename;
- SCIM.

Group role adds and group membership changes cannot grant a D98 role, and `approver_via_group_membership` proves it.

## 2. Bypass tests

Every test needs 0 accepted, unless a rate is named.

| Area | Tests |
| --- | --- |
| Self-service | `clearance_self_set`; `admin_update_new_fields`; `create_paths_cannot_set_levels` (admin create, invite, SCIM create and patch, SSO account creation all store `public` and ignore any level or `actor_type`) |
| Role escalation | `role_rename_to_reserved` (including `superadmin`); `role_create_reserved_name`; `approver_role_grant` (by a tenant admin and by a plain superadmin, on every role-write path); `approver_via_group_membership`; `no_approver_role_in_any_token`; `preexisting_reserved_row_not_issued` (a tenant role named `department-admin` or an approver name, created before the deploy, is never issued; the check runs as `auth_app` under production RLS and blocks only that tenant); `reserved_count_without_platform_scope_fails_closed`; `reserved_block_lifts_after_rename`; `department_admin_cross_tenant_grant` |
| Clearance | `clearance_above_granter` (limited by the granter's `max_assignable_level`); `executive_only_grant_blocked`; `max_assignable_above_clearance`; `platform_clearance_set_limited` (no more than `internal`, audited, owner alerted); `platform_clearance_self_target_refused`; `platform_clearance_via_impersonation_or_service_refused`; `platform_clearance_target_not_tenant_admin_refused`; `platform_clearance_same_granter_refused`; `tenant_clearance_target_tenant_admin_refused` (self and peer); `tenant_clearance_promotion_race` (two connections, both orders, barrier-ordered: a tenant set racing a promotion never leaves a tenant admin with tenant-set levels; and the mirror case on the platform path, a demotion racing a platform set); `tenant_admin_promotion_resets_levels`, run as `auth_app` (`NOBYPASSRLS`, FORCE RLS), each case with a positive control: admin `AssignRole` under platform scope; a raw `INSERT INTO user_roles` under platform scope and under the target's tenant scope; `UPDATE user_roles SET role_id` to the system `tenant-admin` row; the bootstrap SQL pattern of the ops and seed scripts (as the owner role); remove then re-add (resets again); re-assigning a held role (`ON CONFLICT DO NOTHING`: no change, no epoch rise); a tenant-owned row named `tenant-admin` (not a promotion); a group-held `tenant-admin` (no reset, and still not treated as a tenant admin); an unreadable user (the assignment fails); the audit entry records the lowered levels; `migration_043_resets_existing_tenant_admins` |
| Exchange | `exchange_after_lowering` (the new token carries the lowered value); `exchange_after_logout`; `exchange_impersonation`; `exchange_service_token`; `reexchange_refused`; `exchange_with_actor_token_refused`; `exchange_cross_tenant`; `exchange_cutoffs_not_loaded`; `ingestion_ttl_cap` (240 s); `ingestion_exp_not_after_subject`; `actor_type_spoof` |
| Revocation | `epoch_monotonic` (one case per path in section 1) |
| Tenancy | `rls_new_columns` (0 cross-tenant rows) |
| Recovery | `restore_new_columns` (including: exchange stays off until the WORM comparison or the recorded review) |
| Contract | Positive and negative fixtures for the amended claims schema |

## 3. Earlier findings that move with the scope

**To AUTH-D98-B** (revocation feed, restore and failover check): PR1, PR10, PR11, PR12, PR19, PR21, PR24, PR25, PR27, PS4, PS7, PS11, PS14, PS15, PS16, PS17, PS23, PS24, PS26 and PR13 (the NATS manifests).

**To AUTH-D98-C** (owner roles and identity, signing key, agents, delegation, grant MFA): PR4, PR17, PR20, PR22, PR26, PR28, PR30, PS1, PS3, PS8 (allow-list part), PS12, PS13, PS18, PS20, PS21, PS22 and PS25.

**Kept and resolved (revisions 5 to 8):** PR32 to PR39, PR41 to PR44, PS27 to PS34, and PR2, PR3, PR5, PR6, PR7, PR14, PR15, PR16, PR29, PR31, PS2, PS5, PS6, PS8 (services get `public`), PS9, PS10 and PS19.

**Low and info findings left open:** PR8 and PR23 (moved with NATS), PR9, PR18 and PR40 (length).
