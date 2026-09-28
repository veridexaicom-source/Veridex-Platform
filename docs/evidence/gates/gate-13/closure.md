GATE 13 — Four-domain MinIO

Verdict: PASS
Closed (UTC): 2026-09-28T00:55:00Z
Plan: docs/Engineering Documents/Initial Stages Plan.txt @ f3a94c675163f83dc4a83c085b7266533c70566e, sha256 570f85ca54e0e67e929564e1aecf18fd4af9e52653495a4e6aeac6875a54d10f
Tested repo commit: 6c3fb7b (docs/gate-13-closure), and the tag `gate13-evidence-ca44b65` for the operator-run checks G13-C1..C6/C12 (tree-identical for the paths they touch — see g13-commit-note.md)
Target identity: kube-system namespace UID d7d8a462-c503-49ed-a1e0-899f372f9465; API https://127.0.0.1:16443 (SSH tunnel to veridex-server-1:6443); hosts veridex-server-1/2/3, veridex-agent-1/2 (SSH host-key fingerprints in ansible/files/known_hosts)
High-risk: yes — CLAUDE.md Sec.12: MinIO persistence, PV creation, control-plane node scheduling. G13-C4 is a destructive test, authorized (g13-authorization.md).
Verifier independence: Tier 2, three rounds total across build and closure. Build (2026-09-21): Tier 2, docs/evidence/gates/gate-13/tier2-review.md (Claude Sonnet 5 reviewing Claude Opus 5). Closure round 1: Tier 1 only — reviewer and author were the same model (disclosed, not claimed as Tier 2) — found real gaps (heal proof depth, an unreachable evidence commit, a missing authorization record). Closure round 2: genuine Tier 2 (Claude Opus 5.5 reviewing fixes this session authored as Claude Sonnet 5) — found and this record's fixes closed three further bugs, including one (the SOPS check) that was demonstrated live to admit a plaintext key. Not Tier 3: same machine, same operator throughout.

1. OBJECTIVE

   End state (verbatim): "One distributed MinIO deployment of four pinned
   server pods forms a single server set across four labelled node/storage
   domains. TLS, erasure coding, healing, quotas, lifecycle and audit
   logging are configured. Scheduling rules are enforced per Gate 23,
   capacity thresholds per Gate 24, and the disclosed MINIO_KMS_SECRET_KEY
   incident (Gate 22) is closed before this gate can pass."

2. SCOPE

   In scope:
     - Everything the End state names, proven live: topology, TLS, erasure
       coding, healing, quotas, lifecycle, audit logging, Gate 23
       scheduling, Gate 24 capacity, Gate 22 KMS closure.
     - The acceptance evidence: topology assertion; write/read/delete;
       multipart; hard-stop one instance during I/O; restore; heal
       completes; checksum and object count match.
     - A regression this closure run itself found and fixed: a false P0
       page from Gate 24's write-quorum alert on a real single-instance
       loss (Gate 24 reopened and re-closed as a result — see Sec.5).
     - Three build-time findings left open at the 2026-09-21 Tier 2 review
       (4, 5, 9), each closed here as mitigated, accepted, or accepted with
       an expiry (Sec.5).
   Out of scope:
     - MinIO's bucket architecture beyond the one test bucket
       (`gate13-acceptance`) → Gate 18.
     - Automatic write rejection at capacity write-stop (bucket hard
       quotas) → Gate 18; Gate 24's write-stop is procedural until then.
     - Heal time at real data volume, and permanent domain loss → Gate 29
       (drill); this gate's own heal proof is disclosed as bounded (Sec.8).
     - A real two-instance loss → not exercised live here or in Gate 24's
       reclose; boundary-tested only.
     - Data services (CloudNativePG, NATS, Temporal) → Gate 14 (already
       built ahead of this gate under ordering decision O8; not affected by
       anything in this closure).

