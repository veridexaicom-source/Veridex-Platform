# AC-1 plan 0.8.7: Tier 2 review, round 5 (targeted delta)

| Field | Value |
| --- | --- |
| Role | Independent Tier 2 review agent (reviewer, not author) |
| Model id | claude-opus-5-5 |
| Author of the change | claude-sonnet-5-5 (Builder); this review is in a separate session and on a different model (independence tier 2) |
| Target identity | Draft PR #620, branch head commit `2f64b93968951ad5bdc66c3fc0525f4c71b38c9b`, file `docs/agent-contract-consolidation-plan.md`; delta `git diff d0a4ff28 2f64b939 -- docs/agent-contract-consolidation-plan.md` |
| Reviewed head commit | `2f64b93968951ad5bdc66c3fc0525f4c71b38c9b` |
| Date | 2026-10-13 (local, -04:00) |
| UTC window | 2026-10-14T01:04Z to 2026-10-14T01:10Z |
| Scope boundary | Delta only (`d0a4ff28..2f64b939` on the plan) plus the PR body claims about it. Not the security pass. Earlier text is covered by `plan087-tier2-review-4-2026-10-13.md` at `d0a4ff28`. |

## Verdict

**Result: APPROVE WITH NON-MATERIAL FINDINGS**, bound to commit `2f64b93968951ad5bdc66c3fc0525f4c71b38c9b` only. No material finding.

## What was checked

- Delta content (`VERIFIED`, word-diff): the plan changes are exactly intents (a) to (e). No change to section 8, the ODs, section 15, `AGENTS.md`, the ledger or scripts. The only other files changed since `d0a4ff28` are the two round-4 review records.
- Clause in four places (`VERIFIED`, grep "later plan revision"): section 15 row (line 1023, already present at `d0a4ff28`), EG3 Result cell (973), history (c) (308), Closure Readiness (1103). Wording is consistent, except N-1.
- Section 16 Result column (`VERIFIED`): exactly 3 rows `PARTIAL` (closure candidate, its review record, `citation-audit.md`); no row `PENDING`. History (b), Closure Readiness and the PR body all say three. No leftover "two rows".
- Citation-audit row limitation (`VERIFIED`): `git diff --stat ec3683a7 b6aff91d` shows `citation-audit.md`, `d4-report.py` and the `temporal-worker-service-plan.md` line changed after the Tier 2 APPROVE; `citation-audit.md` line 49 labels that citation "historical or immutable record". Matches the closure candidate's F-1 text.
- PR body claims (`VERIFIED`): each bullet about the delta matches the diff. "All pass at this head" is true (commands below).
- Linters and tests all pass at this head.

## Findings

| ID | Material | Label | Where | Finding | Fix |
| --- | --- | --- | --- | --- | --- |
| N-1 | No | `VERIFIED` | Section 13, EG3 Result cell | "it can become `PASS` and then only in a later plan revision ..." is ungrammatical and, unlike the other three places, does not name the owner's approval of the exception as the first condition. "Held by the section 15 exception" implies it, so the meaning survives. | "it can become `PASS` only after the owner approves that exception by name in a ledger row, and then only in a later plan revision ..." |
| N-2 | No | `VERIFIED` | Section 16, plan-0.8.6 row | "one four-sentence history passage": the text changed by `27d58b74..0021fd90` has three sentences ("The owner approved ...", "Status is `APPROVED`.", "It is recorded ...; D6 does not merge ..."). The fourth sentence on the diff line ("No wording of ... changes.") is unchanged. | Say "three-sentence". |
| N-3 | No | `VERIFIED` | Note under the section 16 table | "a cell with a bare SHA names the head that its review record states" is false for bare-SHA cells that are `main` commits or have no review record (`carry-over-check.md` and `citation-audit.md` at `b6aff91d`, ledger rows `696a785a` and `cc09f9f7`, the CI row). Also a comma splice. | "A bare SHA is either a reviewed head or a `main` commit; where a review record exists, it states which head it reviewed." |
| N-4 | No | `VERIFIED` | Section 16, `carry-over-check.md` row (outside the delta, pre-existing) | Limitation says "regenerated after the Tier 2 approval (finding F-1)", but `carry-over-check.md` did not change between `ec3683a7` and `b6aff91d`. Its `PASS` is correct; the note is wrong. | Drop that clause, or say it was re-run and matched. |
| N-5 | No | `VERIFIED` | PR body, Verification, round-3 bullet | "Addressed in this head" now reads as `2f64b939`; it meant `d0a4ff28`. | Say "in `d0a4ff28`". |

Still open from round 4 (not re-checked, carried by the PR body): SR3-4 (Approver cells do not mention 0.8.7) and N3 (section 15 sentence a little elliptical).

## Failure proof (attacks)

- Attack: look for unreported edits in the delta. Word-diff porcelain of `d0a4ff28..HEAD`: only (a)-(e). Failed to find extra change.
- Attack: find a `PENDING` or a fourth `PARTIAL` in section 16, or a stale "two rows". Failed: 3 `PARTIAL`, 0 `PENDING`, no "two rows".
- Attack: find any place claiming EG3 `PASS` or AC-1 `Verified`. Failed: section 7.6 says `Coded` (Verified "proposed, not claimed"), Readiness `OPEN`, every EG3 mention says `PENDING`; the closure candidate's "EG3 as met" is labelled as the candidate's proposal.
- Attack: check the author's sentence and SHA claims against Git. Succeeded in small ways only: N-2 (count is 3, not 4), N-3 (bare-SHA rule not true for every row), N-4 (carry-over-check was not regenerated).
- Attack: could an owner reading only the PR body or one section misjudge EG3 or AC-1? PR body: no (EG3 `PENDING`, three `PARTIAL`, plan `OPEN`, no verdict). EG3 cell alone: weakest place (N-1), but it still says `PENDING` and names the exception. No reading leads to `PASS` or closure.

## Commands (run in `c:\Users\Daniel\Documents\vp-ac1-087`, head `2f64b939`)

- `git diff d0a4ff28 HEAD -- docs/agent-contract-consolidation-plan.md` (also `--word-diff=porcelain`)
- `git diff --word-diff=plain 27d58b74 0021fd90 -- docs/agent-contract-consolidation-plan.md`
- `git diff --stat ec3683a7 b6aff91d -- docs/evidence/agent-contract-ac-1/ "docs/Engineering Documents/temporal-worker-service-plan.md"`
- `gh pr view 620 --json body,headRefOid,isDraft` (head matches, draft true)
- `python scripts/check-agent-contract.py`: passed
- `python scripts/check-build-phase-adapters.py --strict`: PASS
- `python scripts/lint-plan-template.py docs/agent-contract-consolidation-plan.md`: passed
- `python scripts/lint-plan-integrity.py docs/agent-contract-consolidation-plan.md`: passed
- `python scripts/lint-pr-governance.py --root . <PR body file>`: passed
- `python -m pytest -q tests/test_build_phase_adapters.py tests/test_check_agent_contract.py tests/test_lint_pr_governance.py`: 237 passed

## Limitations

- Delta-only review; text outside the delta is relied on from round 4. Not a security pass.
- Linters do not check Status, Result vocabulary or approval claims (security S5), so passing linters does not prove the cells are right; the cells were checked by hand.
- This review approves nothing for the owner; approving 0.8.7 and any ledger row is the owner's decision.
