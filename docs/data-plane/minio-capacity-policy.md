# MinIO capacity policy — Gate 24

Actual thresholds for this cluster's four-domain MinIO server set, not a
general safety margin.

The plan's worked example ("four 30 GiB drives: raw 120 GiB, erasure-coded
usable ~60 GiB") is arithmetic, not this hardware. Every number below is
derived from measurements taken on the four domains on 2026-09-21.

| | |
|---|---|
| Gate | 24 (MinIO capacity policy) |
| Applies to | StatefulSet `minio` in `veridex-object`, four pods, one erasure set |
| Built at | Gate 13 (`docs/evidence/gates/gate-13/`) |
| Status | **Closed** — Gate 24 closure record `docs/evidence/gates/gate-24/closure.md`. |

## 1. The measurement this policy is built on

`VERIFIED` 2026-09-21, `df -BG /` and `du` on each domain:

| Domain | Filesystem | Total | Used | Available | MinIO now |
|---|---|---|---|---|---|
| veridex-agent-1 | `/` (vda3) | 503G | 19G | 464G | 49M |
| veridex-agent-2 | `/` (vda3) | 503G | 21G | 463G | 49M |
| veridex-server-1 | `/` (vda3) | 251G | 13G | 229G | 49M |
| veridex-server-2 | `/` (vda3) | 251G | 12G | 230G | 49M |

Two facts drive everything below.

**The domains are not equal.** The control-plane domains have less than half
the filesystem of the agents. MinIO sizes an erasure set by its smallest
drive, so the two 503G agents contribute no more usable capacity than the two
251G control-plane nodes.

**The MinIO path is not a dedicated device.** Every node has a single virtio
disk with one root partition. `/var/lib/minio/data` is a directory on `/`.
On veridex-server-1 and veridex-server-2 that same filesystem holds **etcd**.
The `150Gi` on each PersistentVolume is advisory — Kubernetes matches a claim
against it and nothing enforces it at runtime. **Nothing in the storage layer
stops MinIO from filling a control-plane root filesystem and stopping an etcd
voter.** That is the risk this policy exists to bound.

## 2. Capacity arithmetic

The policy caps each drive at **150 GiB**, the figure the PersistentVolumes
already declare, rather than at what the filesystem would physically allow.

Why not use the physical free space: on a control-plane domain that would be
229G, which would leave etcd sharing a filesystem with a MinIO instance that
is permitted to consume all of it. 150 GiB on a 251G filesystem with 13G
already used leaves roughly **88G** of headroom for etcd, its snapshots,
container images and logs. That headroom is the point of the number.

| Quantity | Value | Derivation |
|---|---|---|
| Per-drive policy cap | 150 GiB | PV declaration; leaves ~88G for etcd on the smallest domain |
| Raw capacity (policy) | 600 GiB | 4 × 150 GiB |
| Erasure coding | EC:2 | MinIO default for 4 drives — 2 data, 2 parity |
| Usable capacity | ~300 GiB | 50% of raw at EC:2 |
| Operationally safe usable | **< 300 GiB** | healing needs headroom; see thresholds |

Wasted by heterogeneity: each agent contributes 150 GiB against 464G
available, so roughly **314G per agent (628G total)** is unusable by MinIO
under this policy. That is the cost of four equal domains on unequal hardware,
and it is accepted deliberately — see §7.

## 3. Thresholds

Expressed as **absolute object bytes**, measured by
`minio_cluster_usage_total_bytes`.

| Threshold | Level | Object data | Bytes | Action |
|---|---|---|---|---|
| **Warning** | P2 | 180 GiB (60%) | `193273528320` | Plan expansion. No operational restriction. |
| **Critical** | P2 | 225 GiB (75%) | `241591910400` | Expansion must be scheduled. Stop onboarding new bulk workloads. |
| **Write-stop / escalation** | **P1** | **240 GiB (80%)** | `257698037760` | Stop accepting new writes. Page the on-call. Do not wait for expansion. |

**Why absolute bytes and not a percentage of MinIO's own capacity metric.**
`VERIFIED` live 2026-09-21, once the set was scraped for the first time:

```
minio_cluster_capacity_raw_total_bytes     1445.75 GiB
minio_cluster_capacity_usable_total_bytes   964.60 GiB
minio_cluster_usage_total_bytes               0.09 GiB
```

MinIO sizes itself from the **filesystem each drive sits on** — the whole
503G and 251G root partitions, OS usage included. It knows nothing about the
150 GiB the PersistentVolumes declare, because that number is advisory and
enforces nothing.