3. PROCESSES ACTIVATED

     - Object storage for the platform — owner: Argo CD (`minio`
       Application, sync wave 2) — detection if it silently stops:
       MinIOMetricsMissing (P2, Gate 24).
     - Four-domain topology enforcement — owner: CI
       (`scripts/verify-minio-topology.py`, Gate 23) plus the live
       MinIODomainCountLow/MinIOPodCountLow alerts — detection: the CI
       check itself, and G13-C11 at any future audit.
     - Capacity and availability alerting for MinIO, corrected by this
       closure — owner: Argo CD (vmalert `minio` group, Gate 24) —
       detection: MinIOMetricsMissing; the corrected MinIOWriteQuorumLost
       rule is itself the subject of Gate 24's reopen/reclose record.
     - Audit logging to Loki — owner: Argo CD (MinIO audit webhook →
       fluent-bit-audit) — detection: G13-C12's method, repeatable by an
       operator; nothing currently pages if the pipeline silently drops
       events (Sec.8).
     - KMS-encrypted objects, replacement key — owner: Argo CD
       (`minio-kms-key` Secret, Gate 22) — detection: G13-C10, and the SOPS
       parse it now performs on every close-time audit.

4. DELIVERABLES

     D150. tools/gate13-minio-acceptance/ — the Go acceptance harness proving G13-C1..C6, C12 (topology, data-plane, resilience, evidence writer), hardened twice this closure (pre-kill drive-health check, stoppedPod ordering, credential-order, leak-detector coverage) @ cbb686a, 48cc025
     D151. scripts/gate13-closure-checks.py + scripts/capture-gate13-evidence.sh — the read-only live checks G13-C7..C11, hardened this closure (exact erasure/quota/lifecycle values, a real SOPS parse in place of a bypassable substring count) @ cbb686a, 48cc025
     D152. tools/gate13-minio-acceptance/run-gate13-heal-audit.ps1 — operator-run heal-status audit strengthening G13-C8 via the pinned MinIO image's own admin API, independent of the Prometheus scrape @ c65f892
     D153. docs/evidence/gates/gate-13/runtime/closure/ — every check's evidence, the destructive-test authorization record, the evidence-commit retrievability note, and the false-quorum finding that reopened Gate 24 @ 6c3fb7b, plus the tag `gate13-evidence-ca44b65`
     D154. docs/evidence/gate-ledger.md — this closure's row, and (already recorded under Gate 24) the reopen/reclose this run caused

