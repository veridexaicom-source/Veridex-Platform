GATE 24 — MinIO capacity policy (re-closed after reopen)

Verdict: PASS
Closed (UTC): 2026-09-27T23:12:51Z
Plan: docs/Engineering Documents/Initial Stages Plan.txt @ f3a94c675163f83dc4a83c085b7266533c70566e, sha256 570f85ca54e0e67e929564e1aecf18fd4af9e52653495a4e6aeac6875a54d10f
Tested repo commit: a323f60491b7928eaeb0a67befe756ce3a11bd42 (main, merge of PR #293; Argo CD Application monitoring Synced/Healthy at this revision, vmalert reloaded), following c6119972b28a8b59dabfd574dba291aaf8142a30 (main, merge of PR #290)
Target identity: kube-system namespace UID d7d8a462-c503-49ed-a1e0-899f372f9465; API https://127.0.0.1:16443 (SSH tunnel to veridex-server-1:6443)
High-risk: yes — CLAUDE.md Sec.12: MinIO persistence (capacity limits that protect etcd on the shared control-plane filesystems). This closure is read-only; the two PRs it certifies changed a GitOps-reconciled alerting rule only, no PV or workload spec.
Verifier independence: **Correction, 2026-09-28 (see Sec.9): Tier 1, not Tier 2 as originally recorded here.** PR #290's design (commits 8a7e5e9, 558854b, edd1c63) was authored while this session was running Claude Opus 5.5. The review subagent that found I1 was launched with model parameter "opus", which resolves to the same model, Claude Opus 5.5 — clean context and no access to the implementer's reasoning (both true and valuable), but not a different model, which is what the skill's Tier 2 requires. This is Tier 1: same model, separate context. PR #293's own fix (the code that closes I1) was authored after this session switched to Claude Sonnet 5, and was verified by unit tests, mutation tests and a live dry-run against the deployed rule, not by any independent-model review — already disclosed as such in the original text of this line. Not Tier 3: same machine, same operator. Skill Sec.6: a high-risk gate needs Tier 2 or higher to PASS "unless the user explicitly accepts a lower tier"; that acceptance was not obtained before this record was first written. See Sec.9 for disposition. **Update, 2026-09-30: Tier 2 obtained by a re-review under Option B, no blocking finding (Sec.9).**

0. WHY THIS GATE WAS REOPENED

   Gate 24 closed once, 2026-09-27T21:07:04Z (docs/evidence/gates/gate-24/closure.md,
   unedited — this record does not replace it). During Gate 13's closure run,
   an authorized destructive test (G13-C4) hard-stopped MinIO pod minio-3.
   The restarted pod exported minio_cluster_drive_online_total=2 for ~105 s
   after Kubernetes reported it Ready, while the other three servers
   correctly reported 4 the whole time and every write succeeded — no
   quorum was actually lost. The deployed rule
   (minio_cluster_drive_online_total < 3, evaluated per server) fired
   MinIOWriteQuorumLost (P0) at 21:51:00Z and Alertmanager delivered it.
   This contradicted the original closure's own G24-C9 assertion ("one
   drive lost keeps write quorum and must not fire"), so it is a
   REGRESSION under skill Sec.4, not a new gap: the boundary test that
   proved that claim pinned one metric value and could not have modeled
   "one server disagrees with the others". Full timeline:
   docs/evidence/gates/gate-13/runtime/closure/g13-finding-false-quorum-page.md.
   Ledger reopen-log row: docs/evidence/gate-ledger.md, 2026-09-27.

1. OBJECTIVE

   Plan states no End state; objective quoted from gate introduction:

   "Actual thresholds, not a general safety margin. For four 30 GiB drives:
   raw capacity 120 GiB; approximate erasure‑coded usable capacity 60 GiB;
   operationally safe usable capacity is less than 60 GiB, because healing
   requires headroom."

   Unchanged from the original closure — the objective the gate proves did
   not move; only the write-quorum alert's implementation did.

2. SCOPE

   In scope:
     - Re-proving all nine "Define:" items live against the deployed state,
       because the write-quorum alert (Sec.9 item) changed.
     - The MinIOWriteQuorumLost fix itself: set-wide drive quorum, a
       readiness signal independent of the metrics cache, and a
       full-outage branch that does not depend on kube-state-metrics being
       falsely inferred up.
     - The unit-test replay of the 2026-09-27 incident and of the gap the
       Tier 2 review found in the first fix.
   Out of scope (unchanged from the original closure):
     - Automatic write rejection at write-stop (bucket hard quotas) → Gate 18.
     - Measuring heal time at real data volume, and permanent domain loss →
       Gate 29 (drill); B2 mirror → Gate 25.
     - MinIO's own acceptance and production approval → Gate 13 (still
       blocked pending this gate's re-close, per ordering decision O1/O8).
     - Alert routing and paging delivery → the Gate 11 alert fabric.
     - A real two-server loss, and a real complete-outage page → not
       exercised live in this closure either; see Sec.8.

3. PROCESSES ACTIVATED

   Unchanged from the original closure (docs/evidence/gates/gate-24/closure.md
   Sec.3), with the write-quorum alert's expression corrected:
     - Capacity alerting on MinIO object bytes and object count — owner:
       Argo CD (vmalert rules) — detection: MinIOMetricsMissing (P2).
     - etcd protection on the shared control-plane filesystems
       (MinIODomainFilesystemLow, P1) — owner: Argo CD.
     - Availability alerts: offline drives, write quorum, healing backlog —
       owner: Argo CD — detection: MinIOMetricsMissing; and, specific to
       this re-close, MinIOPodCountLow (P2) as a fallback if the write-quorum
       rule's own kube-state-metrics dependency goes dark (Sec.8).
     - The write-stop response — owner: human operator, per policy Sec.3 —
       unchanged.

4. DELIVERABLES

     D145. docs/data-plane/minio-capacity-policy.md — write-quorum row corrected to state the three-signal condition @ 8a7e5e9 (PR #290), a323f60 (PR #293)
     D146. kubernetes/infrastructure/monitoring/vmalert-deployment.yaml, alert MinIOWriteQuorumLost — set-wide drive check, readiness check, gated full-outage check @ c6119972 (PR #290), a323f60 (PR #293)
     D147. scripts/gate24-capacity-checks.py, function c9() — live boundary tests for all three signals, including the 2026-09-27 replay (one real server pinned to 2) and the full-outage-while-monitoring-up probe @ c6119972, a323f60
     D148. tests/vmalert/minio-write-quorum.test.yml — 8 unit cases on the pinned vmalert-tool (replay, adjacent-quiet, each signal alone, whole set down, monitoring down, duplicate series, full outage) @ c6119972, a323f60
     D149. docs/evidence/gate-ledger.md — reopen-log row (this gate) and this closure's row @ this commit

5. TECHNICAL DETAIL

   Resource table (live, VERIFIED this run, 2026-09-27T23:12-23:13Z):

     | Quantity | Value |
     |---|---|
     | Server set | 1 pool, 1 set, 4 drives; write quorum 3, read quorum 2 (EC:2) |
     | Object data now | 0.232 GiB, 556 objects (Gate 13's acceptance run; 7-day lifecycle not yet expired) |
     | Smallest free inodes | 16,480,469 (veridex-server-1) |
     | MinIOWriteQuorumLost errors, last 1h | 0 (fresh reload; was 1/rule immediately after the PR #290 deploy, from vmsingle's own restart during an unrelated PR merge, decayed out of the 1h window) |

   Decision rationale:
     - The rule is now three signals joined by `or`, none of them a plain
       per-series threshold on a metric one server can misreport alone:
       (1) max() of drive counts across servers — a single server's wrong
       self-view no longer satisfies the expression; (2) sum() of
       kube-state-metrics' own Ready condition for MinIO pods, de-duplicated
       by max by (pod) against a kube-state-metrics rolling-update surge
       (Deployment kube-state-metrics: 1 replica, maxSurge 25%, VERIFIED
       live) — MinIO's own /minio/health/cluster probe, independent of the
       metrics cache that fooled signal (1) in the incident; (3) absent()
       of that same readiness metric, gated by
       `and on() (up{job="kube-state-metrics"} == 1)` so a monitoring outage
       cannot itself page P0 for MinIO — found missing by the Tier 2 review
       (I1): sum() over an empty selector is empty, not 0, so a complete
       object-store loss (StatefulSet deleted, every pod unschedulable)
       would otherwise have paged only MinIOPodCountLow (P2, 5m).
     - Severities and thresholds otherwise unchanged from the original
       closure's rationale (docs/evidence/gates/gate-24/closure.md Sec.5).

6. EXIT GATE

   Every check re-run live against the fully deployed fix (a323f60, vmalert
   reloaded, error counters clear). Method and evidence paths unchanged from
   the original closure; each result restates this run's live values.

     EG159. Warning threshold.
            Method: python scripts/gate24-capacity-checks.py C1
            Evidence: docs/evidence/gates/gate-24/runtime/g24-c1.txt
            Result: PASS — 180 GiB (60%) / 193273528320 bytes, P2, 15m; live object bytes 0.232 GiB, headroom 179.8 GiB; boundary exact.
     EG160. Critical threshold.
            Method: python scripts/gate24-capacity-checks.py C2
            Evidence: docs/evidence/gates/gate-24/runtime/g24-c2.txt
            Result: PASS — 225 GiB (75%), P2, 15m; headroom 224.8 GiB; boundary exact.
     EG161. Write-stop / escalation threshold.
            Method: python scripts/gate24-capacity-checks.py C3
            Evidence: docs/evidence/gates/gate-24/runtime/g24-c3.txt
            Result: PASS — 240 GiB (80%), P1, 5m; headroom 239.8 GiB; policy states the stop-writes action.
     EG162. Minimum free capacity during one-node loss.
            Method: python scripts/gate24-capacity-checks.py C4
            Evidence: docs/evidence/gates/gate-24/runtime/g24-c4.txt
            Result: PASS — 4/4 drives online, write quorum 3, one loss keeps writes; every domain filesystem ≥ 25 GiB free.
     EG163. Maximum supported object count.
            Method: python scripts/gate24-capacity-checks.py C5
            Evidence: docs/evidence/gates/gate-24/runtime/g24-c5.txt
            Result: PASS — 556 live objects, well below the 2,000,000 threshold and the ~16.48M inode floor on veridex-server-1; boundary exact.
     EG164. Healing-time objective.
            Method: python scripts/gate24-capacity-checks.py C6
            Evidence: docs/evidence/gates/gate-24/runtime/g24-c6.txt
            Result: PASS — MinIOHealingBacklog (P2, 30m) fires at 1 healing drive, quiet at 0; no drive healing now.
     EG165. Expansion procedure.
            Method: python scripts/gate24-capacity-checks.py C7
            Evidence: docs/evidence/gates/gate-24/runtime/g24-c7.txt
            Result: PASS — policy defines new-pool expansion and forbids PV-capacity-only expansion; unchanged from the original closure.
     EG166. What happens when differently sized disks are used.
            Method: python scripts/gate24-capacity-checks.py C8
            Evidence: docs/evidence/gates/gate-24/runtime/g24-c8.txt
            Result: PASS — smallest-drive sizing and equal-PV-capacity rules unchanged; live layout unchanged since the original closure.
     EG167. Monitoring for offline drives, healing backlog and write quorum.
            Method: python scripts/gate24-capacity-checks.py C9
            Evidence: docs/evidence/gates/gate-24/runtime/g24-c9.txt
            Result: PASS — vmalert reload successful, 11/11 MinIO rules loaded, 0 errors in the last hour on every rule including MinIOWriteQuorumLost; DrivesOffline, HealingBacklog, DomainFilesystemLow (exactly the four MinIO domains), MetricsMissing all boundary-tested as before. MinIOWriteQuorumLost newly asserted branch by branch on live series: (a) drive branch fires at 2, quiet at 3; (b) the 2026-09-27 replay — one real server's series pinned to 2, the other three left as they are — stays quiet; (c) readiness branch fires at 2 Ready, quiet at 3; (d) with the pod-ready series renamed away (no match) and the real live kube-state-metrics up{} series left untouched, the alert fires — the exact case the original fix (PR #290) missed and PR #293 added. None of the nine rules is firing now.

   Stop condition: Plan states none.
   Triggered: no.

7. ROLLBACK

   7.1 Reversal procedure
       - Closing changes no cluster state beyond the two already-merged
         GitOps commits this record certifies. Reverting this record means
         reverting PR #290 and #293 (or just #293, to fall back to the
         first fix with I1 open) via a new commit — never rewriting
         history — and Argo CD reconciles the ConfigMap; vmalert reloads
         within its configCheckInterval (30s).
       - Reverting past PR #290 restores the original per-series rule and
         re-opens this exact regression; do not do this without a
         replacement fix in the same change.
       - Nothing is destroyed. No data, PV or MinIO object was touched by
         either PR.

   7.2 Adversarial hardening loop — 4 iterations across both PRs, cap 11
       not reached, no oscillation.
       - Iteration 1 (design, PR #290): analyzed the original per-series
         rule against the incident; picked max() for drives and, initially,
         count(==1) with an absent() readiness branch. Attacked by
         replaying the incident as a unit case: passed for the drive fix,
         but self-review found the initial absent()-based readiness branch
         would page P0 on any kube-state-metrics blip — a new false
         positive of the same shape as the one being fixed.
       - Iteration 2: fixed by switching to sum() without absent()
         (commit 558854b). Attacked with a new unit case (kube-state-metrics
         down, MinIO healthy → must not fire) and a mutation restoring the
         absent() version: both behaved as predicted (quiet; caught).
         Re-identification found kube-state-metrics runs 1 replica with a
         25% rolling-update surge, so two scrapes of the same pod could
         double-count.
       - Iteration 3: fixed with max by (pod) before summing (commit
         edd1c63). Attacked with a duplicate-series unit case and a
         plain-sum() mutation: both behaved as predicted (fires; caught).
         PR #290 opened and merged (c6119972) on this state.
       - Iteration 4 (Tier 2 review, post-merge): an independent reviewer
         on a different model, clean context, ran the pinned vmalert-tool
         itself and found I1 (Critical for this record's purposes even
         though the reviewer rated it "Important"): sum() over an empty
         selector is empty, not 0, so a complete outage paged only P2. It
         also raised I2 (the readiness signal now depends on one
         kube-state-metrics replica), I3 (the true quorum-loss page latency,
         ~2.5-3.5 minutes, is ASSUMED not measured), and five Suggestions
         (S1-S5). Fixed I1 with the kube-state-metrics-gated absent()
         branch (commit d28c208, PR #293). Attacked with a new unit case
         (full outage, monitoring verifiably up → must fire) and two
         mutations (branch removed; branch present but unguarded): all
         behaved as predicted. Re-identification after this fix found
         nothing new; loop stopped.
       - Findings NOT changed in code, disclosed as residual risk instead
         (Sec.8): I2, I3, S1 (silent on a StatefulSet rename — same
         behavior as I1 before this fix, but scoped to a rename rather than
         a full outage, still caught by MinIOPodCountLow at P2), S2 (drive
         metric not job-scoped — latent, no second MinIO scrape exists),
         S3 (max by (pod)'s stated rationale doesn't match the current
         single-replica scrape config, though the code is still correct and
         guards a real kube-state-metrics-version-upgrade overlap), S4
         (MinIODrivesOffline and MinIOPodCountLow have the same
         per-series/latent-double-count class of issue, not worsened by
         this change, not fixed here), S5 (a control-plane partition
         marking pods NotReady would also page P0 — accepted).

   7.3 IIR attestation
       - Immutable: both fixes are committed and merged (c6119972 = PR
         #290; a323f60 = PR #293); the rule lives in Git and is reconciled
         by Argo CD, not hand-patched. QUORUM_EXPR in
         scripts/gate24-capacity-checks.py is asserted byte-for-byte equal
         to the deployed YAML on every run (rule() in that script), so the
         two cannot silently drift.
       - Idempotent: scripts/validate-monitoring-configs.py and
         scripts/capture-gate24-evidence.sh are read-only queries and
         re-ran cleanly to the same PASS verdicts; Argo CD reports
         Synced/Healthy with no drift. No host automation is owned by this
         gate.
       - Repeatable: a clean rebuild deploys the same ConfigMap via GitOps
         from the same Git source; CI (ci.yml, "Parse the monitoring
         configs with the pinned binaries") runs the same vmalert-tool
         unittest on every PR, so the fix cannot regress silently. The only
         manual steps are the API tunnel and running the capture script,
         unchanged from the original closure.

8. KNOWN LIMITATIONS

   Everything the original closure disclosed (docs/evidence/gates/gate-24/closure.md
   Sec.8) still applies. In addition, specific to this re-close:
     - A real two-instance loss and a real complete outage have not been
       exercised live. G13-C4/C5 exercised one real instance loss (which is
       what surfaced this regression); the write-quorum rule's true-positive
       path for two-or-more-instance loss, and its full-outage branch, are
       proven only by the unit-test replay and by boundary tests on live
       series (Sec.6, EG167).
     - The readiness signal (branches 2 and 3) depends on a single
       kube-state-metrics replica. If it is down during a real quorum loss,
       branch 2 cannot fire and branch 3 is explicitly gated off (by
       design, to avoid paging P0 for a monitoring outage) — only branch 1
       (drive counts) would catch it, which is exactly the signal the
       2026-09-27 incident showed can lag on the affected server itself.
       Not fixed in this closure; recorded as an accepted gap.
     - The time to page a real quorum loss is ASSUMED at roughly 2.5-3.5
       minutes (MinIO probe ~30-55s + kube-state-metrics scrape ~30s +
       vmalert evaluation 30s + the rule's own 1m hold), not measured.
     - MinIODrivesOffline and MinIOPodCountLow were not changed in this
       closure and may carry a smaller version of the same per-series
       false-positive/false-negative shape (Tier 2 review S4); not in
       scope here.
     - The drive-count branch (`max(minio_cluster_drive_online_total)`) is
       not scoped to `job="minio"`; latent, since no second exporter of
       that metric name currently exists.

9. CORRECTION, 2026-09-28

   Found by an independent review of Gate 13's closure package (which
   depends on this gate): this record's Verifier independence line
   originally claimed Tier 2 for PR #290's design. It was actually Tier 1
   — same model, separate context — because the review subagent and this
   session's implementer were both Claude Opus 5.5 at the time PR #290 was
   authored. See the corrected Verifier independence line above.

   Skill Sec.6 requires the **user**, not the agent, to accept a lower
   tier — this record cannot decide its own disposition. **Pending the
   repository owner's decision, recorded here once given:**
     - Option A: accept Tier 1 explicitly for this closure. Reasoning for
       why that would be defensible: the review was still a clean context
       with no access to the implementer's reasoning, it ran the pinned
       vmalert-tool itself rather than trusting the author's test run, and
       it found a real, correctly-scoped gap (I1) the author had missed —
       genuine adversarial value, just not the specific "different model"
       independence Tier 2 names. Every claim the Verdict rests on
       (Sec.6, EG159-EG167) is live evidence captured this run against the
       deployed rule, independent of the review's tier.
     - Option B: get a genuine Tier 2 (different-model) review of
       `MinIOWriteQuorumLost` before treating this gate as validly closed,
       and reopen if it finds anything Sec.6-blocking.
   Until the owner picks one, this record's Verdict line stands as
   written, but is **not** authoritative proof the gate meets skill
   Sec.6's bar — that proof is this correction's own open item.

   **Disposition, 2026-09-30: the repository owner chose Option B.**
   A Claude Sonnet 5.5 subagent (clean context, no access to the authors'
   reasoning, told to change nothing) reviewed `MinIOWriteQuorumLost` on
   main 833bc31e, whose rule text is byte-identical to this record's
   tested commit. Result: **no Sec.6-blocking finding**, so the gate is
   not reopened. Five non-blocking findings. F1 (duplicate P0 alerts on a
   full outage with a lagging drive view) and F2 (the unit tests do not
   pin the `== 1` kube-state-metrics gate: a mutant without it passes
   every test yet pages during a monitoring outage) were reproduced by
   the session on the pinned vmalert-tool v1.152.0. Evidence, including
   commands and all five findings:
   runtime/g24-tier2-review-2026-09-30.txt.

   Tier after this review: **Tier 2 for PR #290's design** (Opus 5.5
   author, Sonnet 5.5 reviewer). For PR #293's fix (Sonnet 5 author) the
   reviewer is a different model version in the same family; recorded as
   Tier 2 on that basis and disclosed here so the owner can overrule it.
   Not Tier 3: same machine, same operator. F1-F5 are open follow-ups,
   not fixed by this record.

   **F1 and F2 fixed, 2026-09-30, at the owner's request (same PR).**
     - F1: branch 3 is wrapped in sum(), which strips the namespace and
       condition labels absent() copied from its selector. One outage now
       fires one alert with the same labels whichever branch holds. No
       Alertmanager route or inhibit rule matched those labels (routes
       match severity; inhibition is equal on alertname, class), so only
       grouping changes: the duplicate group disappears.
     - F2: tests/vmalert/minio-write-quorum.test.yml gains cases 9-11 and
       case 8 now expects no namespace/condition labels.
     - Mutation run on the pinned vmalert-tool v1.152.0 (runtime/
       g24-tier2-review-2026-09-30.txt): the fixed rule passes all 11
       cases; the old rule and five mutants each fail (no "== 1", no job
       selector, pod regex minio-.* in both selectors at once, no sum(),
       branch 3 dropped). Correction, 2026-10-01 (N1): case 11 pins the
       regex in the readiness branch only; widening just the absent()
       selector passed every case until case 13 was added.
     - scripts/gate24-capacity-checks.py QUORUM_EXPR updated to the new
       text, so G24-C9's "live rule exact" keeps comparing verbatim.
     - Verifier independence for this fix: Tier 1 at best (unit and
       mutation tests by the authoring session; no independent review).
     - Open: G24-C9 live evidence (runtime/g24-c9.txt) was captured
       against the old expression. After merge and Argo CD sync, the
       owner re-runs `python scripts/gate24-capacity-checks.py C9`
       against the cluster and records the new capture.

   **F3 and F4 fixed, 2026-09-30, at the owner's request (same PR).**
     - F3: new rule KubeStateMetricsDown (group kube-state-metrics, P0,
       for 5m): `up{job="kube-state-metrics"} == 0 or absent(...)`. While
       kube-state-metrics is down every kube_* series is gone, which blinds
       MinIOWriteQuorumLost's readiness and full-outage branches and 12
       other rules, 4 of them P0. P0 follows the notification-fabric
       precedent (P1 reaches only the in-cluster sink). Note (N3,
       2026-10-01): this departs from LokiDown, a comparable scrape-target
       rule at P1, and each KubeStateMetricsDown page counts against the
       budget of at most 5 pages per on-call per week
       (docs/operations/alert-notification-matrix.md). Tests:
       tests/vmalert/kube-state-metrics.test.yml, 5 cases; four mutants
       (no absent branch, no `== 0`, no job selector, `for: 2m`) each fail.
     - F4: documented, not suppressed. The StatefulSet comment now warns
       that the all-pod restart pages P0 by design, and
       docs/runbooks/alert-notifications.md gains "Planned MinIO full
       restart": open an IRM maintenance window first, not an
       Alertmanager silence (silences live in an emptyDir).
     - Verifier independence for these fixes: Tier 1 at best.
     - Still open: F5 (UNVERIFIED gap right after a kube-state-metrics
       restart). A vmagent outage now fires KubeStateMetricsDown as well
       as AlertEvaluationPathDown: two P0 pages for one fault. Correction,
       2026-10-01 (N4): this was first written as "a vmagent or vmsingle
       outage". A vmsingle outage pages neither rule: vmalert queries
       vmsingle, so the query fails instead of returning 0
       (vmalert-deployment.yaml, comment on AlertEvaluationPathDown). Only
       the external Watchdog heartbeat catches it.

   **F5 fixed, 2026-09-30, at the owner's request (separate PR, after
   #327).**
     - Confirmed in the kube-state-metrics v2.20.0 source (pinned image):
       /readyz passes once KSM's self-metrics exist (pkg/app/server.go,
       buildTelemetryServer), not when the pod store has loaded, and
       MetricsStore.Replace clears then refills without a lock across the
       loop (pkg/metrics_store/metrics_store.go). So vmagent can scrape KSM
       Up with an empty pod store -- briefly after a restart, or for as
       long as the pod List fails.
     - Reproduced on the pinned vmalert-tool: with KSM Up, no pod series
       anywhere and all drives online, the rule on main fired P0.
     - Fix: branch 3 also requires a pod-ready series from another
       namespace (`count(kube_pod_status_ready{namespace!="veridex-object",
       condition="true"}) > 0`), which proves the pod store is loaded.
       Case 12 added; cases 9 and 10 gain another namespace's pod series so
       they keep testing what they claim. All 12 cases pass; the old rule
       and eight mutants fail. One equivalent mutant (`>= 0`) survives, as
       expected, since count() never returns 0.
     - Not changed (same class, outside F5's scope): AuditChainVerificationStale
       (P0) gates its absent() branch on up == 1 alone, so an empty
       CronJob store can page it falsely too.
     - A partial pod store mid-Replace can make branch 2 read low for one
       scrape; for: 1m absorbs it unless it repeats for a minute. Not
       reproduced; UNVERIFIED.
     - Verifier independence for this fix: Tier 1 at best.

   **Live re-capture, 2026-10-01: PASS (49 of 49 assertions ok, exit 0,
   identity matches).** First recorded BLOCKED because the initial paste
   lacked the identity and exit code; addenda 1 and 2 below supplied them.
     - Argo CD Application monitoring: Synced Healthy at e5de32b (main,
       contains #327 and #330; rules identical to 9f6b486).
     - vmalert has KubeStateMetricsDown (group kube-state-metrics) and
       MinIOWriteQuorumLost (group minio) loaded, each evaluating to no
       samples (not firing).
     - G24-C9: 49 assertions ok, "checks failed: 0", including
       "MinIOWriteQuorumLost live rule exact" against the F1+F5
       expression and "fires when every MinIO pod-ready series is gone but
       monitoring is up" with the F5 gate in place.
     - Why BLOCKED, not PASS: skill Sec.5 accepts operator-pasted output
       only with every required field. This run did not print the
       kube-system namespace UID, the API server URL or the process exit
       code, so the target cluster cannot be matched to the ledger's
       recorded identity. An addendum with those three values closes it.
     - Addendum 1 (same day): kube-system UID d7d8a462-... and API
       https://127.0.0.1:16443 captured; both match the recorded identity.
       Only the C9 exit code is still missing.
     - Addendum 2 (same day): two further C9 runs, both "checks failed: 0"
       and exit code 0. All Sec.5 fields present; the evidence file now
       records PASS, and the "re-run G24-C9 after merge and sync" item is
       closed.
     - Evidence: runtime/g24-c9-2026-10-01.txt (operator-captured; C9 block
       and preconditions as pasted). runtime/g24-c9.txt (2026-09-27) is
       kept unchanged.
     - Status (CLAUDE.md Sec.10): merged ->
       reconciled (Argo Synced) -> workload healthy (Argo Healthy; vmalert
       reload ok; 4/4 MinIO and kube-state-metrics scrapes up; no pod or
       probe listing captured) -> behavior verified by live boundary
       tests. Not recovery-verified; no real fault injected.

   **Tier 2 review of the F1-F5 fixes, 2026-10-01.** A Claude Sonnet 5.5
   subagent (clean context, told to change nothing) reviewed #327 and #330
   on main. No blocking finding; six non-blocking (N1-N6). N1 and N4 were
   reproduced by the session. Evidence: runtime/g24-tier2-review-2026-09-30.txt,
   section "TIER 2 REVIEW OF THE F1-F5 FIXES". This raises the F1-F5 fixes
   from Tier 1 to Tier 2 (Opus 5.5 author, Sonnet 5.5 reviewer). Follow-up
   PR, tests and docs only, no rule change:
     - N1: case 13 added (full outage, only a CronJob pod's series left in
       veridex-object). The real rule passes all 13 cases; the absent-only
       minio-.* mutant fails case 13 and passed cases 1-12.
     - N2: "Dropping condition="true": caught" (2026-09-30 review) holds
       for the readiness branch only. In branch 3 these mutants still
       survive, judged mostly equivalent: for: 1m -> 2m; condition="true"
       dropped from the absent() selector or the count gate; namespace!=
       dropped from the count gate; the absent() regex widened to
       veridex-.*. Reviewer's mutation run, not reproduced by the
       session. Not pinned.
     - N3: KubeStateMetricsDown P0 vs LokiDown P1 and the paging budget,
       noted in the F3 bullet above.
     - N4: vmsingle double-page claim corrected in the F3/F4 block above.
     - N5: KubeStateMetricsDown's for: 5m is reasonable, but the tests pin
       it only from below (case 4 kills for: 2m); a hold of about 4.5-7m
       would pass (reviewer, not reproduced). Edge case: if the up series is absent and then returns
       at 0 (or the reverse), the label set changes, the alert restarts its
       hold, and a page can take up to twice the hold. Not tested.
     - N6: docs/runbooks/alert-notifications.md "Planned MinIO full
       restart" now says the procedure is unproven, checks the Watchdog
       heartbeat during the window, and requires explicit authorization
       (CLAUDE.md Sec.12) before the pods are deleted.
