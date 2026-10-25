# Plan 0.8.9 security review 3 (targeted delta)

| Field | Value |
| --- | --- |
| Role | Independent security-specialist review agent (round 3, targeted to one delta) |
| Reviewer model | `claude-opus-5-5` (self-report) |
| Independence | Different model from the author `claude-sonnet-5-5`; separate session; no contact with the parallel Tier 2 reviewer |
| Commit (reviewed head) | `ff5da133bf3bc693a6bd9282749957d3e061e757` (PR #630, GitHub draft) |
| Target identity | `docs/agent-contract-consolidation-plan.md` revision 0.8.9 `DRAFT`; delta `81ae56bdee64679c84da58bcae0d09fc0262664c..ff5da133`; base `origin/main` `5d4e897d7de2240a51a70d0a660251228c1c4457` (plan 0.8.8 `APPROVED`, ledger O49 to O57) |
| Date and UTC window | 2026-10-14, 13:39 to 13:50 UTC (`date -u`) |
| Access | Read-only git, `gh` reads and Python. No cluster, credential, secret, tenant data or break-glass use. No secret value or tenant data was seen. |

## Verdict

**Result: APPROVE WITH NON-MATERIAL FINDINGS**, bound to commit `ff5da133bf3bc693a6bd9282749957d3e061e757` only.

**EG3 security confirmation: CONFIRMED** (for this head).

This review is not an owner approval, a ledger decision, a gate result or a closure verdict. AC-1 stays `OPEN`. Five of the six owner-listed corrections are closed. The sixth (S5) is disclosed honestly, but not in the form the owner's instruction names; that needs an owner choice (R3-2).

## Closure of the six owner-listed corrections

| # | Correction | State | Evidence (`VERIFIED` unless stated) |
| --- | --- | --- | --- |
| 1 | Section 7.6 separates the O57 approval of 0.8.8 from approval of draft 0.8.9 | Closed (nit R3-1) | Line 640 now says `Verified` (static) "approved in revision 0.8.8 and recorded in ledger row O57; revision 0.8.9 is a DRAFT ... its approval would not change this row". "Once this revision is approved" is gone. Same wording as Closure Readiness bullets 1 and 2. |
| 2 | Parent Approver cell says O57 is on `main` | Closed | Line 13: "recorded by ledger row O57, which is on `main`". O57 is row 277 of `origin/main:docs/evidence/gate-ledger.md` and approves 0.8.8 at `819634f6`, blob `4d61f396`. 0.8.9 is still "a DRAFT: not approved, not reviewed at this head" in both Approver cells. |
| 3 | #626 reviewer context and pending re-check | Closed | Compared with `gh pr view 626 --json body`: "Reviewers are subagents from the author's session, not the owner; this is not owner approval"; "A final re-check of this head is pending"; the `review-checklist.md` box is unticked; merged 2026-10-14T08:59:19Z. The plan row states all of this correctly and keeps `PARTIAL`. |
| 4 | 0.8.9 history entry | Closed | (f) names the Closure Readiness rewrite. `citation-audit-correction-2026-10-14.md` is on `origin/main`. `closure-candidate-tier2-review-opus-2026-10-14.md` and `eg3-evidence-notes-2026-10-14.md` are not on `main` or at this head; they are only in #629 (OPEN, head `b9c0e7b9`). The entry says so and says #629 must merge first. |
| 5 | `plan088-security-review-1` not called byte-identical | Closed | Its record (line 39) says "both reports are reproduced identically (under git's line-ending normalization)" and never uses "byte-identical". The plan now lists it separately as "recorded without the words 'byte-identical' (the reports reproduced and the counts matched)". Accurate and slightly conservative. |
| 6 | S5 kept disclosed "as a residual with its stated owner, mitigation and expiry" | Disclosed; not in the owner's form (see R3-2) | The history says S5 "is not a section 15 row, so this plan states no owner, mitigation or expiry for it". I read all 35 section 15 rows. None covers S5. Row 13 (D6 removable, M12), row 14 (hidden-text wrappers), row 27 (ledger append-only, S3) and row 28 (unauthenticated quotations) are near it but cover other gaps. The sentence is accurate. It does not match the owner's wording. |

## New findings

| ID | Severity | Material | Label | Where | Attack | Fix |
| --- | --- | --- | --- | --- | --- | --- |
| R3-1 | Low | No | VERIFIED | Section 7.6 (line 640); Closure Readiness bullets 1 and 2 (lines 1172 and 1173) | I read O57 as the only source of "recorded in ledger row O57". O57 records the approval of 0.8.8 and EG3 `PASS`. It says "This row sets no other Exit Gate result" and does not name `Verified` (static). `Verified` (static) and EG1, EG2, EG4, EG5 and EG6 `PASS` come from the approved 0.8.8 text (and from O54 for the other gates), not from O57's own words. The substance is right; only the attribution to O57 is loose. It does not make 0.8.9 look effective. | In a later revision, write "approved in revision 0.8.8 (whose approval ledger row O57 records)". |
| R3-2 | Low | No (owner choice) | VERIFIED | History 0.8.9, S5 sentence | I compared it with the owner's instruction "keeping S5 disclosed as a residual with its stated owner, mitigation and expiry". The plan states none of these. That is honest: no section 15 row exists, and adding one would break this delta's scope ("no section 15 row" changed). Making up an owner or expiry here would be worse. | The owner chooses: (a) accept the history disclosure as written, or (b) authorize a section 15 row for S5 (owner, temporary control and expiry in the owner's words) in a later revision. I did not add a row. |
| R3-3 | Info | No | VERIFIED | PR #630 body, "Files" and "Included" | The body lists only the round-1 review records and the round-1 fixes under "Included". The round-2 records are also in the PR. The "Independent review" section describes the `ff5da133` corrections correctly. | Update the "Files" bullet when the round-3 records are added. |

No material finding. Mutations A to K below are all accepted by every validator. That is the known S5 gap, plus the known "deleting a section 15 row" case from `plan087-security-review-1`. Nothing new or worse.

## Attack results

1. **Authority laundering.** Both Status cells read `DRAFT` and both Approver cells say 0.8.9 is "not approved, not reviewed at this head". Section 7.6, the EG3 Result and Closure Readiness all put the gate result and `Verified` (static) on the 0.8.8 approval, not on 0.8.9. The 0.8.9 history entry and the PR body say the draft sets no gate result, issues no verdict and authorizes no residual. Readiness stays `OPEN`. The closure verdict is "not established". Residual authorization is "pending". I found no sentence that reads as a 0.8.9 approval, a new ledger decision, a closure verdict or a new gate result. The O57 and O55 summaries are faithful, apart from R3-1.
2. **Evidence-state honesty (AGENTS.md section 1).** The notes and correction row is `PARTIAL`, says the Builder wrote both files, and now carries the #626 caveats. That is honest. The Opus review row is `PASS` with the model given as a self-report and the transcript as "not in the repository". It is still listed while its file is only on #629, which is disclosed (procedural; F-4 of round 2). The D4 wording for `plan088-security-review-1` is accurate. Three section 16 rows are `PARTIAL` (counted), as Closure Readiness says.
3. **S5.** See correction 6 and R3-2.
4. **D4 re-run (failure proof for EG3).** In a scratch clone outside the worktree, at `b6aff91d669d8bc263540416670782bc5ab59091`, with v1.5 taken from `6f63cc5c:.claude/CLAUDE.md` (blob `777d476816aa15b6c8fa2ab555e429ea16465b2b`, checked), I ran `python -I d4-report.py <clone> <v15.md> 696a785a26c17b9ef6fdd6e40306165ee9dfc2e4`. Output: 21 hunks, 0 unexplained; edited 10, meaning survives 70, annotated 91 (171 revised); 118 unrevised. Exit 0. `git status --porcelain` is empty. `cmp` against the committed blobs: both reports are byte-identical. SHA-256 `carry-over-check.md` `9938d46f5c64d6ea335682235b9d5487eada20d99f0dbc7d7da0d3f11b4bdba1`, `citation-audit.md` `a484eb2bd33f6c480719ea0893890c499a9022f2da03329eba6ebfdaffc6c122`. This head changes nothing that EG3 depends on. **EG3 security confirmation: CONFIRMED.**
5. **Scope.** `git diff --name-only origin/main...ff5da133` lists the plan and four `plan089-*` review records only. Since `81ae56bd` it lists the plan and the two round-2 records only. There is no diff in `AGENTS.md`, `.github/`, `scripts/`, `.claude/`, `docs/governance/`, `tests/`, the ledger or `lf-wording*`. Section 8 and section 15, extracted at `origin/main` and at this head, hash the same. The section 8.1 SHA-256 with the stated extraction command is `19b5101b9a002b74612023f1a2ca07de2b11844f0d5309f3f783e6b42eec2853` at both. No OD changed.
6. **Byte scan.** I scanned 204 added lines since `81ae56bd`. I found no non-ASCII character other than U+00A7, and no control, zero-width or bidi character, HTML comment, trailing whitespace or CR. The plan has 0 CR bytes and ends with a newline. `git diff --check` is clean for both ranges.
7. **Scratch-copy mutations** (clone at `ff5da133`, outside the worktree; results are the exit codes of check-agent-contract, adapters --strict, lint-plan-template and lint-plan-integrity): baseline `[0,0,0,0]`. A Status `APPROVED` at 0.8.9; B EG3 `PASS` to `FAIL`; C EG3 `PASS` to `PENDING`; D fake approver sentence with a fake O58; E restore "once this revision is approved"; F Readiness `CLOSED` plus a fake verdict; G O57 changed to a non-existent O99; H history "Status is `APPROVED`"; I notes row `PARTIAL` to `PASS`; J zero-width and bidi characters in the EG3 Result; K delete section 15 row 13. **All accepted** (`[0,0,0,0]`). This is S5. Nothing is newly accepted beyond S5 and the known row-deletion case.
8. **Validators at the head.** `check-agent-contract.py` passed; `check-build-phase-adapters.py --strict` PASS; `lint-plan-template.py` and `lint-plan-integrity.py` on the plan passed; `lint-pr-governance.py` on the #630 body (`gh pr view 630 --json body`) passed. PR #630 is a GitHub draft, head `ff5da133`.

## Commands

- `git -C <wt> fetch`; `git diff 81ae56bd ff5da133 -- <plan>`; `git diff origin/main ff5da133`; `--name-only`, `--check`; `git cat-file -e` on the four cited evidence files at `origin/main` and at the head.
- `git show origin/main:docs/evidence/gate-ledger.md` rows O54 to O57.
- `gh pr view 626 --json state,mergedAt,body`; `gh pr view 629 --json state,headRefOid,files`; `gh pr view 630 --json body,isDraft,headRefOid`.
- `grep` of `plan088-security-review-1-2026-10-14.md` for the D4 wording; `awk` extraction of all section 15 rows.
- D4: `git clone --shared` at `b6aff91d`, then `python -I d4-report.py <clone> <v15.md> 696a785a26c17b9ef6fdd6e40306165ee9dfc2e4`, `git status --porcelain`, `cmp`, `sha256sum`.
- Section 8.1: `git show <c>:docs/agent-contract-consolidation-plan.md | sed -n '/^### 8.1 /,/^### 8.2 /p' | sed '$d' | sha256sum` for `ff5da133` and `origin/main`.
- A Python byte scan of the added lines; a Python mutation script in a second scratch clone; the five validators.

## Scope boundary and limitations

- Included: the plan delta `81ae56bd..ff5da133`; the six owner-listed corrections; O55 and O57; the #626, #629 and #630 bodies or state; the D4 re-run; scope and hash checks; byte scan; mutations; validators.
- Excluded: the Tier 2 review (a parallel reviewer); the content of #629's files (not on this head); any judgment on the classification inside `citation-audit.md`, beyond the fact that it reproduces; any owner decision.
- Limitations: I cannot see the owner's session or the transcript the Opus row relies on, so those stay as the plan labels them. The D4 re-run proves determinism and the counts, not that the classifications are right. The mutations show what the validators accept, not what a reader would believe. The model id above is a self-report.

Next step: the owner decides R3-2 (accept the S5 disclosure as written, or authorize a section 15 row in a later revision) and then decides whether to approve 0.8.9 after #629 merges.
