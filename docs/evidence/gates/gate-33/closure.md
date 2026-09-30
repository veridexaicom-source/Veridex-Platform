GATE 33 — Wave 5 / Wave 6 NATS and Temporal overlap resolution

Verdict: PASS
Closed (UTC): 2026-09-28T12:57:57Z
Plan: docs/Engineering Documents/Initial Stages Plan.txt @ 3059e184e8c09bdcccaad4163c984ca74355a9b7, sha256 b40c8f2362aa7b0e3bc11b099853d898e6b570e1b396e176c97d6e70ff6e11c4 (amended by this gate: Namespace rollout order table, Wave 5 and Wave 6 rows)
Tested repo commit: be08241c4674ff0610db158f53aa7c6cd40d5b83 (main, merge of PR #306)
Target identity: kube-system namespace UID d7d8a462-c503-49ed-a1e0-899f372f9465; API https://127.0.0.1:16443 (SSH tunnel to veridex-server-1:6443)
High-risk: no — documentation, plan text and a CI check only. No CLAUDE.md Sec.12 trigger: no cluster mutation, no network policy rendered. (Ending O10 permits later Wave 6 enforcement; each such enforcement is itself high-risk and needs its own authorization.)
Verifier independence: Tier 2 — reviewer Claude Sonnet 5 in a clean, read-only context given the diff and the plan text; author Claude Opus 5.5. Five review passes (Sec.7.2). Not Tier 3: same machine and operator.
Ordering: built and closed ahead of Gates 15-31 under ledger decision O18. Gate 14 (its substantive dependency) and Gate 32 are closed.

1. OBJECTIVE

   End state (verbatim): "The Namespace rollout order table states one
   unambiguous promotion sequence for NATS and Temporal, with no namespace
   appearing in two waves' scope without an explicit, stated reason.
   Resolved once NATS JetStream and Temporal have real Argo CD application
   definitions (Gate 14)."

2. SCOPE

   In scope:
     - The decision: Wave 5 `veridex-workers` holds NATS/Temporal clients;
       Wave 6 `veridex-messaging` holds their backing infrastructure. A
       deliberate split, not one namespace listed twice.
     - The plan's own rollout table rows and `namespace-map.md`, rewritten
       to state the split.
     - Agreement with the `nats` and `temporal` Applications, repository and
       live, and a CI check that keeps all three true.
     - Ending ordering decision O10, which ends when Gate 33 closes.
   Out of scope:
     - Enforcing any declared Wave 6 network policy → the per-namespace P4
       Enforce step of the Namespace rollout, each separately authorized.
     - Fixing the declared Temporal policy (no kubelet-probe rule; G14-C5
       worker not admitted) → before `veridex-messaging` enforcement.
     - Removing the O10 admission guard, the `deferred-O10` namespace
       annotations, the O10 drift check and the O10 expiry workflow →
       O10 decommission change.
     - Promoting `veridex-workers` → its own wave 5 promotion (Gate 15).

3. PROCESSES ACTIVATED

     - Wave 5 / Wave 6 resolution check (`scripts/check-wave5-wave6-resolution.py`
       and its 28 adversarial cases, CI job "Namespace declarations") — owner:
       CI — detection if it silently stops: the job is a required check on
       `main`; `tests/test_check_wave5_wave6_resolution.py` fails if the
       check stops failing on any recorded weakening.

   Process ended:
     - O10 network-policy deferral for `cnpg-system`, `veridex-database`,
       `veridex-messaging`, `veridex-derived`. `lint-wave6-network-deferral.py`
       reads this gate's closed row and stops asserting ENFORCED=false; the
       2026-10-31 expiry no longer applies. The O10 admission guard stays
       live until decommissioned, so no policy for those namespaces can be
       applied by accident in the meantime.

4. DELIVERABLES

     D163. docs/evidence/gate-ledger.md ordering decision O18, and
           .claude/skills/veridex-gate/SKILL.md gate range 0-35 @ a2d4d70
     D164. docs/architecture/wave5-wave6-resolution.md @ be08241
     D165. Plan amendment, Namespace rollout order table Wave 5 and Wave 6
           rows @ 3059e18; docs/architecture/namespace-map.md rows @ be08241
     D166. scripts/check-wave5-wave6-resolution.py,
           tests/test_check_wave5_wave6_resolution.py,
           .github/workflows/ci.yml and .github/scripts/classify-ci-changes.sh
           wiring @ be08241
     D167. docs/evidence/gates/gate-33/ — build evidence, Tier 2 findings
           (build-status.md) and closure evidence (closure/)
     D168. docs/evidence/gate-ledger.md — this gate's row, and the Position
           correction below; tests/test_wave6_network_deferral.py — its
           fixture now represents the O10-active ledger (it copied the real
           ledger, so ending O10 turned 82 rejection tests vacuous), plus
           test_fixture_represents_o10_active (shown to fail when the
           fixture stops stripping) and test_real_ledger_has_ended_o10

5. TECHNICAL DETAIL

   Decision rationale (docs/architecture/wave5-wave6-resolution.md): split,
   not merge, because the two namespaces have different recovery contracts
   (durable restore vs redeploy), because a namespace boundary lets the
   declared policies admit only NATS 4222 and Temporal frontend 7233 from
   clients, because clients can be proven at zero replicas before the
   backing services, and because Gate 14 already deployed the servers into
   `veridex-messaging` only.

   Applications (VERIFIED, repository and live at be08241):
     nats      kubernetes/platform/messaging/nats      -> veridex-messaging  Synced/Healthy
     temporal  kubernetes/platform/workflow/temporal   -> veridex-messaging  Synced/Healthy
     veridex-workers: planned; namespace absent live.

   Ledger Position correction: Position read "Last gate deliverable D160"
   and "next closed gate starts at D161", but Gate 14's own row and closure
   record (docs/evidence/gates/gate-14/closure.md, D155-D162) used D161 and
   D162. This gate starts at D163 so no number is reused, and Position is
   corrected.

6. EXIT GATE

     EG205. wave5-wave6-resolution.md states whether Wave 5 and Wave 6 are
            the same namespace listed twice in error or a deliberate
            client-side/backing-infrastructure split, and why.
            Method: scripts/check-wave5-wave6-resolution.py (decision and
            Application rows present) and Tier 2 review of the reasoning.
            Evidence: docs/evidence/gates/gate-33/closure/c1-resolution-document.md
            Result: PASS
     EG206. The Namespace rollout order table is rewritten to reflect the
            resolution (rename both to make the split explicit).
            Method: plan rows pinned exactly; namespace-map.md rows parsed,
            each namespace in exactly one wave; 28 adversarial cases.
            Evidence: docs/evidence/gates/gate-33/closure/c2-rollout-table.md
            Result: PASS
     EG207. The resolution matches the actual Argo CD application
            definitions for NATS/Temporal.
            Method: scripts/check-wave5-wave6-resolution.py --live, plus the
            live Application table.
            Evidence: docs/evidence/gates/gate-33/closure/c3-argocd-agreement.md
            Result: PASS

   Stop condition (verbatim): "The rewritten table still lists a namespace
   under two waves without an explicit note explaining the split, or the
   resolution document disagrees with the live Argo CD application
   definitions."
   Triggered: no — EG206 (every namespace in one wave; both plan rows state
   the split) and EG207 (live definitions agree).

7. ROLLBACK

   7.1 Reversal procedure, reverse dependency order:
       1. Revert this closure change (ledger row, Position, closure record).
          O10 becomes active again, with its 2026-10-31T23:59:59Z expiry;
          lint-wave6-network-deferral.py again asserts ENFORCED=false.
          Do this before reverting anything else, and only if no Wave 6
          policy has been enforced since: an enforced policy would then fail
          that lint, and must be reverted first.
       2. Revert PR #306 (be08241): plan rows, resolution document, check,
          CI wiring, O18, skill range.
       Nothing is destroyed: no cluster state depends on this gate.
       No IRREVERSIBLE step.

   7.2 Adversarial hardening loop — 7 iterations (2 author, 5 Tier 2
       passes), cap 11, nothing open. Full table:
       docs/evidence/gates/gate-33/build-status.md.
         - Author: resolution document mis-stated NATS probe entities
           (fixed); table parser missed unquoted/shared-cell duplicates
           (fixed); templated ApplicationSets unjudged (now refused).
         - T2-1 chart-sourced Application invisible — refused (e20e75b).
         - T2-2 server registered in veridex-workers passed — symmetric
           rule (e20e75b).
         - T2-3 plan table unedited — owner chose to amend the plan
           (3059e18); check requires it (de5ed03).
         - T2-5 Application in kind: List invisible — unwrapped (88b7025).
         - T2-6 negation in a plan row passed a substring test — rows
           pinned exactly (e01ddbc).
         - T2-7 .json and Jsonnet under gitops/ unread — read / refused
           (8661df5).
         - T2-8 bare top-level array skipped (unconfirmed against Argo CD)
           — refused (23998f8).
       Each fix was attacked with the reviewer's own reproduction, and each
       new test case was shown to fail against the previous script. The
       fifth pass found no bypass confirmed against live Argo CD behaviour.

   7.3 IIR attestation
         - Immutable: every change is committed on main (a2d4d70..23998f8,
           merged at be08241); the plan amendment is its own commit
           (3059e18).
         - Idempotent: the check is read-only and deterministic; re-running
           it at be08241 reproduced the same PASS (build capture at
           23998f8, closure capture at be08241). Nothing is restarted.
         - Repeatable: a clean checkout reaches EG205-EG207 by running the
           same three commands recorded in each evidence file; no manual
           step is uncaptured. `--live` needs read access to Argo CD
           Applications only.

8. KNOWN LIMITATIONS

     - The check models what Argo CD renders from gitops/; it cannot prove
       it. Five review passes each found a narrower way to hide an
       Application, all now refused. Backstops: lint-namespace-contract.py,
       the AppProject destination list, and --live against Argo CD.
     - Prose cannot be judged by a script, so the plan rows are pinned by
       exact text; a legitimate reword fails CI until the pin is updated
       with it.
     - Gate 14 test clients still run inside veridex-messaging (a recorded
       exception), and the declared Temporal policy is not enforcement-ready
       (Scope, out of scope).
     - Ending O10 does not enforce anything. The four O10 namespaces remain
       unenforced until their own P4 changes.
