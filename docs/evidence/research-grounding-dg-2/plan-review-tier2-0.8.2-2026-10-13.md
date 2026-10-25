# Tier 2 plan review: DOC-GROUNDING-PLAN 0.8.2 (packet DG-2)

| Field | Value |
| --- | --- |
| Role | Tier 2 plan reviewer (independent; did not write the plan) |
| Model | claude-opus-5-5 (plan author: claude-sonnet-5-5) |
| Candidate | PR #617, head `4a200a7d8f365f9447df7ce75854309f5a8c38c3` (base `d9f079619ef58be82716dd6a4461abaad5fdd14f`) |
| Date | 2026-10-13 |
| Verdict | **REQUEST CHANGES**, bound to `4a200a7d`: two medium findings |

Recorded by the builder from the reviewer's returned report. The wording is condensed; findings, severities and verdict are unchanged. The "Addressed in 0.8.3" column was added by the builder.

N1 to N7 and SR1 to SR10 were found present and consistent across section 12, D1, D9, EG1, section 14.2 and section 15. The four checks (plan template, plan integrity, adapter check `--strict`, contract check) pass at the head. The reviewer's own prototype of the rule, run against the real standard and ledger, agreed with the spec.

## Findings

| ID | Severity | Finding | Addressed in 0.8.3 |
| --- | --- | --- | --- |
| R1 | medium | The gating sentence ended "until then 3.0.0 governs", which contradicts the N1 handling (4.0.0 is the version in force from the D1 merge) and goes stale if another version merges; O52's "3.0.0 remains in force" was never reconciled. The sentence is hash-frozen in `AGENTS.md`. | The sentence names no version ("until then this section has no effect and the earlier sections apply unchanged"); section 12 states that O52's wording describes the state before D1 and that section 13.1 governs from the D1 merge; EG1 checks the exact text. |
| R2 | medium | No retained record of the 0.8.1 Tier 2 delta review (N1-N7) and no manifest rows for either 0.8.1 review. | Records added for the Tier 2 review of 0.8.1 and of 0.8.2; section 16 rows added. |
| R3 | low | A row naming section 22 and DG-2 is needed before any version 4.0.0 or later reads `ACTIVE`, so "section 22 stays gated" cannot coexist with activating a later version. | Stated in (e) and in decision point 1: a later version stays `PROPOSED` until D9 or a `CHANGE_REQUEST` revises the rule. |
| R4 | low | The no-retroactivity statement is not a listed section 22 topic, so section 13.1 could win and apply section 22 to packets approved in the window. | Added as a listed topic; section 13.1 is in the EG1 override inventory. |
| R5 | low | "D1 and D9 touch no checker script or test" is false (D1 edits the adapter checker and its test). | Reworded: neither touches `scripts/check-agent-contract.py` or its test. |
| R6 | low | Table boundary and cell split were defined differently for the standard and the ledger. | One definition for both files. |
| R7 | low | The in-flight plan list omitted AC-1 (`APPROVED` 0.8.6, readiness `OPEN`; D1 and D7 edit `AGENTS.md` and the pin). | AC-1 added to the first-merged-is-base rule. |
| R8 | low | Section 14.5 says "the prior standard is the recorded active version" after a forward rollback; the Version stays 4.0.0 `PROPOSED`. Reverting D1 after D2/D3 conflicts on shared lines. | Section 14.5 corrected; pre-activation reverse order D3, D2, D1 stated. |
| R9 | low | Decision points must be recorded before D1, but only EG9 checked them. | EG1 pass threshold checks decision points 1 to 3 in the approving ledger row. |
| R10 | info | The re-flip row does not reference the procedural branch-protection control. | Cross-reference added. |
| R11 | info | D1 says `static` + `unit` while EG1 and section 16 say `unit`; the prototype cases are not retained; a Decision cell starting with bold markup fails closed. | Proof class aligned; bold-markup note added; the prototype stays scratch and its cases are listed as mutations in section 12. |

## Not verifiable by this review

The owner's chat; the capability plan's frozen pointer hunk (not on `main`); the Tier A routing source for Class L; live branch-protection settings (the security review's read is cited); the future behaviour of the rule.
