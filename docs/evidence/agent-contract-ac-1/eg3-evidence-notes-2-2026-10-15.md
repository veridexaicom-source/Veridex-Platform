# AC-1 EG3: evidence notes 2 of 2026-10-15 (supersede the notes of 2026-10-14)

Builder record (claude-sonnet-5-5 by self-report). Append-only. It claims no gate result and no closure verdict. It replaces the reasoning of `eg3-evidence-notes-2026-10-14.md` (PR #629) where two independent reviews found it wrong; the earlier file stays unchanged as a record.

| Field | Value |
| --- | --- |
| Target identity | the EG3 question: is line 306 of `docs/Engineering Documents/temporal-worker-service-plan.md` the only live reliance on the v1.5 meaning of `.claude/CLAUDE.md` Sections 4 and 12? |
| Commit | `main` `79704cd9f7fbc905cb7bbaf1c5cbb82486fd96f6` (contains PR #633 `fd07d818` and the review records of PR #634) |
| UTC window | 2026-10-15, from about 10:05 (Builder-stated, not recorded; `ASSUMED`) to the commit time of the last commit of this file (the first head was committed 10:38:17Z) |
| Inputs | `eg3-notes-tier2-review-1-2026-10-15.md`; `eg3-notes-security-review-1-2026-10-15.md`; `s1-pr633-tier2-review-1-2026-10-15.md`; `s1-pr633-security-review-1-2026-10-15.md`; and the Tier 2 and security reviews of the first two heads of this file (`eg3n2-tier2-review-1-2026-10-15.md`, `eg3n2-security-review-1-2026-10-15.md`, `eg3n2-tier2-review-2-2026-10-15.md`, `eg3n2-security-review-2-2026-10-15.md`; added by the same pull request). All reviewers are `claude-opus-5-5` by self-report, not authenticated. |
| Proof class | `static` |

## 1. Corrected statement

The earlier notes said line 306 is the only `annotated` row that is a live reliance. That holds for the 19 `annotated` rows in the 16 files outside `docs/evidence/` and `archive/`. Among all 91 `annotated` rows, ledger rows O18, O19, O35 and O36 are also live (Tier 2 review, check 3). The wider claim "line 306 is the only live reliance in the repository" is **false**, per the security review (NOT CONFIRMED). The accurate statement, with the labels the reviews give:

| Group | Result | Handling |
| --- | --- | --- |
| Line 306 (`PROPOSED` Temporal worker plan) | Live reliance on v1.5 Section 12. Low. | Exception of ledger row O55. Unchanged. |
| S-1: three `meaning survives` lines relying on v1.5 Section 4 (`secret-register.yml`, `minio-operations.md`, `unit-15-sops-age-plan.md` D6 row) | Live and weaker; Medium as a gap in the EG3 basis, exploitability Low (`VERIFIED`) | **Fixed**: edited to cite `AGENTS.md` Section 4 in PR #633 (`fd07d818`). Its Tier 2 review returned REQUEST CHANGES to the PR body only; the body was then changed to adopt that review's replacement text, and no review covers the changed body. Its security review returned APPROVE WITH NON-MATERIAL FINDINGS. |
| S-2: live `meaning survives` Section 12 lines naming no owner | Live, same shape as line 306, Low (`VERIFIED`). The eleven the security review lists (including line 12 of the Temporal worker plan), plus lines found by the reviews of this file: `ansible/roles/k3s-server/defaults/main.yml:61`, `unit-11-node-identity-plan.md:16` and `:55`, `unit-3-argocd-control-plane-closure-plan.md:16`, `unit-15-sops-age-plan.md:16`, `.claude/skills/veridex-gate/SKILL.md:230`, `docs/plan-and-phase-standard.md:704` (a tier rule, not an authorization; it ranks above `AGENTS.md`; already in plan section 15) and `docs/security/cilium-coredns-ownership.md:25` (a prohibition, not weaker). | **Not edited.** Proposed as a Low residual (section 3). |
| S-3: ledger rows O18 and O19 (binding, append-only) | Live, binding; Low (`VERIFIED` text; which Wave 6 promotions are still open is `ASSUMED`) | **Not edited** (the ledger is append-only). Held by the Governing Decisions rule: a row never replaces an owner authorization that Section 12 requires. Same proposed residual. |
| Found by the Tier 2 review of this file's first head | `unit-3-argocd-control-plane-closure-plan.md:63` and `:205` and `unit-3-argocd-controller-recovery-drill-plan.md:223` cite v1.5 Section 4 for break-glass records (same shape as S-1; the closure plan is `DRAFT`, the drill is spent). Governing-decisions pointers to v1.5 Section 4 or 12 at `unit-3-argocd-controller-recovery-drill-plan.md:16` and `unit-3-argocd-controller-down-alert-plan.md:16` (`unit-3-argocd-control-plane-closure-plan.md:16` and `unit-11-node-identity-plan.md:16` are in the S-2 row; same shape as unit-15 line 16). Live, Low, except the drill plan lines, which are spent. | **Not edited.** Same proposed residual. |
| Found by the second security review of this file | `t1a-tenant-lifecycle-plan.md:374-375` ("An emergency follows section 4.", under "CLAUDE.md section 12"): the rollback authority of a `COMPLETE` plan whose system is live; it resolves to v1.5 Section 4 (same shape as S-1; whether it still governs the live system is `ASSUMED`). Live, Low. | **Not edited.** Same proposed residual. |
| The 72 `annotated` rows in the 48 evidence and archive files | Tier 2 read all 72 cited lines: 51 historical, 17 descriptive, 4 live rows (all ledger: O18, O19, O35, O36; O35 and O36 already name the owner). The earlier `UNKNOWN` about these files is resolved by that review. | No edit. |

The reviews spot-checked the `meaning survives` rows (Sections 4 and 12 only). This table is not proven complete. Spent plans that still cite v1.5 Sections 4 or 12 (for example `temporal-client-auth-plan.md:19`) are not listed; they authorize nothing new.

## 2. Corrections to the notes of 2026-10-14

| ID | Correction |
| --- | --- |
| F1 | The "failure proof" paragraph is withdrawn. Its claim that a live `PROPOSED` or `APPROVED` plan cited by an `annotated` row would have shown in the 16-file list is false: a `PROPOSED` plan (`docs/evidence/temporal-auth/ta3-build-plan-2026-10-04.md`, spent) lives under `docs/evidence/`. The line-by-line pass of the Tier 2 review replaces it. The claim "none is missing from the list" is also withdrawn (security S-5: the audit pattern misses four harmless forms). |
| F2 | The open `UNKNOWN` about the 48 files is resolved by the Tier 2 review; plan section 16 row 42 should cite it in the next plan revision. |
| F3 | Five `annotated` rows in two live `APPROVED` plans (the agent-contract plan, four rows; the unit 3 drill plan, one row) carry the reason "historical or immutable record", which is untrue for a live plan. The outcome holds: the four describe v1.5 as their subject and the fifth quotes a spent authorization. No class change. |
| F4 | The model check of the Opus review is **Builder-observed, `UNKNOWN` to a repository reader**, not `VERIFIED`: the harness transcript is not in the repository (`AGENTS.md` Section 1). The same holds for every model identity in these records. |
| F5 | The UTC window of the earlier notes is understated: first committed 13:15:25Z, text changed 13:23:36Z, merged 15:15:35Z. |
| F6 | The annotate-only rule for immutable files is plan `docs/agent-contract-consolidation-plan.md` section 8.8 item 2. |
| S-4 | Re-labelling line 306 as `meaning survives` is vocabulary only. Which version a reader resolves to is set by the redirect table's date rule, so the reliance and O55 stand. |
| S-6 | Section 8 did change in v2.0, but only by widening what v2.0 allows, so pre-merge Section 8 citations are stricter, not weaker. The audit's "unrevised" label for it is inexact. No security effect. |
| S-7 | Info; covered by F4 and F5. |
| S-8 | The correction file's "`APPROVED`" reflects the plan's own Status cell; the approving ledger row O57 merged after it. |

## 3. Proposed Low residual (not authorized)

A proposal only. It becomes a residual only if a plan revision adds it as a section 15 row and a binding ledger row authorizes it.

| Field | Proposed value |
| --- | --- |
| Residual | Every live `meaning survives` Section 12 citation outside `docs/evidence/` that names no owner (the list in section 1, except `docs/plan-and-phase-standard.md:704`, which plan section 15 already holds), the Section 4 citations and Governing-decisions pointers found by the Tier 2 review of this file, the T1a rollback line `t1a-tenant-lifecycle-plan.md:375`, and ledger rows O18 and O19, resolve to the weaker v1.5 wording ("from the user"). Also the left-over Low items of PR #633's reviews: `minio-operations.md:11-13` omits the 24-hour expiry limit, the incident-record location, the post-incident review and the second approver; the register entry (`secret-register.yml:290-292`) says "recorded" but not "authorized first", and does not say that emergency mutations are the owner's; `unit-15-sops-age-plan.md` lines 16 and 113 still cite `.claude/CLAUDE.md`; wording drift between the unit-15 D6 row and its section 14.2, and between `minio-operations.md` lines 11 and 183; the unit-15 plan text changed on 2026-10-15 without a revision bump (`UNKNOWN` whether required). |
| Severity | Low |
| Temporary control | For the S-2 documents other than the planning standard, and for the Section 4 lines and pointers found by the reviews of this file: `AGENTS.md` ranks above them (section 0). `docs/plan-and-phase-standard.md:704` ranks above `AGENTS.md` (section 0, item 2); it sets a tier and grants no authorization, and plan section 15 already carries it. For ledger rows O18 and O19, which rank above `AGENTS.md`: the Governing Decisions rule that a row never replaces an authorization that Sections 4, 8, 9, 12 or 16 require from the owner in the current session. For all: Section 16 (only the owner's own typed message authorizes) bars self-authorization; the redirect table says not to rely on the v1.5 meaning for new work; independent text review (no validator checks these lines, `VG-1`). |
| Owner, expiry, closure phase | the owner's choice (the Builder suggests Repository owner, 2026-11-12, and editing each plan when next revised; these are suggestions, not decisions) |

## 4. What this file does and does not establish

- EG3 conflict of evidence (`AGENTS.md` section 0), recorded here for the owner (the Builder reports it to the owner directly): the approved text of revision 0.8.8 (O57) records EG3 `PASS`, and the plan records the capability as `Verified` (static), on the assertion "no live reliance on a weakened meaning left uncorrected". Section 1 shows that assertion was false when O57 was recorded (S-1, corrected only in PR #633 on 2026-10-15; `VERIFIED`: the three S-1 lines cite v1.5 Section 4 at the O57 commit `5d4e897d`, by the security review's line reads) and is still false for S-2 and S-3 at this commit, unless an owner-approved exception or an edit covers them. This file changes no Result cell and does not decide what EG3 now is; that is for the owner, through a later independently reviewed plan revision and a binding ledger row.
- It was written by the Builder, so it needs its own independent Tier 2 and security review before the manifest cites it.
- Limitations: static; the earlier reviews' `UNKNOWN`s (the 118 unrevised count was not re-derived; Wave 6 status; model identities) are carried over unchanged.

Failure proof: none run on this file; it records corrections. The attack that defeated the earlier notes (a live plan or binding rule under `docs/evidence/`) was run by the two independent reviews. A security reviewer showed that rewriting section 3 to say the owner authorizes the residual still passes every validator, so only text review guards that boundary (`VG-1`).
