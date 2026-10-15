# PR #635 (EG3 evidence notes 2): Tier 2 review 1 (2026-10-15)

| Field | Value |
| --- | --- |
| Role | Independent Tier 2 reviewer (adversarial, read-only). Not the author. |
| Model | `claude-opus-5-5` (self-report) |
| Head reviewed | `0f02f89641903fdd830c72ae0b62e1dcd731f257` (matches `gh pr view 635` headRefOid); base `origin/main` `79704cd9f7fbc905cb7bbaf1c5cbb82486fd96f6` (merge-base = base) |
| Target identity | `docs/evidence/agent-contract-ac-1/eg3-evidence-notes-2-2026-10-15.md` (the only file in the diff) |
| UTC window | 2026-10-15 10:38:49 to 10:41:25 (`date -u`), plus report writing |
| Independence | Author is the Builder `claude-sonnet-5-5`. Different model, fresh session, own new scratch clone (`scratchpad/eg3n2clone`). No contact with other reviewers. No cluster, credential or secret use. |
| Proof class | static |

## Verdict

**REQUEST CHANGES.** Two material findings (T-1, T-2). Everything else is accurate or non-material.

## Per-check results

1. **Facts vs reviews and repo.**
   - Counts 72 rows, 51 H / 17 D / 4 L, L = O18 O19 O35 O36: match the Tier 2 review check 3 table (`VERIFIED`, read). O35/O36 "already name the owner": `VERIFIED` in `gate-ledger.md` ("Each needs the owner's explicit confirmation").
   - F1, F3, F5, F6, S-4, S-6: faithful. F5 times `VERIFIED` from `pr629` commits `655e5b05` 13:15:25Z, `b9c0e7b9` 13:23:36Z and merge `314a4f68` 15:15:35Z. F4: faithful and correctly downgraded.
   - S-1 fixed in #633 `fd07d818`: `VERIFIED` on `origin/main`: `secret-register.yml:292` "per `AGENTS.md` §4 rule (5)"; `minio-operations.md:11-13` cites `AGENTS.md` §4 rule (1); unit-15 D6 row (line 105) "performed by the owner (`AGENTS.md` section 4, rule (1))". `fd07d818` has the same patch-id as the reviewed head `8002add9`.
   - S-1 severity omitted (security review rated it Medium) (T-5). "fixed" for the #633 PR body rests on the body only; no re-review of the fixed body (T-6).
   - S-2: the security review lists **eleven** entries, not "about ten" (T-7). S-3: "Live in form" softens the reviews ("Live, binding"; "L") (T-8).
   - Group row "Other 48 evidence and archive rows" confuses files and rows: 48 files, 72 rows (T-3).
2. **Labels.** Labels are attributed to the reviews ("with the labels the reviews give"); acceptable. No claim is labelled `VERIFIED` on the Builder's own unrecorded inspection. The new file has no UTC window field (T-9).
3. **Gate/verdict/authorization.** The file claims no gate result, verdict or authorization. Section 3 is clearly a proposal ("authorizes nothing"; "the Builder proposes: Repository owner; 2026-11-12"). Not misused. But section 4 says EG3 `PASS` "is for plan revision 0.9.0", while the approved plan text already reads EG3 `PASS` (T-1).
4. **Omissions vs the two EG3 reviews and #633 reviews.** F2 (update section 16 row 42), S-7, S-8 not mentioned (T-10). #633 leftovers: N-2 omitted; F6 omitted; F4 mis-described (T-4).
5. **Honesty.** Builder authorship and the need for its own review are stated. The "only line 306" claim is stated false. One sentence still narrows it misleadingly: "That statement holds for the `annotated` rows read at the audit base" — four annotated ledger rows (O18, O19, O35, O36) are also live (T-3).
6. **Linters and PR.** `lint-plan-template.py`, `lint-plan-integrity.py`, `check-agent-contract.py`, `check-build-phase-adapters.py --strict`: all exit 0. LF only, no BOM, ASCII only. `gh pr checks 635`: "PR governance contract" pass; "Fast validations" pending at 10:41Z. PR body accurate except the failure proof, which is a reviewer's earlier attack, not a test run on this head (T-11).
7. **Attack on the corrected statement.** `git grep CLAUDE.md` on `origin/main`, live non-evidence files, sections 4 and 12. Lines not in any group of the file's table: see T-2.

