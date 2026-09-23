# Gate ledger — Veridex cluster production end-state plan, Revision 3

Maintained by `.claude/skills/veridex-gate/SKILL.md`. **The three tables are
append only.** Never edit or renumber a row; a reopened gate is recorded in the
reopen log and gets a new row when it closes again, and a changed ordering
decision is a new row that names the row it supersedes.

Plan: `docs/Engineering Documents/Initial Stages Plan.txt`

## Position

Last gate deliverable **D121**, last gate exit-gate check **EG130** (Gate 12,
closed 2026-09-20). The next closed gate starts at **D122** and **EG131**.

**Correction, 2026-09-20.** The paragraph below said the next closed gate would
start at D105/EG109. Gate 32 had already taken D105–D110 and EG109–EG118 when
it closed on 2026-09-19, so that start point was stale; Gate 12 therefore
continues from D111/EG119. The rule the paragraph states is unchanged: numbers
spent by the Public TLS gap-closure plan are spent whether or not they are ever
built, and this Position line must be moved past any it allocates before the
next gate closes.

**Correction, 2026-09-22 (decision O11's wording).** Row O11 describes
B10-A as treating an absent `spec.syncPolicy.retry` "explicitly as no
retries". That paraphrase is factually wrong for automated syncs.

- In Argo CD v3.5.3, `autoSync` starts every automated operation with
  `RetryStrategy{Limit: 5}`, and replaces it only when a policy is set.
- So an absent policy means 5 retries with the built-in 5 s ×2, 3 m backoff.
  That is not zero retries, and not a documentation example.
- The owner's actual requirement stands and is what the check implements:
  treat the absence explicitly, and do not substitute example defaults.
- The O11 row itself is not edited (the table is append-only). Found by the
  focused Tier 2 review (finding X3), 2026-09-22.

**Numbers allocated outside the gates.** The Public TLS gap-closure plan
(`docs/Engineering Documents/Gap Closure Plan — Public TLS.md`, Revision 3)
uses this same cumulative sequence, confirmed by the repository owner (its
decision R1, 2026-09-16). It holds **D63–D104** and **EG68–EG108**, some built
and some only allocated; see its §0 table. Those numbers are spent whether or
not they are ever built. The next closed gate therefore starts at **D105** and
**EG109**. If that plan allocates more numbers before the next gate closes, move
this start point past them. When that plan completes, record its final range
here.

**Gate 12 deferred criterion.** Gate 12 closed **PASS** with exit-gate check
**EG121 ("MinIO paths are excluded") DEFERRED to Gate 13**, not passed. No MinIO
exists at Gate 12, so the exclusion cannot be shown behaviourally; Gate 12
establishes only that Longhorn's single data path is `/var/lib/longhorn/`, that
its StorageClass is not the cluster default, and that no MinIO-claimed PV is
Longhorn-backed. Gate 13 owns the behavioural proof, and its own stop condition
("shared storage path, Longhorn‑backed data") is the check. Authorized by the
repository owner, 2026-09-20; full wording in ordering decision **O7** below and
in `docs/evidence/gates/gate-12/closure.md` Sec.6 EG121. Gate 13 must not close
without it.

**Gate 11 tracked exception.** Gate 11 closed **PASS** with one disclosed,
user-accepted exception rather than a fully clean hardening pass:
`kubernetes/cluster/policies/argocd-health-probes.yaml` admits ports
8080/8082/8084 by L4 port alone (not path-restricted), which over-grants
the full ArgoCD UI/API/gRPC surface on those ports, not just the /healthz
probe, to any source matching host/remote-node/health, the pod CIDR, or
(compensating for a separate, still-unfixed Cilium identity-
misclassification bug) the `world` entity. An L7 fix was implemented and
rolled out live, immediately caused a real production regression
(argocd-server/repo-server/application-controller probe failures with
climbing restart counts), and was reverted within minutes — see
`docs/evidence/gates/gate-11/closure.md` Sec.7.2 for the full finding,
attack, and revert record. Accepted as a tracked exception by the
repository owner, 2026-09-15, rather than holding closure for a safer L7
approach. Any gate that later touches Argo CD's network exposure should
revisit this.

**Gate 10 stop-condition deviation.** Gate 10 closed **PASS** despite its own
stop condition ("writable repo key") being triggered: the deployed
`ARGOCD_REPO_PAT` was found live to carry near-full account-admin GitHub
scope, not read-only. This is an explicit, disclosed operator override of
the plan's own stop-condition rule, not a finding that the condition didn't
apply — see `docs/evidence/gates/gate-10/closure.md`'s deviation note and
`pat-scope-finding.txt` for the full account. Treat `ARGOCD_REPO_PAT`'s scope
as an open risk in any later gate that touches repository credentials.

**Gate 9 implementation note.** The plan's End state for Gate 9 names "k3s's
native S3-compatible snapshot target" as the off-cluster upload mechanism.
That mechanism was tried, live, against the exact pinned k3s version and
found incompatible with Gate 8's Object-Lock-enabled bucket (it never sends
the `Content-MD5`/`x-amz-checksum-` header B2's Object Lock requires — full
finding in `docs/evidence/gates/gate-09/native-uploader-incompatibility.txt`).
With the repository owner's explicit authorization, a sidecar uploader
(`roles/etcd-s3-backup`, built on the already-proven-working `b2` CLI)
replaces it. Gate 9's substantive acceptance evidence is met in full; the
specific tool is not the one the plan's prose names.

