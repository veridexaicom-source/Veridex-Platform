# Gate 14 — Data services — build status

**This is a build record, not a closure record.** No ledger row is written by a
build (skill §7.3). Gate 14 is being built ahead of Gate 13's closure under
ordering decision **O8** (2026-09-21), and it does not close until Gate 13 has
closed.

| | |
|---|---|
| Mode | `build` |
| Branch | `feat/gate-14-data-services` (from `origin/main` @ `1d09d9f`) |
| Plan | `docs/Engineering Documents/Initial Stages Plan.txt` @ `f3a94c6`, sha256 `570f85ca54e0e67e929564e1aecf18fd4af9e52653495a4e6aeac6875a54d10f` (committed, clean) |
| Target identity | kube-system namespace UID `d7d8a462-c503-49ed-a1e0-899f372f9465`; context `veridex-netcup` (read-only default identity) |
| High-risk | **yes**: CNPG/Temporal/Redis persistence, CRDs/operators, auth/secrets (B2 key), per CLAUDE.md §12 |
| Deployed | **no.** Nothing has been merged or applied. Merging a `gitops/` Application is itself the deployment (root app, auto-sync with prune), so it needs its own §6 authorization. |

## 1. Dependency check

`VERIFIED` against `docs/evidence/gate-ledger.md` @ `83e37cf`:

- Gates 0–12 and 32 have current closed rows, and the reopen log is empty.
- Gate 13 has **no** row. It is built and deployed but not closed.
- Building Gate 14 anyway is authorized by **O8**, which supersedes the last
  sentence of O1. Closing Gate 14 still requires Gate 13 to be closed.

## 2. Gate text, verbatim

> **End state.** CloudNativePG, NATS JetStream, Redis cache and Temporal deploy
> in dependency order with anti‑affinity, resource budgets, backups and
> recovery tests.

> **Acceptance evidence.** WAL reaches external backup; database restore; NATS
> redelivery; Redis loss causes no durable loss; Temporal workflow completes
> after component restart.

> **Stop condition.** Two‑instance database accepted as fully HA without risk
> record, durable dependency on Redis, missing WAL restore, or quorum members
> co‑located.

> **Gap closure sequencing.** Gate 33's Wave 5/Wave 6 decision can only be
> verified once NATS JetStream and Temporal have real Argo CD application
> definitions — that happens here. Gate 33 does not close until this gate does,
> and Wave 6 (data‑plane namespaces) must not be enforced until Gate 33 is fully
> resolved against this gate's manifests.

## 3. Checks

These are the acceptance items, one check each. Nothing is invented and nothing
is dropped. The stop condition is evaluated separately at close.

| Check | Acceptance clause | Intended method (not yet implemented) |
|---|---|---|
| G14-C1 | WAL reaches external backup | Force a WAL switch (`pg_switch_wal()`), then list that segment in `veridex-cnpg-backup` with a read-only restore key. CNPG `ContinuousArchiving=True` is supporting evidence only. |
| G14-C2 | Database restore | Bootstrap a new CNPG Cluster (`bootstrap.recovery`) from the B2 base backup plus WAL to a recorded target time. Assert that a marker row written after the base backup and before the target time is present, and that one written after the target time is absent. |
| G14-C3 | NATS redelivery | Publish to an R3 stream and consume with an explicit-ack consumer without acking. Assert redelivery after `AckWait`, then that nothing is lost across the loss of one NATS pod. |
| G14-C4 | Redis loss causes no durable loss | Record the durable-state checksums (CNPG rows, JetStream stream sequence, Temporal workflow count), delete the Redis pod and its data, and assert every checksum is unchanged and Redis comes back empty. |
| G14-C5 | Temporal workflow completes after component restart | Start a workflow that has a durable timer. Restart the history service, then matching and frontend, while it runs. Assert the workflow completes with the expected result and its event history has no gap. |

Stop-condition evaluation at close. Each clause is taken from the plan and gets
one assertion:

- **Two‑instance database accepted as fully HA without risk record.** Assert
  `instances: 3`. If there are only two, a risk record must exist.
- **Durable dependency on Redis.** Assert no persistence (no PVC, RDB/AOF off)
  and no consumer that treats Redis as a system of record (CLAUDE.md §7).
- **Missing WAL restore.** Covered by G14-C2.
- **Quorum members co‑located.** Assert CNPG instances, NATS peers and Temporal
  replicas each sit on distinct `kubernetes.io/hostname` values, enforced by
  *required* anti-affinity rather than preferred.

## 4. Live facts this design rests on

All `VERIFIED` via `kubectl` (context `veridex-netcup`) on 2026-09-21:

- **StorageClasses:** `longhorn`, `longhorn-static`, `acc-three-replica`
  (Longhorn) and `minio-local` (no provisioner). There is **no** `local-path`
  class, so Longhorn is the only dynamic provisioner.
- **Longhorn disk nodes:** `veridex-agent-1` (~503 GiB total),
  `veridex-agent-2` (~503 GiB) and `veridex-server-3` (~251 GiB), each labelled
  `node.longhorn.io/create-default-disk=true`. `veridex-server-1` and
  `veridex-server-2` have no Longhorn disk.
- **Taints:** only the two agents are untainted. The three servers carry
  `node-role.kubernetes.io/control-plane`, so any three-member quorum needs a
  control-plane toleration.
- **MinIO:** pods run on agent-1, agent-2, server-1 and server-2.
  `veridex-server-3` hosts no MinIO pod and has 18 % CPU / 2 % memory requested.
- **Requested versus allocatable** (requests / limits):
  - agent-1: CPU 23 % / 46 %, memory 15 % / 48 %
  - agent-2: CPU 20 % / 34 %, memory 10 % / 34 %
  - server-1: CPU 27 % / 41 %, memory 17 % / 63 %
  - server-2: CPU 30 % / 41 %, memory 18 % / 66 %
  - server-3: CPU 18 % / 41 %, memory 2 % / 18 %

## 5. Owning layers

| Concern | Layer | Path |
|---|---|---|
| CNPG operator, Barman Cloud plugin | ArgoCD / rendered manifests | `gitops/platform/cnpg/`, `kubernetes/platform/databases/` |
| CNPG Cluster, ObjectStore, scheduled backup | K8s manifests | `kubernetes/platform/databases/` |
| NATS JetStream, Temporal Server | ArgoCD / rendered manifests | `gitops/platform/{nats,temporal}/`, `kubernetes/platform/{messaging,workflow}/` |
| Redis cache | K8s manifests | `gitops/platform/redis/`, `kubernetes/platform/…` → namespace `veridex-derived` |
| Namespace promotion (`planned/` → `active/`) | ArgoCD (`cluster-namespaces`) | `kubernetes/cluster/namespaces/` |
| B2 bucket `veridex-cnpg-backup` and its keys | Out of cluster: B2 account (Gates 18–21) | Recorded in `docs/security/secret-register.yml`; keys SOPS-encrypted |

## 6. Open decisions blocking implementation

1. **CNPG and NATS storage model: DECIDED as ordering decision O9
   (2026-09-21).** Longhorn single-replica, `dataLocality: strict-local`;
   application replication (CNPG streaming, JetStream R3) is the only
   replication layer. Pods are held to the three Longhorn disk nodes and to
   distinct hosts. Gate 27 closes later on measured evidence and may reverse
   this.
2. **B2 writer key without `deleteFiles`.** Gate 20 requires this for backup
   writers. Barman's own `retentionPolicy` prunes by deleting, so retention
   would have to come from B2 lifecycle rules instead. `ASSUMED` that WAL
   archiving itself never deletes; verify against the pinned plugin release
   before relying on it.