So a percentage of MinIO's usable metric is the wrong trigger. 80% of
964.6 GiB is 771 GiB of object data, and long before reaching that the 229G
control-plane drives would have filled and taken etcd with them — the exact
outcome this policy exists to prevent. The thresholds above come from §2's
300 GiB policy capacity and are compared against object bytes, which exclude
OS usage.

This was caught by deploying the monitoring and reading the real metrics, not
from the design. An earlier revision of this policy used percentages and
would not have protected etcd.

**Why write-stop is at 80%, not 90%.** Two reasons, both specific to this
cluster:

1. Healing a failed drive rewrites that drive's share from parity. At EC:2
   across four drives the set must have room to reconstruct, and a set that
   is 90% full heals slowly or not at all.
2. The 20% reserve on a control-plane domain is roughly 30 GiB of the 150 GiB
   cap — which, combined with the ~88G of filesystem headroom outside the cap,
   is what keeps object growth from reaching etcd.

**Write-stop is an operational action, not an automatic one.** MinIO has no
per-drive quota, and nothing in this deployment stops writes on its own. The
P1 alert exists because a human or an automated runbook has to act. Bucket
hard quotas (`mc quota set`) are the mechanism to enforce it per bucket once
Gate 18 defines the bucket architecture; until then the threshold is enforced
by alerting and procedure.

## 4. Minimum free capacity during one-node loss

One domain lost leaves three drives of a four-drive EC:2 set. The set stays
readable and writable (proven live at Gate 13, check G13-C4: 75 writes
succeeded with one instance hard-stopped).

**Requirement: each surviving domain must hold at least 25 GiB free within its
150 GiB cap at all times.**

Derivation: when the lost domain returns, MinIO rebuilds its share from
parity. The rebuild reads from survivors and writes to the replacement, which
rebinds the same local PV and therefore starts with whatever it had. The
binding constraint is that the survivors must not be at their cap while
serving both client traffic and the heal. At EC:2 over four drives each drive
holds half of the object bytes' raw footprint, so at the 240 GiB write-stop
threshold each drive holds 120 GiB of its 150 GiB cap. That leaves 30 GiB per
drive, which covers the 25 GiB minimum with 5 GiB to spare.

If a domain is lost **permanently** (disk loss, not instance loss), its share
must be rebuilt onto a replacement node. This cluster has no spare node, so
that is a rebuild-from-B2 scenario, not a heal — Gate 25 owns the mirror and
Gate 29 owns the drill. `UNKNOWN`: no such recovery has been exercised here.

## 5. Maximum supported object count

The binding limit is **inodes on the smallest domain**, not bytes.

`VERIFIED` 2026-09-21 on veridex-server-1: `df -i /` reports **16,711,680**
inodes total, 188,649 used, **16,523,031 free**.

MinIO stores each object as a directory containing `xl.meta`, plus a part file
per part. A small single-part object therefore costs roughly 3 inodes per
drive; a multipart object costs more.

| | |
|---|---|
| Free inodes on the smallest domain | ~16.5M |
| Inodes per small object (per drive) | ~3 |
| Theoretical ceiling | ~5.5M objects |
| **Supported maximum** | **2,000,000 objects** |

The supported figure is deliberately well under the ceiling: inode exhaustion
on a control-plane root filesystem would break etcd and the container runtime,
not just MinIO, and there is no way to add inodes to an ext4 filesystem
without recreating it. Reaching 2M objects is the trigger to revisit the
storage layout, not to consume the remaining margin.

`ASSUMED`: the ~3 inodes/object figure is from MinIO's on-disk layout as
observed at Gate 13 (each object key is a directory containing `xl.meta`). It
has not been measured at scale on this cluster.

## 6. Healing-time objective

**Objective: a single-instance heal completes within 30 minutes of the
instance returning.**

`VERIFIED` at Gate 13 (G13-C5): with ~90 small objects in the set, the
instance returned and the set regained write quorum in **12 seconds**. That
measurement is real but not representative — the dataset was trivial.

`UNKNOWN`: heal time at any meaningful data volume has not been measured on
this cluster. The 30-minute objective is a target to measure against, not a
demonstrated figure, and it must be re-measured before any workload with real
data volume is onboarded. Measuring it is the natural companion to Gate 29's
drill.

The heal is bounded by the slower of: reading parity from three surviving
drives over the vLAN (1500 MTU, no jumbo frames), and writing the
reconstructed share to the replacement drive. `MINIO_SCANNER_SPEED=default`
and `MINIO_HEAL_MAX_SLEEP=1s` are set deliberately so healing does not starve
client I/O on the 4 vCPU control-plane domains — that trades heal speed for
availability, and is the reason the objective is 30 minutes rather than
minutes.

## 7. Expansion procedure

