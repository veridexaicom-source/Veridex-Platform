# Tier 2 review 4 (targeted): AC-1 plan 0.8.7 DRAFT, PR #620

| Field | Value |
| --- | --- |
| Role | Tier 2 review agent (independent, read-only; not the author) |
| Model | claude-opus-5-5 |
| Author of the change | claude-sonnet-5-5 (independent by model and by separate session) |
| Target identity | PR #620, `docs/agent-contract-consolidation-plan.md` revision 0.8.7 `DRAFT`, base `origin/main` `58546546` |
| Reviewed head commit | `d0a4ff28ec4809303a576920a59a829b8611c47f` (PR head matches, `gh pr view 620`) |
| Delta reviewed | `0352a68e..d0a4ff28` on the plan, plus whole-file consistency of the 0.8.7 claims and the PR body |
| Date | 2026-10-13 (local); UTC window 2026-10-14T00:58Z to 2026-10-14T01:05Z |
| Result (verdict) | **APPROVE WITH NON-MATERIAL FINDINGS**, bound to `d0a4ff28` |

## Prior findings closure

| ID | Status | Evidence (VERIFIED at `d0a4ff28`) |
| --- | --- | --- |
| R3-M1 / SR2-1 | Closed | Plan line 1092: cites `d6-tier2-review-5` and `d6-security-review-5`, tested commit `27d58b74` (reviewed head), Result `PASS`, limitation names `27d58b74..0021fd90` as approval-only. Both records give "Verdict, plan 0.8.6 wording: APPROVE WITH NON-MATERIAL FINDINGS, bound to `27d58b74`" (delta `52ad3432..27d58b74`). `git diff 27d58b74 0021fd90` is one file, +10/-6: both Status cells, both Approver cells, one history sentence. `0021fd90` is on `origin/main`. Section 16 now has exactly two `PARTIAL` rows (1095, 1096) and no `PENDING`; history (b), Closure Readiness and the PR body all say two. |
| R3-N1 | Closed | Section 7.6 Verified column reads "No (proposed, not claimed: EG3 `PENDING`)"; effective maturity `Coded`. Agrees with EG3 `PENDING`, section 15, history (e), Closure Readiness and the PR body. |
| R3-N2 | Closed | History (b) parenthetical now names both `PARTIAL` rows and why. |
| SR2-2 | Closed, with N2 | The note no longer claims every cell is a `main` commit. |
| SR2-3 | Partly closed (N1) | Section 15 row now says EG3 changes only in a later, independently reviewed plan revision citing the owner's row. History (c), Closure Readiness and the PR body do not carry that clause. |
| SR2-4 | Closed | Closure-candidate row Result is `PARTIAL`, limitation "a candidate, not an accepted closure record or a verdict". |

## New findings

| ID | Material | Label | Where | Finding | Fix |
| --- | --- | --- | --- | --- | --- |
| N1 | No | VERIFIED | History (c) line ~306; Closure Readiness line 1102; PR body "Independent review" ("this is what releases EG3") | These say EG3 stays `PENDING` "until the owner approves" the exception. Only the section 15 row adds "and then only in a later plan revision that cites that row and is itself independently reviewed". An owner reading only the PR body could think the ledger row alone flips EG3. Not material: the section 15 row is the stricter text, and EG3's cell cannot change without a plan edit anyway. | Add the same clause to history (c), Closure Readiness and the PR body. |
| N2 | No | VERIFIED | Note after the section 16 table, line 1098 | "as each cell states" overclaims: many cells give a bare SHA with no label (for example `6d77f028`, `70033b97`, `9c95c335`, `b27b8bb5`, `ad049350`, `696a785a`). | Drop "as each cell states", or say "the review record states which". |
| N3 | No | VERIFIED | Section 15 row, line 1022 | "stays `PENDING` until …, and then only in a later plan revision …" is elliptical (the verb for "then" is implied). It reads correctly in context. | Optional: "…; EG3 becomes `PASS` only in a later plan revision that …". |
| N4 | No | VERIFIED | Line 1092, Method cell | Method says "diff of 0.8.5 to 0.8.6", but the cited `-5` records cover only `52ad3432..27d58b74`. The parenthetical in the Artifact cell discloses that the `-4` records cover the earlier part, so nothing is hidden. | Optional: "delta `52ad3432..27d58b74` (with the `-4` records for 0.8.5 to `52ad3432`)". |

## Failure proof (what I attacked)

- Re-read the claimed R3-M1 row at head instead of trusting the PR body or history: the fix is present (attack failed).
- Counted `PARTIAL` and `PENDING` in section 16 (lines 1058-1099): 2 and 0. Counted against every place that states the count: all say two (attack failed).
- Checked the `27d58b74..0021fd90` claim by diff and ancestry: accurate (attack failed).
- Grepped the whole plan for `PASS`, `Verified`, `met`, `one row`, `EG3`: no statement claims EG3 passes or the capability is `Verified`; line 495 "one row" is section 8 text, unrelated (attack failed).
- Looked for a release path an owner could misread from the PR body alone: found N1 (non-material).
- Scope: `git diff --name-only origin/main...HEAD` lists the plan and five `plan087-*` records only. Plan hunks do not touch section 8 (lines 577-896). No `AGENTS.md`, OD or lf-wording change (attack failed).
- Next free ledger ID: last row on `origin/main` is O53, so O54 in the PR body is right.

## Commands (all at `d0a4ff28`, worktree `vp-ac1-087`)

- `git diff 0352a68e HEAD -- docs/agent-contract-consolidation-plan.md`; `git diff origin/main...HEAD`; `git diff 27d58b74 0021fd90`; `git merge-base --is-ancestor 0021fd90 origin/main`
- `gh pr view 620 --json body,headRefOid`
- `python scripts/check-agent-contract.py`: passed
- `python scripts/check-build-phase-adapters.py --strict`: PASS
- `python scripts/lint-plan-template.py docs/agent-contract-consolidation-plan.md`: passed
- `python scripts/lint-plan-integrity.py docs/agent-contract-consolidation-plan.md`: passed
- `python scripts/lint-pr-governance.py --root . <PR body file>`: passed
- `pytest -q tests/test_build_phase_adapters.py tests/test_check_agent_contract.py tests/test_lint_pr_governance.py`: 237 passed

## Scope boundary and limitations

- Included: the `0352a68e..d0a4ff28` plan delta, whole-file consistency of the 0.8.7 claims, the PR body, and the cited D6 review-5 records.
- Excluded: this is not the security-specialist pass, which is still owed for this head. I did not re-derive EG1-EG6 results, the D4 counts or the D6 hashes. No cluster, credential or ledger access.
- Limitation: the verdict is bound to `d0a4ff28` only; any later commit needs a new review. Approval of 0.8.7 and the section 15 exception remain the owner's decisions.