3. **Pinned versions.** Chosen from the GitHub releases API on 2026-09-21
   (`DOCUMENTED` upstream). The rule was the latest patch of a line that has
   been out for some time, never a release from the last few days.
   - **Pinned:** CNPG 1.30.0, Barman Cloud plugin 0.15.0, PostgreSQL 18.6
     (`ghcr.io/cloudnative-pg/postgresql:18.6-standard-trixie@sha256:58d19a1e…`).
   - **Selected, not yet pinned:** NATS 2.14.7 (chart `nats-2.14.6`),
     Temporal 1.31.3 (chart `temporal-1.6.0`, appVersion 1.31.2), Redis 8.8.3.
4. **CONFLICT, instructions: namespace promotion bundle vs Wave 6 enforcement.**
   - `docs/architecture/namespace-map.md` ("Promotion invariant") says: "No
     production pod starts until its namespace's deny policy and minimum DNS,
     probe, monitoring, quota, ServiceAccount and RBAC controls have landed as
     one bundle."
   - The plan (Gate 14 sequencing, and the Namespace rollout order text) says
     "Wave 6 must not enforce until Gate 33 has resolved" the NATS/Temporal
     overlap against this gate's manifests.
   - A deny policy that has landed on Cilium is enforced, so the two cannot
     both hold for `cnpg-system`, `veridex-database`, `veridex-messaging` and
     `veridex-derived`.
   - The repo evidence also conflicts: Gate 13 promoted `veridex-object` and
     runs MinIO there with no deny policy, quota or RBAC bundle (`VERIFIED`: no
     such manifests reference `veridex-object`). Under O8 that is Gate 13's to
     fix, not this build's.
   - This blocks every namespace promotion in this gate, and
     `lint-namespace-contract.py` correctly fails closed until promotion
     happens.
5. **CONFLICT, instructions: Temporal persistence vs CLAUDE.md §7.**
   - §7 says "CloudNativePG: transactional relational data only. Never objects
     or workflow state."
   - Temporal Server needs a SQL (PostgreSQL/MySQL) or Cassandra persistence
     store for exactly that state. PostgreSQL is the only approved relational
     engine (§6), and CNPG is the only approved way to run it.
   - No ADR records a decision (`VERIFIED` by search of `docs/`, excluding
     legacy).
   - This blocks the Temporal build only.

## 8. Progress

| Step | Commit | State |
|---|---|---|
| Ordering decision O8 (build 14 before 13 closes) | `83e37cf` | Recorded |
| Ordering decision O9 (storage model) | `0e7bf22` | Recorded |
| CNPG operator 1.30.0 and Barman plugin 0.15.0, pinned render | `5f3b703` | Built. `render.py --check` exits 0. Webhooks verified to match only `postgresql.cnpg.io`. Not deployable: `cnpg-system` is still planned (conflict 4). |
| Strict-local StorageClass, CNPG Cluster, ObjectStore, ScheduledBackup | — | Not started. Needs the B2 bucket and key (authorization) and conflict 4. |
| NATS JetStream, Redis cache | — | Not started. Needs conflict 4. |
| Temporal Server | — | Not started. Needs conflicts 4 and 5. |

Hardening-loop input already found:

- **H1.** The upstream `plugin-barman-cloud` ClusterRole grants cluster-wide
  Secret `get/list/watch/create/delete` and Role/RoleBinding
  create/patch/update. The fix to assess is namespace-scoping it to
  `veridex-database` plus `cnpg-system`, which must be proven against the
  plugin's watch behaviour before it is adopted.
- **H2.** The `cnpg-manager` ClusterRole holds cluster-wide Secret write. That
  is upstream's design for a cluster-wide operator. The alternative is
  single-namespace operator mode (`WATCH_NAMESPACE`).

## 7. Not in scope for this gate

- Wave 6 NetworkPolicy *enforcement* (P3+) → Gate 33 and the namespace rollout.
  Creating the namespaces (P0/P1) is in scope.
- Final Longhorn tiering → Gate 26. Backup consistency across producers → Gate 28.
- Temporal and NATS clients in `veridex-workers` → Gate 15.
- Any change to Gate 13's MinIO deliverables (O8).
