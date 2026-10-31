# AUTH-D98-B annex (part of the plan, revision 1)

## 1. Event kinds and the wire mapping

The `kind` is informational. Consumers decide by epoch alone, so a wrong kind is never a security fault, and an unknown kind in the session variable falls back to `clearance_lowered`.

| Epoch-raising path | Source in Git (`VERIFIED` at `9ff53666`) | Kind |
| --- | --- | --- |
| Clearance or max-assignable level lowered | `ClearanceStore.SetForTarget` | `clearance_lowered` |
| Tenant-admin promotion resets both levels | migration 043 trigger | `clearance_lowered` |
| Department changed | migration 042 `trg_users_revocation_epoch` | `department_removed` |
| User leaves `active`, soft delete, SCIM deprovision | same trigger | `subject_disabled` |
| Tenant suspended or deleted (one event per user) | migration 042 `trg_tenants_revocation_epoch` | `subject_disabled` |
| Direct `user_roles` row deleted, role deleted (cascade), tenant-admin removed | migration 042 `trg_user_roles_revocation_epoch`, 043 | `role_removed` (new) |
| B5 remedy | annex 4 | `clearance_lowered` |
| AUTH-D98-C role paths | their own writes | `role_removed`, through the same trigger |

`auth_bump_revocation_epoch` gains an overload that takes the kind and sets a transaction-local variable, `auth.revocation_kind`, before its upsert. The trigger reads and clears it. The old two-argument function stays and calls the new one with no kind.

**Envelope to D98 event.** The outbox envelope (`packages/go/outbox/CONTRACT.md` section 5) wraps the event. The mapping is fixed:

| D98 field (`revocation.schema.json`) | From |
| --- | --- |
| `event_id` | envelope `id` (UUIDv7, the same value as `revocation_log.event_id`) |
| `tenant_id` | envelope `tenant_id` |
| `subject_id` | envelope `aggregate_id` |
| `kind`, `revocation_epoch`, `effective_at` | envelope `data` |

The Go registry declares aggregate `auth`, event type `revocation.v1`, and `data` fields `kind` (enum), `revocation_epoch` (int), `effective_at` (timestamp). It exists for `Registry.Subjects()` and the CI subject check; because the trigger writes the row, a test (`event_maps_to_schema`) feeds every trigger row through the registry's validator and the schema. This is a deliberate step away from "`Write` is the only supported write path" (CONTRACT section 2). The reason is that cascades and triggers raise the epoch where no Go code runs; the database repeats the shape checks.

## 2. Write paths and tables

- **`public.outbox`, `outbox_park_audit`, park functions:** migration 044, rendered by `outbox.RenderMigration(Roles{App: auth_app, Relay: auth_outbox_relay, Operator: auth_outbox_operator})`, committed as up and down files, never edited after release. Run as the table owner. CI runs `outbox.VerifyPrivileges` against migrations 044 and 045, so migration 031's bulk grants cannot reopen the table.
- **`revocation_log`** (migration 045): `event_id uuid primary key`, `tenant_id`, `subject_id`, `kind` (CHECK to the closed list), `revocation_epoch bigint`, `effective_at timestamptz`, `source` (`commit` or `stream`). Tenant-scoped like migration 042: RLS enabled and FORCEd, `tenant_isolation` and `platform_scope` policies, no bypass. `auth_app` gets INSERT and SELECT only (UPDATE and DELETE are revoked, `log_append_only`). It is the permanent local record of every revocation, so a restore can be compared with the stream at any age. It is dropped only with its tenant.
- **`user_clearances.review_required boolean not null default false`** (migration 045).
- **Emit trigger** (migration 045): `AFTER INSERT` (when `revocation_epoch > 0`) and `AFTER UPDATE OF revocation_epoch` (when it rose) on `user_clearances`, `FOR EACH ROW`, running as the invoker with a fixed `search_path` ending in `pg_temp` (as migration 043). It generates one `uuidv7()`, reads and clears the kind variable, saves `current_setting('app.current_tenant_id', true)`, sets it to the row's tenant (transaction-local), inserts the outbox row and the log row, and restores the saved value. If either insert fails, the whole write fails (fail closed).
- **Writers that reach it:** the paths in `auth-d98-claims/plan-annex.md` section 1, migration 043's reset, the B5 remedy, and `ClearanceStore.SetForTarget`'s upsert, which raises the epoch only when it lowers a level.

## 3. The restore and failover check

State per process: `gate` (closed at start), `lastOK`, `dirty`. One check runs at start, then every 10 s, and at once when a database connection-class error or a NATS reconnect sets `dirty`.

