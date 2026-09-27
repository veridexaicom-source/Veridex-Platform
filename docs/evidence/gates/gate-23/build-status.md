# Gate 23 — MinIO scheduling rules — build status

**Build record, not a closure record.** No ledger row is written by a build.
Ordering decision **O1** fixes the sequence as 22 → 23 → 24, then Gate 13, so
Gate 23 cannot close until **Gate 22** closes.

| | |
|---|---|
| Mode | `build` |
| Branch | `feat/gate-23-scheduling-rules` |
| Plan | `docs/Engineering Documents/Initial Stages Plan.txt` @ `f3a94c6`, sha256 `570f85ca…4d10f` (committed, clean) |
| Target identity | repository `github.com/caribrefresh-source/Veridex-Platform`; kube-system namespace UID `d7d8a462-c503-49ed-a1e0-899f372f9465` |
| High-risk | **yes** — MinIO persistence and topology; a monitoring change to the Gate 11 stack |
| Prompted by | The Tier 2 review of Gate 13 (`docs/evidence/gates/gate-13/tier2-review.md`), findings 2 and 3 |

## 1. Dependency check

Per **O1**, Gates 22/23/24 depend on Gates 0–12 closed plus Gate 13
*deployed* — not on Gates 14–21. `VERIFIED` against the ledger: Gates 0–12
all hold current rows, reopen log empty. Gate 13 is deployed with all six
acceptance checks PASS live. Build authorized; closure is not.

## 2. Gate text, verbatim

> **GATE 23 — MinIO scheduling rules**
>
> A preferred topology rule is insufficient. Enforceable requirements:
>
> StatefulSet replicas exactly four.
> Required pod anti‑affinity using kubernetes.io/hostname.
> Exactly four eligible labelled nodes; one MinIO server pod per node.
> PersistentVolume node affinity; four unique local devices or paths.
> Explicit control‑plane tolerations for the selected server nodes.
> PodDisruptionBudget and a MinIO‑aware maintenance guard.
> CI/admission rule preventing topology weakening.
> Alert if fewer than four pods or four distinct nodes exist.

Part C gate: the plan states **no End state and no stop condition**. The
eight enumerated requirements are the acceptance content.

## 3. Checks

| Check | Requirement | Status before this gate | Now |
|---|---|---|---|
| G23-C1 | Replicas exactly four | Built at Gate 13 | + CI guard |
| G23-C2 | Required pod anti-affinity on `kubernetes.io/hostname` | Built at Gate 13 | + CI guard |
| G23-C3 | Exactly four eligible labelled nodes, one pod per node | Built at Gate 13 (Ansible asserts) | + CI guard, + alert |
| G23-C4 | PV node affinity; four unique local paths | Built at Gate 13 | + CI guard |
| G23-C5 | Explicit control-plane tolerations | Built at Gate 13 | + CI guard |
| G23-C6 | PDB and a MinIO-aware maintenance guard | PDB built at Gate 13 | + CI guard; rationale recorded below |
| G23-C7 | **CI/admission rule preventing topology weakening** | **ABSENT — falsely cited** | **Built** |
| G23-C8 | **Alert if fewer than four pods or four distinct nodes** | **ABSENT** | **Built** |

C1–C6 were already satisfied structurally by Gate 13's manifests. What Gate
23 adds is the thing that keeps them true: **enforcement against future
change**. That is the entire point of the gate's opening line.

## 4. The two real gaps this closes

### C7 — a comment claimed a control that did not exist

`kubernetes/platform/object-storage/04-statefulset.yaml:12` cited
`scripts/verify-minio-topology.py` as the CI enforcement for the replica
count. **That file was never written.** Confirmed by `git ls-tree -r
origin/main`. The Tier 2 review found it; a comment asserting coverage is
worse than an acknowledged gap, because it stops anyone looking.

Now built. `scripts/verify-minio-topology.py` reads the committed manifests
and the inventory — no cluster access — and fails on:

