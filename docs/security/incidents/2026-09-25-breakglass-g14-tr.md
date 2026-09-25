# Break-glass kubeconfig use, 2026-09-25: G14-TR Temporal database restore test

Recorded per `docs/security/kubectl-access.md` ("record each use per
`.claude/CLAUDE.md` §4: who, why, what changed").

| | |
|---|---|
| Who | The repository owner's explicit authorization in session (2026-09-25, "run the Temporal restore test"). This covers the test writes and the restore Cluster. Both runs were made by the owner in their own PowerShell, so the B2 restore key never passed through the agent. The agent prepared the command, built the harness from `834f627` and watched the run with the read-only identity |
| Credential | `~/.kube/veridex-netcup-breakglass.yaml`, plus the B2 restore key `veridex-cnpg-backup-restore` (read-only). The key was loaded from the operator's key file into environment variables for one PowerShell session, then removed. Neither credential was printed. The evidence files name the kubeconfig by file name only and contain no key-shaped token (checked) |
| Target | kube-system namespace UID `d7d8a462-c503-49ed-a1e0-899f372f9465` (the ledger's cluster), read by the harness before any write. API at `https://127.0.0.1:16443` through the operator tunnel |
| Why | G14-TR (`docs/evidence/gates/gate-14/temporal-restore-method.md`): the recovery test CLAUDE.md §9 requires for the `temporal` CloudNativePG Cluster. The default identity is read-only |

## Runs

| Run | Window (UTC) | Checks | Result | What changed |
|---|---|---|---|---|
| 1 | 06:42:38–06:42:39 | TR | BLOCKED | Nothing. The literal placeholder `...` was passed as the key; B2 answered "Malformed Access Key Id" at the first precondition |
| 2 | 06:44:25–06:49:21 | TR | PASS (17/17) | See below |

Run 2 changed the following:

- **`veridex-messaging`:** two one-shot marker Jobs, each created and then deleted. Over verified TLS (1.3) they started two Temporal workflows, `g14-tr-20260925T064425Z-94da26de-A` and `-B`. No worker polls their task queue, so each timed out after 10 minutes. Their history stays in Temporal until the namespace's retention removes it.
- **`veridex-database`:**
  - `pg_switch_wal()` ran twice on primary `temporal-1`, as `postgres` over the local socket.
  - The harness created Secret `temporal-restore-20260925t064425z-94da26de-b2` (holding the restore key), ObjectStore `…-source` and Cluster `temporal-restore-20260925t064425z-94da26de`: one instance, point-in-time recovery to 06:44:42Z, no WAL archiver. The Cluster was Ready after 3m50s.
  - The Cluster was deleted at 06:49:07. Garbage collection removed its two PVCs by 06:49:17.
- **Cluster-scoped:** PVs `pvc-edafc43e-2b24-4fd9-96d0-d0f8f296c94d` and `pvc-6a14e8f7-7e50-4bb2-a36b-d8771641d6a5`, and the Longhorn volumes of the same names, were deleted. Each was deleted only after it was matched to its restore claim.
- **Back in `veridex-database`:** the ObjectStore and the Secret were deleted (06:49:20).

## Outcome

| | |
|---|---|
| Evidence | `docs/evidence/gates/gate-14/g14-tr-20260925t064425z-94da26de.txt` (PASS). `g14-tr-20260925t064237z-e93df3a3.txt` (BLOCKED, run 1) |
| Stop conditions | Built into the harness: wrong cluster UID; a missing `-allow-*` class; an image not pinned by digest; unverified TLS; a PV or Longhorn volume that does not match a restore claim. None triggered |
| Emergency mutation? | No. This was a test mutation, not a permanent change. Zero drift afterwards, checked with the read-only identity at about 06:50Z: <ul><li>no restore Cluster, ObjectStore, PVC, PV or Longhorn volume remains</li><li>no `g14` Job remains in the three namespaces</li><li>`temporal` is 3/3 "Cluster in healthy state", primary `temporal-1`</li><li>all 19 Applications are Synced/Healthy</li></ul> The read-only identity cannot list Secrets; the Secret's deletion is taken from the harness log |
| Left behind by design | The two timed-out marker workflows in Temporal namespace `gate14`, until retention removes them |