**Resolved 2026-09-15:** the plan document has now been amended to describe
the implemented sidecar rather than the native uploader — Gate 9's End
state, the "Highest-priority unresolved issue" section, the k3s/etcd row of
the Recovery objectives table, and the immediate implementation backlog
(which now says explicitly: "The etcd producer is the pinned b2-CLI
sidecar; do not substitute the failed native k3s path in its evidence
row"). Gate 9's row below names the pre-amendment plan commit, which
remains valid: the amendment corrects prose to match what Gate 9 actually
proved and changes no decision it recorded. Gate 17 must assess the
sidecar path.

The plan blob advanced from `4ebc8de` to `64d80e6` at Gate 7's closure (the
Gates 32-35 amendment, Part D; hardening backlog renumbered to Part E). Gates
0-6's rows name the earlier blob and remain valid against the newer one: the
amendment adds gates and cross-references only and changes no decision recorded
for Gates 0-31. A differing plan commit between rows is therefore expected here
and is not the release/cluster mismatch `audit all` looks for.

Evidence recorded before Revision 3 lives in `docs/evidence/legacy/`. It is not
closure evidence; `docs/evidence/legacy/README.md` maps it to Revision 3 gates.

## Closed gates

| Gate | Title | D-range | EG-range | Closed (UTC date) | Plan commit | Tested repo commit | Target identity | Record |
|---|---|---|---|---|---|---|---|---|
| 0 | Repository and provider boundary | D1–D8 | EG1–EG4 | 2026-09-14 | `4ebc8de` | `82a1dd4` | repository `github.com/caribrefresh-source/Veridex-Platform` @ `82a1dd4` | `docs/evidence/gates/gate-00/closure.md` |
| 1 | Operating systems and access | D9–D20 | EG5–EG9 | 2026-09-14 | `4ebc8de` | `3573063` | hosts veridex-server-1/2/3, veridex-agent-1/2 @ `3573063` (SSH host-key fingerprints in `ansible/files/known_hosts`) | `docs/evidence/gates/gate-01/closure.md` |
| 2 | Private network | D21–D21 | EG10–EG13 | 2026-09-14 | `4ebc8de` | `5cb1beb` | hosts veridex-server-1/2/3, veridex-agent-1/2 @ `5cb1beb` (SSH host-key fingerprints in `ansible/files/known_hosts`) | `docs/evidence/gates/gate-02/closure.md` |
| 3 | Host prerequisites and firewall | D22–D24 | EG14–EG19 | 2026-09-14 | `4ebc8de` | `a194cf6` | hosts veridex-server-1/2/3, veridex-agent-1/2 @ `a194cf6` (SSH host-key fingerprints in `ansible/files/known_hosts`) | `docs/evidence/gates/gate-03/closure.md` |
| 4 | k3s control plane | D25–D28 | EG20–EG24 | 2026-09-14 | `4ebc8de` | `ccf4041` | kube-system namespace UID d7d8a462-c503-49ed-a1e0-899f372f9465; API https://10.2.0.100:6443 | `docs/evidence/gates/gate-04/closure.md` |
| 5 | kube‑vip failure behavior | D29–D29 | EG25–EG31 | 2026-09-14 | `4ebc8de` | `9f50972` | kube-system namespace UID d7d8a462-c503-49ed-a1e0-899f372f9465; API https://10.2.0.100:6443 | `docs/evidence/gates/gate-05/closure.md` |
| 6 | Cilium and cluster DNS | D30–D33 | EG32–EG37 | 2026-09-14 | `4ebc8de` | `8bf4f56` | kube-system namespace UID d7d8a462-c503-49ed-a1e0-899f372f9465; API https://10.2.0.100:6443 | `docs/evidence/gates/gate-06/closure.md` |
| 7 | Verification automation | D34–D37 | EG38–EG41 | 2026-09-14 | `64d80e6` | `64d80e6` | kube-system namespace UID d7d8a462-c503-49ed-a1e0-899f372f9465; API https://10.2.0.100:6443 | `docs/evidence/gates/gate-07/closure.md` |
| 8 | Backup foundation | D38–D40 | EG42–EG46 | 2026-09-15 | `bc27a0a` | `f287056` | Backblaze B2 account c1beac90ce56; bucket veridex-etcd-backup, bucketId 4c818bbe7abca920ac0e0516 | `docs/evidence/gates/gate-08/closure.md` |
| 9 | etcd recovery | D41–D47 | EG47–EG51 | 2026-09-15 | `bc27a0a` | `212122c` | kube-system namespace UID d7d8a462-c503-49ed-a1e0-899f372f9465; API https://10.2.0.100:6443; Backblaze B2 bucket veridex-etcd-backup, bucketId 4c818bbe7abca920ac0e0516 | `docs/evidence/gates/gate-09/closure.md` |
| 10 | Argo CD handover | D48–D53 | EG52–EG56 | 2026-09-15 | `bc27a0a` | `145df11` | kube-system namespace UID d7d8a462-c503-49ed-a1e0-899f372f9465; API https://127.0.0.1:6443 (local kubeconfig on veridex-server-1; same cluster, confirmed by UID match against Gates 4-9's VIP-addressed https://10.2.0.100:6443) | `docs/evidence/gates/gate-10/closure.md` (**PASS via explicit operator override of the plan's own stop-condition rule** — see Position note above) |
| 11 | Baseline observability | D54–D62 | EG57–EG67 | 2026-09-16 | `4f591e3e` | `dfc225d7af1bd4c5306b8569f8cc98c08442e5ba` | kube-system namespace UID d7d8a462-c503-49ed-a1e0-899f372f9465; API https://127.0.0.1:6443 (local kubeconfig on veridex-server-1; same cluster, confirmed by UID match against Gates 4-10's VIP-addressed https://10.2.0.100:6443) | `docs/evidence/gates/gate-11/closure.md` (**PASS with one disclosed, user-accepted tracked exception** — see Position note above) |
| 32 | Namespace operationalization | D105–D110 | EG109–EG118 | 2026-09-19 | `f3a94c6` | `758bbab0524f57146fcef07ca15a429294ae01d6` | kube-system namespace UID d7d8a462-c503-49ed-a1e0-899f372f9465; veridex-policy-test namespace UID 75acbe48-0c4c-4c75-8e5a-098802ca82bf; API https://10.2.0.100:6443 | `docs/evidence/gates/gate-32/closure.md` |
| 12 | Longhorn | D111–D121 | EG119–EG130 | 2026-09-20 | `f3a94c6` | `3cdebc4d79408532e8659aff50f4cbc7195e19d2` | kube-system namespace UID d7d8a462-c503-49ed-a1e0-899f372f9465; API https://127.0.0.1:16443 (SSH tunnel to veridex-server-1:6443; same cluster, confirmed by the UID check in `scripts/start-netcup-kube-tunnel.ps1`); hosts veridex-server-1/2/3, veridex-agent-1/2 (SSH host-key fingerprints in `ansible/files/known_hosts`) | `docs/evidence/gates/gate-12/closure.md` (**EG121 DEFERRED to Gate 13** under ordering decision O7 — see below) |

