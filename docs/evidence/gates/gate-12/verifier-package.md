# Gate 12: independent verifier package (Tier 2 or higher)

Purpose: everything a verifier with a **clean context** needs to decide `CLOSE` or `DO NOT CLOSE` for Gate 12, and nothing else. It contains no verdicts from the implementer.

## 1. Tier definitions (`.claude/skills/veridex-gate/SKILL.md` section 6)

- Tier 0: same context that wrote the change. Not sufficient.
- Tier 1: same model, separate context. Degraded; disclose.
- Tier 2: different model or external grader.
- Tier 3: separate runtime with restricted permissions.
- Tier 4: human or external system.

Gate 12 is high-risk (CLAUDE.md section 12: PV migrations, CRDs/operators, persistence). It needs **Tier 2 or higher to PASS**. A lower tier, or the owner's acceptance of one, has been ruled out by the owner. The verifier must state which tier it actually is, and why.

## 2. Gate 12, verbatim from `docs/Engineering Documents/Initial Stages Plan.txt` (commit `f3a94c675163f83dc4a83c085b7266533c70566e`, sha256 `570f85ca54e0e67e929564e1aecf18fd4af9e52653495a4e6aeac6875a54d10f`)

```text
GATE 12
Longhorn
End state
Pinned Longhorn uses declared disks and at least three eligible nodes. Replica anti-affinity works. MinIO paths are excluded. Default StorageClass selection is deliberate. Final tiering and node feasibility are specified in Gate 26; interaction with CloudNativePG replication in Gate 27.

Acceptance evidence
Preflight; create PVC; write data; detach/reschedule; fail one storage node; verify data; rebuild and capacity alerts.

Stop condition
MinIO backed by Longhorn, replicas share a node/path, fewer than three eligible domains without accepted risk, or failed recovery.
```

For comparison, Gate 11's acceptance wording (same document): "Trigger and receive node, etcd snapshot, disk, Cilium, DNS and Argo reconciliation alerts."

Decomposition used by the evidence (gate-local ids): C1 pinned Longhorn, declared disks, at least three eligible nodes. C2 replica anti-affinity. C3 MinIO paths excluded. C4 default StorageClass deliberate. C5 preflight. C6 create PVC. C7 write data. C8 detach/reschedule. C9 fail one storage node. C10 verify data. C11 rebuild. C12 rebuild and capacity alerts. Plus the stop condition, and a hardening finding (RBAC).

The exit-gate rule (SKILL.md section 5): a check is PASS only on live evidence captured during the run; configuration presence and pod readiness are not behavioural tests; simulation and static inspection never produce a PASS on their own.

Ordering decision O6 (`docs/evidence/gate-ledger.md`): Gate 12 closes on its own End state, Acceptance evidence and Stop condition; final tiering (Gate 26) and the CNPG interaction (Gate 27) are not closure blockers.

## 3. Commits to inspect

| Commit | What |
|---|---|
| `e0be742` | merge of PR #107: disable and mask `multipathd` (role `longhorn-host-prereqs`) |
| `3277119` | merge of PR #106: the Longhorn manager can no longer write RBAC objects (`gitops/vendor/longhorn/render.py`, rendered manifests) |
| `5adf6d5` | evidence commit on branch `docs/gate-12-acceptance-evidence` |
| later commits on that branch | add evidence files, raw captures, recapture outputs, the ledger O7 row and edits to the evidence prose; diff `5adf6d5..HEAD` and compare every changed claim with its raw source |
| `0a68510` | merge of PR #108: read access to `longhorn.io` for the read-only identity, and `scripts/gate12-recapture.py` |
| `249aa30` | merge of PR #109: load and persist the `nfs` kernel module |
| `3cdebc4` | merge of PR #110: the recapture script fails on missing evidence (check E) and derives continuity from committed logs (check D) |

Earlier: PR #104 (Longhorn install), PR #105 (host prerequisites, alerts).

## 4. Evidence (branch `docs/gate-12-acceptance-evidence`, under `docs/evidence/gates/gate-12/`)

`results.md`, `acceptance-c2-c6-c8.md`, `drill-node-failure.md`, `alert-sustained-degradation.md`, `capacity-alert-firing.md`, `multipathd-disable.md`, `rbac-free-operation.md`, `preflight-longhornctl.md`, `recapture-*/`, and `raw/`. The ledger `docs/evidence/gate-ledger.md` on this branch carries ordering decision O7 (C3) (drill and alert-test recorder timelines, writer counter logs, alert-sink delivery records, playbook output, `longhornctl` output).