## Findings

| ID | Material? | Label | Where | Finding | Exact recommended replacement text |
| --- | --- | --- | --- | --- | --- |
| T-1 | **Yes** | VERIFIED (plan section 13 EG3 Result cell on `main` reads `PASS`; O57 says EG3 is `PASS` in the approved text) | Section 4, first bullet | The file implies EG3 is not yet `PASS`. The approved plan 0.8.8/0.8.9 text already sets EG3 `PASS`, and EG3's criterion ("no live reliance on a weakened meaning left uncorrected; the security-specialist pass confirms") is contradicted by the security review's NOT CONFIRMED and by S-2/S-3 being left unedited. That is a conflict of evidence under `AGENTS.md` section 0 and must be reported, not left implicit. | "- The approved plan text (revision 0.8.8, recorded by O57; unchanged in 0.8.9) sets EG3 to `PASS`. The security review's NOT CONFIRMED and the unedited S-2 and S-3 citations conflict with EG3's own criterion. This is a conflict of evidence under `AGENTS.md` section 0, reported to the owner here; this file does not change any gate result. Whether EG3 stays `PASS` is for a reviewed plan revision (0.9.0) and the owner." |
| T-2 | **Yes** | VERIFIED (`git grep` on `origin/main`; audit rows) | Section 1 table | Live v1.5 section 4/12 reliances in no group: `docs/Engineering Documents/unit-3-argocd-control-plane-closure-plan.md` (`DRAFT`, live) line 205 "break-glass use is recorded ... (`.claude/CLAUDE.md` section 4)" (same shape as S-1's register line, no "authorized first") and line 63 (test Application "recorded as a `.claude/CLAUDE.md` section 4 mutation with an expiry", no 24-hour cap); `unit-3-argocd-controller-recovery-drill-plan.md:223` (`APPROVED`, same break-glass wording, drill spent); Governing-decisions pointers citing v1.5 sections 4/12 in live plans: unit-3 closure plan:16, drill plan:16, `unit-3-argocd-controller-down-alert-plan.md:16`, `unit-11-node-identity-plan.md:16` (same shape as unit-15:16). The reviews' spot check missed them; the table is presented as "the accurate statement". Not weakening in practice (`AGENTS.md` ranks above), but the completeness claim repeats the earlier error. | Add a row: "\| Not found by the reviews (Tier 2 review of PR #635) \| `unit-3-argocd-control-plane-closure-plan.md:205` and `:63` and `unit-3-argocd-controller-recovery-drill-plan.md:223` cite v1.5 Section 4 for break-glass records (same shape as S-1; the closure plan is `DRAFT`, the drill is spent); Governing-decisions pointers to v1.5 Sections 4 or 12 at `unit-3-argocd-control-plane-closure-plan.md:16`, `unit-3-argocd-controller-recovery-drill-plan.md:16`, `unit-3-argocd-controller-down-alert-plan.md:16`, `unit-11-node-identity-plan.md:16` (same shape as unit-15 line 16). Live, Low. \| **Not edited.** Added to the proposed residual (section 3). \|" and after the table: "The reviews spot-checked the `meaning survives` rows; this table is not proven complete." |
| T-3 | No | VERIFIED | Section 1 first paragraph; last table row | "holds for the `annotated` rows read at the audit base" is true only for the 19 rows in the 16 non-evidence files; O18/O19/O35/O36 are annotated and live. "Other 48 evidence and archive rows" should be files. | Paragraph: "The earlier notes said line 306 is the only live reliance among the 19 `annotated` rows in the 16 files outside `docs/evidence/` and `archive/`. That holds. Among all 91 `annotated` rows, ledger rows O18, O19, O35 and O36 are also live (Tier 2 review, check 3)." Row label: "The 72 `annotated` rows in the 48 evidence and archive files". |
| T-4 | No | VERIFIED | Section 3, Residual | #633 security F4 is two drifts: unit-15 D6 row vs section 14.2 (`Prune=false` called an emergency mutation) and `minio-operations.md:11` vs `:183`. Tier 2 N-2 and security F6 are missing. F2 also omitted the second approver. | Replace the last two items with: "...`minio-operations.md:11-13` omits the 24-hour expiry limit, the post-incident review and the second approver; the register entry says "recorded" but not "authorized first", and line 290 does not say emergency mutations are owner-only (N-2); `unit-15-sops-age-plan.md` lines 16 and 113 still cite `.claude/CLAUDE.md`; wording drift between the unit-15 D6 row and its section 14.2, and between `minio-operations.md:11` and `:183`; the unit-15 plan text changed on 2026-10-15 without a revision bump (security F6, `UNKNOWN` whether required)." |
| T-5 | No | DOCUMENTED (security review S-1) | Section 1, S-1 row, Result | Severity Medium omitted. | "Live and weaker; Medium, exploitability Low (`VERIFIED` by the security review)" |
| T-6 | No | DOCUMENTED (PR #633 body) | Section 1, S-1 row, Handling | The PR body fix after REQUEST CHANGES was not re-reviewed. | "...after a Tier 2 review (REQUEST CHANGES to the PR body only; the body was then changed to adopt its replacement text, and no review covers the changed body) and a security review..." |
| T-7 | No | VERIFIED | Section 1, S-2 row | Security S-2 lists eleven lines. | "S-2: eleven `meaning survives` Section 12 lines naming no owner (the list in security review S-2, including line 12 of the Temporal worker plan)" |
| T-8 | No | VERIFIED | Section 1, S-3 row | "Live in form" is the security review's wording for spent O22, not O18/O19. | "Live, binding; Low" |
| T-9 | No | VERIFIED | Header table | No UTC window, although F5 corrects exactly that field in the earlier notes. | Add row: "\| UTC window \| <start> to <commit time> (`date -u`) \|" with the real values. |
| T-10 | No | VERIFIED | Section 2 | Tier 2 F2 (cite the review in plan section 16 row 42), S-7 and S-8 not recorded. | Add rows: "\| F2 \| The open `UNKNOWN` is resolved by the Tier 2 review; plan section 16 row 42 should cite it in the next revision. \|", "\| S-7 \| Info; covered by F4 and F5. \|", "\| S-8 \| The correction file's "`APPROVED`" reflects the plan's own Status cell; the approving ledger row O57 merged after it. \|" |
| T-11 | No | VERIFIED | PR #635 body, Failure proof; file last line | Neither is a test run on this head; it restates a reviewer's attack on the earlier file. | "Failure proof: none run on this file; it records corrections. The attack that defeated the earlier notes (a live plan or binding rule under `docs/evidence/`) was run by the two independent reviews." |

## Commands

- `git clone` (local repo) into `scratchpad/eg3n2clone`; `git fetch origin main`, `pull/635/head:pr635`, `pull/629/head:pr629`; `git checkout pr635`.
- `cat -n` of the new file and all inputs; `git show origin/main:` of the three S-1 files; `grep '^| O5[5-9] '` and O18/O19/O35/O36 text in the ledger; plan sections 8.8, 13 (EG3), 15, 16.
- `git log` on `pr629` (F5 times); `git patch-id` of `a48f7f2c..8002add9` vs `fd07d818`.
- `git grep -n CLAUDE.md origin/main` excluding evidence, archive, incidents, the AC-1 plan and contract files, filtered for sections 4 and 12; matching rows of `citation-audit.md`; status lines of the cited plans.
- The four allowed validators; Python byte scan; `gh pr view 633/635 --json body`; `gh pr checks 635`.

## Limitations

- Static only. I did not re-derive the 72-row table; I checked it against the Tier 2 review's table and spot-checked the ledger rows.
- T-2 classification is mine, quick, and for sections 4 and 12 only.
- "Fast validations" was still pending at 10:41Z.
- The owner's "proceed" in the PR body is relayed text (`UNKNOWN`).

## Failure proof

Attack 7 succeeded: the corrected table, offered as the accurate statement, still misses live v1.5 section 4 break-glass citations (T-2). Attack on authority found the unreported EG3 conflict (T-1).