## Reopen log

| Date (UTC) | Gate | Trigger | Evidence | Cascaded to |
|---|---|---|---|---|

## Ordering decisions

| # | Date (UTC) | Conflict | Decision | Decided by |
|---|---|---|---|---|
| O1 | 2026-09-13 | Plan: "Execute each gate in order and stop on the first unmet dependency." Gate 13: the MINIO_KMS_SECRET_KEY incident "(Gate 22) is closed before this gate can pass", with scheduling "enforced per Gate 23" and "capacity thresholds per Gate 24", and a stop condition of "capacity below safety threshold". Gate 22: "must complete before … Gate 13 or Gate 24 can pass." In strict numeric order Gate 13 closes before Gate 22, so neither can close. | Gate 13 may be **built** (MinIO deployed, not approved for production) once Gates 0–12 are closed. Gates 22, 23 and 24 then close, in that order, before Gate 13 **closes**. Their dependencies are Gates 0–12 plus Gate 13's deployment — not Gates 14–21. Gate 14 is not built until Gate 13 closes. | Repository owner, 2026-09-13 session, adopting the resolution proposed there |
| O2 | 2026-09-15 | Gate 8: "Exact bucket architecture, credential mechanism and Object Lock activation are specified in Gates 18–21." Gate 21: "One key per producer/bucket pairing" for producers (CloudNativePG, MinIO, Longhorn, k3s etcd) that do not exist until Gates 9, 12, 13 and 14 close. Neither side can go first under strict numeric order: Gate 8 names Gates 18–21 as its own specification, and Gate 21 cannot fully close before producers built at Gates 9/12/13/14, which themselves follow Gate 8 in numeric order. | Gate 8 **builds and closes now** on its own self-contained acceptance evidence (one protected test bucket, Object Lock two-phase activation per Gate 19, one writer key + one restore key under the application-key model of Gates 20–21) — using Gates 18–21's text as design reference, not as a closure blocker. Gates 18–21 close later, incrementally, as their own fuller requirements become satisfiable: Gate 18 once all six buckets are formally defined, Gate 20 once full account isolation is audited, Gate 21 only once each producer exists (Gates 9/12/13/14) and gets its own scoped key. Mirrors O1's split exactly. | Repository owner, 2026-09-15 session, adopting the resolution proposed there |
| O3 | 2026-09-15 | Gate 9: "see Gate 17, veridex-etcd-backup in Gate 18." Gate 17's "k3s etcd" row requires proof of "Scheduled upload, listing, pruning and isolated restore" — substantively Gate 9's own acceptance evidence — but Gate 17 as a whole cannot close until all six producer rows (CloudNativePG, Velero, MinIO, Longhorn, k3s etcd, audit exporter) are each proven, at gates (12, 13, 14) that follow Gate 9 in numeric order. `veridex-etcd-backup` (Gate 18) already exists live, created at Gate 8. | Gate 9 **builds and closes now** on its own self-contained acceptance evidence (two observed scheduled snapshot cycles, local and remote retention verified, download, isolated restore, API query of restored objects) against the real `veridex-etcd-backup` bucket and `ETCD_S3_ACCESS_KEY`/`ETCD_S3_SECRET_KEY` Gate 8 already created — using Gate 17's "k3s etcd" row and Gate 18's bucket text as design reference, not a closure blocker. Gate 17 closes later, once every producer row is proven at its own gate; Gate 9 proving its own row now is a contribution toward that, not something blocked by it. Mirrors O1 and O2 exactly. | Repository owner, 2026-09-15 session, adopting the resolution proposed there |
| O4 | 2026-09-15 | Gate 10: "Gate 32 (namespace enumeration) runs here ... every namespace name used by the rollout waves below and by Gate 11 onward must be resolved and committed before any wave begins." Gate 11: "Wave 1 of the namespace rollout (dedicated test namespace) opens here, once Gate 32 has resolved its name ... Gate 34 (namespace RBAC) begins riding along at this same wave." Gate 32 is a higher-numbered, unbuilt gate; in strict numeric order Gate 11 closes before Gate 32, but Gate 11's own Wave 1 text is conditional on Gate 32. Same deadlock shape as O1-O3. | Gate 11 **builds and closes now** on its own self-contained End state/Acceptance evidence/Stop condition (node, etcd snapshot, disk, Cilium, DNS and Argo reconciliation alerts; metrics/events/logs coverage; Hubble flow visibility) — none of which name a namespace. Precedent: Traefik (Wave 7 "cluster services") was already deployed live into `kube-system` ahead of Gate 32's namespace map (PR #18), establishing that cluster-infrastructure deployment is not blocked on Gate 32 — only the namespace's *P0-P6 NetworkPolicy enforcement promotion* is (Wave 7, later). Gate 11's `monitoring` namespace is built the same way: a new, plain, unlabeled namespace now; Gate 32 may later confirm/rename it as the resolved Wave 7 name. Wave 1's dedicated test namespace and Gate 34's RBAC riding alongside it are deferred until Gate 32 closes and resolves that name. Mirrors O1-O3 exactly. | Repository owner, 2026-09-15 session, adopting the resolution proposed there |
| O5 | 2026-09-17 | Plan: "Resolve the §6 conflict below (SOPS + age vs. SealedSecrets and Longhorn) before Gate 13 or Gate 24 close", and Gate 17 requires a proven Velero row. But the plan has no §6, and `.claude/CLAUDE.md` §6 (Approved Stack) lists SOPS + age while listing neither Sealed Secrets, Longhorn nor Velero. `docs/architecture/proposed-gitops-structure.md` already says "No Velero". Neither mechanism was deployed when this was decided: no `.sops.yaml`, no SOPS-encrypted file and no SealedSecret on main. | **Longhorn: approved**, scoped exactly as the plan scopes it (Gates 12, 26, 27): replicated block storage for suitable PVCs, never MinIO data. **Secrets: SOPS + age only; Sealed Secrets is not adopted.** Reasons: (1) one mechanism covers both owning layers. Host secrets rendered by Ansible (such as the B2 credentials in `roles/etcd-s3-backup`) cannot use Sealed Secrets, which only decrypts inside the cluster, so adopting it would mean running two mechanisms. (2) Recovery: the plan escrows "SOPS age" material in `veridex-recovery-keys` (Gate 18). An escrowed age key decrypts Git on a rebuilt cluster (Gate 29). Sealed Secrets would first need its controller's private key restored into a live cluster, which adds a step to the recovery order. (3) The plan's Gate 21 already says "Keys are encrypted through SOPS in Git". Implementation cost, carried to Gates 21/22: Argo CD needs a decryption path, planned as a KSOPS config-management-plugin sidecar on the repo-server, with the age private key mounted only there. Bootstrap secrets stay Ansible-owned (Gate 10). **Velero: not adopted.** Every data set already has one native restore path: Git plus etcd snapshots for API objects, Longhorn backupstore for Longhorn PVCs, Barman Cloud for CNPG, and replication for MinIO. Velero would give PVC data a second, overlapping restore mechanism, which CLAUDE.md §9 forbids, and would add load to a capacity-constrained cluster. Gate 17's Velero row is withdrawn by plan amendment. Revisit only if a workload appears whose data has no native backup path. | Repository owner, 2026-09-17 session, delegating the call to best-practice advice ("advise and use best practices to resolve") and adopting the resolution proposed there |
| O6 | 2026-09-19 | Gate 12 End state: "Final tiering and node feasibility are specified in Gate 26; interaction with CloudNativePG replication in Gate 27." Gate 26 stop condition: "The plan must resolve whether three nodes actually have suitable Longhorn capacity before longhorn-critical is used — the two large RS 2000 agent disks alone cannot provide three node-level replicas." In strict numeric order Gate 12 closes before Gates 26 and 27. Gate 12's own stop condition already requires "at least three eligible nodes" or an accepted risk. | Gate 12 **builds and closes now** on its own End state/Acceptance evidence/Stop condition, including proving three eligible storage domains that exclude MinIO paths (or recording an explicit accepted risk). Gate 12 does **not** create or use `longhorn-critical` or any other final Gate 26 tier; Gate 26 closes later and owns final tiering and workload assignment, and Gate 27 owns the CNPG interaction. Neither is a Gate 12 closure blocker. Mirrors O1-O4. Authorization scope: this row records the ordering decision only. It does not authorize any cluster mutation; each mutation needs its own §6 authorization. | Repository owner, 2026-09-19 session, replying "I authorize building longhorn" to the resolution proposed there |
| O7 | 2026-09-20 | Gate 12 End state: "MinIO paths are excluded." No MinIO exists until Gate 13, so the exclusion cannot be shown behaviourally at Gate 12. Gate 13's own stop condition already includes "shared storage path, Longhorn‑backed data". | Criterion G12-C3 is recorded as **DEFERRED to Gate 13**, an explicitly authorized dependency, **not** a Gate 12 pass. Gate 12's closure record must name Gate 13 as its owner and state what Gate 12 does establish (Longhorn's only data path is `/var/lib/longhorn/`; its StorageClass is not the default, so a PVC naming no class is never provisioned onto Longhorn; no MinIO-claimed PV is Longhorn-backed). Gate 13's closure must show that MinIO's data volumes are not Longhorn-backed and that its data paths do not overlap `/var/lib/longhorn/`. No amendment to the plan: Gate 13's existing stop condition is the check. Wording: `docs/evidence/gates/gate-12/verifier-package.md` section 7. | Repository owner, 2026-09-20 session, replying "I agree with all your suggestions proceed as recommended" to the request to authorize that wording |
| O8 | 2026-09-21 | O1's final sentence: "Gate 14 is not built until Gate 13 closes." Gate 13 is built and deployed but cannot close until Gates 22, 23 and 24 close first (O1). The plan's default rule ("Execute each gate in order and stop on the first unmet dependency") makes Gate 13 a dependency of Gate 14. | **Supersedes O1's final sentence only; the rest of O1 stands.** Gate 14 may be **built** now, while Gate 13 stays built and not closed. Gate 14 still does **not close** until Gate 13 has closed (22 → 23 → 24 → 13, per O1), so the default numeric dependency is unchanged for closure. After the Gate 14 build, work returns to Gate 13's closure path. A Gate 14 build must not change any Gate 13 deliverable (`kubernetes/platform/object-storage/`, `gitops/platform/minio/`, the MinIO PVs, the `minio-local` StorageClass or the `veridex.io/storage-domain=minio` node labels). If it needs one, it stops and reports rather than changing it. Authorization scope: this row records the ordering decision only. It authorizes no cluster, Backblaze B2 or Git-history mutation; each needs its own skill §6 authorization. | Repository owner, 2026-09-21 session: "change the ordering and build gate 14 now and return to 13 after" |
| O9 | 2026-09-21 | Gate 27: "The plan must decide whether PostgreSQL uses local/single‑replica storage plus CNPG replication, or Longhorn‑replicated volumes plus CNPG replication ... only with measured latency, failure and recovery evidence." Gate 14 deploys CloudNativePG (and NATS JetStream, whose R3 streams raise the same question) and cannot create a PVC without deciding it. Gate 27 follows Gate 14 in numeric order. | Gate 14 **builds with Longhorn single-replica, `dataLocality: strict-local` volumes** for CloudNativePG instances and NATS JetStream peers. Application-level replication (CNPG streaming replication across 3 instances; JetStream R3) is the only replication layer for these data sets, and Longhorn does not replicate them a second time. Pods are held to the three Longhorn disk nodes (`node.longhorn.io/create-default-disk=true`: veridex-agent-1, veridex-agent-2, veridex-server-3) by required node affinity, and to distinct hosts by required pod anti-affinity. The StorageClass is a Gate 14 class, not one of Gate 26's final tiers. Gate 26 still owns final tiering. Accepted consequence: a strict-local volume cannot move, so while its node is down that instance or peer stays down, and it is replaced by application re-clone/re-sync rather than volume failover. **Gate 27 closes later**, on measured latency, failure and recovery evidence against this model, and may reverse it. Authorization scope: this row records the decision only and authorizes no mutation. | Repository owner, 2026-09-21 session, selecting "Longhorn 1-replica, strict-local (Recommended)" |
| O10 | 2026-09-21 | `docs/architecture/namespace-map.md` "Promotion invariant": "No production pod starts until its namespace's deny policy and minimum DNS, probe, monitoring, quota, ServiceAccount and RBAC controls have landed as one bundle." The plan (Gate 14 sequencing; Namespace rollout order): "Wave 6 must not enforce until Gate 33 has resolved the Wave 5/Wave 6 NATS and Temporal overlap against Gate 14's manifests." On Cilium, any policy that selects an endpoint, including an allow policy, places that traffic direction into default-deny, so a landed policy set cannot also be non-enforcing. | **Wave 6 declaration before network enforcement.** Gate 14 may create and run workloads in the covered namespaces before Gate 33, provided namespace-scoped non-network safeguards are live first. **Coverage:** `cnpg-system`, `veridex-database`, `veridex-messaging`, `veridex-derived` only. **Live before any workload:** Namespace with ownership and lifecycle labels; ResourceQuota (including storage and PVC-count caps) and LimitRange; dedicated ServiceAccounts, never `default`; `automountServiceAccountToken: false` unless explicitly required and justified; least-privilege Roles/RoleBindings; Pod Security Admission `restricted` (enforce, audit, warn, version-pinned); required secret and configuration interfaces; non-enforcing monitoring objects; the O9 scheduling, affinity and disruption controls. **Declared, never applied while O10 is active:** every `NetworkPolicy`, `CiliumNetworkPolicy` and namespace- or endpoint-selecting `CiliumClusterwideNetworkPolicy` for the covered namespaces, including default-deny, DNS, metrics-scrape, kubelet/probe, inter-service, backup and operator allowances. They are committed in Git outside every Argo CD source path. CI requires `DECLARED=true` and `ENFORCED=false`, including a negative render test over every Application. **Bounds.** Test data only; no production or tenant data. Credentials are test-only and generated, SOPS-encrypted, registered as non-production in the secret register, and must be rotated before Gate 15. PostgreSQL: TLS-only through `hostssl`, SCRAM authentication, no plaintext connection path. NATS: TLS and authenticated users, anonymous access disabled. Redis: TLS, ACL users, default user disabled, protected mode enabled, no plaintext listener. **Ends** when Gate 33 closes. **Expires** `2026-10-31T23:59:59Z`: CI fails from `2026-11-01T00:00:00Z` unless an appended decision row renews or closes O10. **Gate 15 cannot close while O10 is active.** **Existing exception, outside Gate 14's changes:** `longhorn-system` already carries seven chart-supplied `NetworkPolicy` objects (Gate 12). They are recorded for Gate 33 review, and Gate 14 does not change them. Gate 14 may build and deploy under this decision but cannot close before Gate 13 (O8). Authorization scope: this row authorizes no B2 bucket, credential or Object Lock action, and no push, merge, deployment, Temporal CNPG exception or Gate 14 closure. Each needs its own authorization. | Repository owner, 2026-09-21 session, authorizing O10 with recommendations 1–3 and the Redis TLS and exact-expiry corrections |
| O11 | 2026-09-22 | O10 requires live checks G14-B9/B10 and a scheduled drift check (P1), and B10 rule 5 bounded the guard's recovery by a combined self-heal wait plus sync timeout of at most 600 s. Live evidence (`docs/evidence/gates/gate-14/sync-duration-evidence-2026-09-22.md`) showed that bound conflating several independent Argo CD clocks. The guard's own Application `cluster-policies` took 310 s on 2026-09-17: a cross-Application ordering race (the AppProject permission was reconciled by `root`) plus retry backoff, not a slow apply. Argo CD v3.5.3 source shows a failed sync to the same revision is never auto-retried. | **Supplements O10; O10 is not rewritten.** **Objective (replaces the 600 s restoration-only reading of B10 rule 5):** "Within 600 seconds of unauthorized O10 guard drift, either the guard is automatically restored and verified, or a high-severity actionable incident alert is successfully delivered. An alert does not authorize continued deployment or make the missing guard acceptable; the affected rollout stops until protection is restored and verified." **Actionable alert** must include: the affected guard object and detected difference; cluster identity; detection timestamp and elapsed time; current Argo CD ownership/sync state; a link or reference to the recovery runbook; delivery to a monitored destination; tested missed-run detection; and evidence that delivery, not merely generation, completed within 600 s. **B10-A (guard recovery):** computed for the guard-owning Application only, from automated sync and self-heal, its `spec.syncPolicy.retry` (an absent policy is treated explicitly as no retries, never as Argo CD's example defaults), `retry.refresh`, applicable sync windows, Application- and system-level ignored fields, global self-heal timing, the global sync timeout, and periodic reconciliation as the fallback for a missed watch event. Deletion drift and failed-apply scenarios are evaluated separately. **B10-B (global timeout safety)** stays open until four inputs exist: the `cert-manager` 391 s root cause; CNPG M1–M4; legitimate hook and wave durations; and an Application retry-policy inventory. A nonzero global sync timeout FAILs B10 without them. **P1** must exist and pass its alert-delivery and missed-run tests before the alert branch can satisfy B10. Until then B10 FAILs with: "The 600-second guard recovery-or-alert objective is not yet demonstrated end to end." **Ordering preflight:** CI FAILs any change that expands an AppProject (whitelist entry, destination or source repository) and introduces a dependent resource through another Application. It requires two staged deployments: the permission first, verified live, and the dependent resource second. A same-change exception is permitted only through an enforceable, tested orchestration mechanism (not a comment, an annotation or an ordinary cross-Application sync wave), and none exists yet. Authorization scope: this row authorizes local implementation, tests and focused review only. It does not authorize a push, P1 changes, live Argo CD changes, a merge or a deployment. | Repository owner, 2026-09-22 session: "Adopt the revised objective and implement the B10 split and ordering preflight locally, followed by focused review" |
| O12 | 2026-09-23 | `.claude/CLAUDE.md` §7: "CloudNativePG: transactional relational data only. Never objects or workflow state." Gate 14's End state deploys Temporal, whose server persists only to a SQL (PostgreSQL/MySQL) or Cassandra store; §6 approves PostgreSQL via CloudNativePG as the only relational engine and no Cassandra. No ADR or decision records how the two fit (Gate 14 build-status conflict 5), and O10 explicitly withholds a "Temporal CNPG exception". | **Temporal's own persistence runs on a dedicated CloudNativePG Cluster owned by the Temporal component.** §7's "never workflow state" governs applications: no application may use CloudNativePG to hold workflow state, and Temporal remains the only workflow-state system. It does not forbid Temporal's internal SQL store. The dedicated Cluster (`temporal`, namespace `veridex-database`) follows the `main` pattern: 3 instances with required hostname anti-affinity on the Longhorn disk nodes (O9), `longhorn-strict-local` data and WAL volumes, TLS-only `hostssl` with SCRAM, no superuser access, Barman Cloud archiving to its own prefix in `veridex-cnpg-backup`, and its own PITR. It is never shared with application databases, and the `main` Cluster never holds Temporal databases. **Accepted consequence:** application and Temporal data sets restore independently, so a disaster recovery must restore both to the **same recovery target time** or workflow history will not match business data; the DR runbook must say so. **Why not the shared `main` Cluster:** it would mix Temporal's schema migrations, upgrades, write load and connection demand into the tenant database, and splitting it later means migrating live workflow history; starting separate is cheap now and easy to reverse. `.claude/CLAUDE.md` §7 gains one clarifying sentence to this effect. The `veridex-database` quota is raised by a separate, reviewed change to fit the three extra instances. Authorization scope: this row records the decision only; the quota change, the Cluster, Temporal Server and each deployment need their own authorization. | Repository owner, 2026-09-23 session: "proceed", adopting the recommendation of a dedicated CloudNativePG Cluster for Temporal |

## Open ordering conflicts

Found by reading every cross-reference in the plan (commit `4ebc8de`). Each is a
forward reference a lower gate depends on, so strict numeric order deadlocks.
Not yet decided — each needs an Ordering decisions row before the lower gate
can close. Remove an entry here only when its decision row is appended.

**This list has not been fully re-derived against plan commit `64d80e6`.** That
amendment (Gates 32-35) adds cross-references of the same shape. The one
directly blocking Gate 11 — Gate 32 must resolve namespace names before the
Wave 1 rollout at Gate 11, with Gate 34 riding along from Wave 1 — is now
decided, see **O4** above. Still not enumerated below or decided: Gate 35 must
be decided by Gate 15, and Gate 29's step 12 is Gate 35's exit check. None
involve Gates 0-7, so none blocked Gate 7's closure; this remaining
re-derivation is owed before Gate 15 closes.

- **Gate 16 ↔ Gate 29.** Gate 16 is "superseded in detail by" Gate 29's drill,
  while every gate after 16 depends on it by numeric order.