## 5. Live access and rules

- **Use only the default kubectl context** (`veridex-netcup`, identity `system:serviceaccount:veridex-access:veridex-operator`, get/list/watch, no Secrets, no exec, no port-forward, no impersonation).
- **Do not use `~/.kube/veridex-netcup-breakglass.yaml`, do not use ssh to any node, and issue no create/apply/patch/delete/exec/port-forward.** Read commands only (`kubectl get`, `kubectl logs`, `git`).
- Since PR #108 that identity can read `longhorn.io` objects (nodes, volumes, replicas, settings); it still cannot write them, read Secrets, exec, port-forward or impersonate. Any criterion that still cannot be checked with it must be classified `NOT EXERCISED` for the verifier, with the reason, not assumed. Running `python scripts/gate12-recapture.py` with the default context passes every check it can perform (C3 and checksum re-execution are reported `NOT EXERCISED`).
- The cluster is `kube-system` UID `d7d8a462-c503-49ed-a1e0-899f372f9465`; verify that first.
- Do **not** clean up, merge, or modify anything. Fixtures (namespace `longhorn-acceptance`, StorageClass `acc-three-replica`) must be left in place.

## 6. What the verifier must do, independently

1. Map every Gate 12 criterion to evidence.
2. Confirm `main` contains `e0be742` and `3277119`.
3. Rerun the RBAC capability matrix. Impersonation is not available to this identity, so compute effective permissions from the live `ClusterRole longhorn-role`, `Role longhorn` and their bindings, and compare with the recorded before/after matrix in `rbac-free-operation.md`.
4. Verify Longhorn health and node conditions.
5. Inspect the degraded-alert firing and resolution evidence, including the delivery records to the receiver.
6. Validate the checksum and write-continuity results from the raw files.
7. Verify that the recapture script is read-only and reproducible (read its source; run it read-only; run `--self-check`).
8. Classify each criterion as exactly one of `PASS`, `FAIL`, `DEFERRED`, `NOT EXERCISED`.
9. Issue an unambiguous `CLOSE` or `DO NOT CLOSE`, with the reasons.

Also answer, from the plan text in section 2 and the evidence: **does Gate 12 require the capacity alert, and the faulted, node-not-ready and metrics-missing alerts, to *fire*, or only to be installed and evaluable?** If firing is required, say which are blockers.

## 7. C3 deferral proposal (explicit, for the owner's authorization)

> **Proposal.** Criterion G12-C3 ("MinIO paths are excluded") is recorded as **DEFERRED to Gate 13**, an explicitly authorized dependency, and **not** as a Gate 12 pass. Reason: no MinIO deployment exists, so exclusion cannot be shown behaviourally. What Gate 12 does establish: Longhorn's only data path is `/var/lib/longhorn/`; its StorageClass is not the cluster default, so a PVC that names no class is never provisioned onto Longhorn; and no PV claimed by a MinIO workload is Longhorn-backed. Gate 13 must show that MinIO's data volumes are not Longhorn-backed (stop condition: "Longhorn-backed data") and that its data paths do not overlap `/var/lib/longhorn/`. Gate 12's closure record must name Gate 13 as the owner of this criterion, and the Gate 13 acceptance must include it.

Status of this proposal: **authorized by the owner on 2026-09-20.** The owner was asked to authorize exactly the wording above and replied in the session: "I agree with all your suggestions proceed as recommended." The verifier should check that the closure record names Gate 13 as the owner of C3 and carries this authorization; if it does not, C3 is `NOT EXERCISED` and blocks closure.

## 8. Known limits the verifier should weigh (stated, not resolved)

- The read-only identity cannot exec, so checksums cannot be re-run by a verifier; only recorded outputs and raw logs can be re-analysed.
- One node-crash drill, one sustained-degradation test and one RBAC test, each once.
- A previous review of an earlier evidence commit found gaps (two raw counter logs excluded from git by `.gitignore`, no evidence files for C6-C8, prose figures that did not match the raw recorder). They were fixed on this branch; check the fixes rather than assuming them.
- `longhornctl check preflight` first reported one error on all five nodes (`nfs` kernel module not loaded); after PR #109 the re-run is clean (see `preflight-longhornctl.md`).
- The faulted, node-not-ready and metrics-missing alerts were not fired; the plan does not name them. The capacity alert firing test is recorded in `capacity-alert-firing.md` if present at the evidence head.
