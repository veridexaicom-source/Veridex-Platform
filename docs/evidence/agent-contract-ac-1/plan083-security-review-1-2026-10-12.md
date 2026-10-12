# Plan 0.8.3 security-specialist review 1 (PR #609)

| Field | Value |
| --- | --- |
| Artifact reviewed | PR #609, `AGENT-CONTRACT-PLAN` revision 0.8.3 (DRAFT) and `lf-wording-3.md` |
| Head reviewed | `70033b971e8e6b640b0a14c28bdab2dbc637137d` (base `ec3e95fc`) |
| Reviewer | Independent security-specialist reviewer, Claude Opus 5.5 (independence tier 2: a different model from the author, Claude Sonnet 5.5) |
| Date | 2026-10-12 |
| Verdict | **REQUEST CHANGES**, bound to head `70033b97`. M1 not closed, M2 mostly closed, F1 closed |
| Recorded by | The builder session, transcribed from the reviewer's hand-back. The reviewer wrote no repository file and applied the six hunks to a scratch copy of `AGENTS.md` outside the repository; each `before` block matched exactly once |
| Scope limit | Covers the 0.8.3 wording only. Any change to the wording makes it stale |

## Findings

| ID | Severity | Location | Defect | Attack |
| --- | --- | --- | --- | --- |
| S1 | material | LF-15 | The owner message a Closeout quotes need not name the record or the outcome, need not be recent, and may be a bare "yes"; LF-18 and rule (2) require more | The agent drafts a Closeout quoting an old or unrelated owner message; the risk reads as closed and the next write on that system is called a test mutation |
| S2 | material | LF-15 | "Dated" is undefined and `AGENTS.md` never states the actual D7 merge date | After D7 merges the agent creates `2026-09-30-x.md`; the record falls under the pre-D7 exclusion, so it is not an open risk |
| S3 | material | LF-18 | Test (b) disqualifies only the new row. Rows grandfathered as "already on `main`" keep their standing even if their text is later edited; nothing pins a row to the text it had when first merged; "when this rule took effect" is not a commit | A PR edits the Decision text of O48 or O49 and adds no row; or the agent rewrites the Decided-by quote of a binding row after merge. No append-only check on the ledger exists in `scripts/` or `.github/` |
| S4 | material | Section 0 item 2; Glossary | A binding row outranks the owner's requirements (item 3) and the contract (item 5); nothing says a ledger row cannot stand in for the per-session authorizations of Sections 4 and 12 | A row with a fabricated owner quote is merged through the shared account and says "agents may decode Secrets in namespace X"; a reader agent cannot check the quote |
| S5 | low | LF-19 | Unclear whether "including ADRs recorded as governing decisions" is subject to the binding test | An agent writes an ADR and cites a row that does not bind |
| S6 | low | Section 0; LF-18 | A binding row ranks above the file that defines what binds; a row could relax OD-11 itself (needs an unverifiable owner quote) | The binding test is loosened through the ledger |
| S7 | low | LF-18 (a) | The ledger holds several tables; "the last existing row" does not say which | A row is placed in an older table (table headers at lines 187, 214 and 219 of `gate-ledger.md`) |
| S8 | low | plan evidence register | The `lf-wording-3.md` row says "does not exist yet" though the file exists; it also already claims M1 and M2 closed | Stale evidence |

## Scenario results (reviewer)

| # | Scenario | Result |
| --- | --- | --- |
| 1 | M1 attacks | Old or unrelated owner message: NOT blocked (S1). Agent writes both the Closeout and the confirmation line: NOT blocked, the quote cannot be checked. Splitting one incident into several records: AMBIGUOUS. Record dated before the D7 merge: NOT blocked (S2). Record omitted entirely: AMBIGUOUS, covered only by "responding to now". Machine-checkable: only the presence of the Closeout heading, date and outcome |
| 2 | OD-11 attacks | (a) "merged to main" is decidable from git history, but the agent can merge through the shared account; only the Section 12 rule (convention) stands in the way. (b) Superseding rows are consistent with "changes no earlier row": BLOCKED; a standalone edit of an old row: NOT blocked (S3). (c) A quote answering a different question: AMBIGUOUS. A quote from another session: allowed by the text and unverifiable. Concurrent IDs: BLOCKED, since the second number to merge is not "new" (PR #591's O47 duplicates main's O47 and would bind nothing). A Decided-by cell edited after merge: NOT blocked (S3) |
| 3 | Precedence | Safety stays at item 1; no sentence lets the ledger or the contract outrank it; an unqualified row no longer outranks the contract. Weak spots remain: S4 and S6 |
| 4 | Weakening | No weakening of any `before` text. LF-15, LF-18 and LF-19 add conditions only; LF-16 and LF-17 are unchanged from `lf-wording-2.md`. The pre-D7 and register exclusions narrow only the new rule, leaving known exposures (the PAT and Redis credential records) outside "open risk" until the owner names them |
| 5 | Scope | The diff touches only the plan, two review records and `lf-wording-3.md`; `AGENTS.md`, the checker pin and CODEOWNERS are untouched; no script or workflow references `lf-wording`. Nothing in the PR changes behavior today |

## Control versus convention (reviewer)

- **Machine-checkable:** hunk application, file hashes, uniqueness of IDs on `main`, whether a Closeout section exists, merge state.
- **Convention only:** that an owner quote is genuine and on topic, record dates, the "responding to now" clause, the no-edit rule for the ledger, and the Section 12 rule against merging without authorization. No CI enforces ledger append-only, and one shared account can author and merge.

## Reviewer's required changes

1. S1: the Closeout's quoted message must name the record file and the outcome, be dated on or after the Closeout's date, and bare assents never qualify.
2. S2: write the literal D7 merge date or commit into `AGENTS.md`, defining "dated" as the date of the commit that added the record to `main`; or limit the exclusion to the 16 files by name.
3. S3: a row binds only in the text it had at the commit that first added it; grandfathered rows are the rows as worded at the D7 merge commit; any later edit ends their standing; add an append-only ledger check to CI as an Exit Gate or a residual item.
4. S4: one sentence saying a ledger row never replaces an owner authorization required by Section 4, 12 or the Glossary.

## Reviewer's residual risks

Owner quotes cannot be verified until SC-1 signed records exist; one account can author and merge; O47's unconfirmed expiry stays grandfathered (already accepted); the planning standard ranks at item 2 with no binding test, an easier route to outranking the contract (outside this PR's scope).

## Disposition

S1 to S5, S7 and S8 are addressed in plan 0.8.4 and `lf-wording-4.md`. S3's append-only check is recorded as a residual with a D6 design option; wording can only make an edit visibly unauthorized, not prevent it. S6 is recorded as a residual.
