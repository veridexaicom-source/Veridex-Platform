# AUTH-D98-C annex (part of the plan, revision 1)

## 1. The pin file and how it is checked

`owner-pin.json`, UTF-8, at most 64 KiB, at most 200 entries, unknown fields refused. Detached signature `owner-pin.json.sig`, namespace `veridex-owner-pin@v1`, made with a hardware-held key that needs a touch (recommended: an SSH signature from an `sk` key; the format is a build choice if it verifies offline in Go and in Python). Both files sit in `kubernetes/applications/auth-service/owner-pin/` and reach the pod as a read-only ConfigMap mount.

| Field | Rule |
| --- | --- |
| `version`, `serial`, `issued_at` | `version` is 1. `serial` is an integer at least 1 and strictly above the one on `origin/main`. `issued_at` is UTC |
| `role_grants[]` | `grant_id` (UUID, never reused), `tenant_id`, `user_id`, `role` (only `scan-exception-approver`), `not_after` (at most `issued_at` plus 366 days), `ref` (at most 80 characters, a pull request or ledger ID, no names) |
| `tenant_admin_levels[]` | `grant_id`, `tenant_id`, `user_id`, `clearance_level` (at most `restricted`), `max_assignable_level` (at most `clearance_level`), `not_after` |
| `services[]` | `service` (the name `MintServiceToken` uses), `workload` (`namespace/serviceaccount`), `max_level` (default `public`), `tenants` (tenant IDs; `["*"]` only when `max_level` is `public`), `act_for`, `not_after` |
| `agents[]` | `agent_id` (UUID), `tenant_id`, `workload`, `model_locality` (`in_cluster` or `external`), `clearance_level` (`internal` at most when `external`; never above `restricted`), `department_id` or null, `act_for`, `not_after` |

**Load order:** size, then the signature (the signature blob carries the public key; its SHA-256 fingerprint must be in `OWNER_PIN_KEY_FPRS`), then the content rules, then `serial` at least the highest applied in this process or recorded in `owner_grants.file_serial`. Any failure keeps the last good file and raises `auth_owner_pin_load_failures_total`. A swap is atomic. Entries whose `tenant_id` does not match the user's own tenant are skipped and reported, never applied.

**Rotation:** (1) the owner-merged anchor change lists the new fingerprint beside the old; (2) the next file is signed with the new key; (3) a later owner-merged change drops the old fingerprint. **Key loss:** privileged changes stop (safe). The owner makes a new key and an owner-merged anchor change with a new custody ledger row. The anchor is not derived from the old key, so recovery needs nothing from it.

