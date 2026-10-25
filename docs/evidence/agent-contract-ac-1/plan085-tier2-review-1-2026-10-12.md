# Plan 0.8.5 targeted Tier 2 re-review 1 (PR #609)

| Field | Value |
| --- | --- |
| Artifact reviewed | PR #609, `AGENT-CONTRACT-PLAN` revision 0.8.5 (DRAFT) and `lf-wording-5.md`; scope `git diff 91a4201e 79994eec` only |
| Head reviewed | `79994eec7a6b5b83c3ca5ac6a8f3e8bc37d4fb06` (base `ec3e95fc`) |
| Reviewer | Independent Tier 2 reviewer, Claude Opus 5.5 (independence tier 2: a different model from the author, Claude Sonnet 5.5) |
| Date | 2026-10-12 |
| Verdict | **APPROVE**, bound to head `79994eec`. Finding A1 is closed; one low finding (B1) |
| Recorded by | The builder session, transcribed from the reviewer's hand-back. The reviewer wrote no repository file |
| Owner's acceptance gate | Low findings only means approve and record as residuals (owner message, 2026-10-12) |

## A1 status: closed

Both anchors name a file (`AGENTS.md`) and say "first added", and both say a later rewording does not move the commit. `git log -S'open risk' origin/main -- AGENTS.md` and `-S'binds this contract'` are both empty, so no earlier copy of either rule can capture the anchor. The plan and the old `lf-wording-*.md` files never count because the anchor is tied to `AGENTS.md`.

## Attacks on the new phrase (reviewer)

| Attack | Result |
| --- | --- |
| Rule later moved to another file | Holds: "added to `AGENTS.md`" is a historical fact `git log` can still decide |
| Rule split or reworded | Holds: "first added" plus "rewording does not move it" |
| Rule deleted and re-added, or D7 reverted then relanded | Fails closed: rows and records added in the gap fall after the cut-off and must meet (a) to (c) or count as open |
| D7 merged together with other content | Fails closed: a row or record added in the D7 merge is "in", not "before" |
| Merge commit instead of squash | The one residual (B1) |

## Finding

| ID | Severity | Location | Defect | Scenario |
| --- | --- | --- | --- | --- |
| B1 | low | `lf-wording-5.md` LF-15 and LF-18 | "The `main` commit that first added" does not say first-parent; this repository merges with merge commits, so a plain `git log -- AGENTS.md` finds the D7 branch commit, not the merge commit | A row or record merged while the D7 PR is open falls between the branch commit and the merge; one reading puts it before the cut-off (as intended), the other after (fails closed) |

B1 is the V3 leftover. Either reading gives the intended design or fails closed; EG6 lists every commit between the base and D7 and the inventory names "the D7 merge commit".

## Checks run (reviewer-reported)

- `lf-wording-4.md` against `lf-wording-5.md`: the only wording changes are the A1 anchors in the LF-15 and LF-18 `after` blocks, the LF-15 description and one inventory line; the rest is header text. Every other block is byte-identical.
- Hunk script on `AGENTS.md` at `ec3e95fc`: 6 pairs; each `before` appears once and each `after` appears once in the result.
- Plan OD-3 rule (3) contains the LF-15 `after` text word for word; OD-11 matches LF-18 except "this" against "the", accepted earlier.
- `lf-wording-2`, `-3` and `-4` appear only in revision history; the D7 row, EG6, IIR and manifest cite `lf-wording-5.md`; the Invariant 3 ADR clause matches LF-19.
- Manifest: 27 rows, all 14 columns.
- `lint-plan-template.py` and `lint-plan-integrity.py` pass on the plan, on `lf-wording-5.md` and repository-wide.
- `git diff --stat ec3e95fc 79994eec -- AGENTS.md .github scripts` is empty.

## Disposition

B1 is recorded as a low residual in plan 0.8.5 section 15. No wording change.
