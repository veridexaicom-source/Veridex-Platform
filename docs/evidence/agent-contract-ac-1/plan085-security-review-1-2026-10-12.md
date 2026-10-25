# Plan 0.8.5 targeted security-specialist re-review 1 (PR #609)

| Field | Value |
| --- | --- |
| Artifact reviewed | PR #609, `AGENT-CONTRACT-PLAN` revision 0.8.5 (DRAFT) and `lf-wording-5.md`; scope `git diff 91a4201e 79994eec` only |
| Head reviewed | `79994eec7a6b5b83c3ca5ac6a8f3e8bc37d4fb06` (base `ec3e95fc`) |
| Reviewer | Independent security-specialist reviewer, Claude Opus 5.5 (independence tier 2: a different model from the author, Claude Sonnet 5.5) |
| Date | 2026-10-12 |
| Verdict | **APPROVE**, bound to head `79994eec`. No high or medium findings; A1 is closed; three low findings (L1 to L3) |
| Recorded by | The builder session, transcribed from the reviewer's hand-back. The reviewer wrote no repository file; scratch work was in a scratch git repository |
| Owner's acceptance gate | Low findings only means approve and record as residuals (owner message, 2026-10-12) |

## Scope checked (reviewer-verified)

- `git diff 91a4201e 79994eec` touches only the plan, the renamed wording file and two review records.
- `git diff ec3e95fc 79994eec` leaves `AGENTS.md`, `.github/CODEOWNERS` and `scripts/` untouched; nothing changes behavior today.
- All hunks of `lf-wording-4.md` and `lf-wording-5.md` applied to scratch copies of `AGENTS.md` at `ec3e95fc`: all six `before` blocks appear exactly once; the two results differ only in the two anchor phrases.
- Other changes are header text only. In the plan, the Invariant 3 ADR clause was narrowed to match LF-19 (the A5 fix), which adds no permission.

## Scenario results (reviewer)

| # | Scenario | Result |
| --- | --- | --- |
| 1 | Moving the anchor | Rewording, moving, or delete-and-re-add with different wording: "first added" plus "a later rewording does not move that commit" pins the anchor; a slightly different later definition cannot take over without contradicting "first". Revert-and-reland: the anchor stays at the original commit; rows added meanwhile need (a) to (c) and records count as open (fails closed). An earlier anchor only makes more records open and grandfathers fewer rows (safe direction) |
| 2 | Decidability with git | `git log --reverse -G'open.risk' -- AGENTS.md` found the squash commit even though it also added other files. `-S` with the current text, or a shallow clone, returned the later re-add commit: an operator error, not a wording defect (L1) |
| 3 | Weakening against 0.8.4 | None. "to `AGENTS.md`" narrows the anchor; no new reading gives permission |
| 4 | Behavior today | No change |

## Findings (all low)

| ID | Location | Defect | Attack | Treatment |
| --- | --- | --- | --- | --- |
| L1 | LF-15, LF-18; EG6 | The anchor is defined in words, not by SHA; a naive `-S` on the current text or a shallow clone finds a later commit | Simulated: `-S` and `--depth 1` both returned the later commit, which grandfathers more rows and closes records it should not | Residual; record the anchor SHA after D7 merges, because the row cannot hold its own merge SHA |
| L2 | same | With a non-squash merge, "first added" is the branch commit and "before" is unclear for rows added in parallel | Reasoned from git ancestry | Residual; the anchor moves earlier, which fails closed; or squash-merge D7 |
| L3 | OD-11 (a) to (c) | The D7 ledger row is added in the anchor commit, not before it, so it must itself meet (c) and carry the owner's dated quote (already true in 0.8.4) | Reading of the text | One added EG6 check |

## Disposition

L1 and L2 are recorded as low residuals in plan 0.8.5 section 15 (with the Tier 2 finding B1, which is the same first-parent point). L3 is added as a check in EG6. No wording change.