1. `T` := `max(effective_at)` of `revocation_log` (none: walk the whole stream).
2. Read the stream **first**: `last_by_subj` on the subject gives the last sequence `L`. No message: if `outbox` holds rows with `published_at` set (read with the relay pool), the stream was lost: close, alert `stream_lost`. Otherwise pass (a fresh deploy).
3. Read sequence 1 with `next_by_subj`. If the first retained sequence is not 1, close and alert `stream_truncated` (OD-B3).
4. Walk back from `L` by sequence while the message's publish time is at or after `T` minus 60 s. The 60 s margin covers relay reordering (events are not published in commit order; the relay publishes batches of 100 with up to 500 in flight). Collect each event's ID, tenant, subject and epoch.
5. `missing` := collected IDs not in `revocation_log`, in batches (`id = ANY($1)`).
6. `missing` empty: `lastOK := now`, `dirty := false`, `gate := open`. Done.
7. `missing` not empty: close, wait 2 s, repeat steps 1 to 5 once. Still not empty: run the annex 4 remedy for each affected subject, repeat once more, and open only if `missing` is empty.

Because every outbox row and log row commits with the change that raised the epoch, and a restore or a promoted lagging replica is a prefix of commit order, a stream event missing from the log means the database is behind the stream, for any restore age. Reading the stream first and the log second means an event seen in the stream always has a committed log row unless it was lost. A write before the check cannot hide a gap, because the test is by event ID, not by epoch value. A stale re-send of a restored row cannot overwrite anything, because the stream keeps every event.

The check keeps the IDs of the 60 s window in memory and reads only sequences newer than the last one it saw, so a burst of 10,000 events is not re-read every 10 s; it reads further back when `T` moves back (a restore), and a restart rebuilds the window with one walk. Clock skew between the database and NATS hosts is covered by the 60 s margin.

**Exchange may mint only if** `gate` is open, `now - lastOK <= 30 s`, `dirty` is false, and the subject's fresh `user_clearances` read shows `review_required = false`. A refusal returns a generic 4xx or 503 like the other C5 refusals. The check reads on the pool the writes use, which must point at the primary service (`UNKNOWN`: the deployed connection string is a secret and was not read; the drill uses the primary).

## 4. The remedy and its clearing

Per affected `(tenant_id, subject_id)`, in one transaction under platform scope, locking `users` `FOR UPDATE` and then `user_clearances` `FOR UPDATE` (the order of `SetForTarget`):

1. If the user's tenant is not the event's tenant, or the event's epoch is above 2^53 - 1 (consumers read JSON integers as doubles), do nothing to the user, log the event as `source='stream'`, and alert `forged_event`.
2. Insert the missing event IDs into `revocation_log` with `source='stream'`, so the next check sees them.
3. Set `review_required = true`. Set `revocation_epoch := GREATEST(revocation_epoch, highest missing epoch) + 1`. The emit trigger writes the new event.
4. Write an audit entry (subject, tenant, count and kinds of missing events), count it, and alert the owner. A subject with no `users` row is only logged.

It never changes a level, role, department or status, and it never strips an owner-granted role (PS24). It is idempotent, and pods that run it at the same moment are safe: the row locks serialize them and the second finds nothing missing.

**Clearing** goes through the existing clearance endpoints: the caller re-submits both levels and names the kinds of the missing events (the flag read returns them, so the admin sees what to re-apply: a department, a role, a deactivation). That is the explicit confirmation, and the flag clears with an audit entry. The C1 rules apply unchanged: a tenant admin cannot clear their own flag or another tenant admin's (that takes the platform path); a flagged user cannot clear their own. The restore report is the list of audit entries, grouped by tenant, for the owner to hand to tenant admins.

## 5. NATS declarations

Stream `services/nats-jetstream/declarations/streams/AUTH_REVOCATION.json`, in the form of `AUTHZ.json`:

```json
{
  "name": "AUTH_REVOCATION",
  "subjects": ["veridex.auth.revocation.v1"],
  "retention": "limits",
  "storage": "file",
  "num_replicas": 3,
  "max_age": 0,
  "max_bytes": 268435456,
  "duplicate_window": 120000000000,
  "discard": "new",
  "deny_delete": true,
  "deny_purge": true
}
```

The budget becomes 6.06 GiB + 256 MiB, under the validator's 8 GiB. `deny_delete` and `deny_purge` stop message deletion and purge through the API for every user (`DOCUMENTED`; the reconciler test must show the stream is created with them and that they hold). `allow_direct` stays off so reads use `$JS.API.STREAM.MSG.GET.*`.

User `declarations/users/auth-service.json`:

