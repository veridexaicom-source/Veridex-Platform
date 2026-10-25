# AC-1 EG3 notes and line 306 correction: Tier 2 review 1 (2026-10-15)

| Field | Value |
| --- | --- |
| Role | Tier 2 reviewer (independent, adversarial, read-only). Not the author. |
| Model identity | `claude-opus-5-5` (self-report) |
| Independence | Different model from the Builder `claude-sonnet-5-5`. Fresh context. Did not coordinate with other reviewers. |
| Reviewed commit | `origin/main` `a48f7f2c91b592b0177f44e382508742c8ee5724` (scratch clone, detached) |
| Target identity | (A) `docs/evidence/agent-contract-ac-1/eg3-evidence-notes-2026-10-14.md` (PR #629, `314a4f68`); (B) `docs/evidence/agent-contract-ac-1/citation-audit-correction-2026-10-14.md` (PR #626, `f0152477`) |
| Audit base read | `696a785a26c17b9ef6fdd6e40306165ee9dfc2e4` |
| UTC window | 2026-10-15 07:38:15 UTC (start, `date -u`) to about 08:05 UTC |
| Proof class | static |

## Verdicts

- (A) EG3 evidence notes: **APPROVE WITH NON-MATERIAL FINDINGS**
- (B) Line 306 correction: **APPROVE**

No finding changes EG3's outcome. The notes' open `UNKNOWN` is now closed (check 3): there are live citations in the evidence tree, but only in ledger rows. The plan requires ledger rows to be annotated (section 8.8 item 2), and `AGENTS.md` (Governing Decisions) says a row never replaces a section 12 authorization. So none of them is an uncorrected live reliance on a weakened meaning.

## Results per check

1. **Counts: all match (`VERIFIED`, parse of `citation-audit.md` at `a48f7f2c`).** 171 rows: 91 annotated, 10 edited, 70 meaning survives. The annotated rows are in 64 distinct files: 48 under `docs/evidence/` or `archive/` (47 evidence + 1 archived plan, 72 rows) and 16 elsewhere (19 rows). The header says 118 unrevised and 171 = 91/10/70. I did not re-derive 118 (see Limitations).
2. **16 non-evidence files: the notes are right (`VERIFIED`, `git show 696a785a:<file>`).** The only live reliance is `temporal-worker-service-plan.md:306`. The plan's status is `PROPOSED`, and the line reads "Building any deliverable in this plan needs its own authorization under CLAUDE.md §12". The other 15 files are historical or descriptive: `unit-3-...-drill-plan.md:7` quotes the owner's 2026-10-09 authorization, which is spent. The 4 rows in `agent-contract-consolidation-plan.md` (91, 229, 630, 863) describe v1.5 §12 as their subject. The 13 incident records at lines 4/5 say "Recorded per ... §4", which records past uses. The "12 + 1" incident split in the notes is correct. But the audit's reason ("historical or immutable record") is literally wrong for two **live** plans (agent-contract plan `APPROVED`, unit-3 drill plan `APPROVED`). The outcome (no reliance) is still right. See F3.
3. **48 evidence and archive files: every one of the 72 cited lines was read with ±2 lines of context.** Result: 4 live rows, 68 historical or descriptive. Table below.
4. **Correction file: every claim checks out (`VERIFIED`).** `citation-audit.md` line 49 is the line 306 row, class `annotated`. Plan 0.8.8 (`819634f6`, `APPROVED`, merged 08:47Z, before #626 at 08:59Z) says "should have been classed `meaning survives`". The count 90/10/71 = 171 is correct arithmetic. The O55 terms match the ledger word for word: severity Low; expiry "when that plan is next materially revised, or 2026-11-12"; closure phase "re-scaffold of the Temporal worker plan". The quote "other chat" is in the 0.8.8 Approver cell, as stated. The file's own `UNKNOWN` ("other annotated rows that cite live plans may carry the same wrong reason") is now answered: yes, 5 rows in 2 live plans. None is a reliance (F3).
5. **Section 8.8 item 3 files on `main`: each one is covered (`VERIFIED`).** `SKILL.md:118` was edited (it now cites `AGENTS.md`; audit `edited`). `route53-dns01.md:36` was edited ("`AGENTS.md` §0 (before the contract merge, ...)"). `unit-52-forwardauth-plan.md:18` was edited ("`AGENTS.md` section 12 (the owner's own interactive message, section 16)"). `kubectl-access.md:90` was edited ("`AGENTS.md` §4 rule (5)"). `temporal-worker-service-plan.md:306` is unchanged on `main` and is the O55 exception. `plan-and-phase-standard.md:704` is unchanged ("`.claude/CLAUDE.md` Section 12"); the audit classes it `meaning survives` through the redirect row, which plan section 15 lists as a Low residual. Also seen: `unit-52-forwardauth-plan.md:810` (live `DRAFT` plan, §12) is classed `meaning survives`. That is consistent with how line 12 of the Temporal plan is treated, so it is not a gap.
6. **Model check: `UNKNOWN` to me.** It is not a defect. The transcript is not in the repository. The notes do qualify it ("a reader of the repository can only take this note's word for it"). But they label it `VERIFIED`, which is not one of the sources `AGENTS.md` §1 accepts (F4).
7. **Other points: no conflict with O55 to O59 or with plan 0.8.9 row 42 / section 16.** Minor overclaims are F1, F5 and F6.

## Check 3 table (72 rows, 48 files, base `696a785a`)

Class key: **H** = historical record of a past act or state (spent). **D** = descriptive mention, heading or label convention. **L** = live, still-binding instruction.

| # | File:line | § | Class | Note |
| --- | --- | --- | --- | --- |
| 1 | `docs/Engineering Documents/archive/sequential-service-build-plan.md:282` | 0 | H | archived plan; conflicts "reported, not resolved here" |
| 2 | `docs/evidence/auth-service/image-620d0490-tenant-lockout-2026-10-06.md:10` | 10 | D | heading "Status (CLAUDE.md section 10)" |
| 3 | `docs/evidence/auth-service/image-a4f25883-rollout-2026-10-05.md:9` | 10 | D | heading |
| 4 | `docs/evidence/auth-service/image-d95ed931-g11-2026-10-07.md:11` | 10 | D | heading |
| 5 | `docs/evidence/gap-closure/alert-fabric-d25/live-verification-2026-09-28.md:14` | 1 | D | "Evidence labels per ... §1" |
| 6 | `docs/evidence/gap-closure/monitoring-durability/build-status.md:10` | 1 | D | same |
| 7 | `docs/evidence/gap-closure/tls-public/stage-d/procedure.md:43` | 1 | D | same |
| 8 | `docs/evidence/gap-closure/tls-public/stage-d/procedure.md:65` | 4 | H | the audit-mode pre-step is "an emergency-style mutation". The procedure header still says "Draft ... Nothing here has been executed", but `build-status.md:33` records Stage D audit mode as PASS on 2026-09-19. Spent (`ASSUMED` not to be re-run; under v2.0 it would be stricter anyway) |
| 9 | `docs/evidence/gate-ledger.md:238` (O18) | 12 | **L** | "enforcing the declared Wave 6 policies ... each needing its own authorization under CLAUDE.md Sec.12". Standing rule (live `ASSUMED`: whether every namespace is already enforced was not checked) |
| 10 | `docs/evidence/gate-ledger.md:239` (O19) | 12 | **L** | "enforcing any namespace -- each is its own change, authorized separately (CLAUDE.md Sec.12)" |
| 11 | `docs/evidence/gate-ledger.md:242` (O22) | 12 | H | TA-1 to TA-4 each need §12 authorization. The client-auth plan is `COMPLETE` 2026-10-04, so this is spent |
| 12 | `docs/evidence/gate-ledger.md:255` (O35) | 12 | **L** | unit 52 deliverables, "the high-risk ones the CLAUDE.md section 12 package". The unit 52 plan is `DRAFT`, with D6-D10 not done |
| 13 | `docs/evidence/gate-ledger.md:256` (O36) | 12 | **L** | migration and EG24 drill need "the CLAUDE.md section 12 package"; open |
| 14 | `docs/evidence/gate-ledger.md:258` (O38) | 4 | H | describes past drift ("treats a cluster change without authorization as drift") |
| 15 | `docs/evidence/gate-ledger.md:258` (O38) | 12 | H | describes the plan's past deploy step |
| 16 | `docs/evidence/gates/gate-00/closure.md:10` | 12 | H | High-risk field of a closed gate |
| 17 | `docs/evidence/gates/gate-01/closure.md:10` | 12 | H | same |
| 18 | `docs/evidence/gates/gate-02/closure.md:47` | 11 | H | decision rationale (scope creep) |
| 19 | `docs/evidence/gates/gate-03/closure.md:10` | 12 | H | High-risk field |
| 20 | `docs/evidence/gates/gate-04/closure.md:10` | 12 | H | same |
| 21 | `docs/evidence/gates/gate-04/closure.md:105` | 12 | H | known limitation (Tier 1 only) |
| 22 | `docs/evidence/gates/gate-05/closure.md:10` | 12 | H | High-risk field |
| 23 | `docs/evidence/gates/gate-05/closure.md:49` | 11 | H | decision rationale |
| 24 | `docs/evidence/gates/gate-06/closure.md:10` | 12 | H | High-risk field |
| 25 | `docs/evidence/gates/gate-06/closure.md:111` | 12 | H | limitation |
| 26 | `docs/evidence/gates/gate-07/closure.md:10` | 12 | H | High-risk field |
| 27 | `docs/evidence/gates/gate-07/closure.md:118` | 12 | H | limitation |
| 28 | `docs/evidence/gates/gate-08/closure.md:10` | 12 | H | High-risk field |
| 29 | `docs/evidence/gates/gate-08/closure.md:123` | 12 | H | limitation |
| 30 | `docs/evidence/gates/gate-09/closure.md:10` | 12 | H | High-risk field |
| 31 | `docs/evidence/gates/gate-09/closure.md:131` | 12 | H | limitation |
| 32 | `docs/evidence/gates/gate-10/closure.md:10` | 12 | H | High-risk field |
| 33 | `docs/evidence/gates/gate-10/closure.md:275` | 12 | H | limitation |
| 34 | `docs/evidence/gates/gate-11/closure.md:8` | 12 | H | High-risk field |
| 35 | `docs/evidence/gates/gate-12/closure.md:8` | 12 | H | High-risk field |
| 36 | `docs/evidence/gates/gate-12/verifier-package.md:13` | 12 | H | past verifier brief |
| 37 | `docs/evidence/gates/gate-13/build-status.md:14` | 12 | H | Gate 13 closed |
| 38 | `docs/evidence/gates/gate-13/build-status.md:105` | 12 | H | "authorization ... not been given" at build time; gate since closed |
| 39 | `docs/evidence/gates/gate-13/closure.md:8` | 12 | H | High-risk field |
| 40 | `docs/evidence/gates/gate-13/closure.md:104` | 4 | D | the accepted exception (Finding 5) is still open, but the citation only classifies the recovery as an emergency mutation. v2.0 keeps that class and is stricter (owner only), so the meaning survives in effect |
| 41 | `docs/evidence/gates/gate-13/closure.md:114` | 12 | D | rationale for an accepted risk; the authorization rule is not used |
| 42 | `docs/evidence/gates/gate-13/runtime/closure/g13-authorization.md:2` | 12 | H | past authorization record |
| 43 | `docs/evidence/gates/gate-13/runtime/closure/g13-authorization.md:17` | 12 | H | same |
| 44 | `docs/evidence/gates/gate-14/argocd-ordering-live-apply-2026-09-25.md:49` | 10 | D | heading |
| 45 | `docs/evidence/gates/gate-14/build-status.md:14` | 12 | H | Gate 14 closed |
| 46 | `docs/evidence/gates/gate-14/closure.md:8` | 12 | H | High-risk field |
| 47 | `docs/evidence/gates/gate-14/verifier-tier-acceptance-2026-09-24.md:7` | 12 | H | past acceptance |
| 48 | `docs/evidence/gates/gate-22/build-status.md:11` | 12 | H | deployed and closed |
| 49 | `docs/evidence/gates/gate-22/closure.md:8` | 12 | H | High-risk field |
| 50 | `docs/evidence/gates/gate-23/closure.md:8` | 12 | H | High-risk field |
| 51 | `docs/evidence/gates/gate-23/closure.md:73` | 5 | D | the owning layer is Ansible; still true under v2.0 |
| 52 | `docs/evidence/gates/gate-24/closure-2026-09-27-reclose.md:8` | 12 | H | High-risk field |
| 53 | `docs/evidence/gates/gate-24/closure-2026-09-27-reclose.md:425` | 10 | D | status ladder |
| 54 | `docs/evidence/gates/gate-24/closure-2026-09-27-reclose.md:459` | 12 | H | describes a fix made to a runbook; the live rule sits in that runbook, not here |
| 55 | `docs/evidence/gates/gate-24/closure.md:8` | 12 | H | High-risk field |
| 56 | `docs/evidence/gates/gate-33/closure.md:8` | 12 | H | "No CLAUDE.md Sec.12 trigger" |
| 57 | `docs/evidence/plan-standard-2-1-0/tier2-review-2-2026-10-11.md:24` | 14 | H | past review |
| 58 | `docs/evidence/plan-standard-2-1-0/tier2-review-2026-10-11.md:24` | 14 | H | past review |
| 59 | `docs/evidence/sequential-build/units-3-12-closure-2026-10-08.md:31` | 12 | H | "needs your explicit authorization"; the drill ran 2026-10-09 |
| 60 | `docs/evidence/temporal-auth/ta3-build-plan-2026-10-04.md:4` | 12 | H | the file says "Status: PROPOSED", but TA-3 is closed (client-auth plan `COMPLETE` 2026-10-04), so it is spent. This is a `PROPOSED` plan under `docs/evidence/` (F1) |
| 61 | `docs/evidence/temporal-auth/ta3-build-plan-2026-10-04.md:168` | 11 | H | heading; spent |
| 62 | `docs/evidence/temporal-auth/tm12-plan-2026-10-05.md:97` | 14 | D | heading; TM-12 verified 2026-10-05 |
| 63 | `docs/evidence/unit-15/d8-review-brief.md:68` | 1 | H | review brief; the verdict file exists |
| 64 | `docs/evidence/unit-3/drill-summary-2026-10-09.md:3` | 12 | H | expired authorization (2026-10-10) |
| 65 | `docs/evidence/unit-52/d13-live-2026-10-06.md:3` | 0 | H | conflict report |
| 66 | `docs/evidence/unit-52/d13-live-2026-10-06.md:5` | 12 | H | describes the plan's step |
| 67 | `docs/evidence/unit-54/plan-review-2026-10-06.md:8` | 1 | H | past review |
| 68 | `docs/evidence/unit-66/t0-post-deploy-2026-10-02.md:16` | 10 | D | heading |
| 69 | `docs/evidence/unit-66/tier2-pr350-2026-10-02.md:22` | 12 | H | governing text of a past review |
| 70 | `docs/evidence/unit-66/tier2-pr350-2026-10-02.md:62` | 10 | H | "still owed" steps that were later done (t0-post-deploy) |
| 71 | `docs/evidence/veridex-messaging/nats-jetstream-live-drill-2026-10-06.md:40` | 10 | D | stage name |
| 72 | `docs/evidence/verification-registry-vr1/build-report-2026-10-09.md:30` | 14 | D | heading |

Summary: L = 4 (all §12, all in `gate-ledger.md`: O18, O19, O35, O36). H = 51. D = 17. Total 72.

Why the 4 L rows are not uncorrected reliances: plan 0.8.9 section 8.8 item 2 says "Immutable files (ledger rows, evidence) are only ever annotated through the redirect table". And `AGENTS.md` (Governing Decisions) says "A row never replaces an authorization that Sections 4, 8, 9, 12 or 16 require from the owner in the current session", so v2.0 §12 controls each act these rows mention. v1.5 §12 is weaker than v2.0 (it lacks the owner-own-message and credentialed-read rules, as the O55 statement says). Even so, the citation cannot lower the bar.

## Findings

| ID | Material? | Label | Where | Finding | Recommended fix |
| --- | --- | --- | --- | --- | --- |
| F1 | No | VERIFIED | (A) "Failure proof" paragraph | The claim is that "a live `PROPOSED` or `APPROVED` plan cited by an `annotated` row would have shown up in the 16-file list". That is false. `docs/evidence/temporal-auth/ta3-build-plan-2026-10-04.md` says "Status: PROPOSED" and lives under `docs/evidence/`, and `docs/evidence/gate-ledger.md` holds binding rows. A path does not tell you a file's status. The attack described could not have found these. | Cite this review as the closure of the open point. Do not reuse the path-based argument. |
| F2 | No | VERIFIED | (A) Limitations / Result ("remains `UNKNOWN` ... for the 48 files") | The `UNKNOWN` is now resolved: 4 live §12 citations (ledger O18, O19, O35, O36), covered by plan 8.8 item 2 and `AGENTS.md` Governing Decisions. Nothing else in the 72 rows is live. The EG3 claim stands. | Update plan section 16 row 42 to cite this review. The row can move from `PARTIAL` once the owner accepts this review. |
| F3 | No | VERIFIED | (A) 16-file table rows for `agent-contract-consolidation-plan.md` and `unit-3-...-drill-plan.md`; (B) Limits, last-but-one bullet | Both plans are `APPROVED` and live. Five annotated rows in them carry the reason "historical or immutable record", which is untrue for a live plan. (A) answers "Yes" without noting this. The outcome is still right: the 4 agent-contract rows describe v1.5 as their subject, and the unit-3 row quotes a spent authorization. This answers (B)'s `UNKNOWN`: the wrong reason does recur, but no reliance does. | Record it in the next revision of the audit or plan. No class change is needed. |
| F4 | No | VERIFIED (about the label); the model fact itself UNKNOWN to me | (A) section 1, "Conclusion" | The model check is labelled `VERIFIED` against a harness transcript that is not in the repository or a live system. That is not a source `AGENTS.md` §1 accepts for `VERIFIED`. The sentence itself does say the reader must take the note's word for it. | Read it as "Builder-observed; `UNKNOWN` to a repository reader". |
| F5 | No | VERIFIED | (A) header "UTC window ... 12:55 to 13:15 (the commit of this note is at 13:15)" | The note was first committed at 13:15:25Z (`655e5b05`). Its text was changed again at 13:23:36Z (`b9c0e7b9`, "UTC window and file-count wording") and merged at 15:15:35Z (`314a4f68`). The window is understated. | Note it; no new decision is needed. |
| F6 | No | DOCUMENTED | (A) "by design of the standard" | The annotate-only rule for immutable files is in plan section 8.8 item 2. The notes cite the standard without naming a section. | Cite plan 8.8 item 2. |

There are no findings against (B) beyond the `UNKNOWN` that F3 answers.

## Commands (key ones)

- `git fetch origin` in the owner checkout (read-only), then `git clone --no-checkout` into the scratch directory `rv-eg3`, and `git checkout a48f7f2c...`
- A Python `-I` parse of the rows in `citation-audit.md` (counts and distinct files, split into evidence/archive and the rest)
- `git show 696a785a:<file> | sed -n <l-2>,<l+2>p` for all 91 annotated rows; full-row grep of the ledger lines 238/239/242/255/256/258
- `git show 696a785a:"docs/Engineering Documents/temporal-client-auth-plan.md"`, `unit-52-forwardauth-plan.md`, the Stage D procedure and `build-status.md` (status lines)
- `grep -n "CLAUDE\.md"` on `main` for the 6 files of section 8.8 item 3; `grep '^| O5[5-9] '` on the ledger
- `git log` / `git merge-base --is-ancestor` for `819634f6` vs `f0152477`, and for `5d4e897d` vs `314a4f68`
- `git fetch <origin> refs/pull/629/head refs/pull/626/head` into the scratch clone only (commit times)

## Limitations

- I did not re-derive the header count 118 (unrevised) or re-run `d4-report.py`. I only re-parsed the 171 rows.
- I did not check, for O18/O19, whether every Wave 6 namespace is already enforced. "Live" there is `ASSUMED`.
- Lines were read at the audit base `696a785a`, not at today's `main` (except check 5).
- The model check (A section 1) and the review rounds of PR #626 cannot be verified from the repository: `UNKNOWN`.
- This is a static review. Nothing was run against the cluster, and no credentials were touched.

## Failure proof (what I attacked)

- Recount attack: I parsed the table myself. 91/64/48(47+1)/16, 72+19 rows, and 171 = 91+10+70 all held.
- "Path means immutable" attack: I looked for a live plan or a binding rule inside `docs/evidence/`. I found a `PROPOSED` plan (TA-3, spent) and 4 live ledger rows. The notes' argument fails (F1), but EG3's outcome holds through plan 8.8 item 2 and `AGENTS.md` Governing Decisions.
- "Weakened procedure" attack on the §4 citations (Stage D procedure:65, gate-13 closure:104): both are spent or are only classifications that v2.0 makes stricter. No live weakening.
- Section 8.8 item 3 file attack: all 5 are on `main` edited or excepted (O55). Line 704 resolves through the redirect row (Low residual).
- O55 terms attack: word-for-word match. Order attack: 0.8.8 was approved (08:47Z) before #626 merged (08:59Z), so the correction's "APPROVED" header is correct.
