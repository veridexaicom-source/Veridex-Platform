# Plan 0.8.3 Tier 2 adversarial plan review 1 (PR #609)

| Field | Value |
| --- | --- |
| Artifact reviewed | PR #609, `AGENT-CONTRACT-PLAN` revision 0.8.3 (DRAFT) and `lf-wording-3.md` |
| Head reviewed | `70033b971e8e6b640b0a14c28bdab2dbc637137d` (base `ec3e95fc`) |
| Reviewer | Independent Tier 2 adversarial plan reviewer, Claude Opus 5.5 (independence tier 2: a different model from the author, Claude Sonnet 5.5) |
| Date | 2026-10-12 |
| Verdict | **REQUEST CHANGES**, bound to head `70033b97`. All five target findings closed in substance; two new material wording defects (N1, N2); nothing blocking |
| Recorded by | The builder session, transcribed from the reviewer's hand-back. The reviewer wrote no repository file |
| Scope limit | Covers the 0.8.3 wording only. Any change to the wording makes it stale |

## Findings

| ID | Severity | Location | Defect | Failure scenario |
| --- | --- | --- | --- | --- |
| N1 | material | `lf-wording-3.md` LF-18; plan OD-11 clause (b) | "It does not change an earlier row" can mean "edits an earlier row's text" or "alters an earlier decision"; every superseding row alters an earlier decision | A later row that reverses an earlier one is argued to fail (b), becomes a proposal, and the reversed row stays in force; or the argument runs the other way |
| N2 | material | LF-15 ("D7 merge date") and LF-18 ("when this rule took effect") | `AGENTS.md` never defines "D7"; the rule names the same moment in two ways; a frozen file cannot hold a literal date; timezone and same-day precision are undefined | An agent in Codex or Kilo reads only `AGENTS.md` and cannot tell which incident records are covered; rule (3) then makes it stop on every incident-touching action (fails closed but blocks work) |
| N3 | low | LF-15 | The Closeout quotation need not name the record, unlike rule (2) and OD-11 (c); the quotation is agent-written; `incidents/` has no code owner; no residual row covers a forged Closeout quotation | The agent asks "ok to close these out?", the owner says "yes", and the agent quotes it to close several records |
| N4 | low | d7-security-review-1 disposition; plan EG6 | L4's real point was that the owner marks all 16 records before merge; that is not an EG6 pass criterion | D7 merges unmarked and two credential-exposure records stay "not open" |
| N5 | low | plan Invariant 3; Section 8.3 row 0 | Both still say a row ranks when "recorded or confirmed by the owner"; OD-11 and LF-19 now require (a), (b) and (c) | A row the owner wrote without quoting an interactive message ranks under Invariant 3 but not under OD-11 |
| N6 | low | LF-18 | "Keep their standing" does not say older rows "bind this contract" | Someone argues O1 to O50 fall out of rank 2 |
| N7 | low | plan evidence manifest | The `lf-wording-3.md` row says revision 0.8.0 and "does not exist yet" though the file is in the PR; a generic pending D7 review row sits beside the real ones | Stale evidence status |
| N8 | low | review records | L2 (semicolon readability) has no disposition; a row renumbered at rebase can lose the link required by (c), as in the O47 / PR #591 collision | Duplicate or renumbered ID fails closed but confuses |

## Checks run (reviewer-reported)

- Hunk script on LF text: 6 before/after pairs; each `before` appears exactly once in `AGENTS.md` at `origin/main`; no two hunks overlap; after applying all six, each `after` appears exactly once.
- OD-3 rule (3) in the plan (931 characters) is a verbatim suffix of the LF-15 `after` block. OD-11 clauses (a) to (c) appear verbatim in LF-18; the second sentence and the grandfather clause differ slightly, drift already accepted as F7.
- Incident inventory at `ec3e95fc` via `git ls-tree`: 16 records plus `README.md`; only `2026-09-18-provider-console-drill.md` has a `## Closeout` heading. The count of 16 is correct.
- `lint-plan-template.py` and `lint-plan-integrity.py` pass on the plan and repository-wide. All manifest rows have 14 columns.
- D, EG and OD identifiers are unchanged from base; LF-15 to LF-19 are newly listed in Section 8.3.
- Plan-standard conformance: status DRAFT, revision 0.8.3, history bullet and Approver note present; no maturity state skipped.
- No stale references to `lf-wording-2.md` or 0.8.2 outside history and approval text.

## Finding status (reviewer)

F1 closed by LF-19 (N5, N6 are leftovers). M1 closed in substance (N3 leftover weakness). M2 closed for branch rows, reused IDs and edited rows (N1 is a new ambiguity in clause (b)). F2 closed (N2 is a new definitional gap). F5 and L4: count fixed; owner marking not gated (N4).

## Reviewer's residual risks

OD-11 and the Closeout rule rest on quotations an agent can write; nothing checks them with one account and no required reviews. The owner's interactive confirmation of the 0.8.3 wording supports review but binds nothing before merge. A rebuilt D7 needs a new Tier 2 review and a new security pass.

## Disposition

N1 to N7 are addressed in plan 0.8.4 and `lf-wording-4.md`; N8's L2 part is accepted as is and the renumbering note is covered by OD-11 clause (a). See the plan's 0.8.4 history bullet.
