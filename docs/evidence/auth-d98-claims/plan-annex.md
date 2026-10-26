# AUTH-D98 annex (part of the plan, revision 4)

## 1. Write paths

Every path below raises `revocation_epoch` in the same transaction and writes one outbox event of the kind shown, and every role-write path is gated as C7 says.

| Path | Kind |
| --- | --- |
| Dedicated clearance endpoint, lowering `clearance_level` or `max_assignable_level` | `clearance_lowered` |
| Department change on any path: tenant-admin `UpdateUser`, admin user update, SCIM | `department_removed` |
| Role removal: a direct `user_roles` row removed, or a system role deleted (group roles never count as D98 roles) | `role_removed` (new kind) |
| User deactivation, deletion, SCIM deprovision | `subject_disabled` |
| Tenant suspension (`revokeTenantAccessTx`): one event per affected user | `subject_disabled` |
| A gap found by the C10 check, per affected subject | `subject_disabled` (most restrictive state) |

Role-write paths gated by C7: tenant-admin user update, tenant-admin role create and rename, admin user role add, admin role create and rename, and SCIM. Group role adds and group membership changes cannot grant a D98 role, so they are not gated for D98, and `approver_via_group_membership` proves it.

## 2. Revocation check (restore and failover)

1. The check runs at every startup, after every database reconnect, and every 60 seconds.
2. For each subject, read the last event for that subject from the stream (one subject per user; the stream keeps the last event per subject) and the subject's `revocation_epoch` in Postgres.
3. If the stream's epoch is higher, the lowering was lost in a restore or failover. Set the subject to `public`, no departments and no approver roles; raise its epoch above the stream's; notify its tenant admins and the owner.
4. Exchange stays closed until the first full check after the last database connection completes, and whenever the stream cannot be read.
5. If the stream does not reach back far enough (7-day retention, older than the oldest backup in use), exchange stays closed until the owner decides.
6. A failover or restore that lost no lowering finds no gap and demotes nobody.

Lowerings acknowledged to an admin are always in the stream, because the acknowledgement waits for the event. A lowering not stored within 60 seconds shows "failed, redo" and alerts the owner. A lowering lost together with its outbox row before the relay sent it is residual risk R-1 (OD-6).

## 3. Bypass tests

Every test needs 0 accepted, unless a rate is named.

| Area | Tests |
| --- | --- |
| Self-service | `clearance_self_set`; `admin_update_new_fields` |
| Role escalation | `role_rename_to_approver`; `role_create_reserved_name`; `approver_role_grant` (by a tenant admin and by a plain superadmin, on every role-write path); `approver_via_group_membership` |
| Owner pin and grant | `owner_grant_needs_mfa`; `mfa_assertion_replay_or_rebind` (a replayed or re-bound assertion, TOTP and recovery codes are refused); `grant_via_impersonated_owner`; `grant_via_delegated_or_service_token`; `c9_unsigned_or_changed_refused`; `c9_key_swap_refused` (a new key without a rotation statement signed by the current key) |
| Clearance | `clearance_above_granter`; `executive_only_grant_blocked`; `max_assignable_above_clearance` |
| Agents and delegation | `agent_caps`; `external_agent_in_chain`; `delegated_clearance_min`; `act_forged_actor`; `act_chain_complete`; `delegated_no_role`; `actor_cross_tenant`; `actor_not_permitted`; `actor_token_user_or_impersonation` |
| Exchange | `exchange_after_revocation`; `exchange_after_lowering` (the new token carries the lowered value); `exchange_after_logout`; `exchange_impersonation`; `exchange_service_token`; `reexchange_refused`; `exchange_cross_tenant`; `ingestion_ttl_cap`; `actor_type_spoof` |
| Revocation | `epoch_monotonic` (one case per row of section 1); `revocation_event_atomic` (kill points before and after commit, at least one delivery, no loss); `ack_waits_for_stream`; `pending_times_out_and_alerts`; `forged_publish_denied`; `stream_purge_denied` |
| Tenancy | `rls_new_columns` (0 cross-tenant rows) |
| Restore and failover | `restore_replays_lowering`; `undetected_restore_closed` (an ordinary pod start after a PITR keeps exchange closed until the check completes); `per_subject_gap_detected`; `failover_not_mass_demotion`; `pending_lowering_after_restore_surfaced`; `stream_gap_stays_closed` |
| Contract | Positive and negative fixtures for both amended schemas, including every revocation kind |
