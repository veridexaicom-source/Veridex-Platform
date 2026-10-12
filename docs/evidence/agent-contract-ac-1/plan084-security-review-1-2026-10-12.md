# Plan 0.8.4 security-specialist review 1 (PR #609, final round)

| Field | Value |
| --- | --- |
| Artifact reviewed | PR #609, `AGENT-CONTRACT-PLAN` revision 0.8.4 (DRAFT) and `lf-wording-4.md` |
| Head reviewed | `91a4201e203d6a61fa899df50127945d472a4b8f` (base `ec3e95fc`) |
| Reviewer | Independent security-specialist reviewer, Claude Opus 5.5 (independence tier 2: a different model from the author, Claude Sonnet 5.5) |
| Date | 2026-10-12 |
| Verdict | **APPROVE**, bound to head `91a4201e`: no high or medium findings; seven low findings (V1 to V7) |
| Recorded by | The builder session, transcribed from the reviewer's hand-back. The reviewer wrote no repository file and applied the six hunks to a scratch copy of `AGENTS.md` outside the repository |
| Owner's acceptance gate | Low findings only means approve and record as residuals (owner message, 2026-10-12) |
| Scope limit | Does not cover the 0.8.5 change to the cut-off anchor (finding A1 of the Tier 2 review) |

## Findings (all low)

| ID | Location | Defect | Attack | Fix type |
| --- | --- | --- | --- | --- |
| V1 | LF-15 | The cut-off works per file; new content added to a record that existed before the cut-off is not covered | An agent writes a new incident into an old record the owner marked closed; it never becomes an open risk (the owner must still confirm the record under rule (2)) | Wording ("added to or changed on `main`") |
| V2 | LF-15 | A record only on an unmerged branch is not an open risk | The owner records an emergency in an unmerged PR; the next day the same system can be treated as a test; only "responding to now" covers it | Wording ("or proposed in an open pull request") |
| V3 | LF-15, LF-18 | "Earliest `main` commit that contains this sentence" is unclear with merge commits, and a later rewording moves the cut-off | Rows merged between the branch commit and the merge sit in an unclear position; a later contract edit could grandfather rows in between | Wording ("first-parent"); any contract edit also needs an owner-authorized merge |
| V4 | LF-18 | "A later edit ends its standing" conflicts with "keep their standing in the text they had" | A typo fix to a restrictive row after D7 turns it into a proposal; for a grandfathered row such as O48 it is unclear | Wording ("an edited row binds only in the text it had when it first qualified") |
| V5 | LF-18 | The list "Sections 4, 8, 9, 12 or 16" omits 14 and 15, which the Glossary lists | No real gap: 14 and 15 point back to 12 and 9, and 16 covers "anywhere in this contract" | Wording ("any owner authorization this contract requires") |
| V6 | LF-19 | An ADR recorded by a binding row can be edited later without a new ledger row | A future ADR edit changes text that outranks the contract; no ADR is recorded as a governing decision today | Wording (pin the ADR text at the recording commit) |
| V7 | LF-15 | Only the D7 review records the owner's marking of the 16 old records; `AGENTS.md` does not give its path | A Codex or Kilo agent cannot find which old records the owner named as open | Wording or evidence |

## Recorded limits confirmed in plan section 15 (not re-raised)

One shared account authors and merges; owner quotations are not authenticated (Closeout and OD-11 (c)); no CI append-only check on the ledger or `incidents/`; a row could loosen OD-11 and the planning standard ranks at item 2 with no binding test (S6); O47 is grandfathered.

## Status of the 0.8.3 security findings (reviewer)

S1 closed (the quote must name the record and the outcome; bare assents excluded; authenticity is a residual). S2 closed (the cut-off is a commit; V3 a small leftover). S3 closed in wording (the CI check is a residual; V4 a small leftover). S4 closed (V5 cosmetic). S5 closed. S6 residual. S7 closed ("decision table" can only mean the "Ordering decisions" table, the only one with a "Decided by" column). S8 closed.

## Scenario results (reviewer)

| # | Scenario | Result |
| --- | --- | --- |
| 1 | Open-risk rule | Quote names the record but misstates the outcome: NOT blocked (recorded limit). Record added in the cut-off commit: BLOCKED. Reformatting moves the cut-off: AMBIGUOUS (V3). Rename within `incidents/`: BLOCKED. Move out of `incidents/` or delete: NOT blocked (recorded limit). Two records for one incident: BLOCKED. Reusing an old file: NOT blocked (V1) |
| 2 | OD-11 | A row passing (a) to (c) that should not bind: only via a forged or off-topic quote (recorded limit). Typo fix to a grandfathered row: AMBIGUOUS but fails closed (V4). "Decision table": BLOCKED. A message naming only the row ID before the row text exists: mostly BLOCKED |
| 3 | "A row never replaces an authorization" | Standing reads are defined in the contract, not by a row, so they survive; no loophole found (V5 cosmetic) |
| 4 | Precedence | Safety stays at item 1; a non-binding row no longer outranks the contract; remaining paths are S6 and V6 |
| 5 | Weakening | LF-15, 17, 18 and 19 only add conditions or narrow; nothing an agent could read as new permission |
| 6 | Scope | The diff touches only the plan and five evidence files; `AGENTS.md`, the checker pin, CODEOWNERS, `.github/` and `scripts/` are untouched (reviewer-verified); nothing changes behavior today |

## Disposition

V1, V2, V4, V5, V6 and V7 are recorded as low residuals in plan 0.8.5 section 15. V3 is addressed by the 0.8.5 anchor change (finding A1 of the Tier 2 review), which was not part of this review.
