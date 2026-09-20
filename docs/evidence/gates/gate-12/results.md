# Gate 12 (Longhorn): acceptance results, 2026-09-20

Build-mode results. **Not a closure record: Gate 12 is not closed and no ledger row exists.**
Target: kube-system UID `d7d8a462-c503-49ed-a1e0-899f372f9465`. Repo: `main` @ `2e722a9` (PR #105). PR #106 is a draft and is not deployed.
Plan: `docs/Engineering Documents/Initial Stages Plan.txt` @ `f3a94c675163f83dc4a83c085b7266533c70566e`, sha256 `570f85ca54e0e67e929564e1aecf18fd4af9e52653495a4e6aeac6875a54d10f`.
Ordering decision O6 applies (Gate 12 closes on its own evidence).

Verdicts are for this run. Evidence text lives in `drill-node-failure.md` (C9-C12) and, for the rest, in the live outputs recorded in the session; a timestamped scripted re-capture is still owed before `close`.

| Check | Plan item | Verdict | Basis |
|---|---|---|---|
| G12-C1 | Pinned Longhorn uses declared disks and at least three eligible nodes | **PASS** | Manager/UI images `v1.12.1`; `nodes.longhorn.io`: default disk `/var/lib/longhorn/`, Ready and Schedulable, on exactly agent-1, agent-2, server-3; server-1/-2 have 0 disks |
| G12-C2 | Replica anti-affinity works | **PASS** | 2-replica volume: 2 distinct nodes. 3-replica volume: 3 distinct nodes. Adversarial 4-replica volume on 3 storage nodes: 3 replicas on 3 distinct nodes, the 4th unscheduled (`Scheduled=False`, `ReplicaSchedulingFailure`) |
| G12-C3 | MinIO paths are excluded | **NOT PROVEN** | No MinIO exists. Only proven: Longhorn's single path is `/var/lib/longhorn/` and its class is not the default. Final proof belongs to Gate 13 |
| G12-C4 | Default StorageClass selection is deliberate | **PASS** | `longhorn` has `is-default-class: "false"`; adversarial: a PVC with no class stayed `Pending` |
| G12-C5 | Preflight | **FAIL (partial)** | `KernelModulesLoaded` True on all 5 after the `dm_crypt` fix. `Multipathd` still False on all 5 per Longhorn's own check, although the blacklist is live |
| G12-C6 | Create PVC | **PASS** | `acc-data`, `acc-three` bound |
| G12-C7 | Write data | **PASS** | 200 MiB and 300 MiB with recorded sha256 |
| G12-C8 | Detach / reschedule | **PASS** | Pod deleted, volume detached and reattached on another node, checksum matched |
| G12-C9 | Fail one storage node | **PASS** | Unclean SysRq reboot of server-3 at 09:46:45Z; `bootID` changed |
| G12-C10 | Verify data | **PASS** | sha256 `blob: OK`; 1002 consecutive writes, none lost |
| G12-C11 | Rebuild | **PASS** | Replica failed 09:47:17Z, back 09:47:56Z, volume healthy 09:48:24Z (67 s degraded) |
| G12-C12 | Capacity alerts | **FAIL** | Scrape of all 5 managers works and all 5 rules load (`health=ok`), but `LonghornVolumeDegraded` only reached `pending`; no capacity alert exercised |

Stop condition (verbatim): "MinIO backed by Longhorn, replicas share a node/path, fewer than three eligible domains without accepted risk, or failed recovery." **Not triggered:** no MinIO exists; replicas were on distinct nodes; three eligible domains; recovery succeeded.

## Blocking Gate 12 closure

1. **C12:** the degraded alert did not fire. Either exercise a sustained degradation (for example hold a replica out longer than ~2 minutes in a controlled, reversible way) or re-decide the `for:` duration; do not simply shorten it to pass.
2. **C5:** decide between disabling `multipathd` (no multipath hardware exists on these nodes) and accepting a documented, unresolved Longhorn warning. The blacklist alone does not clear Longhorn's check.
3. **C3:** deferred to Gate 13.
4. **PR #106** (manager can no longer write RBAC objects) is unmerged; whether Longhorn works without those verbs is unproven.
5. **Verifier independence:** Tier 0. Gate 12 is high-risk; Tier 2+ or the owner's recorded acceptance is required.
6. The Gate 10 / Gate 11 tracked exceptions are unaffected by this work.

## Findings recorded outside the checks

- **IO contention:** while a heavy writer (300 MiB burst, then 2 MiB/s with `sync`) ran on agent-1, the Gate 32 hubble verifier failed 10 consecutive runs (last success 08:41:10Z), and passed again once the writer stopped. Correlation, not a proven cause.
- **`allow-volume-creation-with-degraded-availability=false`** marks `Scheduled=False`; it does not refuse the attach (Longhorn docs; live test).
- **Runtime images** (CSI sidecars, instance manager, engine) are pinned by tag, not digest; `longhorn-static` StorageClass is created at runtime by upstream and is not in Git.
- **Break-glass scope, still active:** namespace `longhorn-acceptance` (pods `drill-writer3`, PVCs `acc-data`, `acc-nodefault`, `acc-three`), cluster-scoped StorageClass `acc-three-replica`, plus two local `kubectl port-forward` processes (vmsingle, vmalert). Expiry: end of this run, on the owner's instruction. Nothing has been cleaned up.
