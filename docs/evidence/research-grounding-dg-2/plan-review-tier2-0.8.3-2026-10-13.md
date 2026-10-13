# Tier 2 plan review: DOC-GROUNDING-PLAN 0.8.3 (packet DG-2)

| Field | Value |
| --- | --- |
| Role | Tier 2 plan reviewer (independent; did not write the plan) |
| Model | claude-opus-5-5 (plan author: claude-sonnet-5-5) |
| Candidate | PR #617, head `e95616488967f6e2d4dc6b47d2e6cfd7d211bc55` (base `d9f079619ef58be82716dd6a4461abaad5fdd14f`) |
| Date | 2026-10-13 |
| Verdict | **REQUEST CHANGES**, bound to `e9561648`: two medium findings |

Recorded by the builder from the reviewer's returned report; wording condensed, findings and verdict unchanged. The "Addressed in 0.8.4" column was added by the builder. R1 to R11 and NR1 to NR10 were found present; the four checks pass at the head; the reviewer checked the spec against the real files by hand and ran no prototype.

## Findings

| ID | Severity | Finding | Addressed in 0.8.4 |
| --- | --- | --- | --- |
| T1 | medium | The R1 fix made the gating sentence "until then this section has no effect and the earlier sections apply unchanged", and the plan required the `AGENTS.md` paragraph to open with the same sentence. In `AGENTS.md`, "this section" would switch off the whole preamble section that holds the review-independence rule, and "the earlier sections" has no referent there. | The `AGENTS.md` paragraph has its own sentence ("until then this paragraph has no effect and the rest of this contract applies unchanged"); both exact texts are pinned in section 12 and EG1. |
| T2 | medium | "No table line may contain `\|`" applied to the whole ledger, so a later legitimate row with an escaped pipe would wedge every plan-route pull request, and a fresh activation row would not clear it; a lone CR in a row behaves the same. | The ban is limited to rows that contain the activation phrase (still defeats X2); a must-pass mutation covers an unrelated escaped pipe; the lone-CR limit is stated honestly as needing a reviewed checker change. |
| T3 | low | Section 12 said 13.1 "is not overridden anywhere" while EG1 lists 13.1 in the override inventory. | Reworded: the text of 13.1 is unchanged; its effect on packets approved in the window is narrowed only by the listed no-retroactivity topic. |
| T4 | low | NR5, NR7 and NR8 were not carried into EG1. | EG1 aligned with section 12. |
| T5 | low | Section 14.2 reverse order omitted D4 to D8 and ignored that D2 and D3 are one pull request. | "D4 to D8, then the joint D2 and D3 pull request, then D1". |
| T6 | low | The rule did not check the table's header and delimiter rows, so a table GFM renders as a paragraph could still be read. | Two-cell (standard) and five-cell (ledger) header and delimiter rows are required; mutations added. |
| T7 | info | The plan's reading of O52 ("3.0.0 remains in force" describes the state before D1) is the plan's own reading of a binding row. | Added as decision point 4, recorded in the approving ledger row. |