5. TECHNICAL DETAIL

   Resource table (live, VERIFIED 2026-09-28):

     | Quantity | Value |
     |---|---|
     | Server set | 1 pool, 1 set, 4 drives; write quorum 3, read quorum 2 (EC:2) |
     | Domains | veridex-agent-1, veridex-agent-2, veridex-server-1, veridex-server-2 — each a dedicated path, not a dedicated device (build-time finding, unchanged) |
     | Object data now | ~556 objects, ~0.23 GiB (Gate 13's own acceptance runs; 7-day lifecycle) |
     | StatefulSet | replicas=4, ready=4, one revision (minio-7d56f86b9c) |
     | Argo CD | `minio`, `monitoring`, `cluster-namespaces` Applications Synced/Healthy |

   Decision rationale, and the three build-time findings closed here:

     - **Finding 4 (AppProject PV/StorageClass grant), mitigated.**
       `kubernetes/cluster/policies/pv-host-paths.yaml` (live, Deny) now
       restricts `local` PVs to paths under `/var/lib/minio/`, closing the
       specific gap the finding named. Accepted residual: the same shared
       project already admits ClusterRoleBinding with no admission guard,
       which is a strictly larger existing grant this gate does not create
       or worsen. Reopen when the project is split per workload, or a
       ClusterRoleBinding guard lands; at that point narrow the PV rule to
       the four declared PV names.
     - **Finding 5 (Released PV after a deleted PVC), accepted as a
       tracked exception.** `docs/data-plane/minio-operations.md` Sec.5
       documents the recovery procedure (marked Untested). Data is
       preserved by `Retain` and the PV's node affinity; the gap is
       operator toil, not data loss, and CLAUDE.md Sec.4 classes the
       recovery step as an emergency mutation. Reopen if the procedure
       fails in a drill, or when `docs/data-plane/backup-dr-runbook.md`
       (CLAUDE.md Sec.2, not yet written) is written and must cover it.
     - **Finding 9 (unauthenticated MinIO metrics), accepted with an
       expiry.** No NetworkPolicy exists in `veridex-object` today; MinIO's
       cluster-metrics endpoint is unauthenticated to any pod that can
       reach it. Not fixed by a NetworkPolicy now: `veridex-object` is a
       Wave 6 namespace, and network enforcement there is sequenced to
       Gate 33 (namespace-map.md), so adding one here would jump that
       sequencing on a live networking control (CLAUDE.md Sec.12). Live,
       only test data exists and the scrape exposes no bucket or drive
       labels. **Accepted until the earlier of Gate 18's closure (first
       non-test bucket) or 2026-10-31.** The eventual fix is
       `MINIO_PROMETHEUS_AUTH_TYPE=jwt` with a SOPS-held bearer token for
       vmagent. Reopen immediately if tenant or production data is written
       to MinIO first.
     - **The Gate 24 regression this closure run found and fixed.** G13-C4
       (authorized destructive test) hard-stopped `minio-3`. The restarted
       pod exported `minio_cluster_drive_online_total=2` for ~105s after
       Kubernetes reported it Ready, while the other three servers correctly
       reported 4 and every write succeeded — no quorum was actually lost.
       The deployed per-series `MinIOWriteQuorumLost` rule fired P0 and
       Alertmanager delivered it, contradicting Gate 24's own closed
       acceptance evidence. Full timeline:
       `docs/evidence/gates/gate-13/runtime/closure/g13-finding-false-quorum-page.md`.
       Gate 24 was reopened, fixed in two rounds (PR #290 for the original
       per-series bug, PR #293 for a further gap — sum() over an empty
       PromQL selector is empty, not 0 — a genuine different-model review
       of PR #290 found), and re-closed:
       `docs/evidence/gates/gate-24/closure-2026-09-27-reclose.md`
       (D145-D149, EG159-EG167). That record's own Sec.9 discloses a
       verifier-independence labeling error (claimed Tier 2, was actually
       Tier 1 for PR #290's design) found while reviewing this gate's own
       closure package; the repository owner accepted Tier 1 for that
       record.
     - **Two rounds of hardening on this gate's own closure tooling.**
       Round 1 (Tier 1, disclosed): fixed a pre-kill health check that only
       looked at pod readiness (which stays green with the set already
       degraded), a credential-exposure ordering issue, an audit-log leak
       detector that missed one signature form, a hard-coded exit status,
       and loosened erasure/quota/lifecycle/KMS checks. Round 2 (genuine
       Tier 2): found the round-1 SOPS check could be satisfied by a
       plaintext key next to an untouched `sops:` block — demonstrated live
       — and two further bugs (a false-PASS path in the recovery check; the
       pre-kill check's own readiness-only blind spot). All fixed and
       re-verified live, including a live test of the new drive-health
       query before trusting it as a safety gate (it first failed against
       the wrong client-go code path; corrected and re-verified).

6. EXIT GATE

     EG168. Topology assertion.
            Method: tools/gate13-minio-acceptance (G13-C1), operator-run via run-gate13.ps1
            Evidence: docs/evidence/gates/gate-13/runtime/closure/g13-c1.txt
            Result: PASS — one server set, four pods on four distinct nodes, four unique non-Longhorn local paths. Discharges Gate 12's deferred EG121 (ordering decision O7).
     EG169. Write/read/delete.
            Method: G13-C2
            Evidence: g13-c2.txt
            Result: PASS — round trip with sha256 verification; delete confirmed by NoSuchKey.
     EG170. Multipart test.
            Method: G13-C3
            Evidence: g13-c3.txt
            Result: PASS — 48 MiB in 3 parts, composed ETag asserted.
     EG171. Hard-stop one instance during I/O; read/write continues.
            Method: G13-C4, destructive, authorized (g13-authorization.md)
            Evidence: g13-c4.txt
            Result: PASS — minio-3 hard-stopped 2026-09-27T21:48:56Z; 322 writes succeeded after the kill, 0 errored.
     EG172. Restore; heal completes.
            Method: G13-C5 (instance recovery) + G13-C8 (drive-level metrics) + G13-C8-HEAL-AUDIT (admin-API cross-check) + G13-C6 (per-object checksum)
            Evidence: g13-c5.txt, g13-c8.txt, g13-c8-heal-audit.txt, g13-c8-heal-audit-analysis.md
            Result: PASS, with a named bound — see Sec.8. The instance returned and the set regained write quorum (G13-C5); native metrics show 0 healing/0 offline (G13-C8); an independent admin-API heal report agrees (drive-level, not per-object — g13-c8-heal-audit-analysis.md explains why); every object from the outage window still reads back byte-identical (G13-C6). What is not directly observed is a per-shard, per-object audit; no tool available on this pinned MinIO version provides one.
     EG173. Checksum and object count match.
            Method: G13-C6
            Evidence: g13-c6.txt, g13-c6-analysis.md (from the build; the reconciliation logic it describes is what ran here)
            Result: PASS — 368 objects byte-identical; 372 listed, reconciled as 368 written + 4 in-doubt (acknowledgement lost, not data lost).

   Supplementary checks (not separately named in the plan's acceptance list,
   proving other End state clauses):

     EG174. TLS, erasure coding, quotas, lifecycle, audit target configured.
            Method: G13-C7
            Evidence: g13-c7.txt
            Result: PASS — pinned image digest running on all 4 pods; TLS peer URLs verified; exactly one erasure set, write quorum 3, read quorum 2; quota exactly 5.0 GiB, lifecycle exactly 7 days; audit webhook configured to fluent-bit-audit.
     EG175. Audit logging reaches Loki, signatures redacted.
            Method: G13-C12, operator-run
            Evidence: g13-c12.txt
            Result: PASS — 778 audit events in window, 766 with Signature=REDACTED, 0 raw signatures (query covers both the query-string and JSON-map forms, live-replayed against the same window after hardening).
     EG176. Capacity per Gate 24, not regressed.
            Method: G13-C9 (reruns Gate 24's C1-C4, C9 unchanged)
            Evidence: g13-c9.txt
            Result: PASS — every Gate 24 check still holds against the corrected rule; usage well below warning threshold.
     EG177. KMS incident (Gate 22) closed, not regressed.
            Method: G13-C10
            Evidence: g13-c10.txt
            Result: PASS — Gate 22 closed, not reopened; key from Secret minio-kms-key only, never a literal; the Secret's data/stringData and mac are genuine SOPS AES256-GCM ciphertext (parsed, not substring-matched); encrypted to exactly both .sops.yaml recipients; no alternate key source (MINIO_KMS_SECRET_KEY_FILE, MINIO_CONFIG_ENV_FILE, envFrom).
     EG178. Scheduling per Gate 23, not regressed.
            Method: G13-C11
            Evidence: g13-c11.txt
            Result: PASS — CI topology guard passes; required (not preferred) pod and node affinity; exactly the four domains labelled and placed; PDB minAvailable 3.
     EG179. Host automation (prepare-minio-nodes.yml) idempotent.
            Method: skill Sec.7's close-time rerun requirement
            Evidence: prepare-minio-nodes-idempotency-2026-09-28.txt
            Result: PASS — changed=0 on every task, every host, through the pinned ansible-core 2.21.4. (A first attempt through an unpinned local ansible-core 2.20.1 falsely reported changed=1 despite identical live state; recorded as a residual workstation-tooling risk, Sec.8.)

   Stop condition (verbatim): "Four pods on fewer than four nodes, shared
   storage path, Longhorn‑backed data, unavailable service after one
   failure, incomplete heal, capacity below safety threshold, or the KMS
   key incident still open."
   Triggered: no. Each clause is the negation of an EG above: EG168 (four
   nodes, no shared path, not Longhorn-backed), EG171 (service stayed
   available), EG172 (heal — bounded as stated, not incomplete by anything
   observed), EG176 (capacity above the safety threshold), EG177 (KMS
   incident closed).

7. ROLLBACK

   7.1 Reversal procedure
       - MinIO itself: delete the `minio` Argo CD Application (no
         `resources-finalizer`, so this does not cascade into deleting the
         PVs) and revert `gitops/platform/minio/application.yaml`. The four
         local PVs stay `Released`, data intact, until re-bound or manually
         cleared (Finding 5's own documented procedure).
       - Host state: reverting `ansible/roles/minio-node-storage` and
         `minio-node-labels` removes the label but not the on-disk data
         (the `file` module never deletes a directory it once created);
         removing the data itself is a separate, explicit operator action.
       - Closure tooling (D150-D154): reverting these commits changes only
         how future checks run, not anything live.
       - Nothing here is destroyed by a revert except by explicit operator
         action on the data path, which the reversal procedure does not
         itself perform.

   7.2 Adversarial hardening loop — 2 rounds this closure (plus the
       build's own round, tier2-review.md), cap 11 not reached, no
       oscillation.
       - Round 1 (Tier 1 — same model as the closure tooling's author,
         disclosed): found the acceptance-run evidence cited an unreachable
         commit (ca44b65, superseded by a rebase); a missing destructive-
         test authorization record; a pre-kill check that only verified
         pod count, not readiness or drive health; a credential-exposure
         ordering issue in run-gate13.ps1; an audit leak-detector query
         missing one signature form; a hard-coded exit status; and
         erasure/quota/lifecycle/KMS checks loose enough to pass a
         differently-configured (not necessarily broken) set. All fixed
         (cbb686a); the KMS fix used a substring count, which round 2 broke.
       - Round 2 (genuine Tier 2, different model than round 1's fixes):
         attacked the round-1 KMS fix directly — committed a plaintext key
         next to an untouched `sops:` metadata block — and it passed,
         reproducing exactly the leak class Gate 22 exists to catch.
         Replaced with a real YAML parse asserting every ciphertext leaf,
         the mac, and both `.sops.yaml` recipients; re-attacked with the
         same mutation, now fails. Also found the pre-kill readiness check
         could not see a degraded-but-still-Ready set (added a drive-level
         metrics query, live-verified against the cluster — its first
         implementation used the wrong client-go code path and was
         rejected by the API server; corrected), and that `stoppedPod` was
         recorded before the kill succeeded, so an abort on the new
         pre-kill check could produce a false PASS on the recovery check
         (fixed: recorded only after `Delete` succeeds). Also corrected two
         evidence files that overstated what they proved (48cc025).
       - Re-identification after round 2: none found. Loop stopped.
       - The owner's decision to get a stronger heal proof (mc admin heal,
         D152) surfaced one more fact, not a defect: this MinIO version's
         admin heal has no per-object walk mode, so it corroborates the
         drive-level metrics rather than exceeding them. Recorded honestly
         (g13-c8-heal-audit-analysis.md) rather than presented as more than
         it is.

   7.3 IIR attestation
       - Immutable: every fix is committed (cbb686a, 48cc025, c65f892,
         6c3fb7b); the unreachable evidence commit (ca44b65) is kept
         retrievable by an annotated tag pushed to origin, not by rewriting
         history. Image digests are pinned throughout, including the heal
         audit's reuse of the already-reviewed CronJob image rather than an
         unpinned new download.
       - Idempotent: prepare-minio-nodes.yml reruns changed=0 (EG179) —
         through the pinned ansible-core; a first attempt through an
         unpinned local install falsely reported changed=1, which is a
         workstation-tooling finding, not a role defect (Sec.8). The heal
         audit Job is safe to rerun any number of times (healing only
         repairs).
       - Repeatable: `run-gate13.ps1`, `capture-gate13-evidence.sh` and
         `run-gate13-heal-audit.ps1` reproduce every check from a
         workstation with the API tunnel up. The only manual steps are the
         tunnel and, for the destructive/credentialed checks, the operator
         running the script.

8. KNOWN LIMITATIONS

   - Heal completeness (EG172) rests on drive-level agreement between two
     independent code paths plus a per-object checksum re-read, not a
     per-object shard audit. No tool on this pinned MinIO version provides
     one (g13-c8-heal-audit-analysis.md).
   - Finding 9 (unauthenticated MinIO metrics) is accepted only until Gate
     18 closes or 2026-10-31, whichever is first — not resolved.
   - Finding 5 (Released PV recovery) remains an undrilled, Untested manual
     procedure; the repo-wide DR runbook it belongs in does not exist yet
     (CLAUDE.md Sec.2).
   - A real two-instance loss has not been exercised live, on this gate or
     on Gate 24's corrected alert; both rest on boundary tests and a unit
     replay.
   - Audit-log delivery to Loki has no its-own-silent-failure alert; if the
     Fluent Bit pipeline drops MinIO's audit events, nothing currently
     pages on that specifically (the general log-pipeline monitoring exists
     but was not asserted here to cover this exact path).
   - This workstation's default `pip`-installed ansible-core (2.20.1)
     drifts from the pinned 2.21.4 (ansible/requirements-python.txt) and
     produces a false non-idempotency signal; the pinned venv
     (`~/.venvs/veridex-ansible`) gives the correct result. A future
     operator without that venv could misdiagnose the same false signal as
     a real regression.
   - MinIO shares a filesystem, not a dedicated device, with etcd on two
     domains (build-time finding, unchanged; Gate 24's capacity alerts are
     the control).
   - The heterogeneous domain sizes (agents ~502 GiB free, servers ~250 GiB
     free) mean all four PVs are capped at the smaller pair's safe ceiling;
     Gate 26 owns whether that is the right long-term number.
