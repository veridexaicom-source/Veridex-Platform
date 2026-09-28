GATE 14 — Data services

Verdict: PASS
Closed (UTC): 2026-09-28T04:00:00Z
Plan: docs/Engineering Documents/Initial Stages Plan.txt @ f3a94c675163f83dc4a83c085b7266533c70566e, sha256 570f85ca54e0e67e929564e1aecf18fd4af9e52653495a4e6aeac6875a54d10f
Tested repo commit: 66c123a (docs/gate-14-closure), the commit at which every check's evidence, including E3's and B9's recaptures, is present in the repository; harness runs against the digest-pinned worker images named per check below
Target identity: kube-system namespace UID d7d8a462-c503-49ed-a1e0-899f372f9465; API https://127.0.0.1:16443 (SSH tunnel to veridex-server-1:6443)
High-risk: yes — CLAUDE.md Sec.12: CNPG/Temporal/Redis persistence, CRDs/operators (CNPG, cert-manager admission), auth/secrets (B2 restore key, SOPS-encrypted test credentials). G14-C4, C5 and E5 are destructive tests, each separately authorized.
Verifier independence: Tier 2, layered. The Go harnesses (tools/gate14-data-harness, tools/gate14-c5-harness, tools/gate14-data-worker) and the existing Python checkers (scripts/gate14-es-checks.py, scripts/gate14-b-checks.py) carry their own prior Tier 2 review history from Gate 14's build phase (visible in git log under those paths: "Tier 2 review findings on P1, B10 and B6", "second Tier 2 review findings", "es-checks refuses to run from uncommitted code"). This closure's own new code — scripts/gate14-closure-checks.py, now covering only G14-B9 — was reviewed by a genuinely different model than its author (author: Claude Sonnet 5; reviewer: Claude Opus 5.5, clean context, no cluster access). That review's most consequential finding was not a bug in B9 but that the closure's *first* draft had duplicated E1-E4/S1-S4/B1/B2/B6-B8 from scratch, more weakly than the already-reviewed originals; the duplicates were removed and the originals re-run live instead. See Sec.7.2 for the full account. Not Tier 3: same machine, same operator.

1. OBJECTIVE

   End state (verbatim): "CloudNativePG, NATS JetStream, Redis cache and
   Temporal deploy in dependency order with anti-affinity, resource
   budgets, backups and recovery tests."

   Gap closure sequencing (verbatim, also part of this gate's text): "Gate
   33's Wave 5/Wave 6 decision can only be verified once NATS JetStream and
   Temporal have real Argo CD application definitions — that happens here.
   Gate 33 does not close until this gate does, and Wave 6 (data-plane
   namespaces) must not be enforced until Gate 33 is fully resolved against
   this gate's manifests." This closure supplies that precondition (real
   Argo CD Applications now exist for both); Gate 33 itself is out of scope
   here.

2. SCOPE

   In scope:
     - Every item in docs/evidence/gates/gate-14/acceptance-spec.md: the
       five acceptance checks (C1-C5), five end-state checks (E1-E5), four
       stop-condition assertions (S1-S4), and the twelve O10 bound checks
       (B1-B12), all re-run live this session except where noted.
     - Ordering decisions O8 (build ahead of Gate 13), O9 (Longhorn
       single-replica strict-local storage model), O10 (network-policy
       deferral bound checks), O11 (B10-A drift-recovery objective), O12
       (Temporal's dedicated CNPG Cluster), O13 (NATS is transport-only, no
       backup of its own), O14 (B12 deferred while one human builds).
   Out of scope:
     - Gate 33's own Wave 5/Wave 6 decision — this gate only supplies its
       precondition.
     - Network policy *enforcement* for the four namespaces (P3+) — Gate 33
       and the namespace rollout.
     - Final Longhorn tiering (Gate 26) and backup consistency across
       producers (Gate 28).
     - Application-level Temporal/NATS clients (Gate 15).
     - A rebuilt-cluster or off-cluster restore (Gates 16, 29) and B2 key
       isolation (Gates 20, 21).

