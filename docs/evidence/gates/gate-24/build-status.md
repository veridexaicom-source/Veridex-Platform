# Gate 24 — MinIO capacity policy — build status

**Build record, not a closure record.** No ledger row is written by a build.
Gate 24 cannot close until **Gate 22** closes — Gate 22's own text says it
"must complete before … Gate 13 or Gate 24 can pass", and ordering decision
**O1** fixes the order as 22 → 23 → 24, then Gate 13.

| | |
|---|---|
| Mode | `build` |
| Branch | `feat/gate-24-capacity-policy`, then `fix/gate-24-absolute-thresholds` |
| Plan | `docs/Engineering Documents/Initial Stages Plan.txt` @ `f3a94c6`, sha256 `570f85ca…4d10f` (committed, clean) |
| Target identity | kube-system namespace UID `d7d8a462-c503-49ed-a1e0-899f372f9465`; hosts veridex-agent-1/2, veridex-server-1/2 |
| High-risk | **yes** — MinIO persistence, and a monitoring change to the Gate 11 stack |
| Deployed | **yes** — PR #129 merged, Argo reconciled at `6a563cb`; MinIO metrics observed live |

## 1. Dependency check

Per **O1**, Gates 22/23/24 depend on Gates 0–12 closed plus Gate 13 *deployed*
— not on Gates 14–21. `VERIFIED` against the ledger: Gates 0–12 all hold
current rows, reopen log empty. Gate 13 is deployed and all six of its
acceptance checks PASS live (`docs/evidence/gates/gate-13/`, merged through
PR #128). Build authorized; closure is not.

## 2. Gate text

Gate 24 is a Part C gate: the plan states **no End state and no stop
condition** for it.

**Objective** — *Plan states no End state; objective quoted from gate
introduction:*

> Actual thresholds, not a general safety margin. For four 30 GiB drives: raw
> capacity 120 GiB; approximate erasure‑coded usable capacity 60 GiB;
> operationally safe usable capacity is less than 60 GiB, because healing
> requires headroom.

**Stop condition:** Plan states none.

The "four 30 GiB drives" figure is the plan's worked example of the
arithmetic, not this cluster's hardware. Every number in the policy is
measured — see §4.

## 3. Checks

Decomposed from the gate body's `Define:` list — nine items, nothing invented,
nothing dropped.

| Check | Acceptance item | Where answered |
|---|---|---|
| G24-C1 | Warning threshold | policy §3 — 180 GiB object bytes, P3 |
| G24-C2 | Critical threshold | policy §3 — 225 GiB object bytes, P2 |
| G24-C3 | Write-stop / escalation threshold | policy §3 — 240 GiB object bytes, P1 |
| G24-C4 | Minimum free capacity during one-node loss | policy §4 — 25 GiB free per surviving domain |
| G24-C5 | Maximum supported object count | policy §5 — 2,000,000, inode-bound, alerted |
| G24-C6 | Healing-time objective | policy §6 — 30 minutes, stated as a target |
| G24-C7 | Expansion procedure | policy §7 — new pool; no in-place path on this fleet |
| G24-C8 | Differently sized disks | policy §8 — set sized by smallest drive; ~628G unusable |
| G24-C9 | Monitoring: offline drives, healing backlog, write quorum | 9 alerts + scrape job, **deployed and observed live** |

C1–C8 are definitions and are satisfied by the committed policy. **C9 is the
only behavioural check**, and it is now proven live (PR #129 merged, Argo
reconciled at `6a563cb`):

- 4 MinIO series ingested, one per pod — which is what the headless scrape
  exists for; a ClusterIP scrape would have produced one.
- `minio_cluster_drive_online_total = 4` on every series, `drive_offline = 0`.
- All 9 rules loaded in vmalert and evaluating, every one `inactive` —
  correct, since nothing is wrong.
- TLS verified against the mounted CA; `insecure_skip_verify` is not set.

**And the first scrape immediately falsified part of this policy.** See §6a.

## 4. The measurement the policy rests on

`VERIFIED` 2026-09-21, `df` and `du` on each domain:

| Domain | Total | Used | Available | Inodes free |
|---|---|---|---|---|
| veridex-agent-1 | 503G | 19G | 464G | — |
| veridex-agent-2 | 503G | 21G | 463G | — |
| veridex-server-1 | 251G | 13G | 229G | 16,523,031 |
| veridex-server-2 | 251G | 12G | 230G | — |

The two findings that shape every threshold:

1. **The domains are unequal.** MinIO sizes an erasure set by its smallest
   drive, so the 503G agents contribute no more than the 251G control-plane
   nodes. Roughly 628G of agent capacity is unusable by MinIO.
2. **MinIO shares a filesystem with etcd** on veridex-server-1 and
   veridex-server-2, and PV `capacity` enforces nothing. This is the risk the
   whole policy exists to bound, and it is why the per-drive cap is 150 GiB
   rather than the 229G the filesystem would allow.

## 5. What was built

| Artifact | Purpose |
|---|---|
| `docs/data-plane/minio-capacity-policy.md` | The policy — all nine items, with derivations |
| `kubernetes/infrastructure/monitoring/vmagent-deployment.yaml` | `minio` scrape job, HTTPS **with** verification, against the headless service |
| `kubernetes/infrastructure/monitoring/minio-ca-configmap.yaml` | The CA, published to `monitoring` so the scrape verifies instead of skipping |
| `kubernetes/infrastructure/monitoring/vmalert-deployment.yaml` | Rule group `minio` — 9 alerts |

Alerts: `MinIODrivesOffline` (P2), `MinIOWriteQuorumLost` (P1),
`MinIOHealingBacklog` (P3), `MinIOCapacityWarning` (P3),
`MinIOCapacityCritical` (P2), `MinIOCapacityWriteStop` (P1),
`MinIOObjectCountHigh` (P2), `MinIODomainFilesystemLow` (P1),
`MinIOMetricsMissing` (P2).

`MinIODomainFilesystemLow` is the one that protects etcd. It deliberately
watches the **node filesystem** via node-exporter rather than MinIO's own
accounting, because MinIO's usable-capacity metric knows nothing about etcd
sharing the disk.

## 6. Deliberate decisions worth challenging at review

- **Per-drive cap 150 GiB, not 229G.** Buys ~88G of etcd headroom on the
  smallest domain at the cost of usable capacity. If object volume ever makes
  300 GiB usable too small, the answer is a new pool (policy §7), **not**
  raising this number on a control-plane domain.
- **Write-stop is procedural.** Nothing rejects writes automatically. Bucket
  hard quotas are the enforcement mechanism and depend on Gate 18 defining the
  buckets. Until then the P1 alert *is* the control, and that is a real
  limitation, not a formality.
- **TLS verified, not skipped.** The scrape mounts the CA rather than setting
  `insecure_skip_verify`. The cost is a copied CA that goes stale if
  cert-manager reissues; that failure surfaces as `MinIOMetricsMissing` rather
  than silently.

## 6a. What the first real scrape changed

The thresholds were originally written as percentages of
`minio_cluster_capacity_usable_total_bytes`. The first live scrape showed why
that was wrong:

```
minio_cluster_capacity_raw_total_bytes     1445.75 GiB
minio_cluster_capacity_usable_total_bytes   964.60 GiB
minio_cluster_usage_total_bytes               0.09 GiB
```

MinIO sizes itself from the **filesystem** each drive sits on — the full
503G/251G root partitions including OS usage — and knows nothing about the
150 GiB the PersistentVolumes declare. 80% of 964.6 GiB is 771 GiB of object
data; the 229G control-plane drives would have filled and taken etcd down
long before that alert fired. **The alerts as first written would not have
protected etcd**, which is the one thing this gate exists to do.

Corrected: the three capacity alerts now compare
`minio_cluster_usage_total_bytes` (actual object bytes, OS excluded) against
absolute thresholds derived from §2's 300 GiB policy capacity — 180/225/240
GiB. A ninth alert, `MinIOObjectCountHigh`, makes G24-C5's 2,000,000-object
ceiling operative, which the first revision had defined but never watched.

This is the second time in this gate sequence that deploying and reading real
output falsified a design that reviewed cleanly on paper — the first being
Gate 13's C6. Worth noting as a pattern, not a one-off.

## 7. Known limitations

- **The alerts have never fired.** They are loaded and evaluating against real
  metrics, but the set holds 0.09 GiB against a 180 GiB warning threshold, so
  no capacity alert has ever gone `firing`. The thresholds are live but
  untriggered; only `MinIOMetricsMissing` has a plausible near-term path to
  firing. Proving a threshold actually pages someone would need a fault
  injection this gate does not perform.
- The healing-time objective (30 min) is a **target**, not a measurement. The
  only heal measured was 12 seconds over ~90 tiny objects at Gate 13 — real,
  but not representative.
- The max-object-count figure rests on an `ASSUMED` ~3 inodes/object, observed
  from MinIO's on-disk layout but not measured at scale.
- No in-place expansion path exists on the current five-node fleet.
- Permanent loss of a domain is a rebuild-from-B2 scenario never exercised
  here; Gates 25 and 29 own it.
