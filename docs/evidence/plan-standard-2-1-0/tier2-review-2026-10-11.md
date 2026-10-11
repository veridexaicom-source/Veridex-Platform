# Tier 2 adversarial review: plan standard 2.1.0 (PR #600)

- Reviewer: fresh independent Tier 2 reviewer, model claude-opus-5-5 (builder: claude-sonnet-5-5)
- Candidate: branch `docs/plan-standard-2-1-0`, exact SHA `945ef017`, base `origin/main` `5f0eedd3`
- Date: 2026-10-11
- Iterations: 5 of the Section 9 default of 5 (the reviewer counted each attack area as an iteration)
- Verdict: **BLOCKED**, `BLOCKED_FINDINGS` (three material findings; no cap exhaustion with unresolved findings, since the builder fixes them)
- Context: #600 is the reduced redesign of the withdrawn #599; whether it carries #599's iteration count is an open owner question (see `review-cap-note-2026-10-11.md`).

## Baseline (reproduced)

235 tests pass in the reviewer's run; adapter checker PASS and pins match; linters over 380 tracked docs unchanged versus main (7 existing subdirectory docs already fail the template lint on main); the three top-level docs pass all linters.

## Material findings

| ID | Finding |
| --- | --- |
| R1 | `--diff-filter=AMR` makes a pure, unchanged move (R100) of a historical plan fail the template lint (for example the O42 archive move), contradicting Section 1's rule against reformatting historical plans. No test covered a pure rename. |
| R2 | The cumulative count is under-defined: it does not say whether a split or redesign starts a new count; whether builder self-check and independent review share one count; and `docs/build-workflow.md` step 7 required `BLOCKED_REVIEW_CAP` and split/escalation at every cap although stop codes belong to the Agent-Team profile. |
| R3 | Section 13.1 bullets conflict (first revision after a later version is ACTIVE vs. a review continuing under the old cap) and the ACTIVE trigger is undefined; packets not yet approved when a later version takes effect are not covered. |

## Non-material

Tier A list omitted cluster-scoped deletions and the operating contract reference had no path; impact-based Tier A rebuttal not explicitly excluded; `BLOCKED_FINDINGS` row said "before any cap" and Section 18 did not mention it; test 1 was static and test 2 depended on the ambient `diff.renames`; renamed new plans skip `--require-canonical` (pre-existing); 11-iteration Tier A and veridex-gate caps exceed CLAUDE.md Section 14's five (pre-existing).

## Builder fixes (commit following this record)

R1: `changed` now uses `-M100% --diff-filter=AM` (exact moves are skipped; renamed-and-edited files are linted); tests run the real git scenario for both cases with a pinned `diff.renames`. R2: Section 9 defines separate builder and review counts and the effect of a recorded split or redesign; step 7 no longer adds rules. R3: 13.1 keys off the Effective date, orders the two bullets, and covers unapproved packets and a carried count at or above the new cap. Non-material wording and test items closed.

These fixes have not been re-reviewed.

## Correction (appended after the re-review)

The claim above that R1 was fixed by `-M100%` was wrong for the case this review itself cited: the O42 archive move was R098 (a move plus a superseded banner), and `-M100%` still linted it. Also, a review that uses the whole cap and ends with material findings is a cap stop, not a plain `BLOCKED_FINDINGS`; the label above is superseded by `tier2-review-2-2026-10-11.md` and the cap note.
