# Tier 2 plan review: DOC-GROUNDING-PLAN 0.8.0 (packet DG-2)

| Field | Value |
| --- | --- |
| Role | Tier 2 plan reviewer (independent; did not write the plan) |
| Model | claude-opus-5-5 (plan author: claude-sonnet-5-5) |
| Candidate | PR #617, head `ceb1099d081c503bff13197e2519f9285abe706d` (base `d9f079619ef58be82716dd6a4461abaad5fdd14f`) |
| Files reviewed | `docs/context7-doc-grounding-plan.md` (new) and 11 closed-packet records under `docs/evidence/research-grounding-dg-1/` |
| Date | 2026-10-13 |
| Verdict | **REQUEST CHANGES**, bound to `ceb1099d`: one high and four medium findings |

Recorded by the builder from the reviewer's returned report. The wording is condensed and the findings and verdict are unchanged. The addressed-in column was added by the builder for revision 0.8.1.

The plan matches ledger row O52 in direction: one CI rule, reading only the head tree, with no standing check, no freeze, no candidate or withdrawal rows, no Annex R and no merge-base logic. The insert-only command works as stated.

## Findings

| ID | Severity | Location | Finding | Addressed in 0.8.1 |
| --- | --- | --- | --- | --- |
| F1 | high | section 12 "Withdrawal"; section 14.2; D9 rollback | Post-activation rollback was "a reviewed revert of the activation pull request". D9 adds the activation ledger row, so a revert deletes it, which breaks the append-only rule of the `AGENTS.md` Governing Decisions. After a correct rollback the row stays forever, so a later re-flip passes CI without a new owner row. The section 15 residual rated this Low. | Rollback is now a forward pull request that touches no ledger row; the permanent-row limit is stated, rated Medium, and offered to the owner as a decision point with the optional withdrawal phrase. |
| F2 | medium | section 12 insert-only; D1 and D9 Effective date; section 2 | The plan never said what Effective-date text D1 and D9 write, and dropped 0.7.0's statement that 3.0.0 remains the version for packets until activation. A packet approved in the window would be retroactively governed. | Exact Effective-date text for D1 and for D9; the cited version in the window; the no-retroactivity statement inside the new standard section. |
| F3 | medium | section 12 gating; section 3.2; D1 | Several planned additions cannot be written insert-only behind a gating sentence: the Researcher role (a table row), the pre-approval research stage (a numbered lifecycle), evidence fields (existing table columns), and no precedence rule between old and new text. | Additions go in one new last section 22 and in the one capability pointer hunk; no existing table gains a row or column; a precedence statement sits inside section 22; the scaffold is unchanged. |
| F4 | medium | revision history "unchanged"; EG1; section 15; D1 paths; section 2 | Controls carried from 0.7.0 were dropped without record: (a) verified branch protection or a scoped exception before the D1 merge; (b) the conditional plan-linter script paths; (c) the explicit section 13.1 wording check; (d) the coordination row's timing and the reviewer's dated-quote check. | All four restored. |
| F5 | medium | closed-record paragraph; section 16 first row | "Six rounds" and "claude-sonnet-5-5 for rounds 1-5, claude-opus-5-5 for round 6" are wrong. The 0.4.0 pair was by `gpt-6-astra` (Tier 2) and an unidentified Codex subagent (security, Tier 1). Counting that pair and the six coordination rounds gives seven. | Corrected in both places. |
| F6 | low | section 12 CI rule | The parse was under-specified: heading case and fences, Version token form and comparison, token boundary, the decision-table location and cell split, and whether missing rows fail below version 4. | Full parse specification and added mutations. |
| F7 | low | section 12 | The rule applies to "4.0.0 or later" and rejects other Status words, which goes beyond the owner's wording "4.0.0". | Named as an explicit owner decision point. |
| F8 | low | section 12; D1 | `<3.0.0 base>` was ambiguous, and `AGENTS.md` had no insert-only check. | Base defined as the D1 pull request's merge base; same command on `AGENTS.md` must print nothing. |
| F9 | low | section 12 | "Deliberately not built: the candidate, activation and withdrawal row types" contradicted the activation row the design does build. | Reworded to the typed, blob-citing rows of 0.7.0. |
| F10 | low | D1 gate-test owner and proof class | D1 now has executable CI-rule tests, but its gate-test owner was a reviewer, and its proof class was `static`. | Independent Gate-Test Implementer for the rule's tests; EG1 proof class `unit`. |
| F11 | info | section 2; D9 | If another plan bumps the version during the window, D9's phrase changes. | D9 re-derives the version. |
| F12 | info | section 8.7 | The head has two commits after O52 merged; the iteration number needed a record. | Iteration record in the revision history and section 8.7. |

## Facts verified by the reviewer

- O52 is on `main` (added by `db8a1746`, a one-line ledger change), and the plan's base is current.
- The DG-2 count starts after O52 (O52 merged at 17:46:48Z; the first DG-2 commit is at 18:01:18Z).
- AC-1 deliverable 6 is merged and its CI run is green.
- The closed-record plan blob is `bfb57d319c288330ff420c03c13def0eac2e5f95`, and the 11 review records were copied unchanged.
- The capability plan is absent from `main` and present on the old branch.
- The standard's document control has exactly the rows Standard ID, Version, Status, Owner, Effective date, Supersedes and Change authority, so changing only Version, Status and Effective date is achievable.
- The insert-only command, tested on a scratch repository built from the real standard, lists removed bullet lines and changed rows and prints nothing for a pure addition.
- `classify-ci-changes.sh` routes `docs/**/*.md` (including the standard and the ledger) to the plan job, which runs `check-build-phase-adapters.py --strict`, so the rule runs on ledger-only and standard-only pull requests.
- The sections carried over from 0.7.0 are unchanged apart from the evidence paths (D2 to D8, EG2 to EG8, sections 1, 3.1, 3.3, 4, 5, 7, 8.1 to 8.6, 9, 10 and 11).
- The plan linters, `check-build-phase-adapters.py --strict` and `check-agent-contract.py` pass on a clean export of the head.

## Unverifiable by this review

- The owner's chat, so the 2026-10-13 coordination decisions that section 2 cites.
- Live branch-protection settings (not inspected by this reviewer).
- Whether a Tier A routing source maps Class L models (the `BLOCKED_ROUTING` precondition).
- Whether the capability plan's frozen pointer text is compatible with the gating rule (that plan is not on `main`).
- The future behaviour of the CI rule: nothing is built yet, so this review covers plan text only.
