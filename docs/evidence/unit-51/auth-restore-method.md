# Unit 51: auth database restore test (G14-AR), method

Unit 51's exit gate needs a tested restore of the auth database. This is the
Gate 14 restore method (C2, TR) applied to the `auth` Cluster in
`veridex-auth`, with one difference: **no test row is written to production
authdb.**

- Check: `tools/gate14-data-harness -checks ar` (`tools/gate14-data-harness/auth.go`).
- Network: `kubernetes/cluster/auth-safeguards/40-netpol-auth-restore-drill.yaml`.
- Authorized by the owner on 2026-10-01 ("approve the restore-drill policy").

## What it does

1. **Preconditions.** `auth` is Ready with 3 instances and continuous
   archiving. The read-only restore key can list `auth/auth/wals/`. A
   completed base backup exists. The `auth-baseline` quota has room for one
   restore instance. Any miss blocks the run before anything changes.
2. **F1.** A count and md5 for each identity table, read on the primary.
   Only counts and digests leave the pod.
3. **T.** A whole second at least 3 s ahead of the primary's clock. The
   harness waits until the primary is past T.
4. **One empty transaction**, `SELECT pg_current_xact_id()`. It writes no
   row. PostgreSQL refuses to finish a time-target recovery that never sees a
   commit after the target, so the restore needs this commit.
5. **F2 must equal F1.** If any table changed across T, the run is BLOCKED.
   Rerun when auth is quiet.
6. **Archive.** A WAL switch, then the harness waits for that segment in B2
   (read with the restore key).
7. **Restore.** A one-instance Cluster `auth-restore-<nonce>` recovers to T.
   It uses only the restore key, archives nowhere, and gets new PVCs. Its pods
   carry `veridex.io/restore-drill: "true"`, which selects the drill policy:
   B2, DNS and the API server out; the operator and probes in on 8000. They
   have no path to the live `auth` instances or to auth-service.
8. **Judge.** The restored instance must be:

   - promoted;
   - equal to F1 for every table;
   - stopped, per its newest timeline history, "before" a commit time t with T < t ≤ the read after step 4. This proves recovery stopped at the target, not at the end of the archive.
9. **Clean up.** The Cluster, its PVCs, PVs and Longhorn volumes, the
   ObjectStore and the key Secret are deleted, each matched to this run first.

Tables compared:

- `api_keys`, `group_members`, `group_roles`, `groups`, `permissions`
- `rbac_generation`, `role_permissions`, `roles`, `schema_migrations`
- `tenants`, `user_mfa`, `user_permissions`, `user_roles`, `users`
- `webauthn_credentials`

## Running it

The owner runs it in their own terminal. It needs:

- the break-glass kubeconfig;
- the `test-write` and `create` classes;
- the read-only B2 restore key in `G14_B2_RESTORE_KEY_ID` and `G14_B2_RESTORE_KEY`, set the same way as for C1/C2. Never print it.

From `tools/gate14-data-harness` (its own Go module):

```text
go run . -kubeconfig ~/.kube/veridex-netcup-breakglass.yaml -checks ar \
  -out ../../docs/evidence/unit-51 -repo-commit <merged main commit> -allow-test-write -allow-create
```

It runs no worker image, so `-image` is not needed.

## What it does not prove

- **auth-service was not pointed at the restore.** The data came back; the
  test does not show logins work on it.
- **Sessions, tokens, idempotency keys, jobs and audit rows are not compared.**
  They change on every request.
- **The restore is read over the pod's local socket as `postgres`**, not over
  TLS as `auth_app`.
- **There was no restore to a rebuilt cluster** (Gates 16 and 29), and the DR
  runbook is not written.