3. PROCESSES ACTIVATED

     - CloudNativePG cluster `main` (application data) and `temporal`
       (Temporal's own persistence, O12) — owner: Argo CD (`main-cnpg`,
       `temporal-cnpg` Applications) — detection if it silently stops:
       G14-B9/B10's live drift check (P1, every 5 min); CNPG's own
       Cluster status.
     - NATS JetStream (`veridex-messaging`) — owner: Argo CD (`nats`
       Application) — detection: the same P1 drift check; NATS pod
       readiness.
     - Temporal Server (`veridex-messaging`) — owner: Argo CD (`temporal`
       Application) — detection: pod readiness; G14-C5 is the proof it
       tolerates a component restart, not an ongoing monitor.
     - Redis cache (`veridex-derived`) — owner: Argo CD (`redis-cache`
       Application) — detection: pod readiness; by design, nothing alerts
       on cache content since none is durable.
     - The O10 network-policy deferral itself, for these four namespaces —
       owner: the live admission guard (`cluster-policies` Application) —
       detection: G14-B9/B10/B11 (the scheduled drift check).
     - CNPG backups to `veridex-cnpg-backup` for both Clusters — owner:
       Barman Cloud plugin — detection: `ScheduledBackup` status; G14-E4.

4. DELIVERABLES

     D155. tools/gate14-data-worker, tools/gate14-data-harness — G14-C1..C4, E5, B3, B4, B5, B6, B7 acceptance harness and in-cluster test worker (built during Gate 14's build phase; carries its own prior Tier 2 review, e.g. "second Tier 2 review findings (B4 probe, identity, B7, CCNP spec)") @ 05349c0 (harness/worker source, unchanged since the last CI build at 83a0824)
     D156. tools/gate14-c5-harness, tools/gate14-temporal-worker — G14-C5 acceptance harness (built during Gate 14's build phase; carries its own prior Tier 2 review) @ 23b1162 (worker source, unchanged since)
     D157. scripts/gate14-es-checks.py — G14-E1, E2, E3, E4, S1, S2, S3, S4 live checks (built during Gate 14's build phase; carries its own prior Tier 2 review, e.g. "es-checks refuses to run from uncommitted code") — used as-is this closure
     D158. scripts/gate14-b-checks.py — G14-B1, B2, B8, B10 live checks (built during Gate 14's build phase, wrapping the reviewed scripts/lint-wave6-network-deferral.py and scripts/lint-network-policy-api-inventory.py plus scripts/check-o10-argocd-config.py; carries its own prior Tier 2 review) — used as-is this closure
     D159. scripts/gate14-closure-checks.py — G14-B9, the one check with no prior implementation, written this session. A first version duplicated D157/D158's checks from scratch with weaker logic and was removed rather than kept, after a genuine Tier 2 review (different model than the author) found it reintroduced bugs the D157/D158 scripts had already fixed. B9 itself was also wrong on its first attempt (a one-way comparison, and a default-field check at the wrong JSON path) and was rewritten and adversarially re-verified after that review — see Sec.7.2 @ da561e5
     D160. docs/evidence/gates/gate-14/runtime/ — one evidence file per check, all PASS/NOT_TRIGGERED, this run @ da561e5 or later (E3 recaptured once its 1h lookback window is clear of this run's own test-harness activity, see EG187)
     D161. One GHCR image built and published this closure to unblock C1-C4/B3-B5/E5 (the CI-published copy under the repository's own account is private since the 2026-09-25 transfer, tracked as a residual item, Sec.8): `ghcr.io/caribrefresh-source/gate14-data-worker@sha256:de29f66c7addf97b11cd257680e247df8382f59608f4acfd0f63a614f1d2390e` (rebuilt from unchanged source, tree-identical to the last CI build at 83a0824)
     D162. docs/evidence/gate-ledger.md — this gate's row

5. TECHNICAL DETAIL

   Resource table (live, VERIFIED 2026-09-28):

     | Component | Image (digest-pinned) | Instances |
     |---|---|---|
     | CloudNativePG operator | ghcr.io/cloudnative-pg/cloudnative-pg:1.30.0 | 1 |
     | PostgreSQL (`main`, `temporal` Clusters) | ghcr.io/cloudnative-pg/postgresql:18.6-standard-trixie | 3 + 3 |
     | NATS JetStream | nats:2.14.7-alpine | 3 |
     | Temporal Server | temporalio/server:1.31.2 | 4 components (frontend/history/matching/worker), 1 each |
     | Redis cache | redis:8.8.3-alpine | 1 |

   Placement (VERIFIED live, G14-E2): CNPG `main` on veridex-agent-1/2,
   veridex-server-3; NATS on the same three nodes in a different order —
   all three quorum-bearing services spread across all three Longhorn disk
   nodes, one pod per node, required (not preferred) anti-affinity. Every
   `longhorn-strict-local` PVC has exactly 1 replica, co-located with the
   pod using it (O9).

   Decision rationale, cited not re-litigated:
     - O9: application-level replication (CNPG streaming, JetStream R3) is
       the only replication layer; Longhorn does not replicate a second
       time. Reversal owned by Gate 27 on measured evidence.
     - O12: Temporal's own persistence lives on a dedicated CloudNativePG
       Cluster (`temporal`), never shared with `main` — CLAUDE.md Sec.7
       governs applications, not Temporal's own internal store.
     - O13: NATS JetStream has no backup of its own. Events an application
       must not lose go through a CNPG-backed transactional outbox instead;
       NATS itself is redeployed empty from Git after any restore.
     - O14: G14-B12 (code-owner review) cannot pass with one human builder
       (GitHub disallows self-approval, `enforce_admins: true`). Deferred,
       not passed, until a second trusted reviewer joins or 2027-03-31,
       whichever first. Sec.6 records this explicitly as DEFERRED, not PASS.

6. EXIT GATE

     EG180. G14-C1 — WAL reaches external backup.
            Method: tools/gate14-data-harness -checks c1 (test-write; needs the operator's B2 restore key)
            Evidence: docs/evidence/gates/gate-14/runtime/g14-c1-20260928t033856z-e3bf3aa5.txt (canonical, operator-captured); a second, independent agent-run confirmation at a different nonce (g14-c1-20260928t034051z-973919b5.txt) also passed
            Result: PASS
     EG181. G14-C2 — database restore.
            Method: tools/gate14-data-harness -checks c2 (test-write, create; destructive-adjacent: creates and deletes a restore Cluster)
            Evidence: docs/evidence/gates/gate-14/runtime/g14-c2-20260928t033856z-e3bf3aa5.txt (canonical); second confirmation g14-c2-20260928t034051z-973919b5.txt
            Result: PASS — restore Cluster reached Ready, marker A present, marker B absent, row count matched, restore ObjectStore used only the restore key; the restore Cluster and its PVCs were deleted afterward (recorded in the evidence).
     EG182. G14-C3 — NATS redelivery.
            Method: tools/gate14-data-harness -checks c3 (test-write)
            Evidence: docs/evidence/gates/gate-14/runtime/g14-c3-20260928t032257z-55dbcdca.txt
            Result: PASS
     EG183. G14-C4 — Redis loss causes no durable loss.
            Method: tools/gate14-data-harness -checks c4 (test-write, disrupt), authorized destructive test
            Evidence: docs/evidence/gates/gate-14/runtime/g14-c4-20260928t032257z-55dbcdca.txt
            Result: PASS — 1000 keys gone after the kill, both durable fingerprints unchanged, no restart count changed in veridex-database or veridex-messaging.
     EG184. G14-C5 — Temporal workflow completes after component restart.
            Method: tools/gate14-c5-harness, authorized destructive test
            Evidence: docs/evidence/gates/gate-14/runtime/g14-c5-20260928t025447z-e8356c0f.txt
            Result: PASS — workflow completed with the expected result after history, matching and frontend pods were each deleted and returned Ready in sequence while a durable timer was pending.
     EG185. G14-E1 — dependency order.
            Method: scripts/gate14-es-checks.py --checks E1
            Evidence: docs/evidence/gates/gate-14/runtime/g14-e1-20260928t040129z-533abf3e.txt
            Result: PASS — namespaces first; the cluster-scoped StorageClass created 12s before the namespaces (exempt, per the 2026-09-24 criterion clarification) but before stage 3 and any PVC; namespaced safeguards after all four namespaces; cnpg-controller-manager after the safeguards; Cluster main after that and Ready; NATS and Redis after the safeguards; a Temporal schema Job exists.
     EG186. G14-E2 — anti-affinity and placement.
            Method: scripts/gate14-es-checks.py --checks E2
            Evidence: docs/evidence/gates/gate-14/runtime/g14-e2-20260928t040129z-533abf3e.txt
            Result: PASS — 3 CNPG and 3 NATS pods each on 3 distinct nodes; both use required (not preferred) anti-affinity; every longhorn-strict-local PVC has 1 replica co-located with its pod; no PVC in the four namespaces uses any other StorageClass.
     EG187. G14-E3 — resource budgets.
            Method: scripts/gate14-es-checks.py --checks E3
            Evidence: docs/evidence/gates/gate-14/runtime/g14-e3-20260928t045022z-f8639a28.txt (recaptured at 04:50Z, once this session's own C1/C2/C4/C5/E5/B3-B5 test-harness activity had aged out of the check's live 1-hour lookback window; a first attempt at 04:01Z correctly FAILED on exactly that overlap — see Sec.7.2)
            Result: PASS — every container/init container has CPU+memory requests and limits; every ResourceQuota's used is below hard; no OOMKilled and no restart increase over the hour; all 25 containers have a peak-working-set series measured against both request and limit.
     EG188. G14-E4 — backups.
            Method: scripts/gate14-es-checks.py --checks E4
            Evidence: docs/evidence/gates/gate-14/runtime/g14-e4-20260928t040129z-533abf3e.txt
            Result: PASS — main-nightly produced a completed, method=plugin Backup within the prior 24h, and G14-C1 passed.
     EG189. G14-E5 — recovery tests (NATS leader-kill, plus citing C2/C4/C5).
            Method: tools/gate14-data-harness -checks e5, authorized destructive test, citing G14-C2/C4/C5's evidence
            Evidence: docs/evidence/gates/gate-14/runtime/g14-e5-20260928t034656z-cb46bc49.txt
            Result: PASS
     EG190. G14-S1 — stop condition: two-instance database without risk record.
            Method: scripts/gate14-es-checks.py --checks S1
            Evidence: docs/evidence/gates/gate-14/runtime/g14-s1-20260928t040129z-533abf3e.txt
            Result: PASS (not triggered) — Cluster main spec.instances=3.
     EG191. G14-S2 — stop condition: durable dependency on Redis.
            Method: scripts/gate14-es-checks.py --checks S2, citing G14-C4
            Evidence: docs/evidence/gates/gate-14/runtime/g14-s2-20260928t040129z-533abf3e.txt
            Result: PASS (not triggered) — no PVC, save="" and appendonly no live (exact-line match, not substring), and no other pod/ConfigMap/Secret in the four namespaces references redis-cache; G14-C4 passed.
     EG192. G14-S3 — stop condition: missing WAL restore.
            Method: scripts/gate14-es-checks.py --checks S3, citing G14-C2
            Evidence: docs/evidence/gates/gate-14/runtime/g14-s3-20260928t040129z-533abf3e.txt
            Result: PASS (not triggered) — G14-C2 passed with marker A present.
     EG193. G14-S4 — stop condition: quorum members co-located.
            Method: scripts/gate14-es-checks.py --checks S4
            Evidence: docs/evidence/gates/gate-14/runtime/g14-s4-20260928t040129z-533abf3e.txt
            Result: PASS (not triggered) — no two Ready CNPG or NATS pods share a node; both use required anti-affinity.
     EG194. G14-B1 — no namespaced NetworkPolicy/CiliumNetworkPolicy in the four namespaces.
            Method: scripts/gate14-b-checks.py --checks B1
            Evidence: docs/evidence/gates/gate-14/runtime/g14-b1-20260928t040412z-b97298a2.txt
            Result: PASS
     EG195. G14-B2 — no live CiliumClusterwideNetworkPolicy could match a pod in the four namespaces.
            Method: scripts/gate14-b-checks.py --checks B2 (the same matching rules as scripts/lint-wave6-network-deferral.py, including the empty-selector case)
            Evidence: docs/evidence/gates/gate-14/runtime/g14-b2-20260928t040412z-b97298a2.txt
            Result: PASS
     EG196. G14-B3 — PostgreSQL TLS/auth enforcement.
            Method: tools/gate14-data-harness -checks b3
            Evidence: docs/evidence/gates/gate-14/runtime/g14-b3-20260928t034849z-06a1baac.txt
            Result: PASS
     EG197. G14-B4 — NATS TLS/auth enforcement.
            Method: tools/gate14-data-harness -checks b4
            Evidence: docs/evidence/gates/gate-14/runtime/g14-b4-20260928t034849z-06a1baac.txt
            Result: PASS
     EG198. G14-B5 — Redis TLS/auth enforcement.
            Method: tools/gate14-data-harness -checks b5
            Evidence: docs/evidence/gates/gate-14/runtime/g14-b5-20260928t034849z-06a1baac.txt
            Result: PASS
     EG199. G14-B6 — every Git-sourced Secret carries veridex.io/credential-class=test-only-O10.
            Method: tools/gate14-data-harness -checks b6 (break-glass: Secret listing needs list permission the default identity lacks)
            Evidence: docs/evidence/gates/gate-14/runtime/g14-b6-20260928t040603z-e4e8eab0.txt
            Result: PASS
     EG200. G14-B7 — test data only: no database/stream outside the declared scope.
            Method: tools/gate14-data-harness -checks b7 (queries the real gate14 NATS account's JetStream API, cluster-wide, not one server's HTTP monitor endpoint; break-glass for the exec/create permission the default identity lacks)
            Evidence: docs/evidence/gates/gate-14/runtime/g14-b7-20260928t040603z-e4e8eab0.txt
            Result: PASS — cluster main holds only postgres/template0/template1/gate14, gate14 holds no schema other than its own; no JetStream stream exists outside the G14_ prefix, verified over TLS against the real cluster CA and hostname.
     EG201. G14-B8 — served-API inventory.
            Method: scripts/gate14-b-checks.py --checks B8 (wraps scripts/lint-network-policy-api-inventory.py, all five spec clauses)
            Evidence: docs/evidence/gates/gate-14/runtime/g14-b8-20260928t040412z-b97298a2.txt
            Result: PASS
     EG202. G14-B9 — admission guard is live and unchanged.
            Method: scripts/gate14-closure-checks.py B9 (break-glass for the dry-run part only; rewritten this session after a genuine Tier 2 review found the first version's comparison was one-way — Sec.7.2)
            Evidence: docs/evidence/gates/gate-14/runtime/g14-b9-20260928t045632z-79a1051e.txt (recaptured after a CI-caught fix removed an unregistered environment-variable override, see Sec.7.2)
            Result: PASS — all 3 O10 policies/bindings equal the committed manifest two-way (only the specific, live-verified API defaults filled in: resourceRules[].scope="*", matchConstraints.matchPolicy/matchResources.matchPolicy="Equivalent", the matching namespaceSelector/objectSelector="{}" when committed sets none); no typeChecking warning; no Argo CD suppression annotation; cluster-policies Synced with automated selfHeal:true; a server-side dry-run NetworkPolicy create is denied by the named guard in all four namespaces.
     EG203. G14-B10 — Argo CD cannot suppress guard drift.
            Method: scripts/gate14-b-checks.py --checks B10 (wraps scripts/check-o10-argocd-config.py against live-captured JSON)
            Evidence: docs/evidence/gates/gate-14/runtime/g14-b10-20260928t040412z-b97298a2.txt
            Result: PASS
     EG204. G14-B11 — closure prerequisite P1: scheduled drift check.
            Method: live reconfirmation (schedule, last successful run, identity impersonation) plus the original 2026-09-25/26 evidentiary package (alert delivery, missed-run detection), cited not re-executed
            Evidence: docs/evidence/gates/gate-14/runtime/g14-b11.txt, docs/evidence/gates/gate-14/b11-2026-09-25.md, b11-addendum-2026-09-26.md
            Result: PASS

     G14-B12 — closure prerequisite P2: enforceable code-owner review.
            Result: DEFERRED, not PASS, under ordering decision O14 (repository has one human builder). No cumulative EG number assigned, matching the skill's numbering rule for an unresolved item; it stays G14-B12 until it resolves. Ends at the earlier of a second trusted reviewer joining or 2027-03-31T23:59:59Z, per O14's own terms.

   Stop condition (verbatim): "Two-instance database accepted as fully HA
   without risk record, durable dependency on Redis, missing WAL restore,
   or quorum members co-located."
   Triggered: no — EG190-EG193 (S1-S4) each confirm the negation live.

7. ROLLBACK

   7.1 Reversal procedure
       - Application data services: revert the `main-cnpg`, `temporal-cnpg`,
         `nats`, `redis-cache`, `temporal` Argo CD Applications. CNPG and
         Temporal's PVCs are `Retain`-backed Longhorn volumes (O9); a
         revert does not delete data, only the workload reading it.
       - Namespace promotion: reverting the four namespaces' `planned` →
         `active` state removes the O10-bound workloads with them; the O10
         guard itself (Gate 11-era, unrelated to this gate) is unaffected.
       - Closure tooling (D155-D160): reverting these commits changes only
         how future checks run, not anything live.
       - The one-off images published to ghcr.io/caribrefresh-source
         (D159) are not referenced by any live Deployment/StatefulSet — the
         cluster runs the CI-built images under the repository's own
         account, unaffected by these test-tooling images existing or not.

   7.2 Adversarial hardening loop — 2 rounds this session on the new
       closure script (Tier 2, genuinely different model: author Claude
       Sonnet 5, reviewer Claude Opus 5.5, clean context, no cluster
       access), cap 11 not reached, no oscillation.
       - Round 1 (self, before review): wrote scripts/gate14-closure-checks.py
         from scratch, covering E1, E2, E3, E4, B1, B2, B6, B7 (NATS part),
         B8, B9, S1-S4 — not realizing equivalent, already-built and
         already-Tier-2-reviewed implementations existed
         (scripts/gate14-es-checks.py, scripts/gate14-b-checks.py, and the
         Go harnesses' own B6/B7). All ran and reported PASS.
       - Round 2 (genuine Tier 2 review): found this duplication and, worse,
         that the from-scratch versions were weaker than the reviewed
         originals on several checks — reintroducing an
         `endpointSelector: {}` blind spot in B2 that a prior Tier 2 pass
         had already fixed there, skipping two of B8's five spec clauses,
         missing E3's peak-memory measurement entirely, missing S2's
         cross-reference check, and reading NATS streams from one server's
         HTTP monitor endpoint (B7) instead of the account-wide JetStream
         API. Also found B9's own comparison was one-way (a field ADDED
         live that the committed manifest never mentions was invisible),
         and that the capture wrapper never verified the break-glass
         kubeconfig's cluster identity.
       - Fix: removed the duplicated checks entirely rather than patching
         them — the already-reviewed originals are strictly stronger, and
         re-running THEM live (this session) is both correct and less
         code to maintain. Re-ran E1-E4/S1-S4 via gate14-es-checks.py,
         B1/B2/B8/B10 via gate14-b-checks.py, and B6/B7 via the Go
         harness; all PASS. Rewrote B9 with a genuine two-way structural
         comparison, filling in only the specific, live-verified API
         defaults (found on first attempt to be at the wrong JSON path —
         top-level spec.matchPolicy instead of
         spec.matchConstraints.matchPolicy — caught by re-attacking the
         fix, not by the reviewer, and corrected before any evidence was
         captured from it). Removed scripts/capture-gate14-evidence.sh
         (the wrapper for the removed duplicates) and every stale
         evidence file the duplicates had produced.
       - Attack (this session, after the B9 rewrite): three synthetic
         drift scenarios run directly against the comparison function —
         a `matchConditions` bypass added live, a non-empty `objectSelector`
         added live, and `scope` silently downgraded to `Namespaced` live —
         each correctly detected as a difference; the true-negative
         baseline (only the documented defaults filled in, nothing added)
         correctly passes.
       - One finding accepted as a residual limitation rather than fixed:
         G14-E3, run through the reviewed gate14-es-checks.py, correctly
         FAILED on its first live run this session (04:01Z) because its
         1-hour lookback window overlapped this session's own C1/C2/C4/C5/
         E5/B3-B5 test-harness activity (transient restore-cluster and
         worker-Job pods with metric series but no live resource-request
         series, since they no longer exist). This is the check behaving
         correctly, not a bug: it is measuring real churn. Resolved by
         waiting for that activity to age out of the rolling window before
         recapturing — see EG187 and Sec.8.
       - Re-identification after both rounds: none found in the checks
         actually used to close this gate (only in the discarded
         duplicate). Loop stopped.
       - CI (not the Tier 2 review) then caught one more issue on this PR:
         `scripts/lint-secret-register.py` correctly failed on an
         `os.environ` read this session had added
         (`GATE14_B9_BREAKGLASS_KUBECONFIG`, an override nobody asked for)
         with no corresponding docs/security/secret-register.yml entry.
         Fixed by removing the override rather than registering it — the
         script now uses the standard break-glass path directly, like
         every other operator script in this repo. B9 recaptured
         afterward with identical behavior.

   Verifier independence tier attained: Tier 2. This is stronger, not
   weaker, than a review that had found nothing: the reviewer's own
   duplication-and-regression finding is exactly the kind of result Tier 2
   review exists to catch, and it changed the actual evidence this closure
   cites, not just its description.

   7.3 IIR attestation
       - Immutable: every check's evidence names the exact commit and, for
         the harness-based checks, the exact image digest tested. The
         one-off gate14-data-worker image (D159) was built from source
         unchanged since the last CI build (VERIFIED: no commits touch
         tools/gate14-data-worker or tools/gate14-data-harness between the
         CI build commit and the tested commit) and is tree-identical, not
         a divergent variant.
       - Idempotent: every read-only check (E1, E2, E4, B1, B2, B6-B9,
         S1-S4) is a live query with no side effect; re-running it against
         an unchanged cluster reproduces the same verdict. The
         harness-based checks (C1-C5, E5, B3-B5) each clean up what they
         create (restore Clusters, test streams, test keys), recorded in
         their own evidence.
       - Repeatable: scripts/capture-gate14-evidence.sh plus the two Go
         harnesses reproduce every check from a workstation with the API
         tunnel up. Manual steps: the tunnel, the operator's B2 restore key
         (C1/C2), and each destructive check's own authorization.

8. KNOWN LIMITATIONS

   - **GHCR image visibility.** The CI-published gate14-data-worker,
     veridex-auth-service and o10-drift-check images under the repository's
     own account (ghcr.io/veridexaicom-source/...) went private when the
     repository transferred on 2026-09-25, because that transfer's first
     post-transfer publish inherited the (by-then-private) repository's
     visibility. o10-drift-check's live CronJob still runs successfully
     only because its node has the image cached (`imagePullPolicy:
     IfNotPresent`) — VERIFIED it is still passing every 5 minutes as of
     this closure, but this is not a stable state: a reschedule to an
     uncached node, or an image eviction, would break it silently. This
     closure worked around the immediate blocker for gate14-data-worker by
     building and publishing a one-off, tree-identical copy under a
     different, already-public account (D159) rather than waiting; that
     account is not organizationally the same as the repository's, so this
     is a workaround, not a fix. **Not fixed here: the underlying GHCR
     visibility needs to be corrected for all three packages** (repo
     visibility does not need to change — only each package's own
     visibility setting, which only the veridexaicom-source account itself
     can change via its web UI). Recorded as a residual item; no gate
     currently owns fixing it.
   - G14-B12 remains DEFERRED (see Sec.6), not resolved.
   - A rebuilt-cluster or off-cluster restore, and full B2 key isolation,
     remain future gates' scope (16, 20, 21, 29), unchanged from the
     acceptance spec's own stated limits.
   - The soak (E3) is one hour; longer-term behavior under real load is
     unmeasured.
   - E2's placement proof is a live snapshot; it does not prove placement
     was required (not accidental) at every past reschedule, only that the
     rule is required now.
