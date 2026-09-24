# Break-glass kubeconfig use, 2026-09-24: G14-C1 to G14-C4 data-service checks

Recorded per `docs/security/kubectl-access.md` ("record each use per
`.claude/CLAUDE.md` §4: who, why, what changed").

| | |
|---|---|
| Who | The repository owner's explicit authorization in session (2026-09-24, "run C1–C4"). The owner authorized the test writes, the restore Cluster and the Redis pod deletion. Run 1 was made by the Claude Code agent. Runs 2–4 were made by the owner in their own PowerShell, so the B2 restore key never passed through the agent |
| Credential | `~/.kube/veridex-netcup-breakglass.yaml`, plus the B2 restore key for runs 2–4. The restore key is `veridex-cnpg-backup-restore`: read-only, and loaded from the operator's key file into environment variables for one PowerShell session, then removed. Neither credential was printed or copied, and the evidence files name the kubeconfig by file name only. The evidence files contain no key-shaped token (checked) |
| Target | kube-system namespace UID `d7d8a462-c503-49ed-a1e0-899f372f9465` (the ledger's cluster). The harness read it before any write. The API was reached through the operator tunnel at `https://127.0.0.1:16443` |
| Why | Gate 14 acceptance checks G14-C1 to C4 (`acceptance-spec.md`). They need to create Jobs, run `pg_switch_wal()` by exec, create and delete a restore Cluster and its volumes, and delete the Redis pod. The default identity is read-only |

## Runs

| Run | Window (UTC) | By | Checks | Result | What changed |
|---|---|---|---|---|---|
| 1 | 12:59:25–12:59:43 | agent | C3 | PASS | One worker Job in `veridex-messaging`, created and deleted. It created stream `G14_C3_20260924T125925Z_3632c326` in the NATS `APP` account and then deleted it |
| 2 | 13:02:09 | owner | C1, C2, C4 | all BLOCKED | Nothing written. C1 stopped at its B2 precondition because literal placeholder text was passed as the key ("Malformed Access Key Id"). C2 was blocked because C1 did not pass. C4 ran only its read-only fingerprint Job, created and deleted, and stopped because `g14_markers` did not exist yet |
| 3 | 13:02:55 | owner | C1, C2, C4 | all BLOCKED | Same as run 2, with the same cause |
| 4 | 13:04:42–13:09:06 | owner | C1, C2, C4 | all PASS | See below |

Run 4 changed the following:

- **`veridex-database`**
  - Three marker rows were written to `g14_markers` in the test database `gate14` on Cluster `main`.
  - `pg_switch_wal()` ran three times on the primary `main-1`, as `postgres` over the local socket.
  - Worker Jobs were created and deleted.
  - C2 created Secret `main-restore-20260924t130442z-1b12c03a-b2` (holding the restore key), ObjectStore `…-source`, and Cluster `main-restore-20260924t130442z-1b12c03a` (one instance, point-in-time recovery, no WAL archiver). The Cluster was Ready after 2m18s.
  - Between 13:08:08 and 13:08:22 the harness deleted the Cluster, and garbage collection removed its two PVCs.
- **Cluster-scoped**
  - PVs `pvc-7ceb66b1-e572-42ac-b78b-5c448c0799d8` and `pvc-86db3bb8-42ab-48aa-8baf-e76f70cd5a4c` were deleted. Each was deleted only after it was matched to its restore claim.
  - The two Longhorn volumes of the same names were deleted, after the same match.
- **Back in `veridex-database`**, after the volumes: the ObjectStore and the Secret were deleted.
- **`veridex-messaging`:** read-only fingerprint Jobs were created and deleted.
- **`veridex-derived`**
  - 1000 keys `g14:20260924T130442Z-1b12c03a:*` were written (1 h TTL).
  - Pod `redis-cache-694dcd7b86-l7nqh` was deleted with grace period 0. The Deployment replaced it with `redis-cache-694dcd7b86-x2f7p`, which was Ready after 7 s.
  - Worker Jobs were created and deleted.

## Outcome

| | |
|---|---|
| Evidence | `docs/evidence/gates/gate-14/g14-c{1,2,3,4}-*.txt`. PASS: `g14-c3-20260924t125925z-3632c326` and `g14-c{1,2,4}-20260924t130442z-1b12c03a`. BLOCKED: the six files of runs 2 and 3 |
| Stop conditions | These were built into the harness: wrong cluster UID; a missing `-allow-*` class; an image not pinned by digest; unverified TLS; a PV or Longhorn volume that does not match a restore claim (left untouched and disclosed). None triggered |
| Emergency mutation? | No. This was a test mutation, not a permanent change. Zero drift afterwards, checked with the read-only identity: <ul><li>no restore Cluster, ObjectStore, PVC, PV, Longhorn volume or Secret remains</li><li>no worker Job remains in the three namespaces</li><li>`main` is 3/3, "Cluster in healthy state"</li><li>Redis is 1/1 Running</li><li>all 19 Applications Synced/Healthy</li></ul> |
| Left behind by design | The three marker rows in `gate14.g14_markers`. They are test data under O10, and later C4 fingerprints use them |
