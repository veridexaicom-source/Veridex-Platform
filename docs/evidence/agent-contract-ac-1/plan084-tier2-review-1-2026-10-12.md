# Plan 0.8.4 Tier 2 adversarial plan review 1 (PR #609, final round)

| Field | Value |
| --- | --- |
| Artifact reviewed | PR #609, `AGENT-CONTRACT-PLAN` revision 0.8.4 (DRAFT) and `lf-wording-4.md` |
| Head reviewed | `91a4201e203d6a61fa899df50127945d472a4b8f` (base `ec3e95fc`) |
| Reviewer | Independent Tier 2 adversarial plan reviewer, Claude Opus 5.5 (independence tier 2: a different model from the author, Claude Sonnet 5.5) |
| Date | 2026-10-12 |
| Verdict | **REQUEST CHANGES**, bound to head `91a4201e`: one medium finding (A1), all others low. Fixing A1 is a one-phrase change in LF-15 and LF-18, mirrored in OD-3 and OD-11; only those hunks need re-review |
| Recorded by | The builder session, transcribed from the reviewer's hand-back. The reviewer wrote no repository file |
| Owner's acceptance gate | A high or medium finding is fixed and only the changed hunks re-reviewed; low findings only means approve and record as residuals (owner message, 2026-10-12) |

## Findings

| ID | Severity | Location | Defect | Failure scenario |
| --- | --- | --- | --- | --- |
| A1 | **medium** | `lf-wording-4.md` LF-15 and LF-18; plan OD-3 and OD-11 | The cut-off "the earliest `main` commit that contains this sentence" does not name a file, and it moves when the sentence is reworded | (1) The LF-15 sentence already sits word for word in the plan's OD-3 and in `lf-wording-4.md`, and both merge with #609 before D7; read literally the cut-off is the #609 merge, not the D7 merge the residual row and the inventory intend. (2) Fail-open: a later contract revision rewords the grandfather sentence, so every row added between D7 and that revision becomes "added before" the cut-off and is binding at rank 2 in its current text, including rows that failed (a) to (c) or were edited; the same move turns open-risk incident records into non-open ones |
| A2 | low | LF-15 | "Added to `main`" leaves out incident records on an open branch or pull request | In a new session, a record on an unmerged branch is not an open risk, so a write to that system can proceed as an owner-authorized test; rule (2) still requires the owner's scoped message |
| A3 | low | LF-18 | "A later edit to a row's text ends its standing" also catches typo fixes and table reformats; adding one column voids every row | Nine past commits edited existing O-rows; recoverable by a superseding row with a fresh owner quote |
| A4 | low | LF-18 | The sentence lists Sections 4, 8, 9, 12 and 16; the Glossary lists 4, 8, 9, 12, 14 and 15 | A binding row could stand in for the Section 15 "asking first" approval |
| A5 | low | plan D7 row; Invariant 3; manifest; `lf-wording-4.md` | Stale text: the D7 dependency says "as revised in 0.8.3"; Invariant 3 keeps the broad ADR clause LF-19 narrowed; a manifest row says "re-review of the 0.8.3 wording"; `lf-wording-4.md` cites `lf-wording-2.md`, which is not in the repository, and says "0.8.0-0.8.3" | Evidence drift; no behavior impact |

## Attacks that held (reviewer)

- "Decision table": exactly one table has Decision and "Decided by" columns (`gate-ledger.md` line 219).
- Clause (b) with a superseding row fits the convention stated at ledger line 6.
- Bare-assent exclusions match rule (2).
- A commit that only reformats does not move the "earliest" anchor; only a reworded sentence does, which is A1.

## Status of the 0.8.3 findings (reviewer)

N1 closed. N2 closed, but its fix introduced A1. N3 closed with a residual. N4, N6, N7 closed (small A5 leftovers). N5 closed for the ranking test; Invariant 3's ADR clause still broad (A5). N8 accepted. S1 closed. S2 closed subject to A1 and A2. S3 closed in wording, the CI check is a residual. S4 closed apart from A4. S5, S7, S8 closed. S6 recorded as a residual. Wording-unfixable limits (shared account, unauthenticated quotations, no append-only CI check) are recorded as residuals.

## Checks run (reviewer-reported)

- Hunk script: 6 before/after pairs; each `before` appears exactly once in `AGENTS.md` at `ec3e95fc`; no hunks overlap; each `after` appears once in the result.
- Plan OD-3 rule (3) equals the LF-15 text; OD-11 clauses (a) to (c) are verbatim; remaining sentences match except "this contract/sentence" against "the contract/OD-11 sentence".
- `lf-wording-2.md` and `lf-wording-3.md` appear only in history and in the `lf-wording-4.md` preamble.
- Manifest: 25 rows, all 14 columns.
- `lint-plan-template.py` and `lint-plan-integrity.py` pass on the plan and repository-wide.
- `git diff --stat` shows no change to `AGENTS.md`, `.github/CODEOWNERS` or `scripts/`.

## Disposition

A1 is closed in plan 0.8.5 and `lf-wording-5.md` ("the `main` commit that first added this rule to `AGENTS.md`; a later rewording does not move that commit"). A5 is corrected. A2, A3 and A4 are recorded as low residuals in plan section 15. Only the changed hunks need re-review.