MinIO does not grow an existing server set. Capacity is added by adding a
**new server pool**, and the existing pool is never resized in place.

Ordered procedure:

1. **Confirm the constraint.** Re-run §1's measurement. If the smallest
   domain has grown (a larger disk on the control-plane nodes), raising the
   per-drive cap is the cheaper move than adding a pool — change
   `minio_drive_capacity`, the PV `capacity`, and the thresholds in §3
   together, then restart the set.
2. **If the constraint is node count**, add a second pool of four domains on
   four nodes. This cluster has five nodes and three are already Longhorn
   storage domains, so a second pool requires **new hardware**. There is no
   in-place expansion path on the current fleet — that is the honest state.
3. Add the new pool to the StatefulSet's server arguments as a second
   expansion (`https://minio-{0...3}...` plus the new set), never by editing
   the existing one.
4. Rebalance is not automatic. New writes land in the pool with the most free
   space; existing objects stay where they are.
5. Update this document's §2 arithmetic and §3 thresholds in the same commit.

**Never** expand by raising the PV `capacity` alone. The PV number is advisory
and changing it grants no space — it only makes the policy disagree with the
filesystem.

## 8. What happens when differently sized disks are used

This is not hypothetical here: the domains are 503G and 251G.

**MinIO sizes an erasure set by its smallest drive.** A set built across
unequal drives uses the smallest capacity on every drive and leaves the
difference unused. There is no partial-stripe mode that consumes the extra.

Consequences carried by this cluster:

- The two agents contribute 150 GiB each under this policy against 464G
  available. Roughly **628G is unusable** by MinIO.
- Replacing a control-plane domain with a larger disk changes nothing on its
  own: the set is still sized by whichever drive is now smallest.
- Adding a fifth, larger domain does **not** help — a set is exactly four
  drives here, and a fifth node would be a new pool, not a wider set.
- The unused agent capacity is not wasted overall: Longhorn's storage domains
  are veridex-agent-1, veridex-agent-2 and veridex-server-3, and Longhorn
  consumes the space MinIO leaves on the agents.

**Rule: never set unequal PV capacities across the four domains.** It would
not increase usable capacity and it would make the arithmetic in §2 wrong
while looking like it had helped.

## 9. Monitoring

Required signals, with the alert that carries each. Rules live in
`kubernetes/infrastructure/monitoring/vmalert-deployment.yaml`, group
`minio`; the scrape job is `minio` in `vmagent-deployment.yaml`.

| Signal | Alert | Condition |
|---|---|---|
| Offline drives | `MinIODrivesOffline` (P2) | any drive offline for 2m |
| Write quorum | `MinIOWriteQuorumLost` (P0) | for 1m: no server sees 3 drives online, or fewer than 3 pods pass cluster-health readiness, or every MinIO pod is gone while monitoring itself is up |
| Healing backlog | `MinIOHealingBacklog` (P2) | a drive still healing after 30m |
| Capacity — warning | `MinIOCapacityWarning` (P2) | object bytes ≥ 180 GiB for 15m |
| Capacity — critical | `MinIOCapacityCritical` (P2) | object bytes ≥ 225 GiB for 15m |
| Capacity — write-stop | `MinIOCapacityWriteStop` (P1) | object bytes ≥ 240 GiB for 5m |
| Object count | `MinIOObjectCountHigh` (P2) | ≥ 2,000,000 objects for 30m |
| Node filesystem | `MinIODomainFilesystemLow` (P1) | a domain's `/` below 15% free for 10m |
| Scrape health | `MinIOMetricsMissing` (P2) | no MinIO metrics for 15m |

Severities follow `docs/architecture/observability-catalogue.md` §7
(commit `6f3d803`). Gate 23 added `MinIOPodCountLow` and
`MinIODomainCountLow` to the same group; they are topology alerts, not
capacity alerts, and are documented with Gate 23.

`MinIODomainFilesystemLow` is the one that protects etcd. It watches the
**filesystem**, not MinIO's own accounting, because MinIO's usable-capacity
metric knows nothing about etcd sharing the disk. It fires on the node, from
node-exporter, and it is the last line of defence if the per-drive cap is ever
raised or bypassed.

## 10. Known limitations

- Write-stop is procedural. Nothing automatically rejects writes at 80%.
  Bucket hard quotas are the enforcement mechanism and depend on Gate 18.
- The healing-time objective is a target, not a measurement (§6).
- The maximum object count rests on an `ASSUMED` inodes-per-object figure (§5).
- There is no in-place expansion path on the current five-node fleet (§7).
- Permanent loss of a domain is a rebuild-from-B2 scenario that has never been
  exercised (§4); Gates 25 and 29 own it.
