# Gate 14 — acceptance specification

**Status:** fixed before deployment, 2026-09-21. Landed on `main` on 2026-09-24,
verbatim from branch `feat/gate-14-06-acceptance-spec` at `5086629`, then
updated as listed in the change log. This file states, in advance,
what each Gate 14 check does and the exact result that counts as PASS. It
exists so that success criteria are not chosen after results have been seen.

**Changing a criterion** after any live run has started needs a separate
commit that states:

- the old and new criterion
- why it changed
- whether any run had already been observed

A criterion must never be relaxed in the same change that records a result.

The harness that implements this spec is written against it; it is not
written here. Where the harness and this spec disagree, this spec wins until
it is changed as described above.

## Sources

- **Plan:** `docs/Engineering Documents/Initial Stages Plan.txt` @ `f3a94c6`,
  Gate 14 (End state, Acceptance evidence, Stop condition), verbatim in
  `build-status.md` §2.
- **Ordering decisions:** O8, O9, O10, O11, O12 and O13
  (`docs/evidence/gate-ledger.md`). O12 (2026-09-23) put Temporal's own
  persistence on a dedicated CloudNativePG Cluster, `temporal`. O13
  (2026-09-25) made NATS JetStream transport only, with no backup of its own.
- **Criterion changes after live runs:** each one has its own decision record
  in this directory, named in the change log.
- **Skill:** `.claude/skills/veridex-gate/SKILL.md` §5 (evidence fields,
  `live` proof class, target identity) and §6 (authorization).

## Structure

The plan gives three kinds of requirement. Each becomes its own set of checks
so that none is dropped and none is invented:

| Set | Source | Ids |
|---|---|---|
| Acceptance checks | the plan's *Acceptance evidence*, one clause each | G14-C1 … G14-C5 |
| End-state checks | the plan's *End state*: dependency order, anti-affinity, resource budgets, backups, recovery tests | G14-E1 … G14-E5 |
| Stop-condition assertions | the plan's *Stop condition*, one clause each | G14-S1 … G14-S4 |
| O10 bound checks | ordering decision O10, which Gate 14 deploys under | G14-B1 … G14-B12 |

The gate is PASS only if every C, E and B check is PASS and no S assertion
triggers. Any BLOCKED check means the gate is not PASS.

## Rules common to every check

