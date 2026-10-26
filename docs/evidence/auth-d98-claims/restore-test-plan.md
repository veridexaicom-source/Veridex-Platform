# AUTH-D98 gate AD-G6: `restore_new_columns` test plan

| Field | Value |
| --- | --- |
| Status | **NOT RUN.** This is a step list, not evidence. AD-G6 is not met until these steps run and their output is retained |
| Plan | `AUTH-D98`, revision 8 (`plan.md`, "Recovery test (stateful)"; annex section 2, row "Recovery") |
| Gate | AD-G6: `restore_new_columns` passes. Threshold: pass |
| Written by | The independent gate-test implementer (lean operating guide Section 2A.4), not the builder, 2026-10-26 |
| Why not in CI | The test needs a CloudNativePG point-in-time restore of an `auth` backup into an isolated runtime. CI has a plain Postgres 16 container and no CNPG, no object store and no WAL archive, so it cannot run there. It is not faked by a dump and reload, which would not test PITR |

## Preconditions

- The AUTH-D98 image and migration 042 are deployed to the source cluster (plan Authorization 2). Before that, there is no backup that holds the new columns.
- A base backup **and** archived WAL taken **after** migration 042 ran, in the `auth` Barman object store (`kubernetes/platform/databases/auth/11-objectstore.yaml`).
- An isolated runtime: a separate namespace or cluster whose restored `auth` Cluster and auth-service cannot reach production clients, ingestion or the production object store for writes.
- Its own owner authorization (`AGENTS.md` Section 12: CNPG persistence, credentialed reads). This plan grants none. The restore method is `docs/evidence/unit-51/auth-restore-method.md`; the surrounding steps are `docs/runbooks/auth-restore.md`.

## Seed, before the backup (in the source database)

Record each value with its UTC time. Use synthetic tenants and users only.

1. Tenant `T1` with users `U1` (clearance `internal`, max `public`, one department, `department-admin`) and `U2` (defaults), and tenant admin `A1` (`internal`/`internal`, set through the platform endpoint).
2. Lower `U1` to `public`/`public` through `PUT /v1/tenant/users/{id}/clearance`. Record `U1`'s `revocation_epoch` (call it `E1`).
3. Exchange a token for `U2` and keep it (call it `K1`), with its `iat` and `exp`.
4. Record the restore point time `R` (after step 3, with WAL archived past it).
5. **After `R`**, change access: lower `A1` to `public`/`public`, remove `U1`'s department, and deactivate `U2`. These are the changes a restore to `R` brings back (OD-6, ledger row O139).

## Steps

1. **Exchange off before start.** In the isolated runtime's auth-service manifest, set `INGESTION_TOKEN_EXCHANGE_ENABLED=false` before the restored pods start (runbook step 1).
2. **PITR** the `auth` Cluster to `R` by the unit 51 method. Record the CNPG `Cluster` status and the recovery target in the output.
3. **Columns and constraints.** As the migration owner, check that `user_clearances` exists with its five-level CHECKs, the `max_assignable_level <= clearance_level` CHECK, `auth_level_rank`, `auth_bump_revocation_epoch`, the three epoch triggers, and the system `department-admin` role row.
4. **RLS.** Check `relrowsecurity` and `relforcerowsecurity` are both true on `user_clearances`, with the `tenant_isolation` and `platform_scope` policies. Then, as `auth_app` scoped to another tenant, count `T1`'s `user_clearances` rows: the count must be 0 (AD-G5 again, on the restored data).
5. **Values at `R`.** `U1` reads `public`/`public` with epoch `E1`, its department is still set, and `A1` reads `internal`/`internal` (the change after `R` is gone, as OD-6 expects). `U2` is active.
6. **Epoch rule works after restore.** As `auth_app`, change `U1`'s department in the restored database and check the epoch is `E1 + 1` in the same transaction; roll a second change back and check the epoch did not move.
7. **Exchange stays off.** `POST /v1/token/exchange` is not served (404 or 405) while the flag is off. Record the response.
8. **WORM comparison** (runbook step 3). Compare the newest WORM checkpoint with the restored audit chain head. Because step 5 of the seed wrote audit rows after `R`, the comparison must show lost rows. Record the output.
9. **Recorded review** (runbook step 5). Because rows were lost, record the tenant-admin and owner review of `T1`, including re-applying the after-`R` changes (lower `A1`, remove `U1`'s department, deactivate `U2`).
10. **Exchange back on** only after step 9's record exists. Exchange for `U1` and check the claims carry the restored-then-reviewed values from Postgres (clearance, `department_ids`, roles `[department-admin]`, the current epoch), and pass every AD-G2 check (exact C7 claim set, schema-valid, `exp - iat <= 240`, `aud` `ingestion`, `jti`, `actor_type` `user`).
11. **Tokens from before the restore.** For `K1`, check `exp - iat <= 240` (plan PR36), so it has expired well before step 10.

## Pass rule

Every step above passes, with its command output, UTC time and the identity used retained in a dated evidence file in this folder. Any failure fails AD-G6. Step 7 or step 10 issuing a token before step 9's record exists fails AD-G6.

## Rollback

Delete the isolated runtime. Nothing in the source cluster changes, apart from the seed rows, which are synthetic.