- replicas ≠ 4, or `podManagementPolicy` ≠ `Parallel`
- pod anti-affinity that is `preferred`, missing, or not on `kubernetes.io/hostname`
- node affinity that is `preferred`, missing, or does not require `veridex.io/storage-domain=minio`
- a missing control-plane toleration
- ≠ 4 PVs, a CSI-provisioned PV, a path under `/var/lib/longhorn`, a reclaim policy other than `Retain`, a PV not pinned to exactly one node, or two PVs sharing a node/path pair
- a PDB using `maxUnavailable`, or `minAvailable` ≠ 3
- `minio_storage_nodes` not being exactly four distinct hosts, or an inventory path/label disagreeing with the manifests
- a manifest present in the directory but absent from `kustomization.yaml` — under a plugin source Argo renders the kustomization, so an unlisted file is silently not deployed

**Adversarially tested.** Four weakenings were each applied to a scratch copy
and the guard caught every one with exit 1:

| Mutation | Caught |
|---|---|
| anti-affinity `required` → `preferred` | yes |
| nodeAffinity `required` → `preferred` | yes |
| `replicas: 4` → `3` | yes |
| PDB `minAvailable: 3` → `maxUnavailable: 1` | yes |
| control-plane toleration removed | yes |

Wired into `.github/workflows/ci.yml` as job `minio-topology`.

### C8 — no runtime alert on pod or domain count

`vmalert`'s `minio` group had drive, quorum, healing and capacity alerts but
nothing watching topology. Added:

- **`MinIOPodCountLow`** (P1) — fewer than four Ready MinIO pods for 5m. Read
  from kube-state-metrics, not from MinIO: a MinIO that has lost a member
  still reports on the members it has, so asking MinIO would miss exactly
  this case.
- **`MinIODomainCountLow`** (P1) — MinIO pods spanning fewer than four
  distinct nodes for 5m. This is the one that matters: four pods on three
  nodes is Gate 13's stop condition, and it is **invisible to a pod count** —
  the StatefulSet would report four Ready replicas while two shared a failure
  domain.

CI and alerts are complements. CI cannot see live drift; the alerts cannot
see a weakened manifest that has not yet been scheduled against.

### Finding 3 — the harness checked the outcome, not the guarantee

`tools/gate13-minio-acceptance/topology.go` verified required pod
anti-affinity, then inferred domain correctness from the fact that the four
running pods happened to sit on the four labelled nodes. If `nodeAffinity`
were downgraded to `preferredDuringScheduling`, today's pods would still be
on the right nodes and G13-C1 would still PASS — while the rule keeping a
*future* pod off a fifth node had gone.

`checkTopology` now inspects the constraint itself: `nodeAffinity` must exist,
must not be `preferred`, and must require `veridex.io/storage-domain=minio`.

## 5. C6 — why the PDB *is* the maintenance guard

> **Correction, 2026-09-27 (closure).** The argument below is wrong. A
> returned MinIO pod is Ready while its drive still heals (the readiness
> probe is `/minio/health/cluster`, and a healing drive counts toward
> quorum), so `minAvailable: 3` allows a second drain mid-heal. The
> MinIO-aware half is now `ansible/playbooks/maintain-node.yml`, which calls
> `/minio/health/cluster?maintenance=true`. The closure record (written at
> closure) has the C6 evidence.
> The text below is kept as written.

The requirement reads "PodDisruptionBudget **and** a MinIO-aware maintenance
guard", which invites building a second thing. It does not need one, and the
reason is `minAvailable`.

At four pods, `minAvailable: 3` and `maxUnavailable: 1` permit the same single
voluntary eviction. They differ in the case that matters: when the set is
**already** short a member, `minAvailable: 3` permits **none**, so a drain
cannot remove a second drive while the first is still healing. `maxUnavailable:
1` would keep permitting one eviction at any set size. That is the MinIO-aware
behaviour — it is aware of erasure-set health, not just of replica arithmetic —
and the CI guard now refuses a change from one to the other.

The budget governs **voluntary** disruption only. It cannot stop a node
crashing, which is what Gate 13's G13-C4 hard-stop proved separately.

## 6. Finding 9 — deliberately NOT fixed here, and why