- **Target identity.** Before any check runs, the harness reads the
  `kube-system` namespace UID. If it is not
  `d7d8a462-c503-49ed-a1e0-899f372f9465` (the ledger's recorded cluster), every
  check is FAIL with `wrong cluster`, and nothing else runs.
- **Proof class.** Every check is `live`. There is no simulated or replayed
  result. A check that cannot reach its target is BLOCKED, never PASS.
- **Run isolation.** Every object, row, stream, key and workflow a run creates
  is named with a run nonce: a UTC timestamp plus 8 random hex characters.
  Checks count only what their own run created.
- **TLS verification.** Every client verifies the server certificate against
  the service's own CA. A run with verification disabled is not evidence;
  the harness refuses to write a PASS for it.
- **Credentials.** Credentials are read from the environment or mounted
  Secrets, never flags. Evidence files name the credential, never its value.
- **Clock.** Timeouts below are wall-clock limits on the check. Exceeding one
  is FAIL, not BLOCKED.
- **Authorization classes** (skill §6). Each check lists its class. The
  harness refuses a class that the operator has not enabled with a flag.
  - `read`: reads only.
  - `test-write`: writes test data inside the O10 test database, test stream
    or test keys.
  - `create`: creates Kubernetes resources, such as a restore Cluster or a
    test Job.
  - `disrupt`: deletes running pods.

  Only `read` runs by default. Every other class needs explicit authorization
  in the conversation for that run, recorded in the evidence file.

---

## Acceptance checks

### G14-C1 — "WAL reaches external backup"

- **Class:** test-write.
- **Preconditions.**
  - Cluster `main` reports `Ready` with 3 ready instances.
  - Condition `ContinuousArchiving` is `True`.
  - The restore-side (read-only) B2 key exists in the harness environment.
- **Procedure.**
  1. As `gate14`, over TLS, insert one row into `g14_markers` with the run
     nonce. Commit.
  2. Read `pg_walfile_name(pg_current_wal_lsn())` as `W`.
  3. Call `pg_switch_wal()`. Record `pg_stat_archiver.failed_count` as `F0`.
  4. Using the **restore key**, not the writer key, poll
     `veridex-cnpg-backup` under `main/main/wals/` for an object whose name
     starts with `W`.
- **PASS** requires all of these:
  - An object named `W…` exists, listed with the read-only key, within
    **300 s** of the switch. 300 s is CNPG's own `archive_timeout`
    (`VERIFIED` in its v1.30.0 source).
  - Its size is greater than 0.
  - `pg_stat_archiver.last_archived_wal` ≥ `W`.
  - `pg_stat_archiver.failed_count` = `F0` at the end of the window.
- **FAIL:** any of the above not met within 300 s.
- **Does not prove:** that the segment can be restored. That is G14-C2.

### G14-C2 — "database restore"

- **Class:** test-write and create.
- **Preconditions.**
  - At least one `Backup` of cluster `main` has phase `completed` and was
    taken after the cluster's creation.
  - G14-C1 has passed in the same run.
- **Procedure.**
  1. After the latest completed base backup's `stoppedAt`, insert marker
     **A** (nonce + `A`). Commit.
  2. Switch WAL and wait for A's segment to be archived, using the C1
     method.
  3. Record `T` = PostgreSQL `now()` at least 2 s after A's commit.
  4. Wait 2 s, insert marker **B** (nonce + `B`), commit, switch WAL, and
     wait for B's segment to be archived too.

     B is **deliberately available** in the archive. A restore that ignores
     its target time would therefore contain B, so this procedure detects it.
  5. Create a new, one-instance Cluster `main-restore-<nonce>` in
     `veridex-database` with `bootstrap.recovery`. Its source reads the same
     bucket through a separate ObjectStore that holds only the **read-only
     restore key**, with `recoveryTarget.targetTime: T`.
- **PASS** requires all of these:
  - The restore Cluster reaches `Ready` within **30 min**. This is the
    CLAUDE.md RTO target, used here as the check's time limit.
  - Marker A is present with the exact nonce.
  - Marker B is absent.
  - The restored count of `g14_markers` rows equals the source count of rows
    committed at or before `T`.
  - The restore Cluster used only the restore key (its ObjectStore's secret
    reference).
- **FAIL:** any of the above. **FAIL also covers S3:** if A is absent, WAL was
  not replayed beyond the base backup.
- **Afterwards:** the restore Cluster, its PVCs and their `Retain` Longhorn
  volumes are deleted. The deletion is recorded in the evidence.
- **CLAUDE.md §9:** the restore goes into a new Cluster with new PVCs, so no
  existing CNPG PVC is ever touched by a second mechanism.
- **Does not prove:**
  - a restore without the production cluster (Gate 29)
  - a restore to a rebuilt cluster (Gate 16/29)
  - RPO. Recorded: the time between A's commit and its archive.

### G14-C3 — "NATS redelivery"

- **Class:** test-write.
- **Preconditions.**
  - StatefulSet `nats` has 3/3 ready.
  - `/healthz?js-enabled-only=true` returns OK on every peer, over HTTPS.
- **Procedure.**
  1. As `gate14`, over TLS, create stream `G14_C3_<nonce>`.
     - Replicas: 3. Storage: file.
     - Subjects: `g14.c3.<nonce>.>`.
  2. Record the stream's cluster info: the leader and replica server names.
  3. Publish **100** messages, each with a unique `Nats-Msg-Id`. Record every
     PubAck sequence.
  4. Create a durable pull consumer with:
     - `AckPolicy: explicit`
     - `AckWait: 5s`
     - `MaxDeliver: 5`
  5. Fetch up to 100 messages and **ack none**.
  6. Wait 8 s, which is longer than `AckWait`, and fetch up to 100 again.
- **PASS** requires all of these:
  - All 100 PubAcks are received.
  - The first fetch returns exactly the 100 published `Nats-Msg-Id`s.
  - The second fetch, within 30 s, returns exactly the same 100 ids, each
    with delivery count **2**.
  - The stream reports 3 replicas with every replica `current`, on 3 distinct
    server names.
- **FAIL:** any of the above.
- **Afterwards:** the stream is deleted.

### G14-C4 — "Redis loss causes no durable loss"

- **Class:** test-write and disrupt.
- **Procedure.**
  1. Record the durable fingerprints:
     - PostgreSQL: `count(*)` and
       `md5(string_agg(id || ':' || nonce, ',' ORDER BY id))` over
       `g14_markers`.
     - JetStream: for every `G14_*` stream, `messages`, `first_seq` and
       `last_seq`.
     - Pods: the `restartCount` of every pod in `veridex-database` and
       `veridex-messaging`.
  2. As `gate14`, over TLS, write **1000** keys `g14:<nonce>:<i>` to Redis.
  3. Delete the Redis pod with grace period 0.
  4. Wait for the replacement pod to be `Ready`.
- **PASS** requires all of these:
  - The replacement pod is `Ready` within **120 s**.
  - `EXISTS` returns 0 for all 1000 keys. This proves the cache held no
    persistent copy.
  - Both durable fingerprints are identical before and after.
  - No `restartCount` changed in `veridex-database` or `veridex-messaging`.
- **FAIL:** any of the above.

### G14-C5 — "Temporal workflow completes after component restart"

- **Class:** create and disrupt.
- **Status (2026-09-24):** Temporal Server is built on the dedicated
  `temporal` CloudNativePG Cluster (ordering decision O12), which resolved the
  CLAUDE.md §7 conflict. G14-C5 passed live on 2026-09-24
  (`g14-c5-20260924t001044z-004d7562.txt`). The criteria below are unchanged.
- **Procedure.**
  1. A test worker runs as a Job in `veridex-messaging` for the duration of
     the check. It starts workflow `g14-c5-<nonce>`: activity 1, a durable
     timer of **120 s**, then activities 2 and 3. It returns a
     deterministic string built from the nonce.
  2. While the timer is pending:
     - delete the `history` pods and wait for them to be Ready
     - then the `matching` pods
     - then the `frontend` pods
- **PASS** requires all of these:
  - The workflow reaches `Completed` within **15 min** of starting.
  - The result equals the expected string.
  - The event history contains exactly one `WorkflowExecutionCompleted`,
    one `TimerFired`, and three `ActivityTaskCompleted`, each for a distinct
    activity.
  - The history contains no `WorkflowExecutionFailed`, `…TimedOut` or
    `…Terminated` event.
- **FAIL:** any of the above.

---

## End-state checks

The End state says: "deploy in dependency order with anti‑affinity, resource
budgets, backups and recovery tests".

### G14-E1 — dependency order

- **Class:** read.
- **Method.** Read the `creationTimestamp` of each object below. Read also
  the time each Argo CD Application first reported `Healthy`, from its
  operation history.
- **PASS:** each stage started only after the one before it was ready:

  | Stage | Object | Ready before the next stage started |
  |---|---|---|
  | 1 | the four Namespaces | — |
  | 2 | `wave6-safeguards` objects (ResourceQuota, LimitRange, StorageClass) | yes |

  **Stage 2, clarified 2026-09-24** (`criterion-change-e1-2026-09-24.md`):
  stage 2's *namespaced* objects (the ResourceQuotas and LimitRanges) must
  start after stage 1. The *cluster-scoped* StorageClass has no dependency on
  stage 1 and is exempt from "after stage 1", but it must exist before stage 3
  and before any PVC uses it.
  | 3 | Deployment `cnpg-controller-manager` | Healthy |
  | 4 | Cluster `main` | Ready |
  | 5 | Temporal schema Job (when Temporal exists) | — |

  Also, NATS and Redis were created after stage 2.

### G14-E2 — anti-affinity and placement

- **Class:** read.
- **PASS** requires all of these:
  - **Spread.** CNPG instance pods of `main`: 3 pods on 3 distinct nodes.
    NATS pods: 3 pods on 3 distinct nodes.
  - **Required rules.** The Cluster's `podAntiAffinityType` is `required`,
    and the NATS StatefulSet has a
    `requiredDuringSchedulingIgnoredDuringExecution` hostname rule.
  - **O9 placement.** For every PVC bound through `longhorn-strict-local`:
    - the Longhorn volume has exactly 1 replica
    - that replica's `nodeID` equals the node of the pod using the PVC
    - `dataLocality` is `strict-local`
  - **Class exclusivity.** No PVC in the four namespaces uses any other
    StorageClass.

### G14-E3 — resource budgets

- **Class:** read.
- **PASS** requires all of these:
  - **Requests and limits.** Every container and init container of every
    pod in the four namespaces has both CPU and memory requests and limits.
  - **Quota headroom.** Each ResourceQuota's `used` is below its `hard` for
    every resource.
  - **1-hour soak** after all Gate 14 workloads are Ready:
    - no container is `OOMKilled` and no restart count increases
    - peak memory working set is recorded against each container's request
      and limit, queried from VictoriaMetrics, not `kubectl top`

  Peak usage is reported, not judged, because budgets are resized from it.

### G14-E4 — backups

- **Class:** read, plus G14-C1.
- **PASS** requires all of these:
  - The `ScheduledBackup` `main-nightly` produced at least one `Backup` with
    phase `completed`, method `plugin`, within the 24 h before the run.
  - G14-C1 passed.
- **Scope, stated rather than invented.** CNPG is the only Gate 14 producer
  with a defined backup path (CLAUDE.md §6: the backup producers are etcd,
  CNPG, Longhorn and MinIO). Temporal's durable state lives in the
  dedicated CloudNativePG Cluster `temporal` (O12), which has its own Barman
  Cloud backup to the same bucket. That backup is not part of this criterion.
  Its restore was tested live by G14-TR on 2026-09-25 and passed
  (`temporal-restore-method.md`, `g14-tr-20260925t064425z-94da26de.txt`).
  G14-TR is not a Gate 14 criterion.
- **Not backed up, by design.**
  - Redis is a cache and has no backup by design.
  - NATS JetStream is transport only and has no backup of its own (ordering
    decision O13, 2026-09-25). Events an application must not lose are held
    in a transactional outbox in its CloudNativePG database, which CNPG PITR
    restores. The outbox keeps sent rows too, and re-publishes everything it
    holds after a restore. NATS is redeployed empty
    from Git. Its in-cluster protection is R3 replication, tested by G14-E5.
    O13 adds no Gate 14 criterion.

### G14-E5 — recovery tests

- **Class:** create and disrupt.
- **PASS** requires all of these:
  - G14-C2 passed (CNPG).
  - G14-C4 passed (Redis).
  - G14-C5 passed (Temporal).
  - The NATS recovery test below passed.
- **NATS recovery test.**
  1. With a 3-replica stream `G14_E5_<nonce>`, publish continuously at
     20 msg/s with unique `Nats-Msg-Id`s.
  2. Delete the stream **leader's** pod with grace period 0.
  3. Keep publishing for 60 s, retrying each unacked publish for up to 30 s.
- **NATS recovery PASS** requires all of these:
  - **No data loss.** Every message that received a PubAck is later
    delivered to a fresh consumer. Delivery is at least once, and duplicates
    are allowed: consumers must be idempotent (CLAUDE.md §7).
  - **Leadership.** A new leader is elected within 30 s.
  - **Rejoin.** The deleted peer rejoins, and the stream reports 3 `current`
    replicas within 5 min.
  - **Sequence.** The stream's `last_seq` equals the number of distinct
    acknowledged `Nats-Msg-Id`s.

---

## Stop-condition assertions

A triggered assertion makes the gate FAIL whatever the checks say.

| Id | Plan clause | Assertion (triggers when …) |
|---|---|---|
| G14-S1 | "Two‑instance database accepted as fully HA without risk record" | Cluster `main` has `spec.instances` < 3, and `docs/evidence/gates/gate-14/` holds no signed-off risk record for it. |
| G14-S2 | "durable dependency on Redis" | Any of: the Redis pod has a PVC; the live `redis-cache-config` has a `save` other than `""` or `appendonly` other than `no`; any pod spec, ConfigMap or Secret in the four namespaces, other than Redis's own, references `redis-cache` while it also backs a durable store; G14-C4 fails. |
| G14-S3 | "missing WAL restore" | G14-C2 does not pass, or passes without marker A being present. |
| G14-S4 | "quorum members co‑located" | Two ready instances of cluster `main`, or two ready NATS peers, share a node, or either relies only on *preferred* anti-affinity. Temporal is added when it exists, if it runs replicated. |

---

## O10 bound checks

These are the conditions under which ordering decision O10 lets Gate 14
workloads run without network enforcement. They are gate criteria for as long
as O10 is active.

| Id | Class | PASS requires |
|---|---|---|
| G14-B1 | read | For each of the four namespaces, the namespace-scoped list `kubectl get networkpolicies,ciliumnetworkpolicies -n <ns>` is empty. (`longhorn-system`'s chart policies are the recorded exception, outside this list.) |
| G14-B2 | read | No live `CiliumClusterwideNetworkPolicy` has an `endpointSelector`, or a `specs[]` entry with one, that could match a pod in the four namespaces. Host-only policies (a `nodeSelector` and no `endpointSelector`) are allowed. The matching rules are the ones `lint-wave6-network-deferral.py` applies. |
| G14-B3 | test-write | PostgreSQL, from a test pod: `sslmode=disable` is rejected with a `pg_hba.conf … no encryption` error. `sslmode=verify-full` with the cluster CA succeeds and reports TLSv1.3. A wrong password is rejected. |
| G14-B4 | test-write | NATS: a connection without credentials gets `Authorization Violation`. A plaintext client is refused, because the server requires TLS. A wrong password is refused. `gate14` over verified TLS can publish. Plain HTTP to 8222 is refused, and HTTPS answers. |
| G14-B5 | test-write | Redis: plaintext is refused or reset. TLS without auth gets `NOAUTH`. `default` gets `WRONGPASS`. A TLS 1.2 handshake is refused. `gate14` over verified TLS 1.3 works. |
| G14-B6 | read | Every Git-sourced Secret in the four namespaces carries `veridex.io/credential-class=test-only-O10`. Any other Secret there is listed with the controller that created it, such as cert-manager or CNPG. |
| G14-B7 | read | Test data only: cluster `main` holds no database other than `postgres`, `template0`, `template1` and `gate14`. Temporal's databases are not in `main`: O12 put them in the separate Cluster `temporal`. `gate14` holds no schema other than the harness's own. No JetStream stream exists outside the `G14_` prefix. |
| G14-B8 | read | Served-API inventory. Every API group and resource that `kubectl api-resources` reports is compared with `docs/security/network-policy-api-inventory.yaml`. PASS requires all of: every served API matching the inventory's policy-capable pattern is listed there; every `covered` API is listed, whether served or not; no `CiliumNodeConfig` object exists; `kube-system/cilium-config` has `enable-policy` = `default`; every `steering` class API has 0 objects that select pods in, or route traffic to Services in, the four namespaces. |
| G14-B9 | read | Admission guard is live and unchanged. The three ValidatingAdmissionPolicies and bindings named in `kubernetes/cluster/policies/o10-network-policy-deferral.yaml` exist live, and every field the committed file sets is equal live. Values the API server defaults in and stores (`matchConstraints.resourceRules[].scope`, `matchPolicy`, empty `namespaceSelector`/`objectSelector`) are not drift. Each policy's `status.typeChecking` reports no expression warnings. No Argo CD *suppression* annotation is set on the guard objects: `argocd.argoproj.io/compare-options`, `sync-options`, any `ignore-*`, `refresh`, or any `hook*`; `argocd.argoproj.io/tracking-id` is expected controller metadata and does not fail this check. A server-side dry run (`kubectl create --dry-run=server`) of a NetworkPolicy in each of the four namespaces is denied by `veridex-o10-deny-namespaced-network-policy`. That dry run writes nothing, but it needs create permission; the default identity is read-only, so it runs only when authorized. |
| G14-B10 | read | Argo CD's global configuration cannot suppress guard drift. The live `argocd/argocd-cm` has no `resource.customizations.ignoreDifferences.*`, `resource.exclusions`, `resource.inclusions` or `resource.compareoptions` entry that covers `admissionregistration.k8s.io` (explicitly, or through `*` or `all`). No Argo CD *suppression* annotation is set on the live guard objects: `argocd.argoproj.io/compare-options`, `sync-options`, any `ignore-*`, `refresh`, or any `hook*`. `argocd.argoproj.io/tracking-id` is expected controller metadata and does not fail this check (corrected 2026-09-22: the earlier wording forbade every `argocd.argoproj.io/*` annotation, which the controller always sets, so it could never pass). The Application that renders the guard reports `Synced`, with automated sync and `selfHeal: true` live. |
| G14-B11 | read | **Closure prerequisite P1: scheduled drift check.** A scheduled, read-only job runs G14-B9 and G14-B10 while O10 is active. The evidence names all of these: where it runs, and why that place is independent of what it checks; the identity it uses, with a recorded **denied** write attempt proving it is read-only; the alert destination, with a recorded test alert received; the missed-run detection (a dead-man alert when no successful run reports within the interval), with a recorded test that it fires; and the interval. PASS requires all five recorded. |
| G14-B12 | read | **Closure prerequisite P2: enforceable review.** `main` requires code-owner review. CODEOWNERS names owners for `kubernetes/cluster/policies/`, `gitops/`, `scripts/lint-wave6-network-deferral.py`, `scripts/lint-network-policy-api-inventory.py`, their tests, `docs/security/network-policy-api-inventory.yaml` and `ansible/roles/argocd-bootstrap/`. The evidence is the branch-protection settings, plus a test pull request on a protected path that cannot merge without owner approval. The emergency bypass is the recorded emergency-access process. **Deferred** under ordering decision O14 (2026-09-25) while the repository has one human builder, until 2027-03-31 at the latest; DEFERRED is not PASS (`criterion-change-b12-2026-09-25.md`). |

**When B9 and B10 run.** Both are mandatory twice:

- **Before merging PR 1.** B9 in its pre-merge form: a server-side dry run
  of the guard file against the live API succeeds. It cannot yet deny
  anything live, because merging PR 1 deploys it. B10 in full.
- **After deployment, and on every scheduled run (B11).** B9 and B10 in full.

A FAIL before merge blocks the merge. A FAIL after deployment is an
incident: O10's guarantee is not being provided. B11 and B12 are
prerequisites for Gate 14 closure. They are not recommendations. The one
exception is B12 while O14 is active: Gate 14 may then close with B12
recorded as DEFERRED.

The CI checks (`lint-wave6-network-deferral.py`,
`lint-network-policy-api-inventory.py`) are best-effort early warnings. No
Gate 14 criterion is satisfied by a green CI run.
(`docs/security/o10-network-policy-deferral.md`)

For as long as O10 is active, Hubble flow capture for the four namespaces is
recorded as input to Gate 33. It keeps flow metadata only: source, destination,
port, verdict and identity; no payloads or headers. It is evidence for Gate 33,
not a Gate 14 criterion.

## Required measurements (input to the O10 mechanism decision)

These are not PASS/FAIL checks. They produce the evidence needed to choose
how the approved 600-second O10 drift-recovery objective is met, and they
must be recorded before that mechanism is selected (owner, 2026-09-22).

| Id | When | Record |
|---|---|---|
| G14-M1 | The first deployment of the `main-cnpg` Application | The Argo CD operation duration (`deployStartedAt` to `deployedAt`, retries included) and the time from Cluster creation to `Ready` with 3 instances. |
| G14-M2 | G14-C2 (restore) | The time from creating `main-restore-<nonce>` to `Ready`, and the operation duration if the restore is driven through Argo CD. |
| G14-M3 | Any Gate 14 Application with hooks or more than one sync wave | Its longest operation duration. |
| G14-M4 | Before the mechanism decision | Argo CD's sync-duration metrics over the full VictoriaMetrics retention (30 days). This needs a query route that is actually read-only: plain `services/proxy` on `vmsingle` is not, because its delete API answers GET without `-deleteAuthKey`. Status (2026-09-24): that route now exists, `vm-readonly` (PRs #203 and #204, `docs/security/kubectl-access.md`). |

Existing live history (2026-09-22) is recorded in
`sync-duration-evidence-2026-09-22.md`: 70 syncs, a maximum of 391 s, and
`cluster-policies` at 310 s (cause under investigation).

## What this specification cannot prove

- **Operating period.** Behaviour under production load or over time; the
  soak in G14-E3 is one hour.
- **Isolation.** Network isolation. It is deliberately absent under O10 and
  belongs to Gate 33.
- **Recovery beyond this cluster.** Restore without this cluster or onto a
  rebuilt one (Gates 16 and 29), and B2 key isolation (Gates 20 and 21).
- **Consistency.** Consistency across producers restored at different times
  (Gate 28).

## Change log

| Date | Change | Reason | Live runs observed before the change? |
|---|---|---|---|
| 2026-09-21 | Added G14-B8 (served-API inventory) and G14-B9 (admission guard live). No criterion was removed or relaxed. | The owner required an admission guard and an inventory of network-policy-capable APIs as O10 controls. | No. No Gate 14 check has run against the cluster. |
| 2026-09-21 | Added G14-B10 (live Argo CD global config cannot suppress guard drift). No criterion was removed or relaxed. | Review round 4 finding U3: Git checks cannot see an `argocd-cm` edited on the cluster. | No. No Gate 14 check has run against the cluster. |
| 2026-09-21 | Added G14-B11 (scheduled drift check) and G14-B12 (enforceable code-owner review) as closure prerequisites; B9/B10 made mandatory before merge and after deployment; stated that no criterion is satisfied by CI. No criterion was removed or relaxed. | The owner closed the hardening loop on 2026-09-21 on the basis that CI is early warning and the admission guard, review and live detection are the controls. | No. No Gate 14 check has run against the cluster. |
| 2026-09-22 | Added required measurements G14-M1 to M4 (sync and bootstrap durations). These are not criteria; no criterion was removed or relaxed. | The owner requires CNPG bootstrap and recovery durations, and a longer sync record, before choosing the O10 mechanism. | No. No Gate 14 check has run against the cluster. |
| 2026-09-22 | Corrected G14-B9 and G14-B10: they forbid Argo CD *suppression* annotations rather than every `argocd.argoproj.io/*` annotation, because the controller always writes `tracking-id`, and B9 states that API-server default values are not drift. No criterion was relaxed: every suppression mechanism previously covered is still forbidden, and B9 gains the annotation clause it lacked. | As written neither criterion could pass: `tracking-id` is always present, and the live `spec` always carries server defaults. | Yes. G14-B9 PASSED on 2026-09-22 (`b9-2026-09-22.md`); G14-B10 remains FAIL on P1. |
| 2026-09-24 | Landed on `main` verbatim from `5086629`, then: G14-C5 status (Temporal built under O12; C5 passed); E4 scope and B7 wording updated for O12 (Temporal on its own Cluster `temporal`); M4 notes the read-only query route now exists; sources add O11 and O12. None of these changes a criterion. | The spec lived only on a branch while documents on `main` cited it, and those passages described decisions that have since been made. | Yes: C1–C5, E1–E4 and S1–S4 had run. |
| 2026-09-24 | **Criterion change, G14-E1 stage 2:** namespaced safeguards must follow the namespaces; the cluster-scoped StorageClass is exempt from "after stage 1" but must precede stage 3 and any PVC. Decided by the owner ("accept E1 as clarified") and recorded in its own commit, `criterion-change-e1-2026-09-24.md`. | The StorageClass was created 12 s before the namespaces on 2026-09-22. It is not namespaced, and it was first used about 9 h later, after every namespaced safeguard existed. The underlying Argo CD ordering gap is an open finding in `docs/security/open-remediation-register.md`; it is not waived here. | Yes: E1 FAILED under the old wording at 2026-09-24T15:31:36Z (kept) and PASSED under the new one at 15:49:52Z. |
| 2026-09-24 | **Implementation notes for the C1–C4 harness (`tools/gate14-data-harness`).** No criterion was changed or relaxed. C2 step 3: T is the first whole second at least 3 s after marker A's `created_at` (PostgreSQL time), not a raw `now()`, because CloudNativePG's `targetTime` is RFC 3339; it therefore satisfies "at least 2 s after A's commit" with margin. "Rows committed at or before T" is counted by `created_at <= T`, which is exact here because each marker commits alone and the markers near T are seconds apart. C4 is stricter than written: a replaced (not just restarted) pod in `veridex-database` or `veridex-messaging` also fails, and all 1000 keys must exist before the loss. Every evidence file states its limitations. | Transparency: these choices were made while implementing, after the spec was fixed, and each evidence file discloses them. | Yes: C1–C4 PASSED on 2026-09-24 with these implementations. |
| 2026-09-24 | **Implementation notes for G14-E5 (`tools/gate14-data-harness -checks e5`, worker subcommand `nats-e5`).** No criterion was changed or relaxed. C2, C4 and C5 are judged from their evidence files, which count only as a live Gate 14 PASS for that check against the ledger's cluster. They are judged before anything is created or deleted, and nothing is disrupted unless all three pass. The worker names the stream leader on one log line; the harness deletes that pod (grace 0, UID precondition) only while all three NATS pods are Ready. Leadership and rejoin times are measured from that line, which precedes the deletion, so they are upper bounds. "Keep publishing for 60 s" runs to 60 s after the new leader is first seen, which is at least 60 s after the deletion. Stricter than written: the run also needs `test-write` (the stream and messages are test data); rejoin must also hold in the final stream observation, and the harness separately requires the deleted pod to be back under a new UID and Ready, so a stale `current` cannot pass; "no data loss" needs at least one acknowledged message; and the run is FAIL if no publish was acknowledged after the new leader. | Transparency: these choices were made while implementing, after the spec was fixed, and each evidence file discloses its limitations. | No. G14-E5 has not run against the cluster. |
| 2026-09-25 | E4 scope note: the `temporal` Cluster's restore is no longer "not yet tested". G14-TR (not a criterion) passed live on 2026-09-25. No criterion was added, changed or relaxed. | The note described a gap that has since been closed. | Yes: G14-TR PASSED on 2026-09-25 (`g14-tr-20260925t064425z-94da26de.txt`). |
| 2026-09-25 | E4 scope note: the open NATS backup question is closed by ordering decision O13 (NATS is transport only; events are protected by a CNPG outbox and replayed after a restore). Sources list adds O13. No criterion was added, changed or relaxed. | The owner decided the question on 2026-09-25 ("i pick A"). | Yes: C1–C5, E1–E5 and G14-TR have run live. B11 and B12 (P1, P2) are still blocked. No check depended on this note. |
| 2026-09-25 | **Criterion change, G14-B12:** may be recorded as DEFERRED, not PASS, at Gate 14 closure while ordering decision O14 is active (one human builder; ends when a second trusted human accepts write access, or 2027-03-31). What B12 requires is unchanged. B11 is not deferred. Decided by the owner ("option B") and recorded in its own commit, `criterion-change-b12-2026-09-25.md`. | B12 cannot pass with one human: GitHub does not let an author approve their own pull request, and `enforce_admins` is on. | No. G14-B12 has never run; it was recorded BLOCKED on 2026-09-22. |
