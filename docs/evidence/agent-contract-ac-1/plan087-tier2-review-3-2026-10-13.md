# Tier 2 Review 3: AC-1 plan revision 0.8.7 (PR #620)

| Field | Value |
| --- | --- |
| Role | Tier 2 independent reviewer (read-only), round 3, targeted; not the author |
| Reviewer model | Claude Opus 5.5 (`claude-opus-5-5`), self-reported; separate session from the author and from the round-1 and round-2 reviewers |
| Independence | Tier 2: a different model from the author (`claude-sonnet-5-5`). I did not write or edit the change |
| Reviewed commit (head) | `0352a68eabaf03e6e09b7c7c10a6fee6cc3bfe0a` (branch `docs/ac1-plan-087-draft`, PR #620, GitHub draft, OPEN); base `origin/main` `58546546`; delta `61da3788..0352a68e` plus a whole-file consistency check |
| Target identity | Repository checkout (worktree `vp-ac1-087`) and GitHub (PR #620 body); no cluster target |
| Date and UTC window | 2026-10-13 (local); UTC 2026-10-14T00:50Z to 01:00Z |
| Result (verdict) | **REQUEST CHANGES** at `0352a68e`: 1 material (R3-M1), 3 non-material |

## Verdict

REQUEST CHANGES, bound to head `0352a68eabaf03e6e09b7c7c10a6fee6cc3bfe0a`.

R2-M2 and S1 (EG3) are closed and consistent everywhere. R2-M1 and S2 are **not** closed: the
plan-0.8.6 review row is still `PARTIAL`, still cites round 4 at `52ad3432`, and still says the
`52ad3432..27d58b74` review is not in the repository. The PR body, the Closure Readiness line and
the history entry all say this was fixed. That is a false claim of a fix, so it is material. The
fix is one table row.

## Prior findings: closure check

| ID | Status | Evidence (VERIFIED unless stated) |
| --- | --- | --- |
| R2-M1 / S2 | **Not closed** | Plan line 1091 at head: row `d6-tier2-review-4`, `d6-security-review-4`, tested commit `52ad3432`, Result `PARTIAL`, limitation "a review of the difference between those two heads is not in the repository (`UNKNOWN`)". The delta `61da3788..HEAD` does not touch this row. The evidence for the fix exists: `d6-tier2-review-5` line 11 and `d6-security-review-5` line 10 both say "Verdict, plan 0.8.6 wording: APPROVE WITH NON-MATERIAL FINDINGS, bound to `27d58b74`" (delta `52ad3432..27d58b74`). `git diff 27d58b74 0021fd90` changes only the plan: both Status cells (`DRAFT` to `APPROVED`), both Approver cells and one history sentence, all recording the approval (10+/6-). See R3-M1. |
| R2-M2 / S1 | Closed | EG3 Result `PENDING` (line 971); section 7.6 effective maturity `Coded` (line 574); section 15 row cites section 8.8 item 3 and holds EG3 at `PENDING` until the owner approves by name (line 1021); history (a), (c) and (e) agree (lines 288-311); Closure Readiness lines 1101-1102 agree; the PR body agrees. Section 8.8 item 3 (lines 787-794) names `temporal-worker-service-plan.md:306` and requires "edited in the same PR or listed as an owner-approved exception in D4", as quoted. A grep for `EG1-EG6`, `Verified (static)`, `PENDING`, `met` and `#619` finds no remaining statement that EG3 passes or that the capability is `Verified`, apart from R3-N1. |
| R2-N1 | Closed | d7r row now reads Tier 2 RC, RC, APPROVE; security RC, APPROVE, APPROVE. Matches the six `d7r-*` records (security rounds 2 and 3 and Tier 2 round 3 approve; rounds 3 bound to `b27b8bb5`). |
| R2-N2 | Closed | "#619 must merge first" is gone; history, Closure Readiness and the PR body name `58546546`. #619 merged as `58546546` (`git log` on the closure files). |
| R2-N3 | Closed | Two new section 16 rows. Candidate row `PASS` with "a candidate, not a verdict; ... 0.8.7 holds [EG3] at `PENDING`". Review row `PARTIAL`, independence `UNKNOWN`, matching lines 10-12 of `closure-candidate-review-1-2026-10-13.md` ("Not recorded", `UNKNOWN`, Builder did not re-derive). |
| R2-N4 | Closed | `lf-wording-5.md` row now says `55f57eda` (added); `git log --diff-filter=A` confirms `55f57eda` (#609) added it. The note after the table ("tested-commit cells ... name the commit where the artifact landed on `main`; each review record states the exact head it reviewed") resolves the other cells. |
| R2-N5 / S3 | Closed | Body says the PR advances no maturity state and the plan records `Coded`; consistent with the plan. |
| M4 (round 1, history claim) | Closed | Commit `64b7ec95` exists on the PR #606 branch (`gh pr view 606 --json commits` lists it). Its message: "CI plan lint requires the canonical scaffold for any modified plan file". The history claim holds. Note: the same message also says section 8.8 "allows annotating instead of editing" and the citation "keeps its meaning under v2.0"; 0.8.7 now reads section 8.8 item 3 the other way. The plan is the later and stricter reading, so no change is needed. |

## New findings

| ID | Severity | Label | Where | Finding | Fix |
| --- | --- | --- | --- | --- | --- |
| R3-M1 | material | VERIFIED | plan section 16 line 1091; Closure Readiness line 1105; history (b) line 296; PR body "Verification" | R2-M1/S2 fix was not applied. The row is unchanged, yet the PR body says "the wrongly `PARTIAL` plan-0.8.6 row is now `PASS`, citing the round-5 D6 records", and Closure Readiness says "one row is `PARTIAL` (the review record of the closure candidate)". The manifest at head has **two** `PARTIAL` rows (lines 1091 and 1095), so the Closure Readiness count and the PR body are both false. | Edit line 1091: cite `d6-tier2-review-5-2026-10-13.md` and `d6-security-review-5-2026-10-13.md`, tested commit `27d58b74`, Result `PASS`, limitation "the only later change, `27d58b74..0021fd90`, records the approval (Status, both Approver cells, one history sentence) and is not reviewed". Keep the round-4 row as superseded. Then the Closure Readiness line and PR body become true. |
| R3-N1 | non-material | VERIFIED | section 7.6 row, line 574, `Verified` column | The column still reads `Yes (static)` while effective maturity is `Coded` because EG3 is `PENDING`. Declared, Reconciled and Running are `N/A`, so a `Yes` in `Verified` reads as a proved state. | Change the cell to `Proposed (static); EG3 PENDING` or `No`. |
| R3-N2 | non-material | VERIFIED | history (b), line 296 | The new parenthetical reads "(a row whose evidence is not fully in the repository is `PARTIAL`, which is the review record of the closure candidate)". It is garbled and, with R3-M1 unfixed, wrong. | After the R3-M1 fix, say "(the one `PARTIAL` row is the review record of the closure candidate)". |
| R3-N3 | non-material | VERIFIED | EG3 Result cell, line 971 | `PENDING` followed by a parenthetical. The standard's template (line 548) lists only `PENDING` / `PASS` / `FAIL` / `BLOCKED`. The token is first and in backticks, and neither plan lint checks Result values (both pass). Acceptable as written; a future Result-vocabulary lint (security S5) should allow trailing text or the reason should move to the Evidence cell. | None required. |

## Other attacks (no defect)

1. **Scope.** `git diff --name-only 61da3788 HEAD`: the plan plus the two round-2 records (added in `fc759b72`). Plan hunks at lines 285 (history), 571 (7.6), 968 (EG3), 1018 (section 15), 1079-1107 (section 16, Closure Readiness). Section 8 spans lines 576-895; no hunk falls in it, so section 8.1 is unchanged. No change to `AGENTS.md`, ODs, lf-wording files, scripts or workflows. `git diff --check` clean. The only non-ASCII code point in added lines is U+00A7.
2. **Stale-claim grep.** `EG1-EG6`, `Verified (static)`, `PENDING`, `met`, `#619`: every hit agrees with EG3 `PENDING` and `Coded`, except R3-N1. Line 88 and 359 "met" refer to the O48 prerequisite, unrelated.
3. **PR body honesty.** Lint passes, but the body states a fix that is not in the diff (R3-M1). It correctly says Tier 2 round 3 and a fresh security pass are owed, and that the control against an early merge is procedural.

## Commands run (read-only)

`git -C vp-ac1-087 rev-parse HEAD`; `git log 58546546..HEAD`; `git diff 61da3788 HEAD -- docs/agent-contract-consolidation-plan.md`; `git diff --name-only 61da3788 HEAD` and `58546546 HEAD`; `git diff --check`; `git diff 27d58b74 0021fd90`; `git log --diff-filter=A` on `lf-wording-5.md`; `git log -1 64b7ec95`; `gh pr view 606 --json commits`; `gh pr view 620 --json body,headRefOid,isDraft,state`; grep of the plan, the `d6-*-review-5`, `d7r-*` and closure records; `python scripts/lint-pr-governance.py --root . <body>` (passed); `python scripts/check-agent-contract.py` (passed); `python scripts/check-build-phase-adapters.py --strict` (PASS); `python scripts/lint-plan-template.py` and `lint-plan-integrity.py` on the plan (passed); `python -m pytest -q tests/test_build_phase_adapters.py tests/test_check_agent_contract.py tests/test_lint_pr_governance.py` (237 passed).

## Failure proof

I attacked the claimed R2-M1/S2 fix by reading the row at head instead of trusting the PR body: line 1091 still says `PARTIAL` and `UNKNOWN`, and the delta never touches it. Counting `PARTIAL` cells in section 16 gives two, against the Closure Readiness claim of one. That attack succeeded (R3-M1). Attacks on EG3 consistency, the d7r wording, the `55f57eda` cell, commit `64b7ec95` and scope failed to find a defect.

## Scope boundary and limitations

This is a targeted Tier 2 review of the round-3 delta and whole-file consistency. It is not the security pass, which is still owed on this head. I did not re-judge EG1-EG6 content, re-run `d4-report.py`, the D6 mutations or the rollback, or verify any owner quotation. Reviewer models in cited records are self-reported. No cluster, credential, secret or tenant data was used. I did not edit the plan, stage, commit, push or merge; this file is the only file I wrote, and it is not staged.
