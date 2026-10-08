# Unit 12 (Longhorn and storage classes): closure

**Closed:** 2026-10-08, on the repository owner's instruction ("systematically close all units").
**Repository revision checked:** `origin/main` `f23c51c`. **Target:** kube-system UID `d7d8a462-c503-49ed-a1e0-899f372f9465` (context `veridex-netcup`), read-only observation 2026-10-08.
**Rule applied:** plan crosswalk section 8: a unit is verified when the gate that owns it has closed, or its own section 3 evidence exists.
**Owning gate:** 12 (Longhorn), PASS 2026-09-20 (Tier 2 review): `docs/evidence/gates/gate-12/closure.md`. Its deferred EG121 (MinIO paths excluded) was discharged by gate 13, PASS 2026-09-28.

| Requirement | Result | Evidence |
|---|---|---|
| Application reconciled | **Met** | Live: `longhorn` Synced/Healthy at `f23c51c`. |
| Workloads available | **Met** | Live: manager, CSI plugin, engine-image 5/5; attacher, provisioner, resizer, snapshotter 3/3; UI 2/2. |
| No default StorageClass | **Met** | Live: `longhorn`, `longhorn-static`, `longhorn-strict-local`, `minio-local`; none marked default. Gate 12. |
| Replication and failure behavior | **Met** | Gate 12: 3 replicas on 3 nodes; PVC bind and checksum tests. |
| MinIO not on Longhorn | **Met** | Gate 13 (discharges EG121). |

Maturity: all six states.

## Residual risks

1. Gate 26 (final tiering) and gate 27 (CNPG interaction) are not closed. They share this unit's scope in the crosswalk.
2. Longhorn images are tag-pinned, not digest-pinned (unit 1 finding 2).
3. A restore of a Longhorn backup was not re-run here.

## Evidence record

- Commit: `origin/main` `f23c51c`; this closure is on branch `docs/units-3-12-closure`.
- Target identity: kube-system UID `d7d8a462-c503-49ed-a1e0-899f372f9465`, context `veridex-netcup`.
- Observed (UTC): 2026-10-08; the Hubble capture is stamped 18:40:58Z and the other live reads were taken in the same session.
- Result: Met.
- Failure path: gate 12 replica and node-failure tests.
- Limitation: point-in-time read-only observation; see the residual risks above for what was not tested.

## Rollback

Revert the commit that added this file. Nothing in the cluster changes.