**`scripts/check-owner-pin.py`** (owner-merged; wired into the required job "Fast validations" by an owner-merged `ci.yml` edit; it runs from the base branch's copy, as the lane check does): the three anchors agree; the signature verifies; the content rules hold; `serial` rises; and a plain-language summary of grants, levels and principals added and removed goes to the job summary, so the owner can compare it with what they signed. It cannot stop a pull request that edits the check itself; that is the owner-only merge of `scripts/check-*` (residual R-1).

## 2. Write paths

The reconciler writes `owner_grants`, the owner role's `user_roles` row, `user_clearances` (tenant admins only), `principal_epochs`, an audit entry per applied serial (counts) and per grant change (IDs), and the metrics `auth_owner_pin_serial`, `auth_owner_pin_info{fingerprint}` and `auth_owner_pin_load_failures_total`. It touches nothing the file does not name.

Each of these lowers access and raises `revocation_epoch` in the same transaction (042's function for users, `principal_epochs` for agents and services):

- a role grant removed from the file, or past `not_after` (revoked within 60 seconds; issuance stops at `not_after` at once);
- a superadmin removing an owner-granted role (the existing DELETE route; a new `AFTER DELETE` trigger marks the grant revoked and the reconciler never re-adds it);
- an owner-role holder who is assigned `tenant-admin` (the grant is revoked and the row removed);
- a tenant admin's levels lowered, expired or dropped from the file (reset to `public` and `public`);
- a tenant ceiling lowered: every user of that tenant whose stored level is above the new ceiling;
- an agent removed, expired, lowered or with `act_for` turned off; a service removed, lowered, with a tenant dropped, or with `act_for` turned off.

**Not a write path:** no HTTP route grants an owner role, sets a level above `internal`, or creates a principal. The existing generic role assignment keeps refusing approver names; the removed route is `PUT /v1/admin/users/{id}/ingestion-clearance`.

**Gap named for plan B:** when the pin turns unverifiable or off, every holder is lowered in effect without a database write, so no epoch rises. Tokens live at most 240 seconds.

## 3. Bypass tests

Every test needs 0 accepted. Integration tests run against the production schema as `auth_app` under FORCE RLS, each with a positive control, and each protected gate has a mutation test.

| Gate | Tests |
| --- | --- |
| ADC-G1 pin | `pin_unsigned_refused`; `pin_wrong_key_refused` (valid signature, key not anchored); `pin_key_swap_refused` (anchor and file changed together in one pull request: the check fails, and a runtime with the old anchor refuses); `pin_serial_rollback_refused` (an older validly signed file); `pin_unknown_field_oversize_malformed_refused`; `pin_bad_update_keeps_last_good` (and alerts); `pin_missing_at_start_owner_state_off` (ordinary login unaffected); `pin_no_tofu` (empty database plus a swapped key is refused, and no table is ever written with a key); `pin_entry_tenant_mismatch_skipped`; `pin_expired_entry_not_issued`; `check_owner_pin_ci` (the check fails each of: unsigned change, anchor mismatch, serial not rising) |
| ADC-G2 roles and levels | `owner_role_only_reconciler_writes` (generic admin assign, group add, SCIM, tenant admin, raw `INSERT` as `auth_app`: refused); `owner_role_planted_row_not_issued` (row and grant both planted, grant not in the file); `owner_role_not_in_access_impersonation_principal_xroles`; `owner_role_grantee_rules` (system-tenant user, tenant-admin holder, inactive, deleted, agent or service subject: refused; a later `tenant-admin` assignment revokes); `owner_role_removal_sticks` (superadmin delete is not re-added; a new `grant_id` grants again); `owner_role_expiry`; `levels_only_reconciler_above_internal`; `level_above_ceiling_not_issued` (planted level); `no_pin_all_capped_internal`; `levels_target_not_tenant_admin_skipped`; `levels_executive_only_refused`; `levels_cap_restricted`; `platform_clearance_route_gone` (every token type, a superadmin included); `route_inventory_no_online_grant` (every registered route, every token type: none writes an owner role, a level above `internal` or a principal); `reconcile_vs_promotion_race` (two connections, both orders, barrier-ordered, as for 043); `tenant_admin_cannot_exceed_own_max` and `tenant_admin_promotion_resets_levels` (existing, kept) |
| ADC-G3 principals and delegation | `workload_unknown_wrong_audience_expired_refused`; `workload_user_or_service_api_token_refused`; `service_above_public_needs_tenant_list`; `agent_external_capped_internal`; `agent_never_holds_role`; `agent_immutable_fields_refused_whole`; `act_forged_in_request_ignored_or_refused`; `act_depth_one`; `delegated_clearance_is_minimum`; `external_agent_in_chain_caps_internal` (subject at `restricted`); `delegated_roles_empty`; `delegated_departments_intersection`; `actor_cross_tenant`; `actor_not_act_for`; `actor_token_wrong_type` (user, impersonation, ingestion, service); `subject_service_or_ingestion_refused`; `delegated_exp_is_minimum`; `workload_and_delegation_flags_off`; positive and negative `act` fixtures |
| ADC-G4 epoch | `epoch_monotonic_on_every_c_lowering` (one case per bullet of section 2, including a reconcile retry after a failure) |
| ADC-G5 tenancy | `rls_owner_grants_principal_epochs` (0 cross-tenant rows as `auth_app`) |
| ADC-G6 recovery | `restore_pin_reconcile` |
| ADC-G7 passkeys | `privileged_passkey_register_needs_assertion` (a stolen access token with valid TOTP cannot add a key; user verification required; the assertion is single use, 2 minutes, bound to the user and the action; a replay is refused); `privileged_passkey_delete_needs_assertion`; `privileged_first_credential_needs_fresh_totp`; `privilege_checked_between_begin_and_finish`; `nonprivileged_unchanged` (control) |

## 4. Finding map

| Finding | Closed by | Note |
| --- | --- | --- |
| PR4 (who grants each approver role) | P3, OD-3 | The owner's signature grants `scan-exception-approver`. The other two are not seeded and not grantable |
| PR17 (service allow-list has no owner or merge rule) | P1, P5 | The list is in the signed file; no change without the owner's signature |
| PR20, PS18 (CODEOWNERS enforces nothing) | P1 | `VERIFIED` today. The control is the signature and runtime check, not review: `pin_unsigned_refused`, `check_owner_pin_ci` |
| PR22 (external agent credential is a new secret) | P5 | Left out: workload identity only, no new secret |
| PR26, PS21 (trust on first use) | P1 | Out-of-band anchor, `pin_no_tofu`, no runtime-written key |
| PR28 (refusing to start crash-loops pods) | P1 | Last good file kept; start with none runs with owner state off |
| PR30 (adding a passkey to the owner account) | P7; moot for the owner | The owner is a key, not an account. Role holders are covered by P7 |
| PS1 (external agent exchanges a high-clearance user's token) | P6 | Minimum over the chain, external cap, actor authenticates with its own token, `act` built only from verified tokens |
| PS3 (platform owner undefined) | P1, P3, P4 | The owner is the anchored key. No route grants, so a plain superadmin has nothing to try: `route_inventory_no_online_grant` |
| PS8, allow-list part (service clearance) | P5 | In the signed file; default `public`; a tenant list is required above `public` |
| PS12 (pin in agent-mergeable path; refusals on the grant path; step-up) | P1, OD-7 | No grant path exists, so there is nothing to refuse and no step-up to define. The pin and verifier paths go to OD-7 |
| PS13 (actor tenant and right to act) | P5, P6 | Tenant equality, `act_for`, own projected token, wrong token types refused |
| PS20 (TOTP replay; grant not bound by the factor) | Closed by design (OD-1) | No grant rests on TOTP or any online factor. It returns if the owner picks option B (section 7) |
| PS22 (verifier in an agent-mergeable path) | P1, OD-7, R-1 | Lane exclusion by an owner-merged change; the residual is stated |
| PS25 (a stolen token adds an attacker's passkey) | P7 | C owns it (section 6) |
| PR46 (one superadmin, every user stays `public`) | P4 | The owner is the granter; a second signer arrives only with the second human |
| PR45, PS35, row O138 | P4, C-0 | The platform route and its granter gap go. Every owner role and level has a granter record. Row O138 ends at this plan's approval; C-0 closes the interval before C-2 ships |

## 5. What this plan assumes of PR 764 (AUTH-ROLE-1, head `b4a9a410`, not merged)

- R2: a reserved or D98 name is refused in every tenant, the system tenant included, so the system `scan-exception-approver` row comes only from a C migration. The row is `is_system` in the system tenant.
- R3: only a system `is_system` role crosses tenants, so the reconciler's insert passes it. R5: no API changes or deletes a system role, so revoking a grant removes a `user_roles` row and never a role.
- `GrantsInTenant`, `IssuableInToken` and `NormalizeRoleName` are the helpers where P3's rule "never in a non-ingestion token" is added.
- Migration 044 re-creates the 042 and 043 functions with `pg_catalog, public, pg_temp`. C's functions and triggers use the same search path, and C's migrations are numbered after 044 (and after whatever main holds at build).
- `AdminGuard` takes only the exact scope `admin:*`. C needs no change there.

If PR 764 changes before it merges, this section is rechecked before C-1 starts. C-1 does not start before PR 764 merges.

## 6. Where C touches other plans

**AUTH-D98-B** (not on origin yet; nothing read, `UNKNOWN`):
- C raises the epoch for every lowering in section 2 and sends nothing to NATS. B's outbox must cover `owner_grants` effects through `user_clearances` and `user_roles`, which 042 already covers, and `principal_epochs`, which C creates in C-4. If B lands first and has a per-subject structure for subjects without a `users` row, C-4 uses it and creates no table.
- The revocation schema v1 kinds are `clearance_lowered`, `department_removed`, `eyes_only_removed` and `subject_disabled`. A removed owner role fits none exactly. B decides whether to add `role_removed`. Until then the loss of an owner role reaches ingestion through the 240-second expiry and the epoch, and C's plan makes no claim of "next read".
- B's restore check must not write `owner_grants`, `user_roles` rows of owner roles, or the levels the reconciler sets. The next reconcile restores them from the file.
- Ingestion must check `act.revocation_epoch` as well as the token epoch, and B must publish events for agent and service subject IDs.
- No column of an existing table changes in C, so B's triggers on `user_clearances` and `user_roles` do not conflict. Migration numbers are assigned at build.

**AUTH-ENT-1** (PR 779, draft; not edited). C owns PS25. ENT-1 should:
1. drop "Checked against AUTH-D98-C finding PS25" from the E5b row and stop claiming that `passkey_registration_needs_recent_auth` closes PS25;
2. keep that test for users who are not privileged accounts, and reference C's `privileged_passkey_register_needs_assertion` for the rest;
3. run `RequireRecentAuth` in addition to P7 on the same routes, never instead of it;
4. keep P7 working when E5b removes `RegisterBegin`'s TOTP check: P7's fresh-TOTP fallback for an account without a credential uses its own path;
5. not define a second "privileged account": it calls C's single new function, `store.IsPrivilegedAccount`.

Both plans edit `handler/webauthn.go` and `service/webauthn_service.go`; whichever lands second adapts. Neither needs the other's migration.

**Ingestion** (D16, D102, D107): the schema gains an optional `act`; top-level `actor_type` and `model_locality` describe the acting principal (`UNKNOWN` whether the verifier plan reads it so, so the build records it in `docs/evidence/ingestion/phase-is-1/entry-conditions.md`); D107 relies on P3; levels above `internal` rely on P4.

## 7. Files, tables, build order and the alternative to OD-1

**Tables:** new `owner_grants` (by C-1) and `principal_epochs` (by C-4, subject to B). Changed: a trigger pair on `user_roles`, one seeded row in `roles`, rows written to `user_clearances`. Both new tables get the 042 pattern: RLS enabled and forced, `tenant_isolation` and `platform_scope` policies, no bypass.

**Code and config:** `internal/ownerpin/` (new: parse, verify, reconcile), `internal/store/{role_store,clearance_store}.go`, `internal/handler/{clearance,ingestion_exchange,webauthn}.go` plus a new workload-token handler, `internal/service/{ingestion_exchange,webauthn_service}.go`, `internal/router/router.go`, `internal/config/config.go`, `cmd/server/main.go`, `schemas/ingestion/auth-claims/v1/claims.schema.json`, `kubernetes/applications/auth-service/{configmap,deployment}.yaml` and `owner-pin/`, `scripts/check-owner-pin.py`, `.github/workflows/ci.yml` (one step), `docs/runbooks/owner-pin.md`, guide 2B.1 with `scripts/check-app-lane-paths.py` and the pin in `scripts/check-build-phase-adapters.py` (OD-7).

**Order:**
- C-0: a Git flag that serves the old platform route only when on, default off (small; may qualify for the app lane, the reviewers decide).
- G-1 (owner-merged): the check, the CI step, the runbook, the custody ledger row, the lane exclusion.
- C-1: migrations, `internal/ownerpin/`, the reconciler, config and metrics. Gates G1, G4, G5, G6.
- C-2: owner roles, levels and ceilings; the platform route removed. Gate G2.
- C-3: P7. Gate G7.
- C-4: services, agents, workload token, `principal_epochs`. Gate G3.
- C-5: delegation and the schema amendment. Gate G3, EG4.

Each is its own pull request outside the lane, merged by the owner. No Argo CD sync, secret read or cluster write happens before Authorization C.

**Option B for OD-1 (not recommended).** An owner-only route `POST /v1/admin/owner/grants` takes a WebAuthn assertion whose challenge is built with `webauthn.WithChallenge` from the grantee, the role, a nonce and a 2-minute expiry, with `WithUserVerification(required)`. The pending grant is held server-side and consumed once. The pin file still names the owner user and credential IDs (P1 stays). It needs a client page on the WebAuthn origin, and none exists (AUTH-ENT-1 leaves the front end out). PS12 (refuse impersonation, service, agent and delegated tokens), PS20 (replay and re-bind), PS25 (owner-account passkey) and PR30 return in full, and grants then live only in the database, where a restore can lose or revive them.

## 8. Evidence labels

- `VERIFIED` (read at `origin/main` `9ff53666`, except the branch-protection read of 2026-10-31, made with `gh api`):
  - `user_roles` has only `user_id` and `role_id`, and no migration alters it (`migrations/001`);
  - approver names are refused by name in `RoleStore.AssignToUserAuditingReset`, no system row exists for them, and only `department-admin` is seeded (042; 004 seeds `superadmin` and `tenant-admin`);
  - `SetPlatformClearance` caps at `internal` and keeps no granter record (`handler/clearance.go`, route at `router.go:469`);
  - branch protection: 0 approvals, code-owner review off, administrators enforced, 9 required checks including "Fast validations";
  - `RegisterBegin` checks only that TOTP is enabled, finish and delete need only a session, and the WebAuthn config sets no user-verification requirement (`handler/webauthn.go`, `cmd/server/main.go:179`);
  - go-webauthn v0.13.4 has `WithChallenge` and `WithUserVerification` (module cache);
  - one RS256 key signs user, service and ingestion tokens; the claims schema v1 has no `act`; the exchange refuses an actor token and every non-user subject;
  - `apps/` holds only `site/`.
- `DOCUMENTED`: PR 764 (head `b4a9a410`) and PR 779 (head `71554b9c`), read as pull request text and not merged; the shared GitHub account (guide 2B).
- `ASSUMED` (the build proves each): `golang.org/x/crypto` v0.51.0 verifies a hardware-key signature and an SSH signature can be parsed in Go; the CI runner has `ssh-keygen`; a ConfigMap change reaches a pod within a few minutes; an agent session can hold a superadmin token.
- `UNKNOWN`: live state; the Argo CD sync policy of auth-service; the contents of plan B (nothing is on origin yet); whether ingestion's verifier reads top-level `actor_type` as the acting principal (P6 needs it).
