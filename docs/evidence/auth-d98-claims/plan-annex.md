# AUTH-D98 annex (part of the plan, revision 3)

## 1. Write paths

Every path below raises `revocation_epoch` in the same transaction and writes one outbox event of the kind shown, and every role-write path is gated as C7 says.

| Path | Kind |
| --- | --- |
| Dedicated clearance endpoint, lowering `clearance_level` or `max_assignable_level` | `clearance_lowered` |
| Department change on any path: tenant-admin `UpdateUser`, admin user update, SCIM | `department_removed` |
| Role removal: user role, group role, a role deleted or renamed away from a D98 name | `role_removed` (new kind) |
| User deactivation, deletion, SCIM deprovision | `subject_disabled` |
| Tenant suspension (`revokeTenantAccessTx`): one event per affected user | `subject_disabled` |
| A restore replay (C10), per subject named after the restore point | The same kind as the replayed event |

Role-write paths gated by C7: tenant-admin user update, tenant-admin role create and rename, admin user role add, admin group role add, admin role create and rename, and SCIM.

## 2. Restore procedure

1. At every startup, read the restore marker (the database's system identifier and timeline) and the highest `revocation_epoch` in Postgres. Then read the last event in the revocation stream.
2. If the marker differs from the stored one, the stream's highest epoch is above Postgres's, or the stream cannot be read: keep exchange closed.
3. Replay every event after the restore point: set each named subject to `public`, no departments and no approver roles, and set its epoch above the stream's highest epoch.
4. Reopen exchange only when the replay is complete and 300 seconds have passed since the startup that detected the restore.
5. If the stream does not reach back to the restore point (7-day retention), keep exchange closed until the owner decides.
6. Store the new marker.

Lowerings acknowledged to an admin are always in the stream, because the acknowledgement waits for the event. A lowering lost before acknowledgement was never reported as done.

## 3. Bypass tests

Every test needs 0 accepted, unless a rate is named.

| Area | Tests |
| --- | --- |
| Self-service | `clearance_self_set`; `admin_update_new_fields` |
| Role escalation | `role_rename_to_approver`; `role_create_reserved_name`; `approver_role_grant` (by a tenant admin and by a plain superadmin, on every role-write path) |
| Owner pin and grant | `owner_grant_needs_mfa`; `grant_via_impersonated_owner`; `grant_via_delegated_or_service_token`; `owner_pin_codeowners` (a CI check that the C9 file is listed in CODEOWNERS) |
| Clearance | `clearance_above_granter`; `executive_only_grant_blocked`; `max_assignable_above_clearance` |
| Agents and delegation | `agent_caps`; `external_agent_in_chain`; `delegated_clearance_min`; `act_forged_actor`; `act_chain_complete`; `delegated_no_role`; `actor_cross_tenant`; `actor_not_permitted`; `actor_token_user_or_impersonation` |
| Exchange | `exchange_after_revocation`; `exchange_after_lowering` (the new token carries the lowered value); `exchange_after_logout`; `exchange_impersonation`; `exchange_service_token`; `reexchange_refused`; `exchange_cross_tenant`; `ingestion_ttl_cap`; `actor_type_spoof` |
| Revocation | `epoch_monotonic` (one case per row of section 1); `revocation_event_atomic` (kill points before and after commit, at least one delivery, no loss); `ack_waits_for_stream`; `forged_publish_denied`; `stream_purge_denied` |
| Tenancy | `rls_new_columns` (0 cross-tenant rows) |
| Restore | `restore_replays_lowering`; `undetected_restore_closed` (an ordinary pod start after a PITR keeps exchange closed); `stream_gap_stays_closed` |
| Contract | Positive and negative fixtures for both amended schemas, including every revocation kind |
