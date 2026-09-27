GATE 24 — MinIO capacity policy

Verdict: PASS
Closed (UTC): 2026-09-27T21:07:04Z
Plan: docs/Engineering Documents/Initial Stages Plan.txt @ f3a94c675163f83dc4a83c085b7266533c70566e, sha256 570f85ca54e0e67e929564e1aecf18fd4af9e52653495a4e6aeac6875a54d10f
Tested repo commit: 6ac44334d84de2183dffe33e69b8a1b2078a636c (main, merge of PR #285; Argo CD Applications monitoring, minio and cluster-namespaces Synced/Healthy at this revision), plus 8d53910, 0d4272d and e48a46a, which change only the policy document and add the capture scripts. Evidence files name e48a46a.
Target identity: kube-system namespace UID d7d8a462-c503-49ed-a1e0-899f372f9465; API https://127.0.0.1:16443 (SSH tunnel to veridex-server-1:6443)
High-risk: yes — CLAUDE.md Sec.12: MinIO persistence (capacity limits that protect etcd on the shared control-plane filesystems). Closure itself is read-only.
Verifier independence: Tier 2 — adversarial reviewer on a different model from the implementer (Claude Opus 5.5): Claude Sonnet 5, three rounds, clean contexts, read-only, no cluster access. Not Tier 3: same machine.

1. OBJECTIVE

   Plan states no End state; objective quoted from gate introduction:

   "Actual thresholds, not a general safety margin. For four 30 GiB drives:
   raw capacity 120 GiB; approximate erasure‑coded usable capacity 60 GiB;
   operationally safe usable capacity is less than 60 GiB, because healing
   requires headroom."

   The 30 GiB figures are the plan's worked arithmetic, not this hardware.
   Every number in the policy is derived from this cluster's measurements.

2. SCOPE

   In scope:
     - The nine "Define:" items, as docs/data-plane/minio-capacity-policy.md
       Sec.2-Sec.9, each proven against the live cluster.
     - The alerts that make the thresholds operative, boundary-tested on the
       deployed expressions.
     - Reconciling the policy document with the deployed severities
       (commit 6f3d803 had changed the rules but not the document).
   Out of scope:
     - Automatic write rejection at write-stop (bucket hard quotas) → Gate 18.
     - Measuring heal time at real data volume, and permanent domain loss →
       Gate 29 (drill); B2 mirror → Gate 25.
     - MinIO's own acceptance and production approval → Gate 13.
     - Alert routing and paging delivery → the Gate 11 alert fabric.

3. PROCESSES ACTIVATED

     - Capacity alerting on MinIO object bytes (warning 180 GiB, critical
       225 GiB, write-stop 240 GiB) and object count (2,000,000) — owner:
       Argo CD (vmalert rules) — detection if it silently stops:
       MinIOMetricsMissing (P2) if the scrape stops;
       vmalert_alerting_rules_errors_total per rule.
     - etcd protection on the shared control-plane filesystems
       (MinIODomainFilesystemLow, P1, node-exporter) — owner: Argo CD —
       detection: DiskSpaceLow still watches the same filesystems if the
       storage-domain join breaks; scripts/gate24-capacity-checks.py C9
       asserts the join covers exactly the four MinIO domains.
     - Availability alerts: offline drives, write quorum, healing backlog —
       owner: Argo CD — detection: MinIOMetricsMissing.
     - The write-stop response (stop writes, page on-call) — owner: human
       operator, per policy Sec.3 — detection: none automatic; it is a
       procedure until Gate 18's bucket quotas exist (Sec.8).

4. DELIVERABLES

     D139. docs/data-plane/minio-capacity-policy.md — the nine definitions with derivations @ 8d53910
     D140. kubernetes/infrastructure/monitoring/vmalert-deployment.yaml, group minio — the nine capacity and availability alerts (MinIOPodCountLow and MinIODomainCountLow in the same group are Gate 23's D136) @ 6ac4433
     D141. kubernetes/infrastructure/monitoring/vmagent-deployment.yaml, job minio — HTTPS scrape with CA verification against the headless service @ 6ac4433
     D142. kubernetes/infrastructure/monitoring/minio-ca-configmap.yaml, and the veridex.io/storage-domain node-label export in kube-state-metrics-deployment.yaml that MinIODomainFilesystemLow joins on @ 6ac4433
     D143. scripts/gate24-capacity-checks.py — the nine live checks @ 0d4272d
     D144. scripts/capture-gate24-evidence.sh — reproduces this record's evidence @ e48a46a

5. TECHNICAL DETAIL

   Resource table (live, VERIFIED this run):

     | Quantity | Value |
     |---|---|
     | Server set | 1 pool, 1 set, 4 drives; write quorum 3, read quorum 2 (EC:2) |
     | PVs | minio-drive-0..3, all 150Gi, one per domain |
     | Domain root filesystems | agent-1/2 502.8 GiB; server-1/2 250.9 GiB |
     | MinIO-reported usable | 964.6 GiB (from filesystems, not the 150Gi PVs) |
     | Object data now | 0.094 GiB, 184 objects |
     | Smallest free inodes | ~16.48M (veridex-server-1; exact value in g24-c5.txt) |

   Decision rationale:
     - Thresholds are absolute object bytes, not a percentage of MinIO's
       usable metric. MinIO sizes itself from the whole root filesystem, so
       80% of its 964.6 GiB would be 771 GiB, and the 251 GiB
       control-plane disks would fill and stop etcd first. Found by the
       first live scrape at build (policy Sec.3).
     - Per-drive cap 150 GiB, not the ~228 GiB free: leaves ~88 GiB for
       etcd on the smallest domain (policy Sec.2).
     - Severities follow docs/architecture/observability-catalogue.md Sec.7
       (commit 6f3d803): "MinIO below write quorum" is a named P0 example,
       "capacity above warning" a named P2 example.

6. EXIT GATE

   Every alert check uses the same boundary test: the deployed expression,
   unchanged, evaluated over the live series three times. It must be quiet
   as-is, fire with the metric pinned to the firing side of the threshold,
   and stay quiet one unit away on the quiet side (one byte, object or
   drive; exactly 0.15 for the filesystem ratio). Each rule must equal the
   repository text, be loaded by vmalert, and have had 0 errors in the last
   hour.

     EG150. Warning threshold.
            Method: python scripts/gate24-capacity-checks.py C1
            Evidence: docs/evidence/gates/gate-24/runtime/g24-c1.txt
            Result: PASS — policy row "Warning | P2 | 180 GiB (60%) | 193273528320"; MinIOCapacityWarning live == repo, P2, 15m; fires at 193273528320, quiet at −1 byte; 179.9 GiB headroom.
     EG151. Critical threshold.
            Method: python scripts/gate24-capacity-checks.py C2
            Evidence: docs/evidence/gates/gate-24/runtime/g24-c2.txt
            Result: PASS — 225 GiB (75%), P2, 15m; boundary exact.
     EG152. Write-stop / escalation threshold.
            Method: python scripts/gate24-capacity-checks.py C3
            Evidence: docs/evidence/gates/gate-24/runtime/g24-c3.txt
            Result: PASS — 240 GiB (80%), P1, 5m; boundary exact; policy states the stop-writes and page action.
     EG153. Minimum free capacity during one-node loss.
            Method: python scripts/gate24-capacity-checks.py C4
            Evidence: docs/evidence/gates/gate-24/runtime/g24-c4.txt
            Result: PASS — policy states 25 GiB per surviving domain; 4/4 drives online, write quorum 3, so one loss keeps writes; at write-stop each drive holds 120 of 150 GiB (arithmetic); every domain filesystem has ≥ 227 GiB free now.
     EG154. Maximum supported object count.
            Method: python scripts/gate24-capacity-checks.py C5
            Evidence: docs/evidence/gates/gate-24/runtime/g24-c5.txt
            Result: PASS — 2,000,000 objects, below the ~5.49M inode ceiling on veridex-server-1; MinIOObjectCountHigh P2, 30m, boundary exact.
     EG155. Healing-time objective.
            Method: python scripts/gate24-capacity-checks.py C6
            Evidence: docs/evidence/gates/gate-24/runtime/g24-c6.txt
            Result: PASS — 30-minute objective defined; MinIOHealingBacklog (P2, for 30m) fires at 1 healing drive, quiet at 0.
     EG156. Expansion procedure.
            Method: python scripts/gate24-capacity-checks.py C7
            Evidence: docs/evidence/gates/gate-24/runtime/g24-c7.txt
            Result: PASS — policy defines new-pool expansion and forbids PV-capacity-only expansion; live layout is the single pool and set the procedure starts from (one {0...3} expansion in the server args, five nodes).
     EG157. What happens when differently sized disks are used.
            Method: python scripts/gate24-capacity-checks.py C8
            Evidence: docs/evidence/gates/gate-24/runtime/g24-c8.txt
            Result: PASS — domains live at 502.8 and 250.9 GiB; four PVs all 150Gi; policy states smallest-drive sizing and forbids unequal PV capacities.
     EG158. Monitoring for offline drives, healing backlog and write quorum.
            Method: python scripts/gate24-capacity-checks.py C9
            Evidence: docs/evidence/gates/gate-24/runtime/g24-c9.txt
            Result: PASS — vmalert reload successful, loaded MinIO rules == ConfigMap rules (11); 4/4 scrape targets up over verified TLS; DrivesOffline (P2), WriteQuorumLost (P0: fires at 2 online, quiet at 3), HealingBacklog (P2), DomainFilesystemLow (P1: fires on exactly the four MinIO domains, not veridex-server-3), MetricsMissing (P2) all boundary-tested; none firing.

   Stop condition: Plan states none.
   Triggered: no.

7. ROLLBACK

   7.1 Reversal procedure
       - Closing changes no cluster state. Revert this record's commit, and
         the ledger row by a reopen-log row.
       - D139, D143, D144: revert the closure PR. Nothing runs them on
         their own.
       - D140-D142: a revert is reconciled by Argo CD; vmalert reloads
         within its configCheckInterval. Removing them removes the etcd
         protection alert — do not revert without a replacement.
       - Nothing is destroyed. No data, PV or MinIO object was touched.

   7.2 Adversarial hardening loop — 3 rounds, Tier 2 (Claude Sonnet 5).
       Before round 1 (implementer): a MinIODomainFilesystemLow query
       returned 0 series. Traced to Git Bash rewriting "/" in the PromQL
       argument, not to the rule; the checks call kubectl from Python so
       the evidence cannot hit it. vmalert's error counter keeps series for
       replaced rule ids, so "loaded" is proven from
       last_evaluation_samples instead.
       - Round 1: the fire tests for offline drives, write quorum and
         healing were true for any value (">= 0", "< 5", "metric >= its own
         value"); doc checks matched substrings from different table rows
         and never read doc severities; arithmetic checks were not labelled
         as such. Fixed in 0d4272d: boundary tests on the deployed
         expression, whole-row doc matching, per-rule doc severity.
         Attacked: doc Warning row set back to P3, Warning/Critical bytes
         swapped, a Sec.9 severity reverted — each FAILs.
       - Round 2: the filesystem boundary was ±0.001 loose, so "< 0.1505"
         or "<=" would pass; an empty live rule could reach a query of "";
         C4 did not assert all drives online now. Fixed in 0d4272d (exact
         0.15, verified live to be quiet under "<" and firing under "<=";
         fail-closed on a missing rule; online == total). Attacked: rule
         mutated to "<= 0.15", "< 0.1505", "< 0.149", ">" for ">=",
         threshold moved one byte, rule missing — each FAILs.
       - Round 3: no false-pass path found. The capture's limitation text
         still described the round-1 method. Fixed in e48a46a and the
         evidence recaptured.
       Also: the capture verdict fails closed on a non-zero exit, or on
       output with no assertions (both tested).
       Open: none from the review. Sec.8 lists what the evidence does not
       prove.

   7.3 IIR attestation
       - Immutable: rules and scrape config are in Git and reconciled by
         Argo CD at 6ac4433; policy and scripts are committed (8d53910,
         0d4272d, e48a46a).
       - Idempotent: every check reads only; two full captures (at 0d4272d
         and e48a46a) produced the same verdicts. No host automation is
         owned by this gate, so there is no changed=0 rerun to make.
       - Repeatable: scripts/capture-gate24-evidence.sh reproduces all nine
         evidence files from a workstation with the API tunnel up. The only
         manual step is the tunnel.

8. KNOWN LIMITATIONS

   - No capacity alert has ever fired for real. The boundary tests prove
     each deployed rule's operator, threshold and joins over the live
     series; they do not prove the real metric moves in a real fault, or
     that a page reaches a person. Gate 13 (G13-C4/C5) exercised a real
     instance loss and heal.
   - Write-stop is procedural. Nothing rejects writes at 240 GiB until
     bucket hard quotas exist (Gate 18).
   - The healing-time objective (30 min) is a target. The only measured
     heal was 12 s over ~90 objects (G13-C5); heal time at volume is
     UNKNOWN.
   - The object ceiling rests on an ASSUMED ~3 inodes per object, not
     measured at scale.
   - The one-node-loss free-capacity figure is arithmetic; MinIO exports no
     per-drive usage metric here, and a heal under load is not exercised.
   - Expansion is defined, not exercised: a second pool needs hardware this
     fleet does not have. Permanent loss of a domain is a rebuild from B2,
     never exercised (Gates 25 and 29).
   - The PV 150Gi cap is advisory. Only the alerts, not the storage layer,
     stop MinIO from filling a control-plane filesystem.
   - The filesystem-ratio boundary relies on (size*0.15)/size evaluating to
     exactly 0.15, VERIFIED on this cluster's current sizes; a resized disk
     could make the "quiet" side flaky (it would FAIL, not falsely PASS).
