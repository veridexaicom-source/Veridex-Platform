# Tier 2 delta review: DOC-GROUNDING-PLAN 0.8.1 (packet DG-2)

| Field | Value |
| --- | --- |
| Role | Tier 2 plan reviewer (independent; did not write the plan) |
| Model | claude-opus-5-5 (plan author: claude-sonnet-5-5) |
| Candidate | PR #617, head `8e2f63918fbba9ac6c5450a0e85e7c1602078453` (base `d9f079619ef58be82716dd6a4461abaad5fdd14f`) |
| Date | 2026-10-13 |
| Verdict | **REQUEST CHANGES**, bound to `8e2f6391`: two medium findings |

Retained late (flagged by the 0.8.2 Tier 2 review as R2). The reviewer's original report was only in the session transcript; this record is reconstructed by the builder from the dispositions the builder wrote down in revision 0.8.2 and is condensed. Severities and the verdict are as the builder recorded them then; the wording is the builder's.

## Findings

| ID | Severity | Finding | Addressed in 0.8.2 |
| --- | --- | --- | --- |
| N1 | medium | The window rules said 4.0.0 was "not in force" and that 3.0.0 governs section 13.1, which conflicts with section 13.1 as written (a version takes effect at the merge commit that introduces it). | Section 13.1 stands unchanged: 4.0.0 is in force from the D1 merge with its obligations inert (the O47 pattern); D1 and D9 write the Effective-date and Status text. |
| N2 | medium | Adding the `AGENTS.md` gating sentence as a required manifest sentence fails `test_the_floor_covers_exactly_the_manifest_sentences`, so D1 could not be built as listed without editing `scripts/check-agent-contract.py`. | The sentence is covered by its part's section hash and is not a required sentence. |
| N3 | low | The CI rule's heading and fence rules were under-specified and its mutation list contradicted itself on the capital-C heading. | Exactly one heading per file is required, the fence rule is stated, the mutation list is corrected. |
| N4 | low | Decision points were not recorded before D1, and option 2 was called a one-line change. | Recorded before D1; option 2 described as a new revision with new logic and tests. |
| N5 | low | The rollback did not name every cell and line D9 changes. | Enumerated. |
| N6 | low | The EG1 manifest row did not carry proof class `unit`. | Corrected. |
| N7 | info | `AGENTS.md` Version and `declared_by` expectations were unstated. | Version stays 2.0; `declared_by` stays `AGENT-CONTRACT-AC-1`. |
