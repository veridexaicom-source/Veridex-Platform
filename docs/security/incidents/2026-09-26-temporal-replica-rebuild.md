# Temporal CNPG replica rebuild, 2026-09-26

Recovery of the `temporal` CloudNativePG Cluster (namespace
`veridex-database`) after the 2026-09-26 host firewall incident. Recorded per
`docs/security/kubectl-access.md` and `.claude/CLAUDE.md` §4 (who, why, what
changed).

## Cause (from the firewall session's record)

- The 2026-09-26 `prepare-hosts.yml` rollout of PR #240 reloaded nftables with a
  template that started with `flush ruleset`, 08:16–08:21Z.
- That wiped every table on each node, including Cilium's. Longhorn iSCSI sessions
  timed out, and ext4 aborted its journal on several strict-local volumes:
  - `temporal-1` and `temporal-1-wal` on agent-1, 08:22:01Z
  - `temporal-2` on agent-2, 08:23:06Z
  - Loki and vmsingle (monitoring)
- `temporal-1` was the primary. At 08:22:34Z CNPG failed over to `temporal-3`
  (server-3). Replication is asynchronous (`minSyncReplicas: 0`), so writes that
  `temporal-1` committed but had not yet sent before its disk failed may be lost.
  This is test data only (O10).
- `temporal-1` and `temporal-2` then crash-looped (`chmod
  /var/lib/postgresql/data/pgdata: input/output error`). The cluster sat at 1/3,
  phase `Failing over`.
- The cordon/delete/uncordon fix used for Loki and vmsingle does not work here.
  These volumes are `longhorn-strict-local` (O9), so the pod returns to the same
  node and reuses the broken mount.
- Permanent fix: PR #242 (scoped nftables reload), merged 11:46Z and rolled out
  11:48–11:54Z. The kernel logged 0 I/O errors on agent-1, agent-2 and server-3
  from 11:48Z on (VERIFIED).

## Authorization

The repository owner approved the recovery plan in session on 2026-09-26: rebuild
each broken replica from the primary through CNPG's `alpha.cnpg.io/unrecoverable`
annotation, with an on-demand backup first. The order had to change during the
run (see 12:18Z below); the owner authorized that in session.

## Actions (UTC)

| Time | By | Action | Result |
|---|---|---|---|
| 11:54:06 | agent (break-glass) | Created on-demand Backup `temporal-prerebuild-20260926` (plugin barman-cloud, `target: primary`) | completed 11:54:24 from temporal-3, WAL `00000002000000030000001D` |
| 12:08:00 | agent (break-glass) | Annotated pod `temporal-1` `alpha.cnpg.io/unrecoverable=true` | 12:08:05: CNPG deleted the pod and both PVCs |
| 12:08–12:18 | — | Waited | No replacement was built. CNPG does not add an instance while another existing instance (temporal-2, still crash-looping) is not active. Reported to the owner |
| 12:35:25 | owner or another session (not this agent) | Annotated pod `temporal-2` `alpha.cnpg.io/unrecoverable=true` | CNPG deleted the pod and both PVCs. This agent's own attempt at 12:35:46 found the pod already gone and changed nothing |
| 12:35:28–12:36:52 | CNPG | Rebuilt `temporal-1` (agent-1), then `temporal-2` (agent-2), from the primary with join Jobs | 3/3, `Cluster in healthy state` at 12:36:52 |

## Retained volumes (storage class `reclaimPolicy: Retain`)

The four old volumes are `Released` and kept for inspection. Among them,
`temporal-1`'s data may hold writes that were never replicated. Deleting them
needs its own decision.

| PV | Was |
|---|---|
| `pvc-da139fb5-0c25-4074-b7e6-53fca4c68363` | temporal-1 (data), agent-1 |
| `pvc-77ab64d1-9174-455f-a2e8-aff50fc20fe3` | temporal-1-wal, agent-1 |
| `pvc-aa46a981-16c8-4f43-9587-da95da622786` | temporal-2 (data), agent-2 |
| `pvc-77ec5cd0-c491-44ae-9eed-149f2edc8617` | temporal-2-wal, agent-2 |

## Validation (VERIFIED, 12:37Z)

- **Cluster and instances:**
  - `temporal` is 3/3, `Cluster in healthy state`, primary `temporal-3`, ContinuousArchiving True.
  - Instances: temporal-1 on agent-1, temporal-2 on agent-2, temporal-3 on server-3. Each is Ready with 0 restarts.
- **Replication:** `pg_stat_replication` on temporal-3 shows temporal-1 and temporal-2 `streaming`, `async`, with replay lag 0 bytes.
- **Argo CD and Temporal:** `temporal-cnpg` and `temporal` are Synced/Healthy, and all 22 Applications are Synced/Healthy. Temporal frontend, history, matching and worker are each 1/1.
- **Kernel:** 0 new I/O, journal or iSCSI errors since 12:05Z on agent-1, agent-2 and server-3.
- **Gate 14 checks:**
  - G14-E2 (anti-affinity and placement): PASS, `g14-e2-20260926t123735z-a53d91e9.txt`.
  - G14-S4 (quorum members co-located): NOT_TRIGGERED, `g14-s4-20260926t123735z-a53d91e9.txt`.

## Open

- Delete the four retained PVs and their Longhorn volumes: owner decision.
- G14-C5 (a Temporal workflow completes across component restarts) and E5 last ran
  before this incident. Re-run them before Gate 14 is closed.
- `Emergency mutation?` No permanent state changed. The Cluster spec in Git is
  unchanged, and the Backup object and pod annotations are operational actions.
  There is zero drift from Git.