| Direction | Subjects |
| --- | --- |
| Publish | `veridex.auth.revocation.v1`; `$JS.API.STREAM.MSG.GET.AUTH_REVOCATION` |
| Subscribe | `_INBOX_auth-service.>` |

The validator's `allowedJSPublish` already admits the `MSG.GET` prefix. If the client library also needs `$JS.API.STREAM.INFO.AUTH_REVOCATION`, the build adds exactly that one subject to the allow-list and its refusal test; no wider right is added. `check-subjects` must pass with the registry's subject list. Its limit (it reads declared users only, so `gate14`, which is not declared, passes it) is why `gate14` is fixed separately (`gate14_restricted`). Network: a NATS ingress rule for `veridex-auth` pods named `auth-service` on 4222, and an `auth-service` egress rule to NATS on 4222 (`kubernetes/cluster/wave6-safeguards/veridex-messaging-netpol-10-nats.yaml`, `kubernetes/cluster/auth-safeguards/10-netpol-auth-service.yaml`).

## 6. Bypass and failure tests

Every test needs 0 accepted unless a rate is named. Gate tests are written by the independent implementer.

| Area | Tests |
| --- | --- |
| Emission | `epoch_rise_emits_once` (one case per path in annex 1, each with a positive control); `rollback_emits_nothing`; `direct_sql_writer_emits` (the ops and seed pattern, as the owner role); `trigger_tenant_scopes` (tenant, platform only, platform with another tenant set, unscoped: the write succeeds with the right row or fails whole, never half); `trigger_cannot_write_other_tenant`; `kind_variable_spoof` (junk value falls back to a valid kind); `log_append_only`; `log_rls` (0 cross-tenant rows under every scope); `outbox_direct_insert_other_tenant_refused`; `verify_privileges_after_044_045`; `trigger_restores_tenant_setting` |
| Contract | `event_maps_to_schema` (every trigger row through the registry and the schema); `payload_ids_only` (no free-text kind exists; fuzz); `role_removed_fixtures` (positive and negative); the v1 guard test still passes |
| NATS | `forged_publish_denied` (every other declared user and `gate14`: server refusal and no stored message); `stream_purge_denied`; `stream_delete_denied`; `msg_delete_denied`; `stream_update_denied_non_reconciler`; `auth_service_user_scope` (no other subject, no other stream, no consumer create or delete); `gate14_restricted`; `deny_flags_hold`; `check_subjects_ci` |
| Delivery | `relay_crash_windows` (the library's tests, re-run on this schema); `relay_reorders_publish`; `duplicate_event_idempotent`; `consumer_floor_refuses_old_token`; `consumer_never_lowers_floor`; `cross_tenant_event_ignored` (an event for tenant A naming a subject of tenant B changes no floor for B); `tenant_suspension_burst` (10,000 users) |
| Restore and failover | `restore_serves_nothing_before_check`; `restore_flags_exact_subjects` (the lost lowering's subject is flagged, a neighbour is served); `restore_older_than_sweep` (rows older than 7 days swept, the log still finds the gap); `failover_lagging_replica`; `failover_window_closed` (a connection error sets `dirty`; exchange refused until a check passes); `write_before_check_cannot_hide_gap`; `relay_replays_stale_outbox` (no overwrite, no false gap, no loop); `per_subject_gap_detected` (another subject's higher epoch hides nothing); `remedy_idempotent`; `remedy_concurrent_pods`; `restore_before_migration_045` (the log table is gone, so every subject with a stream event is flagged and listed); `remedy_never_touches_state` (levels, roles, department, status and owner-granted roles unchanged); `forged_event_other_tenant`; `forged_event_huge_epoch`; `stream_truncated_closes`; `stream_lost_closes`; `undetected_restore_closed` (no operator step anywhere) |
| Outage | `stale_check_closes` (30 s); `nats_down_at_start_closed_then_recovers`; `lowering_never_blocked_by_nats`; `feed_flag_false_refuses_exchange`; `login_unaffected_by_gate` |
| Clearing | `flag_clear_authority` (self, peer tenant admin, flagged user, cross-tenant: all refused; platform path for tenant admins); `exchange_refuses_flagged`; `clear_requires_both_levels_and_kinds` |
| Recovery | `revocation_restore_drill` (annex 7) |

## 7. The drill and the amendment of `restore-test-plan.md`

Run in an isolated runtime as `auth-d98-claims/restore-test-plan.md` does (separate namespace, no path to production clients, ingestion or the production object store, its own authorization, synthetic tenants only). Steps:

1. Seed: tenants `T1`, `T2`; users `U1` (internal, one department, `department-admin`), `U2`, `U3` (defaults), tenant admin `A1`. Exchange on, feed on, record the stream's last sequence.
2. Record restore point `R`. After `R`: lower `U1`; deactivate `U2`; lower `A1`. Wait until the relay has published all three (stream shows them, outbox shows `published_at`).
3. PITR the `auth` Cluster to `R` by the unit 51 method. Start the restored pods with exchange on and no change in Git.
4. Check, with no operator step: `POST /v1/token/exchange` is refused until the first check passes (record the time); then served for `U3`, refused for `U1`, `U2` and `A1`; each shows `review_required` and an epoch above its lost event; audit entries and alerts exist.
5. The restored database still shows the old levels (the effect is visible, not hidden); no level, role, department or status changed.
6. A tenant admin clears `U1` and `U2` by re-submitting levels; `A1` is cleared on the platform path. The exchanged token for `U1` carries an epoch above the lost event. The B4 fixture consumer, fed the stream, accepts it and refuses a token captured before the restore.
7. Failover: make one replica lag (a drill-only network policy on replication traffic), lower `U3` on the primary, wait for publication, promote the lagging replica. Exchange closes by itself within the connection-error path and `U3` is flagged.
8. Outage: stop NATS, restart a pod. Exchange stays closed and lowerings still commit; start NATS and exchange reopens without a change in Git.
9. D98's AD-G6 steps 3 to 6 (columns and constraints, RLS, values at `R`, epoch rule) hold on the restored data. Step 3 above is the restore itself (AD-G6 step 2).

**Pass rule:** every step passes, with command output, UTC time and identity retained in `docs/evidence/auth-d98-b/`. A token issued before step 4's first check, or for a flagged subject, fails the drill. Rollback: delete the isolated runtime.

**`restore-test-plan.md` (AD-G6 of plan AUTH-D98):** steps 2 to 6 stay and run in this drill. Step 1 (turning exchange off by hand) and steps 7 to 11 (the manual runbook) are replaced by steps 3 to 6 above. The amendment is a short note in the B-4 pull request that the Reviewer confirms; AD-G6 remains a gate of the merged plan AUTH-D98.

## 8. Consumer inventory (PR23)

| NATS user or consumer | Today (`VERIFIED`) | After B |
| --- | --- | --- |
| `reconciler` | Stream and consumer management, generated from declarations | Gains create, update and info for `AUTH_REVOCATION` by the generator |
| `deadletter-mover` | Reads `ADVISORIES`, publishes `veridex.deadletter.>` | Unchanged; `MSG.GET` entry added for the new stream by the generator's expansion |
| `gate14` | No permissions block: full rights in account `APP` | Allow-list from the Gate 14 harness's needs (read by the builder) or retired (OD-B4); never able to publish the subject or purge, delete or update a stream |
| `auth-service` | Does not exist | Publisher of one subject and by-sequence reader of one stream (annex 5) |
| Consumers of `AUTH_REVOCATION` | None | None declared by B. Ingestion declares its own durable consumer and passes the B4 contract test |

## 9. Interactions with AUTH-D98-C and other open work

For the sibling session writing C. Nothing here edits C.

1. **Revocation of an owner-granted role** must raise the epoch in the same transaction by writing `user_clearances` (through `auth_bump_revocation_epoch` with kind `role_removed`, or an upsert). B's trigger then emits and logs it. If C keeps epochs for the owner identity or for agent principals anywhere else, B's feed does not cover them; C must use `user_clearances` or amend the trigger in its own plan.
2. **B never writes roles.** A flagged holder of an owner-granted role is refused at exchange until reviewed; nothing is stripped. C decides who clears the owner identity's flag (a tenant admin cannot).
3. **Exchange order.** B adds the closed-gate and flag refusal before any role lookup; C adds role and actor claims after it. Both edit `internal/service/ingestion_exchange.go`, `clearance_store.go` and `cmd/server/main.go`.
4. **Floors for delegation.** C states which subjects' floors apply to a token with `act` (the principal's and the actor's). B's contract keys floors by `(tenant_id, sub)` only.
5. **Schemas.** B edits `revocation.schema.json` (one enum value); C edits `claims.schema.json`. The two files do not overlap.
6. **Migration numbers.** B 044 and 045; C from 046; the later pull request renumbers.
7. **Other plans:** `AUTH-SC-1` (PR 776) edits `auth-service.yml` and dependency handling, so B-0 merges in turn with it; `AUTH-ROLE-1` (PR 764) edits `go.mod` and handlers; `AUTH-ENT-1` (PR 779) adds sessions that sit on the separate Redis revocation list (migration 039), which this feed does not replace; ingestion D9 to D15 add their own outbox, NATS user and stream and render the same `nats.yaml`, so NATS pull requests merge one at a time.
