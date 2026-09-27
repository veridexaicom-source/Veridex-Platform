GATE 23 — MinIO scheduling rules

Verdict: PASS
Closed (UTC): 2026-09-27T20:21:41Z
Plan: docs/Engineering Documents/Initial Stages Plan.txt @ f3a94c675163f83dc4a83c085b7266533c70566e, sha256 570f85ca54e0e67e929564e1aecf18fd4af9e52653495a4e6aeac6875a54d10f
Tested repo commit: 10a863f56fbd85f8412812916a141a95cb62aeb4 (main, merge of PR #282, reconciled by Argo CD), plus e018f60, which adds only the capture script. Evidence files name e018f60.
Target identity: kube-system namespace UID d7d8a462-c503-49ed-a1e0-899f372f9465; API https://127.0.0.1:16443 (SSH tunnel to veridex-server-1:6443); for C6, veridex-server-1 via Ansible with the pinned known_hosts
High-risk: yes — CLAUDE.md Sec.12: MinIO persistence (quorum and scheduling of the object store) and node drains, which are stateful failovers
Verifier independence: Tier 2 — adversarial reviewers on different models from the implementer (Claude Opus 5.5): Claude Haiku 4.5 (round 1) and Claude Sonnet 5 (rounds 2-13), clean contexts, read-only, no cluster access. Not Tier 3: same machine. Rounds 12 and 13 ran past the 11-round cap with the owner's authorisation (Sec.7.2).

1. OBJECTIVE

   Plan states no End state; objective quoted from gate introduction:

   "A preferred topology rule is insufficient. Enforceable requirements:"
   (the eight requirements are the checks in Sec.6)

2. SCOPE

   In scope:
     - The eight requirements, live on the netcup cluster.
     - C6's MinIO-aware maintenance guard, built at this closure: a PDB alone
       could not see healing.
     - C7's CI guard, hardened over 13 review rounds.
     - C8's domain alert, fixed to fire when its series vanish.
   Out of scope:
     - MinIO capacity thresholds → Gate 24.
     - MinIO's own acceptance and production approval → Gate 13.
     - Network policy for veridex-object (Wave 6) → Gate 33.
     - Review by a second person for the guard's own edits (P2) → deferred
       under ledger decision O14.
     - The content of the minio-bucket-policy CronJob, which holds the root
       credentials → supply-chain and secrets controls (Sec.8).

3. PROCESSES ACTIVATED

     - Guarded node drains: playbooks/maintain-node.yml is the only
       sanctioned drain path — owner: Ansible — detection if it silently
       stops: tests/test_node_maintenance.py in CI; a live "check" run
       (Sec.6 EG147) proves it still reaches MinIO.
     - Topology guard on every change to MinIO manifests, gitops/ or the
       guard — owner: CI — detection: "Fast validations" is a required
       check; tests/test_verify_minio_topology.py must fail on 43
       weakenings.
     - Pod- and domain-count alerts — owner: Argo CD (vmalert rules) —
       detection: vmalert_alerting_rules_errors_total, and
       CapacityMetricsMissing if kube-state-metrics stops.

4. DELIVERABLES

     D131. ansible/roles/node-maintenance/ and ansible/playbooks/maintain-node.yml — the MinIO-aware drain guard @ 10a863f
     D132. tests/test_node_maintenance.py — 18 behavioural cases against a fake cluster @ 10a863f
     D133. scripts/verify-minio-topology.py — the topology guard, incl. the pinned Applications, kustomization, generator and object sets @ 10a863f
     D134. tests/test_verify_minio_topology.py — 43 weakenings, each of which must fail the guard @ 10a863f
     D135. .github/workflows/ci.yml and .github/scripts/classify-ci-changes.sh — the guard and both tests wired into the required "Fast validations" job @ 10a863f
     D136. kubernetes/infrastructure/monitoring/vmalert-deployment.yaml — MinIOPodCountLow and MinIODomainCountLow @ 10a863f
     D137. docs/data-plane/minio-operations.md Sec.7 — the maintenance procedure @ 10a863f
     D138. scripts/capture-gate23-evidence.sh — reproduces this record's evidence @ e018f60

5. TECHNICAL DETAIL

   Decision rationale:
     - C6 needs more than the PDB. The pods' readiness probe is
       /minio/health/cluster, and a healing drive counts toward quorum, so a
       returned pod is Ready mid-heal and minAvailable: 3 allows a second
       drain. /minio/health/cluster?maintenance=true excludes the target
       node's drives and answers 200 only if the rest hold write quorum AND
       none is healing (VERIFIED in MinIO source at the pinned
       RELEASE.2025-09-07T16-13-09Z: healthcheck-handler.go and
       erasureServerPools.Health). The owner chose a guarded drain over
       accepting the PDB alone (2026-09-27).
     - The drain guard lives in Ansible because node lifecycle is Ansible's
       layer (CLAUDE.md Sec.5).
     - C7 is CI only. It pins the root and minio Applications,
       kustomization.yaml and its generator as exact documents, and each
       manifest file's (kind, name) set. That approach followed three
       review rounds in which field-by-field pinning left a gap each time.
       Argo CD's selfHeal reverts a hand edit of the live objects; there is
       no admission rule for MinIO topology.

6. EXIT GATE

     EG142. StatefulSet replicas exactly four.
            Method: live StatefulSet spec and status.
            Evidence: docs/evidence/gates/gate-23/runtime/g23-c1.txt
            Result: PASS — replicas 4, podManagementPolicy Parallel, 4 ready, 4 updated.
     EG143. Required pod anti-affinity using kubernetes.io/hostname.
            Method: live pod template affinity.
            Evidence: docs/evidence/gates/gate-23/runtime/g23-c2.txt
            Result: PASS — required on kubernetes.io/hostname; no preferred rule.
     EG144. Exactly four eligible labelled nodes; one MinIO server pod per node.
            Method: nodes labelled veridex.io/storage-domain=minio; pod placement.
            Evidence: docs/evidence/gates/gate-23/runtime/g23-c3.txt
            Result: PASS — agent-1, agent-2, server-1, server-2 labelled; one pod on each; 4 distinct nodes.
     EG145. PersistentVolume node affinity; four unique local devices or paths.
            Method: live PersistentVolumes of class minio-local.
            Evidence: docs/evidence/gates/gate-23/runtime/g23-c4.txt
            Result: PASS — 4 PVs, 4 unique (node, path) pairs, all Retain, none CSI, all Bound.
     EG146. Explicit control-plane tolerations for the selected server nodes.
            Method: live tolerations, the servers' taints, and pod placement.
            Evidence: docs/evidence/gates/gate-23/runtime/g23-c5.txt
            Result: PASS — node-role.kubernetes.io/control-plane toleration matches the taint; minio-2 and minio-3 Ready on server-1 and server-2.
     EG147. PodDisruptionBudget and a MinIO-aware maintenance guard.
            Method: live PDB status; maintain-node.yml check on the four MinIO domains and on veridex-server-3.
            Evidence: docs/evidence/gates/gate-23/runtime/g23-c6.txt
            Result: PASS — PDB minAvailable 3, disruptionsAllowed 1; MinIO allowed each of the four domains; server-3 correctly out of scope; five runs changed=0, failed=0.
     EG148. CI/admission rule preventing topology weakening.
            Method: the guard and its 43-weakening test at the tested commit; "Fast validations" required on main (GraphQL isRequired, PR #282).
            Evidence: docs/evidence/gates/gate-23/runtime/g23-c7.txt
            Result: PASS — guard OK on the real tree; every weakening fails it.
     EG149. Alert if fewer than four pods or four distinct nodes exist.
            Method: live vmalert-rules ConfigMap; vmalert reload and error metrics; both expressions evaluated through vm-readonly, including against missing series.
            Evidence: docs/evidence/gates/gate-23/runtime/g23-c8.txt
            Result: PASS — both rules loaded (vmalert reloaded after the merge); 4 pods, 4 nodes; not firing; the domain alert returns 1 when its series are gone; 0 errors in the last hour.

   Stop condition: Plan states none.

7. ROLLBACK

   7.1 Reversal procedure
       - Closing changes no cluster state. Revert this record's commit, and
         the ledger row by a reopen-log row.
       - D131-D135 and D137-D138: revert PR #282 and this closure PR.
         Nothing runs them on its own: the playbook runs only when an
         operator starts it, and CI changes affect later PRs.
       - D136: the revert is reconciled by Argo CD, and vmalert reloads
         within its 30 s configCheckInterval.
       - Nothing is destroyed. No data, PV or MinIO object was touched.

   7.2 Adversarial hardening loop — 13 rounds, Tier 2.
       Rounds 12 and 13 ran past the 11-round cap: the owner authorised one
       extra round at round 11 (HARD_CAP, with two findings open) and
       another at round 12. Every fix has a test that fails if the fix is
       removed.
       - Round 1 (Haiku 4.5): templated ApplicationSets could hide a MinIO
         deployment; the four-pod assert was untested. Fixed 1fcc2d4.
       - Round 2 (Sonnet 5): no path to drain unsafely was found. The guard
         had no adversarial tests; Terminating pods were untested;
         per-generator templates; docs. Fixed 83b3a42.
       - Round 3: the ApplicationSet refusal was over-broad. A text
         pre-filter was rejected as bypassable (a path built from pieces);
         a reviewed-exception list was used instead. 292aff7.
       - Round 4: that list was keyed by file, so an appended document
         passed. Now keyed by document digest. 9923039.
       - Round 5: a !!set made the digest vary between runs. Non-JSON
         values are now unreviewable. d6b9656.
       - Round 6: a self-referencing YAML anchor crashed the guard; NaN got
         a digest. 62a78ad.
       - Round 7: about a dozen crash sites on malformed YAML, fixed at
         once by wrapping every check. 4ec6511.
       - Round 8: an Application inside kind: List was skipped (bypass);
         a missing secret was blamed on the wrong file. 2a216f5.
       - Round 9: the guard trusted the root Application for the repo URL
         (bypass, latent until the next bootstrap: VERIFIED the root is
         not self-managed and Ansible applies it unchecked). Pinned.
         952144c.
       - Round 10: the root's directory exclude/recurse could drop MinIO
         from Argo CD. Root spec pinned. b1af001.
       - Round 11: a second document in the root file (Ansible applies it
         whole), and ignoreDifferences on the minio Application. Both
         Applications pinned as exact documents. 362cecb.
       - Round 12: kustomization.yaml patches changed the rendered PDB
         while the guard printed minAvailable=3. Kustomization and
         generator pinned; each file's object set pinned. cc22b94.
       - Round 13: object content is unchecked beyond kind and name; the
         CronJob holding root credentials could exfiltrate them. Not fixed
         — owner decision, Sec.8.
       Also during closure: two capture verdicts were wrong in a way that
       FAILed healthy output. Fixed in e018f60, then attacked: 12 broken
       outputs each FAIL, and the real ones PASS.
       Open: the Sec.8 items.

   7.3 IIR attestation
       - Immutable: every change committed and merged (PR #282,
         10a863f); the capture script at e018f60.
       - Idempotent: the maintenance "check" action changed nothing on five
         live runs (changed=0); drain and return are idempotent by test
         (drained twice, returned twice). Every other check here reads
         only.
       - Repeatable: scripts/capture-gate23-evidence.sh reproduces all eight
         evidence files from a workstation with the API tunnel up. The only
         manual step is the tunnel.

8. KNOWN LIMITATIONS

   - The guard's boundary (owner decision, 2026-09-27): it stops accidental
     or unnoticed topology weakening. It cannot stop a committer who edits
     a manifest and the guard in the same PR, because the guard's pins live
     in the guard. That needs review by a second person (P2, deferred under
     O14).
   - Tracked, outside this gate: the guard checks each MinIO object's kind
     and name, not its content. The minio-bucket-policy CronJob mounts the
     MinIO root credentials, and a PR could change its image or command
     unseen (round 13, reproduced). Supply-chain and secrets risk.
   - The drain guard's refusal path (a 412, a second drain, the healing
     wait) is proven against a fake cluster, not by a live disruption.
     Live, every domain was healthy, so only the "allowed" answer was
     observed.
   - The guard is a procedure. kubectl drain by hand bypasses it; the
     runbook forbids that, and the PDB still holds the offline case.
   - Argo CD's expansion of kind: List, and its handling of YAML duplicate
     and merge keys, are DOCUMENTED or ASSUMED, not tested against Argo CD
     here. The guard fails closed on List regardless.
   - A malformed file is reported at the first problem found; later
     problems in the same file show on the next run.
   - MinIODomainCountLow's summary shows 1, not 0, when its series vanish
     (absent() returns 1). It still fires.
   - The CI guard reads committed manifests. Live drift is C8's and
     selfHeal's to catch.