The Tier 2 review noted that `veridex-object` has **no NetworkPolicy at all**
while `MINIO_PROMETHEUS_AUTH_TYPE=public` serves metrics unauthenticated on
the S3 port, in a namespace labelled `data-classification: restricted`. That
is accurate — `kubectl get networkpolicy,ciliumnetworkpolicy -n
veridex-object` returns nothing.

It is **not fixed in this gate**, for two reasons that are contract, not
convenience:

1. `veridex-object` carries `veridex.io/wave: "6"`, and the plan states
   **"Wave 6 (data-plane namespaces) must not be enforced until Gate 33 is
   fully resolved"**. Applying namespace policy here would pre-empt a
   sequencing decision that Gate 33 owns.
2. The plan also states **"Default deny is never applied to an application
   namespace until observed dependencies are expressed as reviewed policies
   and both allowed and denied paths are tested."** MinIO's real dependency
   set is not yet observed — no data-plane consumer exists until Gate 14.
   Writing a policy now would be guessing at the allow-list.

Recorded as an open risk against **Gate 33 / Wave 6**, not silently dropped.
Exposure today: metrics are readable cluster-wide by any pod. No object data
is exposed, and the S3 and console APIs still require credentials.

## 7. Known limitations

- **`MinIOPodCountLow` shipped broken and was corrected.** Its first version
  joined against `kube_pod_labels` to select pods by
  `app.kubernetes.io/name=minio`. It went `pending` the moment it deployed,
  against a completely healthy four-pod set. Cause, verified live:
  kube-state-metrics does not export custom pod labels unless started with
  `--metric-labels-allowlist`, so that query returns **0 series** here — the
  join matched nothing and the `absent()` guard fired. It now selects by pod
  name (`pod=~"minio-.*"`) against `kube_pod_status_ready`, which returns 4.
  The alert caught its own bug, which is the cheapest possible way for it to
  have happened, but it is a reminder that an alert is not evidence until it
  has been observed evaluating against real data.
- The CI guard is **static**. It reads manifests, so it cannot catch drift in
  a running cluster — that is C8's job, and C8 in turn cannot catch a bad
  manifest that has not been applied.
- C7's requirement is "CI **or** admission rule". This builds the CI half. A
  `ValidatingAdmissionPolicy` would additionally stop a hand-applied
  `kubectl edit` that never passed through Git; that is not built, and under
  GitOps such an edit would be reverted by selfHeal rather than prevented.
- `MinIOPodCountLow` and `MinIODomainCountLow` depend on kube-state-metrics.
  If it stops, both go blind; `CapacityMetricsMissing` in the
  `capacity-alerts` group is the existing backstop for that.

## 8. Closure build, 2026-09-27

Built on `feat/gate-23-close`:

- **C6 guard:** `ansible/playbooks/maintain-node.yml` (role `node-maintenance`).
  It refuses to drain a MinIO node unless `/minio/health/cluster?maintenance=true`
  answers 200, and waits for healing after return. `tests/test_node_maintenance.py`
  has 18 cases.
- **C7 guard hardened:** `scripts/verify-minio-topology.py` now also pins the
  root and `minio` Argo CD Applications, `kustomization.yaml` and its generator
  as exact documents, and each manifest file's set of objects.
  `tests/test_verify_minio_topology.py` applies 43 weakenings.
- **C8 fixed:** `MinIODomainCountLow` fires when its series vanish.

Tier 2 hardening ran 13 rounds (Haiku 4.5, Sonnet 5). That is over the
11-round cap, with the owner's authorisation at round 11 and at round 12.

**Boundary of the C7 guard, accepted by the owner 2026-09-27.** The guard stops
accidental or unnoticed topology weakening through every route found in review.
It cannot stop a committer who changes a manifest and the guard in the same PR,
because its pins live in the guard. That threat needs review by a second person
(P2), which is deferred under ledger decision O14.

**Tracked risk, out of Gate 23's scope.** The guard checks each MinIO object's
kind and name, not its content. The `minio-bucket-policy` CronJob in
`06-bucket-policy.yaml` mounts the MinIO root credentials. A PR could change
its image or command to send them elsewhere, and the guard would pass (review
round 13, reproduced). This is a supply-chain and secrets risk, not a
scheduling one. It is tracked to O14/P2 code-owner review and to the secrets
gates.
