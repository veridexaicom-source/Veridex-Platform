GATE 12 — Longhorn

Verdict: PASS
Closed (UTC): 2026-09-20T13:20:00Z
Plan: docs/Engineering Documents/Initial Stages Plan.txt @ f3a94c675163f83dc4a83c085b7266533c70566e, sha256 570f85ca54e0e67e929564e1aecf18fd4af9e52653495a4e6aeac6875a54d10f
Tested repo commit: 3cdebc4d79408532e8659aff50f4cbc7195e19d2 (main, after PRs #104, #105, #106, #107, #108, #109, #110)
Target identity: kube-system namespace UID d7d8a462-c503-49ed-a1e0-899f372f9465; API https://127.0.0.1:16443 (SSH tunnel to veridex-server-1:6443, scripts/start-netcup-kube-tunnel.ps1, which verifies that UID); hosts veridex-server-1/2/3, veridex-agent-1/2 with SSH host keys checked against ansible/files/known_hosts
High-risk: yes — CLAUDE.md Sec.12 triggers: CRDs/operators (25 Longhorn CRDs, the manager operator), PV migrations/persistence (block storage for every later stateful workload), and auth/secrets (the manager's ClusterRole and the read-only operator identity).
Verifier independence: Tier 2 — an independent reviewer on a different model (Claude Opus 5; the implementer is Claude Sonnet 5) with a clean context, restricted to the read-only cluster identity and forbidden from mutating anything. Its report is Sec.7.2 below. An earlier review of an earlier evidence commit returned DO NOT CLOSE; its findings were fixed and re-verified. Disclosed limits: same harness and machine as the implementer, so not Tier 3; not human, so not Tier 4; it could not exec into pods, so it re-derived checksums from committed raw data rather than re-running them.

1. OBJECTIVE

   Plan End state, verbatim:

   "Pinned Longhorn uses declared disks and at least three eligible nodes.
   Replica anti-affinity works. MinIO paths are excluded. Default
   StorageClass selection is deliberate. Final tiering and node feasibility
   are specified in Gate 26; interaction with CloudNativePG replication in
   Gate 27."

2. SCOPE

   In scope:
     - Longhorn 1.12.1 (V1/iSCSI engine) deployed through Argo CD from
       manifests rendered out of the pinned upstream chart.
     - Three declared storage domains: veridex-agent-1, veridex-agent-2,
       veridex-server-3, each with one disk at /var/lib/longhorn/.
     - One StorageClass, `longhorn`, 2 replicas, deliberately NOT the
       cluster default.
     - Host prerequisites for every node: multipathd disabled and masked,
       dm_crypt and nfs loaded and persisted.
     - Metrics, five alert rules, and the scrape path for them.
     - Hardening: the manager can no longer write RBAC objects, and the
       chart's cluster-admin binding is removed.
     - Acceptance: preflight, create PVC, write, detach/reschedule, crash a
       storage node, verify data, rebuild, and the rebuild and capacity
       alerts end to end to their receiver.

   Out of scope:
     - Final StorageClass tiering (longhorn-critical / -standard /
       -disposable) and node feasibility → Gate 26.
     - Interaction with CloudNativePG replication → Gate 27.
     - Backup target to Backblaze B2 (Longhorn backupstore) → Gates 17-21.
     - "MinIO paths are excluded" proven behaviourally → Gate 13
       (ordering decision O7; see Sec.6 EG121 and Sec.8).
     - Longhorn's own capacity contribution to the cluster budget → Gate 26.

3. PROCESSES ACTIVATED

     - Reconciliation of Longhorn's manifests from Git — owner: Argo CD —
       detection if it silently stops: the `longhorn` Application leaves
       Synced/Healthy, and ArgoAppDegraded / ArgoAppReconciliationStale
       (Gate 11 rule group) fire.
     - Longhorn host prerequisites on every node (multipathd masked,
       dm_crypt and nfs loaded) — owner: Ansible —
       detection: `longhornctl check preflight` reports an error, and
       Longhorn's own Node conditions (Multipathd, KernelModulesLoaded)
       go False, which is visible in longhorn_node_status.
     - The storage-node disk label set (exactly longhorn_storage_nodes) —
       owner: Ansible — detection: the role's own assert fails on the next
       run, and a node that loses the label stops receiving new replicas,
       which shows as LonghornVolumeDegraded when a rebuild cannot place.
     - Storage alerting: scrape of all five longhorn-manager pods and the
       five vmalert rules — owner: Argo CD —
       detection: LonghornMetricsMissing fires when fewer than five
       managers are scraped, and it also fires on total absence of the
       series, so a broken scrape path is not itself silent.
     - Gate 12 recapture available to any reviewer — owner: CI (lint and
       schema tooling lives with CI; the script is read-only and runs on
       demand) — detection: `scripts/gate12-recapture.py` exits non-zero.

4. DELIVERABLES

     D111. gitops/vendor/longhorn/ (values.yaml, render.py, VERSION) — pinned
           chart input and the reproducible renderer @ 3cdebc4
     D112. kubernetes/infrastructure/storage/crds.yaml, longhorn.yaml —
           rendered manifests, prune-guarded CRDs @ 249aa30
     D113. kubernetes/infrastructure/storage/metrics.yaml — headless metrics
           Service and the additive scrape NetworkPolicy @ 2e722a9
     D114. gitops/platform/longhorn/application.yaml — Argo CD Application,
           and the AppProject's scheduling.k8s.io/PriorityClass entry
           (gitops/projects/veridex.yaml) @ dd07de6
     D115. kubernetes/cluster/namespaces/active/longhorn-system.yaml —
           namespace, moved planned → active, plus the namespace and
           workload map entries @ dd07de6
     D116. ansible/roles/longhorn-node-labels + ansible/playbooks/
           label-longhorn-nodes.yml — the declared storage-node disk label
           @ dd07de6
     D117. ansible/roles/longhorn-host-prereqs + ansible/playbooks/
           prepare-longhorn-hosts.yml — multipathd masked, dm_crypt and nfs
           @ 249aa30
     D118. ansible/inventory/production/group_vars/all.yml —
           longhorn_storage_nodes, longhorn_disk_label_key and the corrected
           Storage section @ 249aa30
     D119. kubernetes/infrastructure/monitoring/vmagent-deployment.yaml and
           vmalert-deployment.yaml — the `longhorn` scrape job and the
           five-rule `longhorn` group @ 2e722a9
     D120. kubernetes/cluster/access/operator.yaml — read-only access to
           longhorn.io for the verification identity @ 0a68510
     D121. scripts/gate12-recapture.py — read-only, reproducible recapture
           of the static checks @ 3cdebc4
     (docs/architecture/longhorn.md carries the design record and the
     residual-trust statement; it is documentation of the above, not a
     separate deliverable.)

5. TECHNICAL DETAIL

   Resource table (live values, not chart defaults):

     StorageClass longhorn      provisioner driver.longhorn.io,
                                numberOfReplicas 2, dataLocality best-effort,
                                is-default-class "false", reclaimPolicy Delete
     Settings                   create-default-disk-labeled-nodes true;
                                default-data-path /var/lib/longhorn/;
                                replica-soft-anti-affinity false;
                                allow-volume-creation-with-degraded-availability
                                false; replica-auto-balance least-effort;
                                default-replica-count {"v1":"2","v2":"2"};
                                v1-data-engine true; v2-data-engine false
     Storage domains            veridex-agent-1 (486 GiB free),
                                veridex-agent-2 (485 GiB),
                                veridex-server-3 (237 GiB);
                                veridex-server-1/-2 hold no disk
     Alert rules (group         LonghornVolumeDegraded P2 for 1m;
     `longhorn`)                LonghornVolumeFaulted P1 for 1m;
                                LonghornNodeNotReady P1 for 2m;
                                LonghornDiskUsageHigh P2 for 10m (>70%);
                                LonghornMetricsMissing P2 for 5m (<5 managers)

   Decision rationale:
     - Replica count 2, not 3: the binding cost is per-replica process CPU
       and memory and synchronous write amplification over the vLAN, not
       disk (ansible/inventory/production/group_vars/all.yml, Storage).
       Longhorn is a second redundancy layer here, not the only one.
     - V1 (iSCSI), not V2 (SPDK): V2 pins a CPU core and 2 GiB hugepages per
       node, a quarter of both on the 4 vCPU control-plane nodes.
     - Not the default StorageClass: a default would silently back a PVC
       that forgot its storageClassName, including a MinIO data volume,
       which CLAUDE.md Sec.6 forbids.
     - Three domains include one control-plane node (server-3) because the
       two agents alone cannot give three node-level replicas
       (docs/architecture/capacity-budget.md Sec.6). Accepted: server-3's
       etcd shares its single vda disk with replica data; measured impact
       during the drill was none (Sec.8).
     - multipathd disabled and masked rather than blacklisted: the
       blacklist was applied and asserted live, and Longhorn still reported
       MultipathdIsRunning on all five nodes. Longhorn's guidance is to
       disable multipath when it is not needed, and no node here has
       multipath hardware.
     - Five deliberate changes from the upstream render, each asserted by
       render.py so an upstream change of shape fails the render rather
       than slipping through: hook Jobs removed; the namespaced Role's
       wildcard verbs made explicit; CRDs prune-guarded; the cluster-admin
       ClusterRoleBinding removed; and RBAC write verbs removed from both
       the ClusterRole and the Role.

   Superseded by later plan text: none. Deferred by O7: EG121 (Gate 13).

6. EXIT GATE

   EG119. Pinned Longhorn uses declared disks and at least three eligible nodes
          Method: kubectl get nodes.longhorn.io -n longhorn-system -o json;
                  kubectl get pods -n longhorn-system -o json (image pins)
          Evidence: docs/evidence/gates/gate-12/recapture-20260920T130819Z-final-after-script-fix/C1.md
          Result: PASS — disk default-disk-95bc43b94d148cbb at
                  /var/lib/longhorn/, Ready and Schedulable, on exactly
                  agent-1, agent-2, server-3; server-1/-2 hold no disk;
                  every manager/UI image is v1.12.1.

   EG120. Replica anti-affinity works
          Method: 4-replica volume on 3 storage nodes (adversarial), plus a
                  static check over every live volume
          Evidence: acceptance-c2-c6-c8.md; raw/c6-c8-c2-capture-2026-09-20.txt;
                    raw/disk-capacity-at-c2-2026-09-20.txt; recapture C2.md
          Result: PASS — 3 replicas on 3 distinct nodes and the 4th left
                  unscheduled (Scheduled=False, ReplicaSchedulingFailure)
                  with 237-486 GiB free, so placement, not capacity, refused
                  it; no live volume has two replicas on one node or path.

   EG121. MinIO paths are excluded
          Method: not exercisable at Gate 12 — no MinIO exists
          Evidence: recapture C3.md; ledger ordering decision O7
          Result: DEFERRED to Gate 13, authorized by the repository owner
                  2026-09-20. Not a Gate 12 pass. Gate 12 establishes only
                  that Longhorn's single data path is /var/lib/longhorn/,
                  that its class is not the default (a PVC naming no class
                  stays Pending), and that no MinIO-claimed PV is
                  Longhorn-backed. Gate 13 must show that MinIO's data
                  volumes are not Longhorn-backed and that its data paths do
                  not overlap /var/lib/longhorn/; Gate 13's own stop
                  condition ("shared storage path, Longhorn-backed data") is
                  that check.

   EG122. Default StorageClass selection is deliberate
          Method: kubectl get storageclass -o json; adversarial PVC with no
                  storageClassName
          Evidence: recapture C4.md
          Result: PASS — no StorageClass carries is-default-class true,
                  `longhorn` carries "false", and PVC acc-nodefault has
                  stayed Pending since 2026-09-20 07:57Z.

   EG123. Preflight
          Method: longhornctl check preflight v1.12.1 (binary checksum
                  verified, check only, removed afterwards) run on
                  veridex-server-1; Longhorn Node conditions
          Evidence: preflight-longhornctl.md;
                    raw/longhornctl-check-preflight-run2-after-nfs-2026-09-20.txt;
                    multipathd-disable.md; recapture C5.md
          Result: PASS — 0 errors and 0 warnings on all five nodes
                  (multipathd inactive, dm_crypt loaded, nfs loaded,
                  packages present, CoreDNS 2/2); Ready, Schedulable,
                  RequiredPackages, KernelModulesLoaded and Multipathd all
                  True on all five. The first run reported one error
                  ([KernelModules] nfs is not loaded) on all five nodes;
                  PR #109 fixed it and the re-run is clean.

   EG124. Create PVC
          Method: PVC acc-c68, StorageClass longhorn
          Evidence: acceptance-c2-c6-c8.md; raw/c6-c8-c2-capture-2026-09-20.txt
          Result: PASS — Bound to pvc-73c15ff8-... within 27 s.

   EG125. Write data
          Method: 50 MiB random with conv=fsync, sha256 recorded
          Evidence: as EG124
          Result: PASS — sha256 0021f9676d0ebdd5950142cab65e5145968e2743bd0bb529b735e578658e13ca,
                  volume attached/healthy, 2 replicas on 2 distinct nodes.

   EG126. Detach / reschedule
          Method: delete the writer pod (agent-1), then attach from a pod
                  pinned to a different node (agent-2) and re-verify
          Evidence: as EG124; also multipathd-disable.md (agent-2 → server-1)
          Result: PASS — volume went detaching, reattached on agent-2, and
                  sha256sum -c printed blob: OK with the same digest.

   EG127. Fail one storage node
          Method: echo b > /proc/sysrq-trigger on veridex-server-3 (unclean
                  kernel reboot), authorized by the repository owner and
                  executed during an attended window
          Evidence: drill-node-failure.md; raw/drill-timeline-2026-09-20.jsonl
          Result: PASS — issued 09:46:45Z; bootID changed from 112104d7-...
                  to d5b8b264-...; the volume's replica on that node failed
                  32 s later. Limitation: the node returned inside the
                  kubelet grace period, so Kubernetes never marked it
                  NotReady and pod rescheduling from a NotReady node was not
                  exercised (Sec.8).

   EG128. Verify data
          Method: sha256sum -c on the live volume after recovery; writer
                  counter log analysed for lost writes
          Evidence: drill-node-failure.md; raw/drill-writer-counter3.log
          Result: PASS — blob: OK for baseline 46d5adac...e436; 1002 counter
                  entries strictly consecutive 1..1002 with no lost write;
                  largest write stall 9 s, starting 4 s after the crash.

   EG129. Rebuild
          Method: observe the volume through the crash and afterwards;
                  separately, delete a replica of a healthy volume
          Evidence: drill-node-failure.md; rbac-free-operation.md;
                    raw/drill-timeline-2026-09-20.jsonl
          Result: PASS — degraded 09:47:17Z, replica running again
                  09:47:56Z, volume healthy 09:48:24Z (67 s), unaided; a
                  forced replica deletion rebuilt in 34 s.

   EG130. Capacity alerts (with the rebuild alert)
          Method: hold a volume genuinely degraded for over 3 minutes and
                  follow the rule to the receiver; separately fire the
                  capacity rule through a temporary copy whose only change
                  is the threshold constant
          Evidence: alert-sustained-degradation.md; capacity-alert-firing.md;
                    raw/alert-test-timeline-2026-09-20.jsonl;
                    raw/alert-sink-delivered-2026-09-20.jsonl;
                    raw/capacity-alert-sink-delivered-2026-09-20.jsonl
          Result: PASS — LonghornVolumeDegraded: pending 10:20:00Z, firing
                  10:21:00Z, delivered to receiver `ops` 10:23:30Z, resolved
                  delivered 10:33:30Z, with the for: 1m unchanged;
                  LonghornDiskUsageHigh: firing after its unchanged for: 10m,
                  delivered for all three storage disks 12:16:55Z, resolved
                  12:26:55Z, production rule untouched and every temporary
                  object removed.

   Stop condition (verbatim): "MinIO backed by Longhorn, replicas share a
   node/path, fewer than three eligible domains without accepted risk, or
   failed recovery."
   Triggered: no — no MinIO exists and no MinIO-claimed PV is Longhorn-backed
   (EG121); no volume has two replicas on one node or path (EG120); three
   eligible domains exist (EG119); recovery succeeded with the data intact
   (EG127-EG129).

7. ROLLBACK

   7.1 Reversal procedure.
       In reverse dependency order: delete every Longhorn PVC and confirm
       its volumes are gone (this destroys that volume data — nothing but
       the Gate 12 acceptance fixtures holds any today) → remove
       gitops/platform/longhorn/application.yaml so Argo CD stops
       reconciling → remove kubernetes/infrastructure/storage/ → the CRDs
       and the namespace carry Prune=false,Delete=false and so survive that
       removal deliberately; delete them by hand, in a reviewed step, only
       after confirming no volume objects remain → move
       kubernetes/cluster/namespaces/active/longhorn-system.yaml back to
       planned/ → revert the monitoring scrape job and the vmalert
       `longhorn` group → revert the AppProject PriorityClass entry and the
       operator's longhorn.io read rule → remove the node labels
       (kubectl label node <n> node.longhorn.io/create-default-disk-) →
       revert roles/longhorn-host-prereqs and, if multipath is ever wanted
       back, systemctl unmask --now multipathd.socket multipathd.service.
       Preserved throughout: etcd, Cilium datapath state, Argo CD itself,
       and every non-Longhorn workload. Nothing in this gate is
       IRREVERSIBLE. The one destructive step is the first: deleting PVCs
       destroys their data, which is why it is explicit rather than implied
       by a prune.

   7.2 Adversarial hardening loop.
       4 iterations over this gate's changes, each finding fixed on the gate
       branch before the next:
       1. Chart audit (render): found the namespaced Role's wildcard verbs
          (would be rejected by veridex-deny-wildcard-roles), unguarded CRDs
          (a prune would delete every volume object), and helm hook Jobs
          with no meaning under a directory source. Fixed in 59b7f72.
          Attack: three tampered renders (extra wildcard Role, extra hook
          Job, reordered upstream rule) — all three stopped by render.py's
          assertions.
       2. Privilege audit (ba0a9a9): found ClusterRoleBinding
          longhorn-support-bundle binding cluster-admin to a ServiceAccount,
          which admission would NOT have caught because
          veridex-deny-privileged-rolebindings only inspects namespaced
          RoleBindings. Removed and asserted. Attack: a tampered render
          adding another cluster-admin binding — stopped.
       3. Escalation path (117fbf6, merged as 3277119): found that upstream
          grants the manager `*` on clusterroles/clusterrolebindings, so its
          ServiceAccount could bind itself to cluster-admin through the API.
          Narrowed to get/list/watch on both the ClusterRole and the Role.
          Attack: as that identity, server-side dry-run creation of a
          cluster-admin ClusterRoleBinding and of a RoleBinding to `admin` —
          both Forbidden; a permitted write (ConfigMap) still succeeded, so
          the denial is specific and not a broken identity. Before/after
          capability matrix in rbac-free-operation.md.
       4. Evidence audit, prompted by the first independent review
          (DO NOT CLOSE): found that .gitignore's `*.log` had silently
          excluded both writer counter logs from every commit, that C6-C8
          and the C2 adversarial case had no evidence files, that several
          prose figures did not match the raw recorder, and that the
          recapture's continuity check iterated zero files and its checksum
          check was circular. Fixed in 0099cd0 and 3cdebc4. Attack: ran the
          fixed recapture against the earlier evidence commit — checks E and
          D both FAIL with exit 1, naming the missing files; against the
          current head E passes.
       Left open, disclosed, not fixed: the manager remains privileged with
       host mounts and retains broad non-RBAC cluster rights (Sec.8);
       .gitignore still matches `*.log`, so a future capture must be
       force-added — recapture check E is the detection for that.

   7.3 IIR attestation.
       - Immutable: every change is committed and pinned. Chart 1.12.1 by
         sha256 c8cf4b35...a6116, helm by image digest, kube-version fixed;
         manifests rendered, never hand-edited; commits 2e722a9, dd07de6,
         3277119, e0be742, 0a68510, 249aa30, 3cdebc4. Runtime-created images
         (CSI sidecars, instance manager, engine) remain tag-pinned, not
         digest-pinned — disclosed in Sec.8.
       - Idempotent: python gitops/vendor/longhorn/render.py --check
         reproduces the committed manifests byte for byte;
         prepare-longhorn-hosts.yml and label-longhorn-nodes.yml each ran
         twice with changed=0 on the second run
         (raw/multipathd-disable-playbook-2026-09-20.txt,
         raw/nfs-module-playbook-2026-09-20.txt), restarting no k3s, Cilium,
         CoreDNS, kube-vip or storage service; the recapture produced
         identical results across two runs apart from timestamps.
       - Repeatable: a clean-node rebuild reaches this state through
         ansible/playbooks/prepare-longhorn-hosts.yml,
         ansible/playbooks/label-longhorn-nodes.yml and Argo CD's sync of
         gitops/platform/longhorn/application.yaml, in that order. The
         ordering constraint is captured in the Application's own comment
         and in docs/architecture/longhorn.md: Longhorn reads its default
         settings once, on first start, so the disk label must exist before
         the first sync. Gap: that ordering is documented and asserted at
         run time, not enforced by an automated dependency.

8. KNOWN LIMITATIONS

   - EG121 (MinIO paths excluded) is DEFERRED to Gate 13, not proven here.
   - The crashed node returned inside the kubelet grace period, so
     Kubernetes never marked it NotReady; pod rescheduling away from a
     NotReady node and a sustained multi-minute outage were not exercised.
   - The capacity alert fired through a copy of the rule whose only
     difference was the threshold constant (1 instead of 70). The literal
     70% threshold has never fired against a really-full disk.
   - LonghornVolumeFaulted, LonghornNodeNotReady and LonghornMetricsMissing
     are installed and evaluating but were never fired. The plan does not
     name them.
   - The alert receiver is a log sink. "Delivered" means received and
     recorded in Loki, not that a human was paged; no external notification
     channel is authorized yet (Gate 11's disclosed limitation).
   - A degradation shorter than about 2.5 minutes will not page: about 56 s
     of metric and scrape delay, up to 30 s of evaluation, the 1-minute for,
     then a 2-minute group_wait. The 67 s crash degradation did not page,
     by design.
   - The manager is still privileged, runs as root, mounts /etc, /dev,
     /proc and /boot from the host, and its ClusterRole still reads Secrets
     cluster-wide and can delete Pods and write Nodes, PersistentVolumes and
     admission webhook configurations. longhorn-system must be treated as
     node-root-equivalent. Only the API path to cluster-admin is closed.
   - Longhorn's operation without RBAC write verbs was observed over about a
     15-minute window covering restart, provisioning and rebuild. Paths that
     run rarely (upgrade, support bundle, backup-target setup) were not
     exercised; re-scan the manager logs for "forbidden" after any upgrade.
   - Support bundles cannot be generated while the cluster-admin binding
     stays removed.
   - Runtime-created images are tag-pinned, not digest-pinned, and the
     `longhorn-static` StorageClass is created at runtime by the manager and
     is not in Git.
   - Three storage domains with no margin: losing one leaves two, and
     server-3 contributes 237 GiB against the agents' ~485 GiB. server-3's
     etcd shares that single vda disk with replica data; etcd WAL fsync p99
     stayed at 0.008-0.011 s through the crash and rebuild, with no leader
     change, but that was a 300 MiB volume under a light writer, not a
     loaded rebuild.
   - Under a heavy writer on agent-1 (300 MiB burst then 2 MiB/s with sync),
     the Gate 32 hubble verifier failed 10 consecutive runs and recovered
     when the writer stopped. Correlation, not a proven cause; it is a real
     IO-contention signal for Gate 26's sizing and for Gate 32's evidence.
   - Each destructive test ran once: one crash, one sustained degradation,
     one capacity test, one RBAC test.
   - The acceptance fixtures (namespace longhorn-acceptance, its PVCs, the
     acc-three-replica StorageClass) are deliberately still in place at
     closure so the evidence can be re-inspected; removing them is the
     first post-closure action and destroys only test data.
