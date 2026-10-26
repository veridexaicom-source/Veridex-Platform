# Runbook: after a restore of the `auth` database

Plan: `docs/evidence/auth-d98-claims/plan.md` (AUTH-D98, revision 8). The
accepted risk this runbook controls is ledger row O139 (OD-6). The restore
method itself, a CloudNativePG point-in-time recovery, is
`docs/evidence/unit-51/auth-restore-method.md`. This runbook adds only what
must happen around it while the revocation event feed (plan AUTH-D98-B) does
not exist.

## Why

A point-in-time restore brings back every access change made after the
restore point: a lowered clearance, a removed department, a revoked role, a
deactivated user. No record of those changes survives the restore. The
audit log (`audit_intake`, `audit_logs`) lives in the same database, and the
WORM copy holds checkpoints only (migration 038), which show that rows were
lost but not which ones. Ingestion tokens built from the restored rows would
carry the restored, possibly wider, access.

The loss is bounded by how far the restore point is behind the last archived
WAL segment. A base backup runs daily at 04:30 UTC
(`kubernetes/platform/databases/auth/11-objectstore.yaml`), and WAL is
archived continuously. The real bound is unmeasured.

## Steps

1. **Before the restored auth-service pods start,** turn ingestion token
   exchange off in Git: set `INGESTION_TOKEN_EXCHANGE_ENABLED` to `false` in
   the auth-service manifest and let Argo CD sync it. That change is the
   owner's, or an authorized one (`AGENTS.md` Section 12). While it is off,
   `POST /v1/token/exchange` is not served, so no ingestion token is issued.
   Ingestion tokens issued before the restore expire within 240 seconds.
2. **Restore** by the unit 51 method.
3. **Compare the audit chain with the WORM checkpoints.** Run the chain check
   (`/internal/v1/audit/verify-chain`, as the `audit-chain-verify` CronJob
   does) against the restored database. Then compare the newest WORM
   checkpoint with the restored chain head. If the WORM checkpoint covers
   rows that the restored chain does not have, rows were lost.
4. **If no rows were lost,** record that comparison, with its output and UTC
   time, in an evidence file. Then turn exchange back on.
5. **If rows were lost, or the comparison cannot be made,** every tenant
   admin reviews every user of their tenant: clearance and max-assignable
   level, department, `department-admin`, and status. The owner reviews every
   tenant admin's levels. Record the review: who reviewed which tenant, when,
   and what was changed. Turn exchange back on only after the record exists.
6. **Turning exchange back on** is the same Git change as step 1, reversed.

The protection depends on this runbook being followed. A restore that skips
step 1 serves exchange at once, from the restored rows (OD-6, ledger row
O139). Plan AUTH-D98-B replaces this runbook with an automatic check.

## Proof

The recovery test `restore_new_columns` (plan annex section 2) is meant to
show that the new columns, RLS and the epoch rule survive a restore, and that
exchange stays off until step 4 or 5 is recorded. It has not run yet (AD-G6,
`docs/evidence/auth-d98-claims/restore-test-plan.md`); until it has, this
runbook is unproven.
